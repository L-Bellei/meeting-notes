package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	copilot "github.com/github/copilot-sdk/go"
)

const defaultCopilotModel = "auto"

type CopilotModelOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type copilotModelRuntime interface {
	Start(context.Context) error
	GetAuthStatus(context.Context) (*copilot.GetAuthStatusResponse, error)
	ListModels(context.Context) ([]copilot.ModelInfo, error)
	Stop() error
}

func normalizedCopilotModel(model string) string {
	if model == "" {
		return defaultCopilotModel
	}
	return model
}

func ListCopilotModels(ctx context.Context, settings SettingsReader) ([]CopilotModelOption, error) {
	values, err := settings.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	if selectedProvider(values) != ProviderGitHubCopilot {
		return nil, fmt.Errorf("%w (selecione o GitHub Copilot nas Configurações)", ErrNotConfigured)
	}
	if err := validateCopilotConfiguration(values); err != nil {
		return nil, err
	}

	bin, err := findCopilotBinary()
	if err != nil {
		return nil, err
	}
	baseDirectory, err := copilotBaseDirectory()
	if err != nil {
		return nil, err
	}
	return listCopilotModelsWithRuntime(ctx, newCopilotSDKClient(bin, baseDirectory))
}

func listCopilotModelsWithRuntime(ctx context.Context, client copilotModelRuntime) (models []CopilotModelOption, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := client.Start(ctx); err != nil {
		return nil, fmt.Errorf("start Copilot CLI: %w", err)
	}
	defer func() {
		if stopErr := client.Stop(); stopErr != nil {
			err = errors.Join(err, fmt.Errorf("stop Copilot model catalog runtime: %w", stopErr))
			models = nil
		}
	}()

	auth, err := client.GetAuthStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("check Copilot authentication: %w", err)
	}
	if auth == nil || !auth.IsAuthenticated || auth.AuthType == nil || *auth.AuthType != "user" {
		return nil, fmt.Errorf("%w (conecte com GitHub Copilot pelo console nas Configurações)", ErrNotConfigured)
	}

	available, err := client.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("list Copilot models: %w", err)
	}
	models = make([]CopilotModelOption, 0, len(available))
	for _, model := range available {
		id := strings.TrimSpace(model.ID)
		if id == "" {
			continue
		}
		name := strings.TrimSpace(model.Name)
		if name == "" {
			name = id
		}
		models = append(models, CopilotModelOption{ID: id, Name: name})
	}
	return models, nil
}
