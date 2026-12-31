package handlers

import (
	"net/http"
	"strconv"

	"insightql/backend/internal/database"
	"insightql/backend/internal/middleware"
	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

// DashboardHandler serves dashboard KPIs and query history.
type DashboardHandler struct {
	history *services.HistoryService
	pools   *database.DBPools
}

// NewDashboardHandler creates a DashboardHandler.
func NewDashboardHandler(history *services.HistoryService, pools *database.DBPools) *DashboardHandler {
	return &DashboardHandler{history: history, pools: pools}
}

// GetSummary handles GET /api/dashboard/summary.
func (h *DashboardHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	var targetPool = h.pools.GetTargetPool()
	summary, err := h.history.GetDashboardSummary(r.Context(), userID, targetPool)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to load dashboard summary")
		return
	}
	utils.WriteJSON(w, http.StatusOK, summary)
}

// GetHistory handles GET /api/query-history.
func (h *DashboardHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	items, err := h.history.List(r.Context(), userID, limit)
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
	userID := middleware.GetUserID(r.Context())
	if err := h.history.Clear(r.Context(), userID); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to clear query history")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "cleared",
	})
}
