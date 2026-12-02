package ai

import (
	"context"
	"errors"
	"testing"

	copilot "github.com/github/copilot-sdk/go"
)

type fakeCopilotModelRuntime struct {
	startErr  error
	authErr   error
	listErr   error
	stopErr   error
	auth      *copilot.GetAuthStatusResponse
	available []copilot.ModelInfo
	started   bool
	stopped   bool
}

func (f *fakeCopilotModelRuntime) Start(context.Context) error {
	f.started = true
	return f.startErr
}

func (f *fakeCopilotModelRuntime) GetAuthStatus(context.Context) (*copilot.GetAuthStatusResponse, error) {
	return f.auth, f.authErr
}

func (f *fakeCopilotModelRuntime) ListModels(context.Context) ([]copilot.ModelInfo, error) {
	return f.available, f.listErr
}

func (f *fakeCopilotModelRuntime) Stop() error {
	f.stopped = true
	return f.stopErr
}

func TestListCopilotModelsRequiresSavedProviderAndConsent(t *testing.T) {
	tests := []struct {
		name     string
		settings copilotTestSettings
	}{
		{
			name: "provider not selected",
			settings: copilotTestSettings{
				"ai_provider":          ProviderClaudeCode,
				"copilot_data_consent": "true",
			},
		},
		{
			name: "consent missing",
			settings: copilotTestSettings{
				"ai_provider": ProviderGitHubCopilot,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ListCopilotModels(context.Background(), test.settings)
			if !errors.Is(err, ErrNotConfigured) {
				t.Fatalf("ListCopilotModels error = %v, want ErrNotConfigured", err)
			}
		})
	}
}

func TestListCopilotModelsMapsAuthenticatedRuntimeOptions(t *testing.T) {
	authType := "user"
	runtime := &fakeCopilotModelRuntime{
		auth: &copilot.GetAuthStatusResponse{IsAuthenticated: true, AuthType: &authType},
		available: []copilot.ModelInfo{
			{ID: "claude-sonnet-4.5", Name: "Claude Sonnet 4.5"},
			{ID: "gpt-5.3"},
			{Name: "Missing ID"},
		},
	}

	models, err := listCopilotModelsWithRuntime(context.Background(), runtime)
	if err != nil {
		t.Fatalf("listCopilotModelsWithRuntime: %v", err)
	}
	if !runtime.started || !runtime.stopped {
		t.Fatalf("runtime lifecycle: started=%v stopped=%v", runtime.started, runtime.stopped)
	}
	if len(models) != 2 || models[0] != (CopilotModelOption{ID: "claude-sonnet-4.5", Name: "Claude Sonnet 4.5"}) ||
		models[1] != (CopilotModelOption{ID: "gpt-5.3", Name: "gpt-5.3"}) {
		t.Fatalf("models = %+v", models)
	}
}

func TestListCopilotModelsRejectsUnauthenticatedRuntime(t *testing.T) {
	runtime := &fakeCopilotModelRuntime{
		auth: &copilot.GetAuthStatusResponse{IsAuthenticated: false},
	}

	_, err := listCopilotModelsWithRuntime(context.Background(), runtime)
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("error = %v, want ErrNotConfigured", err)
	}
	if !runtime.started || !runtime.stopped {
		t.Fatalf("runtime lifecycle: started=%v stopped=%v", runtime.started, runtime.stopped)
	}
}

func TestListCopilotModelsPropagatesCatalogAndCleanupErrors(t *testing.T) {
	listErr := errors.New("model catalog unavailable")
	stopErr := errors.New("runtime stop failed")
	authType := "user"
	runtime := &fakeCopilotModelRuntime{
		auth:    &copilot.GetAuthStatusResponse{IsAuthenticated: true, AuthType: &authType},
		listErr: listErr,
		stopErr: stopErr,
	}

	_, err := listCopilotModelsWithRuntime(context.Background(), runtime)
	if !errors.Is(err, listErr) || !errors.Is(err, stopErr) {
		t.Fatalf("error = %v, want both catalog and cleanup errors", err)
	}
}
