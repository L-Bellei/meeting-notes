package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"meeting-notes/internal/ai"
	"meeting-notes/internal/handlers"
)

func TestCopilotModelsHandlerReturnsAvailableModels(t *testing.T) {
	want := []ai.CopilotModelOption{
		{ID: "claude-sonnet-4.5", Name: "Claude Sonnet 4.5"},
		{ID: "gpt-5.3", Name: "GPT-5.3"},
	}
	h := handlers.NewCopilotModelsHandler(func(context.Context) ([]ai.CopilotModelOption, error) {
		return want, nil
	})
	w := httptest.NewRecorder()

	h.List(w, httptest.NewRequest(http.MethodGet, "/api/ai/copilot/models", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var got []ai.CopilotModelOption
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("models = %+v, want %+v", got, want)
	}
}

func TestCopilotModelsHandlerMapsErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "not configured", err: ai.ErrNotConfigured, want: http.StatusServiceUnavailable},
		{name: "catalog failure", err: errors.New("catalog unavailable"), want: http.StatusBadGateway},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := handlers.NewCopilotModelsHandler(func(context.Context) ([]ai.CopilotModelOption, error) {
				return nil, test.err
			})
			w := httptest.NewRecorder()

			h.List(w, httptest.NewRequest(http.MethodGet, "/api/ai/copilot/models", nil))

			if w.Code != test.want {
				t.Fatalf("status = %d, want %d", w.Code, test.want)
			}
		})
	}
}
