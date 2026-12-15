package handlers

import (
	"net/http"
	"strings"

	"insightql/backend/internal/database"
	"insightql/backend/internal/utils"
)

// SchemaHandler serves database schema and relationship metadata.
type SchemaHandler struct {
	schemaService *database.SchemaService
}

// NewSchemaHandler creates a SchemaHandler.
func NewSchemaHandler(schemaService *database.SchemaService) *SchemaHandler {
	return &SchemaHandler{schemaService: schemaService}
}

// GetSchema handles GET /api/schema (supports optional ?tables=vendors,products).
func (h *SchemaHandler) GetSchema(w http.ResponseWriter, r *http.Request) {
	var filter []string
	if raw := strings.TrimSpace(r.URL.Query().Get("tables")); raw != "" {
		filter = strings.Split(raw, ",")
	}

	tables, err := h.schemaService.GetSchema(r.Context(), filter)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to retrieve database schema")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"tables": tables,
	})
}

// GetRelationships handles GET /api/schema/relationships.
func (h *SchemaHandler) GetRelationships(w http.ResponseWriter, r *http.Request) {
	rels, err := h.schemaService.GetRelationships(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to retrieve table relationships")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"relationships": rels,
	})
}
