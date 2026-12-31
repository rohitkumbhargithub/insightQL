package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"insightql/backend/internal/ai"
	"insightql/backend/internal/config"
	"insightql/backend/internal/middleware"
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
	Question         string `json:"question"`
	PreviousQuestion string `json:"previous_question,omitempty"`
	PreviousSQL      string `json:"previous_sql,omitempty"`
}

// Query handles POST /api/ai/query (standard JSON response).
func (h *AIHandler) Query(w http.ResponseWriter, r *http.Request) {
	var req aiQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	userID := middleware.GetUserID(r.Context())
	provider, model, geminiKey, openAIKey := h.cfg.GetAISettings()
	llmClient, err := ai.NewLLMClient(provider, model, geminiKey, openAIKey)
	if err != nil {
		if ai.IsQuotaOrMissingKeyError(err) {
			if fb, fbErr := ai.RunDemoFallback(r.Context(), h.tools, h.history, userID, req.Question, nil); fbErr == nil {
				utils.WriteJSON(w, http.StatusOK, fb)
				return
			}
		}
		utils.WriteError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	orchestrator := ai.NewOrchestrator(llmClient, h.tools, h.history)
	resp, err := orchestrator.AskForUser(r.Context(), userID, req.Question, req.PreviousQuestion, req.PreviousSQL, nil)
	if err != nil {
		if ai.IsQuotaOrMissingKeyError(err) {
			if fb, fbErr := ai.RunDemoFallback(r.Context(), h.tools, h.history, userID, req.Question, nil); fbErr == nil {
				utils.WriteJSON(w, http.StatusOK, fb)
				return
			}
		}
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.WriteJSON(w, http.StatusOK, resp)
}

// QueryStream handles POST /api/ai/query/stream using Server-Sent Events (SSE).
func (h *AIHandler) QueryStream(w http.ResponseWriter, r *http.Request) {
	var req aiQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		utils.WriteError(w, http.StatusInternalServerError, "Streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	writeSSE := func(event string, payload any) {
		data, _ := json.Marshal(payload)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(data))
		flusher.Flush()
	}

	userID := middleware.GetUserID(r.Context())
	provider, model, geminiKey, openAIKey := h.cfg.GetAISettings()
	llmClient, err := ai.NewLLMClient(provider, model, geminiKey, openAIKey)
	if err != nil {
		if ai.IsQuotaOrMissingKeyError(err) {
			if fb, fbErr := ai.RunDemoFallback(r.Context(), h.tools, h.history, userID, req.Question, func(step ai.AgentStep) {
				writeSSE("step", step)
			}); fbErr == nil {
				writeSSE("complete", fb)
				return
			}
		}
		writeSSE("error", map[string]string{"error": err.Error()})
		return
	}

	orchestrator := ai.NewOrchestrator(llmClient, h.tools, h.history)
	resp, err := orchestrator.AskForUser(r.Context(), userID, req.Question, req.PreviousQuestion, req.PreviousSQL, func(step ai.AgentStep) {
		writeSSE("step", step)
	})
	if err != nil {
		if ai.IsQuotaOrMissingKeyError(err) {
			if fb, fbErr := ai.RunDemoFallback(r.Context(), h.tools, h.history, userID, req.Question, func(step ai.AgentStep) {
				writeSSE("step", step)
			}); fbErr == nil {
				writeSSE("complete", fb)
				return
			}
		}
		writeSSE("error", map[string]string{"error": err.Error()})
		return
	}

	writeSSE("complete", resp)
}
