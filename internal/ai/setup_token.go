package ai

import (
	"context"
	"fmt"
	"os/exec"
)

func LaunchSetupToken() error {
	bin, err := findClaudeBinary()
	if err != nil {
		return err
	}
	return launchConsole(bin)
}

// Console visível de propósito: setup-token exige TTY interativo e imprime o
// token na tela para o usuário copiar (spike 2026-08-29 — com stdio
// redirecionado o comando trava sem sequer abrir o browser).
var launchConsole = func(bin string) error {
	cmd := exec.Command("cmd", "/c", "start", "Conectar com Claude", "cmd", "/k", bin, "setup-token")
	return cmd.Start()
}

func TestConnection(ctx context.Context, token, model string) error {
	return testConnectionWithRunner(ctx, token, model, execRunner{})
}

func TestConfiguredConnection(ctx context.Context, settings SettingsReader) error {
	m, err := settings.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("read settings: %w", err)
	}
	switch provider := selectedProvider(m); provider {
	case ProviderClaudeCode:
		if m["claude_code_token"] == "" {
			return fmt.Errorf("%w (conecte com Claude nas Configurações)", ErrNotConfigured)
		}
		return TestConnection(ctx, m["claude_code_token"], m["claude_code_model"])
	case ProviderGeminiAPI:
		if err := validateGeminiConfiguration(m); err != nil {
			return err
		}
		return NewGeminiClient(m["gemini_api_key"], normalizedGeminiModel(m["gemini_model"])).TestConnection(ctx)
	case ProviderGitHubCopilot:
		if err := validateCopilotConfiguration(m); err != nil {
			return err
		}
		return NewCopilotClient(normalizedCopilotModel(m["copilot_model"])).TestConnection(ctx)
	default:
		return fmt.Errorf("unsupported AI provider %q", provider)
	}
}

func testConnectionWithRunner(ctx context.Context, token, model string, r commandRunner) error {
	c := newClaudeCodeClientWithRunner(token, model, r)
	ctx, cancel := context.WithTimeout(ctx, generateTimeout)
	defer cancel()
	_, _, _, err := c.callJSON(ctx, `Return ONLY the JSON object {"ok":true} and no extra text.`)
	return err
}
