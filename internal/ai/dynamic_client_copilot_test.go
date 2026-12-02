package ai

import (
	"context"
	"errors"
	"testing"
)

type copilotTestSettings map[string]string

func (s copilotTestSettings) GetAll(context.Context) (map[string]string, error) {
	return s, nil
}

type fakeAIClient struct {
	summary string
}

func (f *fakeAIClient) GenerateSummary(context.Context, string, string, string) (string, int, int, error) {
	return f.summary, 7, 3, nil
}

func (*fakeAIClient) GenerateKeyPoints(context.Context, string, string, string) ([]string, int, int, error) {
	return nil, 0, 0, nil
}

func (*fakeAIClient) GenerateTasks(context.Context, string, string, string) ([]TaskSuggestion, int, int, error) {
	return nil, 0, 0, nil
}

func TestDynamicClient_CopilotRequiresDataConsent(t *testing.T) {
	client := NewDynamicAIClient(copilotTestSettings{
		"ai_provider": ProviderGitHubCopilot,
	})
	client.copilotClientFactory = func(string) AIClient {
		t.Fatal("Copilot client should not be constructed without consent")
		return nil
	}
	if _, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", ""); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected consent gate, got %v", err)
	}
	if Configured(map[string]string{"ai_provider": ProviderGitHubCopilot}) {
		t.Fatal("Copilot should not be configured without data consent")
	}
}

func TestDynamicClient_CopilotUsesSelectedProviderAndModel(t *testing.T) {
	client := NewDynamicAIClient(copilotTestSettings{
		"ai_provider":          ProviderGitHubCopilot,
		"copilot_data_consent": "true",
		"copilot_model":        "claude-sonnet-4.5",
	})
	selectedModel := ""
	client.copilotClientFactory = func(model string) AIClient {
		selectedModel = model
		return &fakeAIClient{summary: "Copilot summary"}
	}
	summary, model, input, output, err := client.GenerateSummaryWithModel(context.Background(), "transcript", "", "")
	if err != nil {
		t.Fatalf("GenerateSummaryWithModel: %v", err)
	}
	if summary != "Copilot summary" || model != ProviderGitHubCopilot+":claude-sonnet-4.5" ||
		selectedModel != "claude-sonnet-4.5" || input != 7 || output != 3 {
		t.Fatalf("got summary=%q model=%q usage=%d/%d", summary, model, input, output)
	}
}

func TestDynamicClient_CopilotDefaultsToAutoModel(t *testing.T) {
	client := NewDynamicAIClient(copilotTestSettings{
		"ai_provider":          ProviderGitHubCopilot,
		"copilot_data_consent": "true",
	})
	selectedModel := ""
	client.copilotClientFactory = func(model string) AIClient {
		selectedModel = model
		return &fakeAIClient{summary: "Copilot summary"}
	}
	_, model, _, _, err := client.GenerateSummaryWithModel(context.Background(), "transcript", "", "")
	if err != nil {
		t.Fatalf("GenerateSummaryWithModel: %v", err)
	}
	if selectedModel != "auto" || model != ProviderGitHubCopilot+":auto" {
		t.Fatalf("selected model=%q recorded model=%q, want auto", selectedModel, model)
	}
}
