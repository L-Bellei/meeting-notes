package services_test

import (
	"context"
	"errors"
	"testing"

	"meeting-notes/internal/database"
	"meeting-notes/internal/repository"
	"meeting-notes/internal/services"
)

func newSettingsSvc(t *testing.T) *services.SettingsService {
	t.Helper()
	db, err := database.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return services.NewSettingsService(repository.NewSettingsRepository(db))
}

func TestSettingsService_GetAll_ReturnsMap(t *testing.T) {
	svc := newSettingsSvc(t)
	m, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if _, ok := m["ai_provider"]; !ok {
		t.Error("expected ai_provider key")
	}
	if m["ai_provider"] != "claude-code" {
		t.Errorf("ai_provider = %q, want claude-code", m["ai_provider"])
	}
	if m["gemini_model"] != "gemini-3.8-flash" {
		t.Errorf("gemini_model = %q, want gemini-3.8-flash", m["gemini_model"])
	}
	if m["copilot_data_consent"] != "false" {
		t.Errorf("copilot_data_consent = %q, want false", m["copilot_data_consent"])
	}
	if m["copilot_model"] != "auto" {
		t.Errorf("copilot_model = %q, want auto", m["copilot_model"])
	}
}

func TestSettingsService_Update_ClaudeCodeTokenAccepted(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"claude_code_token": "sk-ant-oat-abc123"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	m, _ := svc.GetAll(context.Background())
	if m["claude_code_token"] != "sk-ant-oat-abc123" {
		t.Errorf("claude_code_token = %q, want sk-ant-oat-abc123", m["claude_code_token"])
	}
}

func TestSettingsService_Update_AnthropicApiKeyRejected(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"anthropic_api_key": "sk-ant-123"})
	var ve *services.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *services.ValidationError, got %T: %v", err, err)
	}
}

func TestSettingsService_Update_AIProviderAcceptedValues(t *testing.T) {
	svc := newSettingsSvc(t)
	for _, provider := range []string{"claude-code", "gemini-api", "github-copilot"} {
		if err := svc.Update(context.Background(), map[string]string{"ai_provider": provider}); err != nil {
			t.Fatalf("%s: %v", provider, err)
		}
	}
	if err := svc.Update(context.Background(), map[string]string{"ai_provider": "gemini"}); err == nil {
		t.Fatal("expected invalid provider to be rejected")
	}
}

func TestSettingsService_Update_CopilotConsentAccepted(t *testing.T) {
	svc := newSettingsSvc(t)
	if err := svc.Update(context.Background(), map[string]string{"copilot_data_consent": "true"}); err != nil {
		t.Fatalf("Update Copilot consent: %v", err)
	}
	m, _ := svc.GetAll(context.Background())
	if m["copilot_data_consent"] != "true" {
		t.Fatalf("copilot_data_consent = %q, want true", m["copilot_data_consent"])
	}
}

func TestSettingsService_Update_CopilotModelAccepted(t *testing.T) {
	svc := newSettingsSvc(t)
	if err := svc.Update(context.Background(), map[string]string{"copilot_model": "claude-sonnet-4.5"}); err != nil {
		t.Fatalf("Update Copilot model: %v", err)
	}
	m, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if m["copilot_model"] != "claude-sonnet-4.5" {
		t.Fatalf("copilot_model = %q, want claude-sonnet-4.5", m["copilot_model"])
	}
}

func TestSettingsService_Update_GeminiSettingsAccepted(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{
		"gemini_api_key":                  "key",
		"gemini_model":                    "custom-model",
		"gemini_free_data_consent":        "true",
		"gemini_paid_model_confirmed_for": "custom-model",
	})
	if err != nil {
		t.Fatalf("Update Gemini settings: %v", err)
	}
}

func TestSettingsService_Update_ClaudeCodeModel_ValidValue(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"claude_code_model": "opus"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	m, _ := svc.GetAll(context.Background())
	if m["claude_code_model"] != "opus" {
		t.Errorf("claude_code_model = %q, want opus", m["claude_code_model"])
	}
}

func TestSettingsService_Update_ClaudeCodeModel_FreeTextAccepted(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"claude_code_model": "claude-sonnet-4-6"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	m, _ := svc.GetAll(context.Background())
	if m["claude_code_model"] != "claude-sonnet-4-6" {
		t.Errorf("claude_code_model = %q, want claude-sonnet-4-6", m["claude_code_model"])
	}
}

func TestSettingsService_Update_InvalidWhisperModel(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"whisper_model": "huge"})
	var ve *services.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *services.ValidationError, got %T: %v", err, err)
	}
}

func TestSettingsService_Update_UnknownKeyRejected(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"unknown_key": "value"})
	var ve *services.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *services.ValidationError, got %T: %v", err, err)
	}
}

func TestSettingsService_Update_SidebarPinned(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"sidebar_pinned": "true"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	m, _ := svc.GetAll(context.Background())
	if m["sidebar_pinned"] != "true" {
		t.Errorf("sidebar_pinned = %q, want true", m["sidebar_pinned"])
	}
}

func TestSettingsService_Update_InvalidSidebarPinned(t *testing.T) {
	svc := newSettingsSvc(t)
	err := svc.Update(context.Background(), map[string]string{"sidebar_pinned": "yes"})
	var ve *services.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *services.ValidationError, got %T: %v", err, err)
	}
}

func TestSettingsService_Update_WhisperDeviceValidValues(t *testing.T) {
	svc := newSettingsSvc(t)
	for _, v := range []string{"auto", "gpu", "cpu"} {
		if err := svc.Update(context.Background(), map[string]string{"whisper_device": v}); err != nil {
			t.Fatalf("%s: %v", v, err)
		}
	}
	for _, v := range []string{"cuda", "vulkan", "tpu"} {
		if err := svc.Update(context.Background(), map[string]string{"whisper_device": v}); err == nil {
			t.Fatalf("%s deveria ser rejeitado: o backend é escolha interna, a UI só conhece auto/gpu/cpu", v)
		}
	}
}
