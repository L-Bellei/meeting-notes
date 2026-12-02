package ai_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"meeting-notes/internal/ai"
)

type fakeSettingsRepo struct {
	data map[string]string
}

func (f *fakeSettingsRepo) GetAll(ctx context.Context) (map[string]string, error) {
	return f.data, nil
}

func TestDynamicClient_NoToken_ReturnsNotConfigured(t *testing.T) {
	repo := &fakeSettingsRepo{data: map[string]string{"claude_code_token": ""}}
	c := ai.NewDynamicAIClient(repo)
	_, _, _, err := c.GenerateSummary(context.Background(), "transcript", "", "")
	if !errors.Is(err, ai.ErrNotConfigured) {
		t.Fatalf("esperava ErrNotConfigured, veio %v", err)
	}
}

func TestDynamicClient_WithToken_ResolvesClient(t *testing.T) {
	repo := &fakeSettingsRepo{data: map[string]string{
		"claude_code_token": "sk-token",
		"claude_code_model": "sonnet",
	}}
	c := ai.NewDynamicAIClient(repo)
	_, _, _, err := c.GenerateSummary(context.Background(), "transcript", "", "")
	if errors.Is(err, ai.ErrNotConfigured) {
		t.Fatalf("nao esperava ErrNotConfigured, veio %v", err)
	}
}

func TestDynamicClient_GeminiRequiresFreeTierConsent(t *testing.T) {
	repo := &fakeSettingsRepo{data: map[string]string{
		"ai_provider":    "gemini-api",
		"gemini_api_key": "test-key",
		"gemini_model":   "gemini-3.8-flash",
	}}
	client := ai.NewDynamicAIClient(repo)
	_, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", "")
	if !errors.Is(err, ai.ErrNotConfigured) || !strings.Contains(err.Error(), "confirme o uso") {
		t.Fatalf("expected free-tier consent gate, got %v", err)
	}
}

func TestDynamicClient_GeminiPaidModelRequiresMatchingConfirmation(t *testing.T) {
	repo := &fakeSettingsRepo{data: map[string]string{
		"ai_provider":                     "gemini-api",
		"gemini_api_key":                  "test-key",
		"gemini_model":                    "gemini-4-argon",
		"gemini_paid_model_confirmed_for": "another-model",
	}}
	client := ai.NewDynamicAIClient(repo)
	_, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", "")
	if !errors.Is(err, ai.ErrNotConfigured) || !strings.Contains(err.Error(), "confirme a cobrança") {
		t.Fatalf("expected paid-model confirmation gate, got %v", err)
	}
}
