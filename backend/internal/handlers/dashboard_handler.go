package handlers

import (
	"net/http"
	"strconv"

	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

// DashboardHandler serves dashboard KPIs and query history.
type DashboardHandler struct {
	history *services.HistoryService
}

// NewDashboardHandler creates a DashboardHandler.
func NewDashboardHandler(history *services.HistoryService) *DashboardHandler {
	return &DashboardHandler{history: history}
}

// GetSummary handles GET /api/dashboard/summary.
func (h *DashboardHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.history.GetDashboardSummary(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to load dashboard summary")
		return
	}
	utils.WriteJSON(w, http.StatusOK, summary)
}

// GetHistory handles GET /api/query-history.
func (h *DashboardHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	items, err := h.history.List(r.Context(), limit)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to load query history")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"history": items,
	})
}

// ClearHistory handles DELETE /api/query-history.
func (h *DashboardHandler) ClearHistory(w http.ResponseWriter, r *http.Request) {
	if err := h.history.Clear(r.Context()); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to clear query history")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "cleared",
	})
}
