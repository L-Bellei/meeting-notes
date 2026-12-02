package ai_test

import (
	"context"
	"errors"
	"testing"

	"meeting-notes/internal/ai"
)

func TestConfigured(t *testing.T) {
	cases := []struct {
		name string
		m    map[string]string
		want bool
	}{
		{"with token", map[string]string{"claude_code_token": "sk-x"}, true},
		{"empty token", map[string]string{"claude_code_token": ""}, false},
		{"missing token", map[string]string{}, false},
		{"Gemini without consent", map[string]string{"ai_provider": "gemini-api", "gemini_api_key": "key", "gemini_model": "gemini-3.8-flash"}, false},
		{"Gemini Free with consent", map[string]string{"ai_provider": "gemini-api", "gemini_api_key": "key", "gemini_model": "gemini-3.8-flash", "gemini_free_data_consent": "true"}, true},
		{"Gemini paid without matching confirmation", map[string]string{"ai_provider": "gemini-api", "gemini_api_key": "key", "gemini_model": "gemini-4-argon", "gemini_paid_model_confirmed_for": "other-model"}, false},
		{"Gemini paid with matching confirmation", map[string]string{"ai_provider": "gemini-api", "gemini_api_key": "key", "gemini_model": "gemini-4-argon", "gemini_paid_model_confirmed_for": "gemini-4-argon"}, true},
		{"Copilot without data consent", map[string]string{"ai_provider": ai.ProviderGitHubCopilot}, false},
		{"Copilot with data consent", map[string]string{"ai_provider": ai.ProviderGitHubCopilot, "copilot_data_consent": "true"}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ai.Configured(tc.m); got != tc.want {
				t.Fatalf("Configured(%v) = %v, want %v", tc.m, got, tc.want)
			}
		})
	}
}

func TestPing_GeminiDoesNotPerformRemoteValidation(t *testing.T) {
	repo := &fakeSettingsRepo{data: map[string]string{
		"ai_provider":              "gemini-api",
		"gemini_api_key":           "key",
		"gemini_model":             "gemini-3.8-flash",
		"gemini_free_data_consent": "true",
	}}
	configured, valid, err := ai.Ping(context.Background(), repo)
	if err != nil || !configured || valid != nil {
		t.Fatalf("Ping = configured %v, valid %v, err %v", configured, valid, err)
	}
}

func TestErrNotConfiguredIsWrapped(t *testing.T) {
	repo := &fakeSettingsRepo{data: map[string]string{
		"claude_code_token": "",
	}}
	c := ai.NewDynamicAIClient(repo)
	_, _, _, err := c.GenerateSummary(context.Background(), "transcript", "", "")
	if !errors.Is(err, ai.ErrNotConfigured) {
		t.Fatalf("expected error to wrap ai.ErrNotConfigured, got %v", err)
	}
}

func TestIsAuthError(t *testing.T) {
	if ai.IsAuthError(errors.New("some random failure")) {
		t.Fatal("plain error should not be an auth error")
	}
	if !ai.IsAuthError(errors.New("authentication_error: invalid x-api-key")) {
		t.Fatal("substring fallback should detect auth error")
	}
	if !ai.IsAuthError(errors.New("OAuth token expired. Please run /login")) {
		t.Fatal("oauth token expired message should be detected as auth error")
	}
	if !ai.IsAuthError(&ai.GeminiAPIError{StatusCode: 401, Message: "API key invalid"}) {
		t.Fatal("Gemini HTTP 401 should be detected as an auth error")
	}
}
