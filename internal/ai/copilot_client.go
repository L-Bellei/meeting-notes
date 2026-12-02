package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	copilot "github.com/github/copilot-sdk/go"
	"github.com/github/copilot-sdk/go/rpc"
	"github.com/google/uuid"
)

type copilotExecutor interface {
	Execute(ctx context.Context, prompt, model string) (content string, inputTokens, outputTokens int, err error)
}

type CopilotClient struct {
	executor copilotExecutor
	model    string
}

type copilotSDKExecutor struct{}

func NewCopilotClient(model string) *CopilotClient {
	return &CopilotClient{executor: copilotSDKExecutor{}, model: normalizedCopilotModel(model)}
}

func (c *CopilotClient) GenerateSummary(ctx context.Context, transcript, notes, customPrompt string) (string, int, int, error) {
	const instruction = `Return ONLY a JSON object with the shape {"summary":"..."} and no extra text. Summarize the meeting in 2-3 paragraphs, in the same language as the content. Encode paragraph breaks as \n inside the JSON string; do not include literal line breaks inside a JSON string.`
	prompt := fmt.Sprintf("%s\n\nContent:\n%s", buildInstruction(instruction, customPrompt), buildContext(transcript, notes))
	text, input, output, err := c.executor.Execute(ctx, prompt, normalizedCopilotModel(c.model))
	if err != nil {
		return "", 0, 0, err
	}
	var result struct {
		Summary string `json:"summary"`
	}
	if err := unmarshalCopilotJSON(text, &result); err != nil {
		return "", 0, 0, fmt.Errorf("parse Copilot summary response: %w", err)
	}
	if strings.TrimSpace(result.Summary) == "" {
		return "", 0, 0, errors.New("Copilot returned an empty summary")
	}
	return result.Summary, input, output, nil
}

func (c *CopilotClient) GenerateKeyPoints(ctx context.Context, transcript, notes, customPrompt string) ([]string, int, int, error) {
	const instruction = `Return ONLY a JSON array of strings and no extra text. Extract the key points discussed in the meeting, in the same language as the content.`
	prompt := fmt.Sprintf("%s\n\nContent:\n%s", buildInstruction(instruction, customPrompt), buildContext(transcript, notes))
	text, input, output, err := c.executor.Execute(ctx, prompt, normalizedCopilotModel(c.model))
	if err != nil {
		return nil, 0, 0, err
	}
	var points []string
	if err := unmarshalCopilotJSON(text, &points); err != nil {
		return nil, 0, 0, fmt.Errorf("parse Copilot key points response: %w", err)
	}
	return points, input, output, nil
}

func (c *CopilotClient) GenerateTasks(ctx context.Context, transcript, notes, customPrompt string) ([]TaskSuggestion, int, int, error) {
	const instruction = `Return ONLY a JSON array with the shape [{"description":"...","assignee":"name or empty string","priority":"low|medium|high"}] and no extra text. Extract action items from the meeting, in the same language as the content.`
	prompt := fmt.Sprintf("%s\n\nContent:\n%s", buildInstruction(instruction, customPrompt), buildContext(transcript, notes))
	text, input, output, err := c.executor.Execute(ctx, prompt, normalizedCopilotModel(c.model))
	if err != nil {
		return nil, 0, 0, err
	}
	var tasks []TaskSuggestion
	if err := unmarshalCopilotJSON(text, &tasks); err != nil {
		return nil, 0, 0, fmt.Errorf("parse Copilot tasks response: %w", err)
	}
	return tasks, input, output, nil
}

func (c *CopilotClient) TestConnection(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	text, _, _, err := c.executor.Execute(ctx, `Return only the JSON object {"ok":true}.`, normalizedCopilotModel(c.model))
	if err != nil {
		return err
	}
	var result struct {
		OK bool `json:"ok"`
	}
	if err := unmarshalCopilotJSON(text, &result); err != nil {
		return fmt.Errorf("parse Copilot connection test response: %w", err)
	}
	if !result.OK {
		return errors.New("Copilot connection test returned an unexpected response")
	}
	return nil
}

func unmarshalCopilotJSON(text string, target any) error {
	return json.Unmarshal(escapeJSONControlCharacters([]byte(stripJSONFence(text))), target)
}

func escapeJSONControlCharacters(data []byte) []byte {
	result := make([]byte, 0, len(data))
	inString := false
	escaped := false
	const hexDigits = "0123456789abcdef"

	for _, current := range data {
		if !inString {
			result = append(result, current)
			if current == '"' {
				inString = true
			}
			continue
		}

		if escaped {
			if current < 0x20 {
				result = append(result, '\\')
				escaped = false
			} else {
				result = append(result, current)
				escaped = false
				continue
			}
		}

		switch {
		case current == '\\':
			result = append(result, current)
			escaped = true
		case current == '"':
			result = append(result, current)
			inString = false
		case current < 0x20:
			result = append(result, '\\', 'u', '0', '0', hexDigits[current>>4], hexDigits[current&0x0f])
		default:
			result = append(result, current)
		}
	}

	return result
}

func (copilotSDKExecutor) Execute(ctx context.Context, prompt, model string) (content string, inputTokens, outputTokens int, err error) {
	ctx, cancel := context.WithTimeout(ctx, generateTimeout)
	defer cancel()

	bin, err := findCopilotBinary()
	if err != nil {
		return "", 0, 0, err
	}
	baseDirectory, err := copilotBaseDirectory()
	if err != nil {
		return "", 0, 0, err
	}

	client := newCopilotSDKClient(bin, baseDirectory)
	started := false
	var session *copilot.Session
	defer func() {
		if !started {
			return
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()

		sessionID := ""
		if session != nil {
			sessionID = session.SessionID
		}
		cleanupErr := cleanupCopilotRuntime(cleanupCtx, sessionID, client.DeleteSession, client.Stop)
		if cleanupErr != nil {
			log.Printf("Copilot session cleanup failed: %v", cleanupErr)
			err = errors.Join(err, cleanupErr)
			content = ""
			inputTokens = 0
			outputTokens = 0
		}
	}()

	if err := client.Start(ctx); err != nil {
		return "", 0, 0, fmt.Errorf("start Copilot CLI: %w", err)
	}
	started = true

	auth, err := client.GetAuthStatus(ctx)
	if err != nil {
		return "", 0, 0, fmt.Errorf("check Copilot authentication: %w", err)
	}
	if auth == nil || !auth.IsAuthenticated || auth.AuthType == nil || *auth.AuthType != "user" {
		return "", 0, 0, fmt.Errorf("%w (conecte com GitHub Copilot pelo console nas Configurações)", ErrNotConfigured)
	}

	session, err = client.CreateSession(ctx, newCopilotSessionConfig("meeting-notes-"+uuid.NewString(), model))
	if err != nil {
		return "", 0, 0, fmt.Errorf("create Copilot session: %w", err)
	}
	if err := disableCopilotSessionExtensions(ctx, session); err != nil {
		return "", 0, 0, fmt.Errorf("disable Copilot session extensions: %w", err)
	}

	var usageMu sync.Mutex
	unsubscribe := session.On(func(event copilot.SessionEvent) {
		usage, ok := event.Data.(*copilot.AssistantUsageData)
		if !ok {
			return
		}
		usageMu.Lock()
		defer usageMu.Unlock()
		if usage.InputTokens != nil {
			inputTokens += int(*usage.InputTokens)
		}
		if usage.OutputTokens != nil {
			outputTokens += int(*usage.OutputTokens)
		}
	})
	defer unsubscribe()

	response, err := session.SendPromptAndWait(ctx, prompt)
	if err != nil {
		return "", 0, 0, fmt.Errorf("Copilot generation failed: %w", err)
	}
	if response == nil {
		return "", 0, 0, errors.New("Copilot returned no response")
	}
	message, ok := response.Data.(*copilot.AssistantMessageData)
	if !ok || strings.TrimSpace(message.Content) == "" {
		return "", 0, 0, errors.New("Copilot returned an empty response")
	}
	usageMu.Lock()
	input, output := inputTokens, outputTokens
	usageMu.Unlock()
	return message.Content, input, output, nil
}

func cleanupCopilotRuntime(
	ctx context.Context,
	sessionID string,
	deleteSession func(context.Context, string) error,
	stopRuntime func() error,
) error {
	var cleanupErr error
	if sessionID != "" {
		if err := deleteSession(ctx, sessionID); err != nil {
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("delete Copilot session: %w", err))
		}
	}
	if err := stopRuntime(); err != nil {
		cleanupErr = errors.Join(cleanupErr, fmt.Errorf("stop Copilot runtime: %w", err))
	}
	return cleanupErr
}

func CopilotAuthStatus(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	bin, err := findCopilotBinary()
	if err != nil {
		return false, err
	}
	baseDirectory, err := copilotBaseDirectory()
	if err != nil {
		return false, err
	}
	client := newCopilotSDKClient(bin, baseDirectory)
	if err := client.Start(ctx); err != nil {
		return false, fmt.Errorf("start Copilot CLI: %w", err)
	}
	defer func() {
		if err := client.Stop(); err != nil {
			log.Printf("stop Copilot authentication check: %v", err)
		}
	}()

	auth, err := client.GetAuthStatus(ctx)
	if err != nil {
		return false, fmt.Errorf("check Copilot authentication: %w", err)
	}
	return auth != nil && auth.IsAuthenticated && auth.AuthType != nil && *auth.AuthType == "user", nil
}

func newCopilotSDKClient(bin, baseDirectory string) *copilot.Client {
	options := copilotSDKClientOptions(bin, baseDirectory)
	return copilot.NewClient(&options)
}

func copilotSDKClientOptions(bin, baseDirectory string) copilot.ClientOptions {
	return copilot.ClientOptions{
		Connection:       copilot.StdioConnection{Path: bin},
		BaseDirectory:    baseDirectory,
		WorkingDirectory: os.TempDir(),
		Env:              copilotEnvironment(baseDirectory),
		UseLoggedInUser:  copilot.Bool(true),
		LogLevel:         "none",
		Mode:             copilot.ModeCopilotCli,
	}
}

func newCopilotSessionConfig(sessionID, model string) *copilot.SessionConfig {
	return &copilot.SessionConfig{
		SessionID:                          sessionID,
		ClientName:                         "meeting-notes",
		Model:                              normalizedCopilotModel(model),
		AvailableTools:                     []string{},
		EnableConfigDiscovery:              copilot.Bool(false),
		EnableExperimentalMode:             copilot.Bool(false),
		EnableSessionStore:                 copilot.Bool(false),
		EnableSessionTelemetry:             copilot.Bool(false),
		EnableFileChangeTracking:           copilot.Bool(false),
		EnableHostGitOperations:            copilot.Bool(false),
		EnableOnDemandInstructionDiscovery: copilot.Bool(false),
		EnableFileHooks:                    copilot.Bool(false),
		EnableSkills:                       copilot.Bool(false),
		IncludedBuiltinSkills:              []string{},
		SkipEmbeddingRetrieval:             copilot.Bool(true),
		EmbeddingCacheStorage:              copilot.String("in-memory"),
		Memory:                             &copilot.MemoryConfiguration{Enabled: false},
		MCPOAuthTokenStorage:               "in-memory",
		SkipCustomInstructions:             copilot.Bool(true),
		CustomAgentsLocalOnly:              copilot.Bool(true),
		CoauthorEnabled:                    copilot.Bool(false),
		ManageScheduleEnabled:              copilot.Bool(false),
		SystemMessage: &copilot.SystemMessageConfig{
			Mode: "customize",
			Sections: map[string]copilot.SectionOverride{
				"environment_context": {Action: copilot.SectionActionRemove},
			},
		},
		WorkingDirectory: os.TempDir(),
	}
}

func disableCopilotSessionExtensions(ctx context.Context, session *copilot.Session) error {
	_, err := session.RPC.Options.Update(ctx, &rpc.SessionUpdateOptionsParams{
		InstalledPlugins:      []rpc.SessionInstalledPlugin{},
		IncludedBuiltinAgents: []string{},
	})
	return err
}

func copilotBaseDirectory() (string, error) {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find Copilot configuration directory: %w", err)
	}
	baseDirectory := filepath.Join(configDirectory, "Meeting Notes", "Copilot")
	if err := os.MkdirAll(baseDirectory, 0o700); err != nil {
		return "", fmt.Errorf("create Copilot configuration directory: %w", err)
	}
	return baseDirectory, nil
}
