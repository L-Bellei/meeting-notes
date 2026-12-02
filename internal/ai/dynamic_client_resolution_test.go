package ai

import (
	"context"
	"testing"
)

type settingsMap map[string]string

func (s settingsMap) GetAll(context.Context) (map[string]string, error) {
	return s, nil
}

func TestDynamicClient_ResolvesGeminiAfterExplicitSelection(t *testing.T) {
	dynamic := NewDynamicAIClient(settingsMap{
		"ai_provider":              ProviderGeminiAPI,
		"gemini_api_key":           "test-key",
		"gemini_model":             defaultGeminiModel,
		"gemini_free_data_consent": "true",
	})
	client, modelUsed, err := dynamic.resolveWithModel(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := client.(*GeminiClient); !ok {
		t.Fatalf("resolved %T, want *GeminiClient", client)
	}
	if modelUsed != "gemini-api:gemini-3.8-flash" {
		t.Fatalf("modelUsed = %q", modelUsed)
	}
}
