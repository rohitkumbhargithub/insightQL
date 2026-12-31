package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"insightql/backend/internal/middleware"
	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

// PinnedChartHandler serves pinned dashboard chart endpoints.
type PinnedChartHandler struct {
	pinned *services.PinnedChartService
}

// NewPinnedChartHandler creates a PinnedChartHandler.
func NewPinnedChartHandler(pinned *services.PinnedChartService) *PinnedChartHandler {
	return &PinnedChartHandler{pinned: pinned}
}

// List handles GET /api/dashboard/pinned-charts.
func (h *PinnedChartHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	charts, err := h.pinned.ListLiveForUser(r.Context(), userID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to load pinned charts")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"charts": charts,
	})
}

// Create handles POST /api/dashboard/pinned-charts.
func (h *PinnedChartHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	var req struct {
		Title     string `json:"title"`
		Question  string `json:"question"`
		SQLQuery  string `json:"sql_query"`
		ChartType string `json:"chart_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	rec, err := h.pinned.Pin(r.Context(), userID, req.Title, req.Question, req.SQLQuery, req.ChartType)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"chart": rec,
	})
}

// Delete handles DELETE /api/dashboard/pinned-charts/{id}.
func (h *PinnedChartHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	idStr := chi.URLParam(r, "id")
	chartID, err := strconv.Atoi(idStr)
	if err != nil || chartID <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid chart ID")
		return
	}

	if err := h.pinned.DeleteForUser(r.Context(), userID, chartID); err != nil {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "deleted",
	})
}
