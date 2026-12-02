package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"meeting-notes/internal/ai"
	"meeting-notes/internal/audio"
	"meeting-notes/internal/config"
	"meeting-notes/internal/database"
	"meeting-notes/internal/handlers"
	"meeting-notes/internal/httpmiddleware"
	"meeting-notes/internal/repository"
	"meeting-notes/internal/services"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cfg := config.Load()

	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Repositories
	logRepo := repository.NewLogRepository(db)
	themeRepo := repository.NewThemeRepository(db)
	meetingRepo := repository.NewMeetingRepository(db)
	summaryRepo := repository.NewSummaryRepository(db)
	keyPointRepo := repository.NewKeyPointRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	settingsRepo := repository.NewSettingsRepository(db)
	boardColumnRepo := repository.NewBoardColumnRepository(db)
	boardCardRepo := repository.NewBoardCardRepository(db)
	searchRepo := repository.NewSearchRepository(db)

	aiClient := ai.NewDynamicAIClient(settingsRepo)
	operations := services.NewMeetingOperationCoordinator()

	// Services
	boardColumnSvc := services.NewBoardColumnService(boardColumnRepo)
	boardCardSvc := services.NewBoardCardService(boardCardRepo, boardColumnRepo, meetingRepo, summaryRepo, keyPointRepo, taskRepo)
	themeSvc := services.NewThemeService(themeRepo)
	meetingSvc := services.NewMeetingService(meetingRepo, themeRepo, operations)
	summarySvc := services.NewSummaryService(summaryRepo, aiClient)
	keyPointSvc := services.NewKeyPointService(keyPointRepo, aiClient)
	taskSvc := services.NewTaskService(taskRepo, aiClient)
	settingsSvc := services.NewSettingsService(settingsRepo)
	searchSvc := services.NewSearchService(searchRepo, meetingRepo)

	// Audio + Orchestrator
	audioClient := audio.NewHTTPClient(cfg.AudioServiceURL)
	orchestrator := services.NewOrchestrator(meetingRepo, themeRepo, summarySvc, keyPointSvc, taskSvc, audioClient, settingsRepo, boardCardSvc, operations)
	orchestrator.SetParentContext(ctx)
	if err := orchestrator.RecoverInterruptedMeetings(ctx); err != nil {
		log.Printf("recover interrupted meetings: %v", err)
		return
	}
	orchestrator.SetLogRepo(logRepo)

	// Handlers
	boardHandler := handlers.NewBoardHandler(boardColumnSvc, boardCardSvc)
	themeHandler := handlers.NewThemeHandler(themeSvc)
	meetingHandler := handlers.NewMeetingHandler(meetingSvc, summaryRepo, keyPointRepo, taskRepo, orchestrator)
	summaryHandler := handlers.NewSummaryHandler(summarySvc, meetingSvc, themeRepo, operations)
	keyPointHandler := handlers.NewKeyPointHandler(keyPointSvc, meetingSvc, themeRepo, operations)
	taskHandler := handlers.NewTaskHandler(taskSvc, meetingSvc, themeRepo, operations)
	settingsH := handlers.NewSettingsHandler(settingsSvc)
	searchHandler := handlers.NewSearchHandler(searchSvc)
	logHandler := handlers.NewLogHandler(logRepo)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(httpmiddleware.RejectUntrustedOrigins)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: httpmiddleware.AllowedLocalOrigins(),
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type"},
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "ok"
		statusCode := http.StatusOK

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			dbStatus = "error"
			statusCode = http.StatusServiceUnavailable
		}

		resp := map[string]any{
			"status":             "ok",
			"database":           dbStatus,
			"model_loaded":       false,
			"gpu_available":      false,
			"gpu_name":           nil,
			"gpu_vram_mb":        nil,
			"gpu_vendor":         nil,
			"gpu_backend":        nil,
			"vulkan_model_ready": false,
			"device":             "",
		}
		if h, err := audioClient.Health(r.Context()); err == nil {
			resp["model_loaded"] = h.ModelLoaded
			resp["gpu_available"] = h.GPUAvailable
			resp["gpu_name"] = h.GPUName
			resp["gpu_vram_mb"] = h.GPUVRAMMB
			resp["gpu_vendor"] = h.GPUVendor
			resp["gpu_backend"] = h.GPUBackend
			resp["vulkan_model_ready"] = h.VulkanModelReady
			resp["device"] = h.Device
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(resp)
	})

	r.Route("/api/themes", func(r chi.Router) {
		r.Get("/", themeHandler.List)
		r.Post("/", themeHandler.Create)
		r.Get("/{id}", themeHandler.GetByID)
		r.Put("/{id}", themeHandler.Update)
		r.Delete("/{id}", themeHandler.Delete)
	})

	r.Route("/api/meetings", func(r chi.Router) {
		r.Get("/", meetingHandler.List)
		r.Post("/", meetingHandler.Create)
		r.Get("/{id}", meetingHandler.GetByID)
		r.Put("/{id}", meetingHandler.Update)
		r.Delete("/{id}", meetingHandler.Delete)

		r.Post("/{id}/start", meetingHandler.Start)
		r.Post("/{id}/stop", meetingHandler.Stop)
		r.Post("/{id}/process", meetingHandler.Process)
		r.Post("/{id}/transcript", meetingHandler.SetTranscript)

		r.Route("/{id}/summary", func(r chi.Router) {
			r.Get("/", summaryHandler.Get)
			r.Post("/", summaryHandler.Create)
			r.Put("/", summaryHandler.Update)
			r.Delete("/", summaryHandler.Delete)
			r.Post("/generate", summaryHandler.Generate)
		})

		r.Route("/{id}/key_points", func(r chi.Router) {
			r.Get("/", keyPointHandler.List)
			r.Post("/", keyPointHandler.Create)
			r.Post("/generate", keyPointHandler.Generate)
			r.Put("/{kpId}", keyPointHandler.Update)
			r.Delete("/{kpId}", keyPointHandler.Delete)
		})

		r.Route("/{id}/tasks", func(r chi.Router) {
			r.Get("/", taskHandler.List)
			r.Post("/", taskHandler.Create)
			r.Post("/generate", taskHandler.Generate)
			r.Put("/{taskId}", taskHandler.Update)
			r.Delete("/{taskId}", taskHandler.Delete)
		})
	})

	r.Route("/api/settings", func(r chi.Router) {
		r.Get("/", settingsH.Get)
		r.Put("/", settingsH.Update)
	})

	r.Route("/api/board", func(r chi.Router) {
		r.Get("/columns", boardHandler.ListColumns)
		r.Post("/columns", boardHandler.CreateColumn)
		r.Patch("/columns/reorder", boardHandler.ReorderColumns)
		r.Put("/columns/{id}", boardHandler.UpdateColumn)
		r.Delete("/columns/{id}", boardHandler.DeleteColumn)
		r.Get("/cards", boardHandler.ListCards)
		r.Post("/cards", boardHandler.CreateCard)
		r.Post("/cards/manual", boardHandler.CreateManualCard)
		r.Get("/cards/{id}", boardHandler.GetCard)
		r.Put("/cards/{id}", boardHandler.UpdateCard)
		r.Delete("/cards/{id}", boardHandler.DeleteCard)
		r.Patch("/cards/{id}/move", boardHandler.MoveCard)
		r.Patch("/cards/{id}/link", boardHandler.LinkCardToMeeting)
	})

	r.Get("/api/search", searchHandler.Search)
	r.Get("/api/logs", logHandler.List)

	aiHealthHandler := handlers.NewAIHealthHandler(func(ctx context.Context) (bool, *bool, error) {
		return ai.Ping(ctx, settingsRepo)
	})
	r.Get("/api/ai/health", aiHealthHandler.Check)
	copilotModelsHandler := handlers.NewCopilotModelsHandler(func(ctx context.Context) ([]ai.CopilotModelOption, error) {
		return ai.ListCopilotModels(ctx, settingsRepo)
	})
	r.Get("/api/ai/copilot/models", copilotModelsHandler.List)

	claudeLoginHandler := handlers.NewClaudeLoginHandler(ai.LaunchSetupToken)
	r.Post("/api/ai/claude-login", claudeLoginHandler.Login)
	copilotLoginHandler := handlers.NewCopilotLoginHandler(ai.LaunchCopilotLogin)
	r.Post("/api/ai/copilot-login", copilotLoginHandler.Login)
	aiTestHandler := handlers.NewAITestHandler(func(ctx context.Context) error {
		return ai.TestConfiguredConnection(ctx, settingsRepo)
	})
	r.Post("/api/ai/test", aiTestHandler.Test)

	audioServeHandler := handlers.NewAudioServeHandler(meetingRepo)
	retranscribeHandler := handlers.NewRetranscribeHandler(orchestrator)
	r.Get("/api/meetings/{id}/audio", audioServeHandler.ServeAudio)
	r.Post("/api/meetings/{id}/retranscribe", retranscribeHandler.Retranscribe)

	log.Printf("server listening on 127.0.0.1:%s", cfg.HTTPPort)
	server := &http.Server{
		Addr:    "127.0.0.1:" + cfg.HTTPPort,
		Handler: r,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	case <-ctx.Done():
	}
	stop()
	if err := server.Shutdown(context.Background()); err != nil {
		log.Printf("server shutdown: %v", err)
		_ = server.Close()
	}
	if err := orchestrator.Shutdown(); err != nil {
		log.Printf("orchestrator shutdown: %v", err)
	}
}
