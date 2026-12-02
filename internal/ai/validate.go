package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ErrNotConfigured is returned (wrapped) when the selected provider is not usable.
var ErrNotConfigured = errors.New("AI not configured")

// Configured checks local provider settings without making network requests.
func Configured(m map[string]string) bool {
	switch selectedProvider(m) {
	case ProviderClaudeCode:
		return m["claude_code_token"] != ""
	case ProviderGeminiAPI:
		return validateGeminiConfiguration(m) == nil
	case ProviderGitHubCopilot:
		return validateCopilotConfiguration(m) == nil
	default:
		return false
	}
}

func selectedProvider(m map[string]string) string {
	if m["ai_provider"] == "" {
		return ProviderClaudeCode
	}
	return m["ai_provider"]
}

func normalizedGeminiModel(model string) string {
	if model == "" {
		return defaultGeminiModel
	}
	return model
}

func IsFreeGeminiModel(model string) bool {
	return normalizedGeminiModel(model) == defaultGeminiModel
}

func validateGeminiConfiguration(m map[string]string) error {
	model := normalizedGeminiModel(m["gemini_model"])
	if m["gemini_api_key"] == "" {
		return fmt.Errorf("%w (configure a chave Gemini nas Configurações)", ErrNotConfigured)
	}
	if IsFreeGeminiModel(model) && m["gemini_free_data_consent"] != "true" {
		return fmt.Errorf("%w (confirme o uso de dados do Gemini Free nas Configurações)", ErrNotConfigured)
	}
	if !IsFreeGeminiModel(model) && m["gemini_paid_model_confirmed_for"] != model {
		return fmt.Errorf("%w (confirme a cobrança do modelo Gemini selecionado nas Configurações)", ErrNotConfigured)
	}
	return nil
}

func validateCopilotConfiguration(m map[string]string) error {
	if m["copilot_data_consent"] != "true" {
		return fmt.Errorf("%w (confirme o envio de dados ao GitHub Copilot nas Configurações)", ErrNotConfigured)
	}
	return nil
}

// IsAuthError reports whether err represents an API authentication failure
// (invalid/expired key), as opposed to a transient or unrelated error.
func IsAuthError(err error) bool {
	if err == nil {
		return false
	}
	var geminiErr *GeminiAPIError
	if errors.As(err, &geminiErr) && (geminiErr.StatusCode == http.StatusUnauthorized || geminiErr.StatusCode == http.StatusForbidden) {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "authentication") ||
		strings.Contains(s, "invalid x-api-key") ||
		strings.Contains(s, "invalid api key") ||
		strings.Contains(s, "incorrect api key") ||
		strings.Contains(s, "oauth token") ||
		strings.Contains(s, "token expired") ||
		strings.Contains(s, "please run /login") ||
		strings.Contains(s, "invalid bearer")
}

// Ping checks local configuration and local CLI state without generating a model response.
func Ping(ctx context.Context, settings SettingsReader) (configured bool, valid *bool, err error) {
	m, err := settings.GetAll(ctx)
	if err != nil {
		return false, nil, err
	}
	provider := selectedProvider(m)
	if provider == ProviderGeminiAPI {
		return Configured(m), nil, nil
	}
	if provider == ProviderGitHubCopilot {
		if !Configured(m) {
			return false, nil, nil
		}
		authenticated, err := CopilotAuthStatus(ctx)
		if err != nil {
			invalid := false
			return true, &invalid, err
		}
		return true, &authenticated, nil
	}
	if provider != ProviderClaudeCode {
		return false, nil, nil
	}
	if !Configured(m) {
		return false, nil, nil
	}
	bin, err := findClaudeBinary()
	if err != nil {
		invalid := false
		return true, &invalid, err
	}
	_, stderr, err := execRunner{}.Run(ctx, bin, []string{"--version"}, "", nil)
	if err != nil {
		invalid := false
		return true, &invalid, fmt.Errorf("claude --version falhou: %w (stderr: %s)", err, stderr)
	}
	valid = new(bool)
	*valid = true
	return true, valid, nil
}
