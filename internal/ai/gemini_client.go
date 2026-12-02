package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	defaultGeminiModel = "gemini-3.8-flash"
	geminiAPIBaseURL   = "https://generativelanguage.googleapis.com/v1beta"
)

type GeminiClient struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

type GeminiAPIError struct {
	StatusCode int
	Message    string
}

func (e *GeminiAPIError) Error() string {
	return fmt.Sprintf("Gemini API HTTP %d: %s", e.StatusCode, e.Message)
}

func NewGeminiClient(apiKey, model string) *GeminiClient {
	return newGeminiClientWithHTTPClient(apiKey, model, &http.Client{Timeout: generateTimeout})
}

func newGeminiClientWithHTTPClient(apiKey, model string, client *http.Client) *GeminiClient {
	if model == "" {
		model = defaultGeminiModel
	}
	return &GeminiClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: geminiAPIBaseURL,
		client:  client,
	}
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiGenerationConfig struct {
	ResponseMimeType string         `json:"responseMimeType,omitempty"`
	ResponseSchema   map[string]any `json:"responseSchema,omitempty"`
	MaxOutputTokens  int            `json:"maxOutputTokens,omitempty"`
}

type geminiRequest struct {
	Contents         []geminiContent        `json:"contents"`
	GenerationConfig geminiGenerationConfig `json:"generationConfig"`
}

type geminiResponse struct {
	Candidates []struct {
		Content      geminiContent `json:"content"`
		FinishReason string        `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		ThoughtsTokenCount   int `json:"thoughtsTokenCount"`
	} `json:"usageMetadata"`
}

func geminiSchema(schemaType string, properties map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": schemaType}
	if properties != nil {
		schema["properties"] = properties
	}
	if required != nil {
		schema["required"] = required
	}
	if schemaType == "ARRAY" {
		schema["items"] = map[string]any{"type": "STRING"}
	}
	return schema
}

func validGeminiModelID(model string) bool {
	if strings.TrimSpace(model) == "" {
		return false
	}
	for _, char := range model {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') && char != '-' && char != '_' && char != '.' {
			return false
		}
	}
	return true
}

func (c *GeminiClient) call(ctx context.Context, prompt string, schema map[string]any, maxOutputTokens int) (string, int, int, error) {
	if c.apiKey == "" {
		return "", 0, 0, fmt.Errorf("%w (configure a chave Gemini nas Configurações)", ErrNotConfigured)
	}
	if !validGeminiModelID(c.model) {
		return "", 0, 0, fmt.Errorf("invalid Gemini model id")
	}
	escapedModel := url.PathEscape(c.model)
	body := geminiRequest{
		Contents: []geminiContent{{Parts: []geminiPart{{Text: prompt}}}},
		GenerationConfig: geminiGenerationConfig{
			ResponseMimeType: "application/json",
			ResponseSchema:   schema,
			MaxOutputTokens:  maxOutputTokens,
		},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return "", 0, 0, fmt.Errorf("encode Gemini request: %w", err)
	}
	requestURL := strings.TrimRight(c.baseURL, "/") + "/models/" + escapedModel + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(encoded))
	if err != nil {
		return "", 0, 0, fmt.Errorf("create Gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", 0, 0, fmt.Errorf("Gemini request failed: %w", err)
	}
	defer resp.Body.Close()
	const maxResponseSize = 4 << 20
	responseBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return "", 0, 0, fmt.Errorf("read Gemini response: %w", err)
	}
	if len(responseBytes) > maxResponseSize {
		return "", 0, 0, fmt.Errorf("Gemini response exceeds %d bytes", maxResponseSize)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var errorResponse struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(responseBytes, &errorResponse)
		message := strings.TrimSpace(strings.ReplaceAll(errorResponse.Error.Message, c.apiKey, "[REDACTED]"))
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return "", 0, 0, &GeminiAPIError{StatusCode: resp.StatusCode, Message: message}
	}

	var result geminiResponse
	if err := json.Unmarshal(responseBytes, &result); err != nil {
		return "", 0, 0, fmt.Errorf("decode Gemini response: %w", err)
	}
	if len(result.Candidates) == 0 {
		return "", 0, 0, fmt.Errorf("Gemini returned no candidate")
	}
	candidate := result.Candidates[0]
	if candidate.FinishReason != "" && candidate.FinishReason != "STOP" {
		return "", 0, 0, fmt.Errorf("Gemini generation stopped: %s", candidate.FinishReason)
	}
	var text strings.Builder
	for _, part := range candidate.Content.Parts {
		text.WriteString(part.Text)
	}
	if text.Len() == 0 {
		return "", 0, 0, fmt.Errorf("Gemini returned an empty response")
	}
	return text.String(), result.UsageMetadata.PromptTokenCount,
		result.UsageMetadata.CandidatesTokenCount + result.UsageMetadata.ThoughtsTokenCount, nil
}

func (c *GeminiClient) GenerateSummary(ctx context.Context, transcript, notes, customPrompt string) (string, int, int, error) {
	const instruction = "Summarize the following meeting content in 2-3 paragraphs, in the same language as the content."
	prompt := fmt.Sprintf("%s\n\nContent:\n%s", buildInstruction(instruction, customPrompt), buildContext(transcript, notes))
	schema := geminiSchema("OBJECT", map[string]any{
		"summary": map[string]any{"type": "STRING"},
	}, []string{"summary"})
	text, input, output, err := c.call(ctx, prompt, schema, 4096)
	if err != nil {
		return "", 0, 0, err
	}
	var result struct {
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal([]byte(stripJSONFence(text)), &result); err != nil {
		return "", 0, 0, fmt.Errorf("parse Gemini summary response: %w", err)
	}
	return result.Summary, input, output, nil
}

func (c *GeminiClient) GenerateKeyPoints(ctx context.Context, transcript, notes, customPrompt string) ([]string, int, int, error) {
	const instruction = "Extract the key points discussed in the following meeting content, in the same language as the content."
	prompt := fmt.Sprintf("%s\n\nContent:\n%s", buildInstruction(instruction, customPrompt), buildContext(transcript, notes))
	text, input, output, err := c.call(ctx, prompt, geminiSchema("ARRAY", nil, nil), 4096)
	if err != nil {
		return nil, 0, 0, err
	}
	var points []string
	if err := json.Unmarshal([]byte(stripJSONFence(text)), &points); err != nil {
		return nil, 0, 0, fmt.Errorf("parse Gemini key points response: %w", err)
	}
	return points, input, output, nil
}

func (c *GeminiClient) GenerateTasks(ctx context.Context, transcript, notes, customPrompt string) ([]TaskSuggestion, int, int, error) {
	const instruction = "Extract action items from the following meeting content, in the same language as the content."
	prompt := fmt.Sprintf("%s\n\nContent:\n%s", buildInstruction(instruction, customPrompt), buildContext(transcript, notes))
	schema := geminiSchema("ARRAY", nil, nil)
	schema["items"] = map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"description": map[string]any{"type": "STRING"},
			"assignee":    map[string]any{"type": "STRING"},
			"priority":    map[string]any{"type": "STRING", "enum": []string{"low", "medium", "high"}},
		},
		"required": []string{"description", "assignee", "priority"},
	}
	text, input, output, err := c.call(ctx, prompt, schema, 4096)
	if err != nil {
		return nil, 0, 0, err
	}
	var tasks []TaskSuggestion
	if err := json.Unmarshal([]byte(stripJSONFence(text)), &tasks); err != nil {
		return nil, 0, 0, fmt.Errorf("parse Gemini tasks response: %w", err)
	}
	return tasks, input, output, nil
}

func (c *GeminiClient) TestConnection(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, generateTimeout)
	defer cancel()
	_, _, _, err := c.call(ctx, `Return only the JSON object {"ok":true}.`, geminiSchema("OBJECT", map[string]any{
		"ok": map[string]any{"type": "BOOLEAN"},
	}, []string{"ok"}), 8)
	return err
}
