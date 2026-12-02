package handlers

import (
	"context"
	"errors"
	"net/http"

	"meeting-notes/internal/ai"
)

type CopilotModelsHandler struct {
	list func(context.Context) ([]ai.CopilotModelOption, error)
}

func NewCopilotModelsHandler(list func(context.Context) ([]ai.CopilotModelOption, error)) *CopilotModelsHandler {
	return &CopilotModelsHandler{list: list}
}

func (h *CopilotModelsHandler) List(w http.ResponseWriter, r *http.Request) {
	models, err := h.list(r.Context())
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, ai.ErrNotConfigured) {
			status = http.StatusServiceUnavailable
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, models)
}
