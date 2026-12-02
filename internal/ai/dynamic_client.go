package ai

import (
	"context"
	"fmt"
)

// SettingsReader is satisfied by *repository.SettingsRepository.
type SettingsReader interface {
	GetAll(ctx context.Context) (map[string]string, error)
}

const (
	ProviderClaudeCode    = "claude-code"
	ProviderGeminiAPI     = "gemini-api"
	ProviderGitHubCopilot = "github-copilot"
)

type DynamicAIClient struct {
	settings             SettingsReader
	copilotClientFactory func(model string) AIClient
}

func NewDynamicAIClient(settings SettingsReader) *DynamicAIClient {
	return &DynamicAIClient{
		settings: settings,
		copilotClientFactory: func(model string) AIClient {
			return NewCopilotClient(model)
		},
	}
}

func (d *DynamicAIClient) resolve(ctx context.Context) (AIClient, error) {
	client, _, err := d.resolveWithModel(ctx)
	return client, err
}

func (d *DynamicAIClient) resolveWithModel(ctx context.Context) (AIClient, string, error) {
	m, err := d.settings.GetAll(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("read settings: %w", err)
	}
	switch provider := selectedProvider(m); provider {
	case ProviderClaudeCode:
		token := m["claude_code_token"]
		if token == "" {
			return nil, "", fmt.Errorf("%w (conecte com Claude nas Configurações)", ErrNotConfigured)
		}
		return NewClaudeCodeClient(token, m["claude_code_model"]), ProviderClaudeCode, nil
	case ProviderGeminiAPI:
		if err := validateGeminiConfiguration(m); err != nil {
			return nil, "", err
		}
		model := normalizedGeminiModel(m["gemini_model"])
		return NewGeminiClient(m["gemini_api_key"], model), ProviderGeminiAPI + ":" + model, nil
	case ProviderGitHubCopilot:
		if err := validateCopilotConfiguration(m); err != nil {
			return nil, "", err
		}
		model := normalizedCopilotModel(m["copilot_model"])
		return d.copilotClientFactory(model), ProviderGitHubCopilot + ":" + model, nil
	default:
		return nil, "", fmt.Errorf("unsupported AI provider %q", provider)
	}
}

func (d *DynamicAIClient) GenerateSummary(ctx context.Context, transcript, notes, customPrompt string) (string, int, int, error) {
	content, _, inputTokens, outputTokens, err := d.GenerateSummaryWithModel(ctx, transcript, notes, customPrompt)
	return content, inputTokens, outputTokens, err
}

func (d *DynamicAIClient) GenerateSummaryWithModel(ctx context.Context, transcript, notes, customPrompt string) (string, string, int, int, error) {
	c, modelUsed, err := d.resolveWithModel(ctx)
	if err != nil {
		return "", "", 0, 0, err
	}
	content, inputTokens, outputTokens, err := c.GenerateSummary(ctx, transcript, notes, customPrompt)
	return content, modelUsed, inputTokens, outputTokens, err
}

func (d *DynamicAIClient) GenerateKeyPoints(ctx context.Context, transcript, notes, customPrompt string) ([]string, int, int, error) {
	c, err := d.resolve(ctx)
	if err != nil {
		return nil, 0, 0, err
	}
	return c.GenerateKeyPoints(ctx, transcript, notes, customPrompt)
}

func (d *DynamicAIClient) GenerateTasks(ctx context.Context, transcript, notes, customPrompt string) ([]TaskSuggestion, int, int, error) {
	c, err := d.resolve(ctx)
	if err != nil {
		return nil, 0, 0, err
	}
	return c.GenerateTasks(ctx, transcript, notes, customPrompt)
}
