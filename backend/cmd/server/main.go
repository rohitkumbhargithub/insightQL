package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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

	schemaService := database.NewSchemaService(pools.GetTargetPool())
	sqlValidator := services.NewSQLValidator(cfg.MaxQueryRows)
	queryExecutor := services.NewQueryExecutor(pools.GetTargetPool(), sqlValidator, cfg.QueryTimeoutMs)
	historyService := services.NewHistoryService(pools.AppPool)
	authService := services.NewAuthService(pools.AppPool, cfg.JWTSecret)
	if err := authService.EnsureSchemaAndDemoUser(ctx); err != nil {
		log.Fatalf("Auth schema initialization error: %v", err)
	}
	settingsStore := services.NewSettingsStore(pools.AppPool, cfg.JWTSecret)
	if err := settingsStore.EnsureTable(ctx); err != nil {
		log.Fatalf("Settings store initialization error: %v", err)
	}

	// Seed initial .env database into database_connections if empty, then load active DB
	initialDBName, _ := pools.GetDatabaseName(ctx)
	if initialDBName == "" {
		initialDBName = "insightql_demo"
	}
	_ = settingsStore.SeedDefaultDatabase(ctx, initialDBName, initialDBName, cfg.ReadOnlyDatabaseURL)

	activeTargetURL := cfg.ReadOnlyDatabaseURL
	if savedActiveURL, err := settingsStore.GetActiveDatabaseURL(ctx); err == nil && savedActiveURL != "" {
		if newPool, swapErr := pools.SwapTargetPool(ctx, savedActiveURL); swapErr == nil {
			schemaService.SetPool(newPool)
			queryExecutor.SetPool(newPool)
			activeTargetURL = savedActiveURL
		} else {
			log.Printf("Warning: active saved database failed to connect, using .env fallback: %v", swapErr)
		}
	} else if savedDB, err := settingsStore.GetDecrypted(ctx, "target_database_url"); err == nil && savedDB != "" {
		if newPool, swapErr := pools.SwapTargetPool(ctx, savedDB); swapErr == nil {
			schemaService.SetPool(newPool)
			queryExecutor.SetPool(newPool)
			activeTargetURL = savedDB
		}
	}
	savedGemini, _ := settingsStore.GetDecrypted(ctx, "gemini_api_key")
	savedOpenAI, _ := settingsStore.GetDecrypted(ctx, "openai_api_key")
	cfg.SetAIKeys(savedGemini, savedOpenAI)

	if discovered, err := schemaService.DiscoverPublicTables(ctx); err == nil && len(discovered) > 0 {
		sqlValidator.RefreshAllowlist(discovered)
	}

	pinnedChartService := services.NewPinnedChartService(pools.AppPool, sqlValidator, queryExecutor)
	reportScheduler := services.NewReportScheduler(pools.AppPool, sqlValidator, queryExecutor)
	if err := reportScheduler.EnsureTables(ctx); err != nil {
		log.Fatalf("Report scheduler initialization error: %v", err)
	}
	reportScheduler.StartScheduler(ctx)

	schemaHandler := handlers.NewSchemaHandler(schemaService)
	sqlHandler := handlers.NewSQLHandler(sqlValidator, queryExecutor, historyService)
	dashboardHandler := handlers.NewDashboardHandler(historyService, pools)
	authHandler := handlers.NewAuthHandler(authService)
	pinnedChartHandler := handlers.NewPinnedChartHandler(pinnedChartService)
	reportHandler := handlers.NewReportHandler(reportScheduler)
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
			protected.Get("/semantic-metrics", func(w http.ResponseWriter, req *http.Request) {
				utils.WriteJSON(w, http.StatusOK, map[string]any{
					"metrics": services.GetSemanticMetrics(),
				})
			})
			protected.Post("/sql/validate", sqlHandler.Validate)
			protected.Post("/sql/execute", sqlHandler.Execute)
			protected.Post("/sql/explain", sqlHandler.Explain)
			protected.Get("/dashboard/summary", dashboardHandler.GetSummary)
			protected.Get("/dashboard/pinned-charts", pinnedChartHandler.List)
			protected.Post("/dashboard/pinned-charts", pinnedChartHandler.Create)
			protected.Delete("/dashboard/pinned-charts/{id}", pinnedChartHandler.Delete)
			protected.Get("/query-history", dashboardHandler.GetHistory)
			protected.Delete("/query-history", dashboardHandler.ClearHistory)
			protected.Get("/reports", reportHandler.List)
			protected.Get("/reports/{id}/runs", reportHandler.ListRuns)
			protected.Get("/databases", func(w http.ResponseWriter, req *http.Request) {
				list, err := settingsStore.ListDatabases(req.Context())
				if err != nil {
					utils.WriteError(w, http.StatusInternalServerError, "Failed to list saved databases")
					return
				}
				utils.WriteJSON(w, http.StatusOK, map[string]any{"databases": list})
			})
			protected.Get("/settings", func(w http.ResponseWriter, req *http.Request) {
				dbName, _ := pools.GetDatabaseName(req.Context())
				provider, model, geminiKey, openAIKey := cfg.GetAISettings()
				timeoutMs, maxRows := cfg.GetLimits()
				utils.WriteJSON(w, http.StatusOK, map[string]any{
					"ai_provider":       provider,
					"ai_model":          model,
					"query_timeout_ms":  timeoutMs,
					"max_query_rows":    maxRows,
					"database_name":     dbName,
					"masked_db_url":     services.MaskDatabaseURL(activeTargetURL),
					"has_gemini_key":    geminiKey != "",
					"masked_gemini_key": services.MaskSecret(geminiKey),
					"has_openai_key":    openAIKey != "",
					"masked_openai_key": services.MaskSecret(openAIKey),
				})
			})

			// Admin-only routes (Settings, Database Connections, User Roles, Scheduled Reports)
			protected.Group(func(admin chi.Router) {
				admin.Use(middleware.RequireAdmin)

				admin.Get("/admin/users", authHandler.ListUsers)
				admin.Put("/admin/users/{id}/role", authHandler.UpdateUserRole)

				admin.Post("/reports", reportHandler.Create)
				admin.Delete("/reports/{id}", reportHandler.Delete)
				admin.Post("/reports/{id}/run", reportHandler.RunNow)

				admin.Post("/databases", func(w http.ResponseWriter, req *http.Request) {
					var body struct {
						Label       string `json:"label"`
						DatabaseURL string `json:"database_url"`
						Activate    *bool  `json:"activate"`
					}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
						return
					}
					if body.DatabaseURL == "" {
						utils.WriteError(w, http.StatusBadRequest, "database_url is required")
						return
					}

					activate := true
					if body.Activate != nil {
						activate = *body.Activate
					}

					newPool, err := pools.SwapTargetPool(req.Context(), body.DatabaseURL)
					if err != nil {
						utils.WriteError(w, http.StatusBadRequest, err.Error())
						return
					}
					dbName, _ := pools.GetDatabaseName(req.Context())
					if dbName == "" {
						dbName = "custom_db"
					}

					rec, err := settingsStore.AddDatabase(req.Context(), body.Label, dbName, body.DatabaseURL, activate)
					if err != nil {
						utils.WriteError(w, http.StatusInternalServerError, "Failed to save database connection")
						return
					}
					if activate {
						activeTargetURL = body.DatabaseURL
						schemaService.SetPool(newPool)
						queryExecutor.SetPool(newPool)
						if discovered, err := schemaService.DiscoverPublicTables(req.Context()); err == nil && len(discovered) > 0 {
							sqlValidator.RefreshAllowlist(discovered)
						}
					}
					list, _ := settingsStore.ListDatabases(req.Context())
					utils.WriteJSON(w, http.StatusCreated, map[string]any{
						"database":  rec,
						"databases": list,
					})
				})
				admin.Post("/databases/{id}/activate", func(w http.ResponseWriter, req *http.Request) {
					id, err := strconv.Atoi(chi.URLParam(req, "id"))
					if err != nil || id <= 0 {
						utils.WriteError(w, http.StatusBadRequest, "Invalid database ID")
						return
					}
					rawURL, _, err := settingsStore.GetDatabaseURL(req.Context(), id)
					if err != nil {
						utils.WriteError(w, http.StatusNotFound, err.Error())
						return
					}
					newPool, err := pools.SwapTargetPool(req.Context(), rawURL)
					if err != nil {
						utils.WriteError(w, http.StatusBadRequest, err.Error())
						return
					}
					if err := settingsStore.SetActiveDatabase(req.Context(), id); err != nil {
						utils.WriteError(w, http.StatusInternalServerError, "Failed to mark database active")
						return
					}
					activeTargetURL = rawURL
					schemaService.SetPool(newPool)
					queryExecutor.SetPool(newPool)
					if discovered, err := schemaService.DiscoverPublicTables(req.Context()); err == nil && len(discovered) > 0 {
						sqlValidator.RefreshAllowlist(discovered)
					}
					dbName, _ := pools.GetDatabaseName(req.Context())
					list, _ := settingsStore.ListDatabases(req.Context())
					utils.WriteJSON(w, http.StatusOK, map[string]any{
						"active_database": dbName,
						"databases":       list,
					})
				})
				admin.Delete("/databases/{id}", func(w http.ResponseWriter, req *http.Request) {
					id, err := strconv.Atoi(chi.URLParam(req, "id"))
					if err != nil || id <= 0 {
						utils.WriteError(w, http.StatusBadRequest, "Invalid database ID")
						return
					}
					if err := settingsStore.DeleteDatabase(req.Context(), id); err != nil {
						utils.WriteError(w, http.StatusBadRequest, err.Error())
						return
					}
					list, _ := settingsStore.ListDatabases(req.Context())
					utils.WriteJSON(w, http.StatusOK, map[string]any{"databases": list})
				})
				admin.Put("/settings", func(w http.ResponseWriter, req *http.Request) {
					var body struct {
						AIProvider     string `json:"ai_provider"`
						AIModel        string `json:"ai_model"`
						QueryTimeoutMs int    `json:"query_timeout_ms"`
						MaxQueryRows   int    `json:"max_query_rows"`
						DatabaseURL    string `json:"database_url"`
						GeminiAPIKey   string `json:"gemini_api_key"`
						OpenAIAPIKey   string `json:"openai_api_key"`
					}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
						return
					}

					if body.DatabaseURL != "" {
						newPool, err := pools.SwapTargetPool(req.Context(), body.DatabaseURL)
						if err != nil {
							utils.WriteError(w, http.StatusBadRequest, err.Error())
							return
						}
						if err := settingsStore.SetEncrypted(req.Context(), "target_database_url", body.DatabaseURL); err != nil {
							utils.WriteError(w, http.StatusInternalServerError, "Failed to encrypt and save database URL")
							return
						}
						activeTargetURL = body.DatabaseURL
						schemaService.SetPool(newPool)
						queryExecutor.SetPool(newPool)
						if discovered, err := schemaService.DiscoverPublicTables(req.Context()); err == nil && len(discovered) > 0 {
							sqlValidator.RefreshAllowlist(discovered)
						}
					}

					if body.GeminiAPIKey != "" {
						if err := settingsStore.SetEncrypted(req.Context(), "gemini_api_key", body.GeminiAPIKey); err != nil {
							utils.WriteError(w, http.StatusInternalServerError, "Failed to encrypt and save Gemini API key")
							return
						}
					}
					if body.OpenAIAPIKey != "" {
						if err := settingsStore.SetEncrypted(req.Context(), "openai_api_key", body.OpenAIAPIKey); err != nil {
							utils.WriteError(w, http.StatusInternalServerError, "Failed to encrypt and save OpenAI API key")
							return
						}
					}
					cfg.SetAIKeys(body.GeminiAPIKey, body.OpenAIAPIKey)

					if err := cfg.UpdateRuntime(body.AIProvider, body.AIModel, body.QueryTimeoutMs, body.MaxQueryRows); err != nil {
						utils.WriteError(w, http.StatusBadRequest, err.Error())
						return
					}
					timeoutMs, maxRows := cfg.GetLimits()
					sqlValidator.SetMaxRows(maxRows)
					queryExecutor.SetTimeoutMs(timeoutMs)

					dbName, _ := pools.GetDatabaseName(req.Context())
					provider, model, geminiKey, openAIKey := cfg.GetAISettings()
					utils.WriteJSON(w, http.StatusOK, map[string]any{
						"ai_provider":       provider,
						"ai_model":          model,
						"query_timeout_ms":  timeoutMs,
						"max_query_rows":    maxRows,
						"database_name":     dbName,
						"masked_db_url":     services.MaskDatabaseURL(activeTargetURL),
						"has_gemini_key":    geminiKey != "",
						"masked_gemini_key": services.MaskSecret(geminiKey),
						"has_openai_key":    openAIKey != "",
						"masked_openai_key": services.MaskSecret(openAIKey),
					})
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
