package handlers

import (
	"encoding/json"
	"net/http"

	"insightql/backend/internal/ai"
	"insightql/backend/internal/config"
	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

// AIHandler handles natural-language analytics queries via the AI orchestrator.
type AIHandler struct {
	cfg     *config.Config
	tools   *ai.ToolRegistry
	history *services.HistoryService
}

// NewAIHandler creates an AIHandler.
func NewAIHandler(cfg *config.Config, tools *ai.ToolRegistry, history *services.HistoryService) *AIHandler {
	return &AIHandler{
		cfg:     cfg,
		tools:   tools,
		history: history,
	}
}

type aiQueryRequest struct {
	Question string `json:"question"`
}

// Query handles POST /api/ai/query.
func (h *AIHandler) Query(w http.ResponseWriter, r *http.Request) {
	var req aiQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	provider, model, geminiKey, openAIKey := h.cfg.GetAISettings()
	llmClient, err := ai.NewLLMClient(provider, model, geminiKey, openAIKey)
	if err != nil {
		utils.WriteError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	orchestrator := ai.NewOrchestrator(llmClient, h.tools, h.history)
	resp, err := orchestrator.Ask(r.Context(), req.Question)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, resp)
}
