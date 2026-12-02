package ai

import (
	"context"
	"errors"
	"strings"
	"testing"

	copilot "github.com/github/copilot-sdk/go"
)

type fakeCopilotExecutor struct {
	content string
	input   int
	output  int
	err     error
	prompt  string
	model   string
	models  []string
}

func (f *fakeCopilotExecutor) Execute(_ context.Context, prompt, model string) (string, int, int, error) {
	f.prompt = prompt
	f.model = model
	f.models = append(f.models, model)
	return f.content, f.input, f.output, f.err
}

func TestCopilotClient_GeneratesStructuredContent(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantPrompt  string
		assertValue func(*testing.T, *CopilotClient, *fakeCopilotExecutor)
	}{
		{
			name:       "summary",
			content:    `{"summary":"meeting summary"}`,
			wantPrompt: "Summarize the meeting",
			assertValue: func(t *testing.T, client *CopilotClient, executor *fakeCopilotExecutor) {
				t.Helper()
				summary, input, output, err := client.GenerateSummary(context.Background(), "transcript", "notes", "")
				if err != nil {
					t.Fatal(err)
				}
				if summary != "meeting summary" || input != 12 || output != 5 {
					t.Fatalf("got summary=%q usage=%d/%d", summary, input, output)
				}
				if !strings.Contains(executor.prompt, "Transcript:\ntranscript") ||
					!strings.Contains(executor.prompt, "Meeting Notes (added by the user):\nnotes") {
					t.Fatalf("prompt omitted meeting context: %q", executor.prompt)
				}
			},
		},
		{
			name:       "key points",
			content:    `["point one","point two"]`,
			wantPrompt: "Extract the key points",
			assertValue: func(t *testing.T, client *CopilotClient, executor *fakeCopilotExecutor) {
				t.Helper()
				points, input, output, err := client.GenerateKeyPoints(context.Background(), "transcript", "", "")
				if err != nil {
					t.Fatal(err)
				}
				if len(points) != 2 || points[0] != "point one" || input != 12 || output != 5 {
					t.Fatalf("got points=%v usage=%d/%d", points, input, output)
				}
			},
		},
		{
			name:    "tasks",
			content: `[{"description":"follow up","assignee":"Alex","priority":"high"}]`,
			assertValue: func(t *testing.T, client *CopilotClient, executor *fakeCopilotExecutor) {
				t.Helper()
				tasks, input, output, err := client.GenerateTasks(context.Background(), "transcript", "", "")
				if err != nil {
					t.Fatal(err)
				}
				if len(tasks) != 1 || tasks[0].Description != "follow up" || tasks[0].Assignee != "Alex" ||
					tasks[0].Priority != "high" || input != 12 || output != 5 {
					t.Fatalf("got tasks=%+v usage=%d/%d", tasks, input, output)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor := &fakeCopilotExecutor{content: test.content, input: 12, output: 5}
			client := &CopilotClient{executor: executor}
			test.assertValue(t, client, executor)
			if test.wantPrompt != "" && !strings.Contains(executor.prompt, test.wantPrompt) {
				t.Fatalf("prompt %q does not contain %q", executor.prompt, test.wantPrompt)
			}
		})
	}
}

func TestCopilotClient_TestConnectionValidatesResponse(t *testing.T) {
	executor := &fakeCopilotExecutor{content: `{"ok":true}`}
	if err := (&CopilotClient{executor: executor}).TestConnection(context.Background()); err != nil {
		t.Fatalf("TestConnection: %v", err)
	}
	if !strings.Contains(executor.prompt, `{"ok":true}`) {
		t.Fatalf("unexpected test prompt: %q", executor.prompt)
	}
	if executor.model != "auto" {
		t.Fatalf("connection test model = %q, want auto", executor.model)
	}
}

func TestCopilotClient_GenerateSummaryEscapesLiteralNewlinesInJSONStrings(t *testing.T) {
	executor := &fakeCopilotExecutor{content: "{\n  \"summary\": \"First paragraph.\nSecond paragraph.\"\n}"}
	client := &CopilotClient{executor: executor}

	summary, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", "")
	if err != nil {
		t.Fatalf("GenerateSummary: %v", err)
	}
	if summary != "First paragraph.\nSecond paragraph." {
		t.Fatalf("summary = %q, want paragraph break preserved", summary)
	}
	if !strings.Contains(executor.prompt, `Encode paragraph breaks as \n`) {
		t.Fatalf("prompt does not request escaped paragraph breaks: %q", executor.prompt)
	}
}

func TestCopilotClient_UsesSelectedModel(t *testing.T) {
	executor := &fakeCopilotExecutor{content: `{"summary":"meeting summary"}`}
	client := &CopilotClient{executor: executor, model: "claude-sonnet-4.5"}

	if _, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", ""); err != nil {
		t.Fatalf("GenerateSummary: %v", err)
	}
	if executor.model != "claude-sonnet-4.5" {
		t.Fatalf("model = %q, want claude-sonnet-4.5", executor.model)
	}
}

func TestCopilotClient_UsesSelectedModelForEveryOperation(t *testing.T) {
	executor := &fakeCopilotExecutor{}
	client := &CopilotClient{executor: executor, model: "gpt-5.3"}

	executor.content = `{"summary":"summary"}`
	if _, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", ""); err != nil {
		t.Fatalf("GenerateSummary: %v", err)
	}
	executor.content = `["point"]`
	if _, _, _, err := client.GenerateKeyPoints(context.Background(), "transcript", "", ""); err != nil {
		t.Fatalf("GenerateKeyPoints: %v", err)
	}
	executor.content = `[]`
	if _, _, _, err := client.GenerateTasks(context.Background(), "transcript", "", ""); err != nil {
		t.Fatalf("GenerateTasks: %v", err)
	}
	executor.content = `{"ok":true}`
	if err := client.TestConnection(context.Background()); err != nil {
		t.Fatalf("TestConnection: %v", err)
	}

	if len(executor.models) != 4 {
		t.Fatalf("model calls = %v, want 4 operations", executor.models)
	}
	for _, model := range executor.models {
		if model != "gpt-5.3" {
			t.Fatalf("model calls = %v, want gpt-5.3 for every operation", executor.models)
		}
	}
}

func TestCopilotClient_PropagatesExecutorErrorsAndRejectsMalformedJSON(t *testing.T) {
	executorErr := errors.New("temporary Copilot error")
	client := &CopilotClient{executor: &fakeCopilotExecutor{err: executorErr}}
	if _, _, _, err := client.GenerateSummary(context.Background(), "transcript", "", ""); !errors.Is(err, executorErr) {
		t.Fatalf("expected executor error, got %v", err)
	}

	client = &CopilotClient{executor: &fakeCopilotExecutor{content: "not-json"}}
	if _, _, _, err := client.GenerateTasks(context.Background(), "transcript", "", ""); err == nil {
		t.Fatal("expected malformed response to fail")
	}
}

func TestCopilotEnvironment_UsesDedicatedHomeWithoutAmbientTokens(t *testing.T) {
	t.Setenv("COPILOT_HOME", "old-home")
	t.Setenv("COPILOT_DISABLE_KEYTAR", "1")
	t.Setenv("COPILOT_GITHUB_TOKEN", "copilot-token")
	t.Setenv("GITHUB_TOKEN", "github-token")
	t.Setenv("GH_TOKEN", "gh-token")
	t.Setenv("GH_ENTERPRISE_TOKEN", "enterprise-token")
	t.Setenv("GITHUB_ENTERPRISE_TOKEN", "enterprise-token")

	var homes []string
	for _, entry := range copilotEnvironment("dedicated-home") {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch strings.ToUpper(key) {
		case "COPILOT_HOME":
			homes = append(homes, value)
		case "COPILOT_DISABLE_KEYTAR", "COPILOT_GITHUB_TOKEN", "GITHUB_TOKEN", "GH_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN":
			t.Fatalf("ambient authentication variable %s was inherited", key)
		}
	}
	if len(homes) != 1 || homes[0] != "dedicated-home" {
		t.Fatalf("COPILOT_HOME values = %v, want only dedicated-home", homes)
	}
}

func TestCopilotSDKClient_UsesLoggedInUserAuthentication(t *testing.T) {
	options := copilotSDKClientOptions("copilot.exe", "copilot-home")
	if options.BaseDirectory != "copilot-home" ||
		options.UseLoggedInUser == nil || !*options.UseLoggedInUser ||
		options.Mode != copilot.ModeCopilotCli {
		t.Fatalf("Copilot SDK must use the logged-in user without empty mode: %+v", options)
	}
	for _, entry := range options.Env {
		if strings.EqualFold(entry, "COPILOT_DISABLE_KEYTAR=1") {
			t.Fatal("Copilot SDK environment disables keytar authentication")
		}
	}
}

func TestCopilotSessionConfig_DisablesToolsAndLocalContext(t *testing.T) {
	config := newCopilotSessionConfig("meeting-notes-test", "claude-sonnet-4.5")
	if config.SessionID != "meeting-notes-test" || config.Model != "claude-sonnet-4.5" ||
		config.AvailableTools == nil || len(config.AvailableTools) != 0 {
		t.Fatalf("unexpected session identity or tools: %+v", config)
	}
	if config.EnableSessionTelemetry == nil || *config.EnableSessionTelemetry ||
		config.EnableSessionStore == nil || *config.EnableSessionStore ||
		config.EnableFileChangeTracking == nil || *config.EnableFileChangeTracking ||
		config.EnableHostGitOperations == nil || *config.EnableHostGitOperations ||
		config.EnableFileHooks == nil || *config.EnableFileHooks ||
		config.EnableSkills == nil || *config.EnableSkills ||
		config.SkipCustomInstructions == nil || !*config.SkipCustomInstructions {
		t.Fatal("Copilot session does not disable telemetry, persistence, tools, or local instructions")
	}
	if config.SystemMessage == nil || config.SystemMessage.Sections["environment_context"].Action != copilot.SectionActionRemove {
		t.Fatal("Copilot session must omit local environment context")
	}
}

func TestCopilotSessionConfig_DefaultsToAutoModel(t *testing.T) {
	if got := newCopilotSessionConfig("meeting-notes-test", "").Model; got != "auto" {
		t.Fatalf("default model = %q, want auto", got)
	}
}

func TestCleanupCopilotRuntime_DeletesSessionAndStopsAfterDeleteFailure(t *testing.T) {
	deleteErr := errors.New("delete failed")
	stopErr := errors.New("stop failed")
	deleteCalled := false
	stopCalled := false

	err := cleanupCopilotRuntime(
		context.Background(),
		"meeting-notes-test",
		func(_ context.Context, sessionID string) error {
			deleteCalled = true
			if sessionID != "meeting-notes-test" {
				t.Fatalf("deleted session %q, want meeting-notes-test", sessionID)
			}
			return deleteErr
		},
		func() error {
			stopCalled = true
			return stopErr
		},
	)
	if !deleteCalled || !stopCalled {
		t.Fatalf("cleanup calls: delete=%v stop=%v", deleteCalled, stopCalled)
	}
	if !errors.Is(err, deleteErr) || !errors.Is(err, stopErr) {
		t.Fatalf("cleanup error %v does not include both failures", err)
	}
}

func TestCleanupCopilotRuntimeStopsWithoutSession(t *testing.T) {
	deleteCalled := false
	stopCalled := false
	err := cleanupCopilotRuntime(
		context.Background(),
		"",
		func(context.Context, string) error {
			deleteCalled = true
			return nil
		},
		func() error {
			stopCalled = true
			return nil
		},
	)
	if deleteCalled || !stopCalled || err != nil {
		t.Fatalf("cleanup without session: delete=%v stop=%v error=%v", deleteCalled, stopCalled, err)
	}
}
