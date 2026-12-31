package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"insightql/backend/internal/ai"
	"insightql/backend/internal/config"
	"insightql/backend/internal/database"
	"insightql/backend/internal/handlers"
	"insightql/backend/internal/middleware"
	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pools, err := database.NewDBPools(ctx, cfg.DatabaseURL, cfg.ReadOnlyDatabaseURL)
	if err != nil {
		log.Fatalf("Database initialization error: %v", err)
	}
	defer pools.Close()

	schemaService := database.NewSchemaService(pools.AppPool)
	sqlValidator := services.NewSQLValidator(cfg.MaxQueryRows)
	queryExecutor := services.NewQueryExecutor(pools.ReadOnlyPool, sqlValidator, cfg.QueryTimeoutMs)
	historyService := services.NewHistoryService(pools.AppPool)
	authService := services.NewAuthService(pools.AppPool, cfg.JWTSecret)
	if err := authService.EnsureSchemaAndDemoUser(ctx); err != nil {
		log.Fatalf("Auth schema initialization error: %v", err)
	}
	pinnedChartService := services.NewPinnedChartService(pools.AppPool, sqlValidator, queryExecutor)

	schemaHandler := handlers.NewSchemaHandler(schemaService)
	sqlHandler := handlers.NewSQLHandler(sqlValidator, queryExecutor, historyService)
	dashboardHandler := handlers.NewDashboardHandler(historyService)
	authHandler := handlers.NewAuthHandler(authService)
	pinnedChartHandler := handlers.NewPinnedChartHandler(pinnedChartService)
	toolRegistry := ai.NewToolRegistry(schemaService, sqlValidator, queryExecutor)
	aiHandler := handlers.NewAIHandler(cfg, toolRegistry, historyService)

	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.CORS(cfg.CorsOrigin))

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		if err := pools.HealthCheck(req.Context()); err != nil {
			utils.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":   "unhealthy",
				"database": err.Error(),
			})
			return
		}
		dbName, _ := pools.GetDatabaseName(req.Context())
		utils.WriteJSON(w, http.StatusOK, map[string]string{
			"status":        "ok",
			"database":      "connected",
			"database_name": dbName,
		})
	})

	r.Route("/api", func(api chi.Router) {
		// Public auth endpoints
		api.Post("/auth/register", authHandler.Register)
		api.Post("/auth/login", authHandler.Login)
		api.Post("/auth/demo", authHandler.DemoLogin)

		// Protected analytics endpoints
		api.Group(func(protected chi.Router) {
			protected.Use(middleware.RequireAuth(authService))

			protected.Get("/auth/me", authHandler.Me)
			protected.Post("/ai/query", aiHandler.Query)
			protected.Post("/ai/query/stream", aiHandler.QueryStream)
			protected.Get("/schema", schemaHandler.GetSchema)
			protected.Get("/schema/relationships", schemaHandler.GetRelationships)
			protected.Post("/sql/validate", sqlHandler.Validate)
			protected.Post("/sql/execute", sqlHandler.Execute)
			protected.Post("/sql/explain", sqlHandler.Explain)
			protected.Get("/dashboard/summary", dashboardHandler.GetSummary)
			protected.Get("/dashboard/pinned-charts", pinnedChartHandler.List)
			protected.Post("/dashboard/pinned-charts", pinnedChartHandler.Create)
			protected.Delete("/dashboard/pinned-charts/{id}", pinnedChartHandler.Delete)
			protected.Get("/query-history", dashboardHandler.GetHistory)
			protected.Delete("/query-history", dashboardHandler.ClearHistory)
			protected.Get("/settings", func(w http.ResponseWriter, req *http.Request) {
				dbName, _ := pools.GetDatabaseName(req.Context())
				provider, model, _, _ := cfg.GetAISettings()
				timeoutMs, maxRows := cfg.GetLimits()
				utils.WriteJSON(w, http.StatusOK, map[string]any{
					"ai_provider":      provider,
					"ai_model":         model,
					"query_timeout_ms": timeoutMs,
					"max_query_rows":   maxRows,
					"database_name":    dbName,
				})
			})
			protected.Put("/settings", func(w http.ResponseWriter, req *http.Request) {
				var body struct {
					AIProvider     string `json:"ai_provider"`
					AIModel        string `json:"ai_model"`
					QueryTimeoutMs int    `json:"query_timeout_ms"`
					MaxQueryRows   int    `json:"max_query_rows"`
				}
				if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
					utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
					return
				}
				if err := cfg.UpdateRuntime(body.AIProvider, body.AIModel, body.QueryTimeoutMs, body.MaxQueryRows); err != nil {
					utils.WriteError(w, http.StatusBadRequest, err.Error())
					return
				}
				timeoutMs, maxRows := cfg.GetLimits()
				sqlValidator.SetMaxRows(maxRows)
				queryExecutor.SetTimeoutMs(timeoutMs)

				dbName, _ := pools.GetDatabaseName(req.Context())
				provider, model, _, _ := cfg.GetAISettings()
				utils.WriteJSON(w, http.StatusOK, map[string]any{
					"ai_provider":      provider,
					"ai_model":         model,
					"query_timeout_ms": timeoutMs,
					"max_query_rows":   maxRows,
					"database_name":    dbName,
				})
			})
		})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("InsightQL Go backend listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Forced shutdown: %v", err)
	}
}
