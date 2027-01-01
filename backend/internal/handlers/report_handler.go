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

// ReportHandler serves scheduled reports and report execution logs.
type ReportHandler struct {
	scheduler *services.ReportScheduler
}

// NewReportHandler creates a ReportHandler.
func NewReportHandler(scheduler *services.ReportScheduler) *ReportHandler {
	return &ReportHandler{scheduler: scheduler}
}

// List handles GET /api/reports.
func (h *ReportHandler) List(w http.ResponseWriter, r *http.Request) {
	reports, err := h.scheduler.ListReports(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to load scheduled reports")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"reports": reports})
}

// Create handles POST /api/reports (admin only).
func (h *ReportHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title            string `json:"title"`
		SQLQuery         string `json:"sql_query"`
		ScheduleInterval string `json:"schedule_interval"`
		WebhookURL       string `json:"webhook_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	userID := middleware.GetUserID(r.Context())
	rec, err := h.scheduler.CreateReport(r.Context(), userID, req.Title, req.SQLQuery, req.ScheduleInterval, req.WebhookURL)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	utils.WriteJSON(w, http.StatusCreated, map[string]any{"report": rec})
}

// Delete handles DELETE /api/reports/{id} (admin only).
func (h *ReportHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid report ID")
		return
	}
	if err := h.scheduler.DeleteReport(r.Context(), id); err != nil {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// RunNow handles POST /api/reports/{id}/run (admin only).
func (h *ReportHandler) RunNow(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid report ID")
		return
	}
	run, err := h.scheduler.RunReportNow(r.Context(), id)
	if err != nil {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"run": run})
}

// ListRuns handles GET /api/reports/{id}/runs.
func (h *ReportHandler) ListRuns(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		utils.WriteError(w, http.StatusBadRequest, "Invalid report ID")
		return
	}
	runs, err := h.scheduler.ListRuns(r.Context(), id)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to load report runs")
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]any{"runs": runs})
}
