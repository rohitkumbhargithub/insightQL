package handlers

import (
	"encoding/json"
	"net/http"

	"insightql/backend/internal/middleware"
	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

// SQLHandler handles manual SQL validation and read-only execution requests.
type SQLHandler struct {
	validator *services.SQLValidator
	executor  *services.QueryExecutor
	history   *services.HistoryService
}

// NewSQLHandler creates a SQLHandler.
func NewSQLHandler(validator *services.SQLValidator, executor *services.QueryExecutor, history *services.HistoryService) *SQLHandler {
	return &SQLHandler{
		validator: validator,
		executor:  executor,
		history:   history,
	}
}

type sqlRequest struct {
	SQL      string `json:"sql"`
	Question string `json:"question,omitempty"`
}

// Validate handles POST /api/sql/validate.
func (h *SQLHandler) Validate(w http.ResponseWriter, r *http.Request) {
	var req sqlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	result := h.validator.Validate(req.SQL)
	status := http.StatusOK
	if !result.Valid {
		status = http.StatusBadRequest
	}
	utils.WriteJSON(w, status, result)
}

// Execute handles POST /api/sql/execute.
func (h *SQLHandler) Execute(w http.ResponseWriter, r *http.Request) {
	var req sqlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	userID := middleware.GetUserID(r.Context())
	validation := h.validator.Validate(req.SQL)
	if !validation.Valid {
		errMsg := validation.Errors[0]
		h.history.Record(r.Context(), userID, req.Question, req.SQL, "blocked", 0, 0, errMsg)
		utils.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"error":      errMsg,
			"validation": validation,
		})
		return
	}

	result, err := h.executor.Execute(r.Context(), validation.NormalizedSQL)
	if err != nil {
		h.history.Record(r.Context(), userID, req.Question, validation.NormalizedSQL, "error", 0, 0, err.Error())
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.history.Record(r.Context(), userID, req.Question, result.SQL, "success", int(result.ExecutionTimeMs), result.RowCount, "")
	chartCfg := services.GenerateChartConfig(result.Columns, result.Rows, "")
	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"sql":               result.SQL,
		"columns":           result.Columns,
		"rows":              result.Rows,
		"row_count":         result.RowCount,
		"execution_time_ms": result.ExecutionTimeMs,
		"chart_config":      chartCfg,
	})
}

// Explain handles POST /api/sql/explain.
func (h *SQLHandler) Explain(w http.ResponseWriter, r *http.Request) {
	var req sqlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	plan, err := h.executor.Explain(r.Context(), req.SQL)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	utils.WriteJSON(w, http.StatusOK, plan)
}
