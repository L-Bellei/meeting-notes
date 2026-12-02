package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGeminiClient_GenerateSummary_SendsStructuredRequestAndUsage(t *testing.T) {
	const key = "test-gemini-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/models/gemini-3.8-flash:generateContent" {
			t.Errorf("request = %s %s", r.Method, r.URL.String())
		}
		if r.URL.RawQuery != "" {
			t.Errorf("API key must not be sent in URL: %q", r.URL.RawQuery)
		}
		if got := r.Header.Get("x-goog-api-key"); got != key {
			t.Errorf("x-goog-api-key = %q, want configured key", got)
		}
		var request struct {
			Contents []struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"contents"`
			GenerationConfig struct {
				ResponseMimeType string `json:"responseMimeType"`
				ResponseSchema   struct {
					Type string `json:"type"`
				} `json:"responseSchema"`
			} `json:"generationConfig"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if len(request.Contents) != 1 || len(request.Contents[0].Parts) != 1 ||
			!strings.Contains(request.Contents[0].Parts[0].Text, "transcript") {
			t.Errorf("unexpected prompt: %+v", request.Contents)
		}
		if request.GenerationConfig.ResponseMimeType != "application/json" ||
			request.GenerationConfig.ResponseSchema.Type != "OBJECT" {
			t.Errorf("structured output config = %+v", request.GenerationConfig)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{\"summary\":\"meeting summary\"}"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":12,"candidatesTokenCount":5,"thoughtsTokenCount":3}}`))
	}))
	defer server.Close()

	client := newGeminiClientWithHTTPClient(key, "gemini-3.8-flash", server.Client())
	client.baseURL = server.URL
	summary, input, output, err := client.GenerateSummary(context.Background(), "transcript", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if summary != "meeting summary" || input != 12 || output != 8 {
		t.Fatalf("got summary=%q input=%d output=%d", summary, input, output)
	}
}

func TestGeminiClient_GenerateKeyPointsAndTasks(t *testing.T) {
	responses := []string{
		`{"candidates":[{"content":{"parts":[{"text":"[\"p1\",\"p2\"]"}]},"finishReason":"STOP"}],"usageMetadata":{}}`,
		`{"candidates":[{"content":{"parts":[{"text":"[{\"description\":\"d\",\"assignee\":\"a\",\"priority\":\"high\"}]"}]},"finishReason":"STOP"}],"usageMetadata":{}}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := responses[0]
		responses = responses[1:]
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	client := newGeminiClientWithHTTPClient("key", "gemini-3.8-flash", server.Client())
	client.baseURL = server.URL
	points, _, _, err := client.GenerateKeyPoints(context.Background(), "t", "", "")
	if err != nil || len(points) != 2 || points[0] != "p1" {
		t.Fatalf("points=%v err=%v", points, err)
	}
	tasks, _, _, err := client.GenerateTasks(context.Background(), "t", "", "")
	if err != nil || len(tasks) != 1 || tasks[0].Priority != "high" {
		t.Fatalf("tasks=%v err=%v", tasks, err)
	}
}

func TestGeminiClient_QuotaErrorDoesNotRetryOrExposeKey(t *testing.T) {
	const key = "test-gemini-secret"
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"quota exceeded: test-gemini-secret"}}`))
	}))
	defer server.Close()

	client := newGeminiClientWithHTTPClient(key, "gemini-3.8-flash", server.Client())
	client.baseURL = server.URL
	_, _, _, err := client.GenerateSummary(context.Background(), "t", "", "")
	if err == nil || !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "quota") {
		t.Fatalf("expected explicit quota error, got %v", err)
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("error exposed API key: %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests=%d, want no retry", requests)
	}
}

func TestGeminiClient_RequestHonorsContextCancellation(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)

	client := newGeminiClientWithHTTPClient("key", "gemini-3.8-flash", server.Client())
	client.baseURL = server.URL
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, _, _, err := client.GenerateSummary(ctx, "t", "", "")
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}
