package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"insightql/backend/internal/database"
	"insightql/backend/internal/services"
)

// ToolDefinition describes a function tool exposed to the LLM.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolRegistry holds the 4 backend tools available to the AI orchestrator.
type ToolRegistry struct {
	schema    *database.SchemaService
	validator *services.SQLValidator
	executor  *services.QueryExecutor
}

// NewToolRegistry creates a ToolRegistry.
func NewToolRegistry(schema *database.SchemaService, validator *services.SQLValidator, executor *services.QueryExecutor) *ToolRegistry {
	return &ToolRegistry{
		schema:    schema,
		validator: validator,
		executor:  executor,
	}
}

// Definitions returns the JSON-schema definitions for all 4 tools.
func (r *ToolRegistry) Definitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "inspect_schema",
			Description: "Retrieve database tables, columns, data types, and primary/foreign key flags.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"table_names": map[string]any{
						"type":        "array",
						"description": "Optional list of table names to inspect. Omit to inspect all allowed tables.",
						"items": map[string]any{
							"type": "string",
						},
					},
				},
			},
		},
		{
			Name:        "get_relationships",
			Description: "Retrieve foreign key relationships between tables so JOINs can be written accurately.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "get_semantic_metrics",
			Description: "Retrieve official governed business metric definitions and SQL formulas (e.g., Gross Revenue, AOV, Total Purchase Spend).",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "validate_sql",
			Description: "Validate a PostgreSQL SELECT query against security rules, allowlists, and row limits before execution.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"sql": map[string]any{
						"type":        "string",
						"description": "The PostgreSQL SELECT query to validate.",
					},
				},
				"required": []string{"sql"},
			},
		},
		{
			Name:        "execute_query",
			Description: "Execute a validated read-only PostgreSQL SELECT query and return columns, rows, row count, and execution time.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"sql": map[string]any{
						"type":        "string",
						"description": "The validated SQL query to execute.",
					},
				},
				"required": []string{"sql"},
			},
		},
	}
}

// ToolExecutionOutcome captures the raw JSON output plus typed metadata for the orchestrator.
type ToolExecutionOutcome struct {
	Output         any
	Validation     *services.ValidationResult
	QueryResult    *services.QueryResult
	SummaryMessage string
	Success        bool
}

// Execute runs one of the 4 registered backend tools.
func (r *ToolRegistry) Execute(ctx context.Context, name string, rawArgs json.RawMessage) ToolExecutionOutcome {
	switch name {
	case "inspect_schema":
		var args struct {
			TableNames []string `json:"table_names"`
		}
		_ = json.Unmarshal(rawArgs, &args)

		tables, err := r.schema.GetSchema(ctx, args.TableNames)
		if err != nil {
			return ToolExecutionOutcome{
				Output:         map[string]any{"error": err.Error()},
				SummaryMessage: fmt.Sprintf("Failed to inspect schema: %v", err),
				Success:        false,
			}
		}
		return ToolExecutionOutcome{
			Output:         map[string]any{"tables": tables},
			SummaryMessage: fmt.Sprintf("Inspected %d table(s)", len(tables)),
			Success:        true,
		}

	case "get_relationships":
		rels, err := r.schema.GetRelationships(ctx)
		if err != nil {
			return ToolExecutionOutcome{
				Output:         map[string]any{"error": err.Error()},
				SummaryMessage: fmt.Sprintf("Failed to get relationships: %v", err),
				Success:        false,
			}
		}
		return ToolExecutionOutcome{
			Output:         map[string]any{"relationships": rels},
			SummaryMessage: fmt.Sprintf("Found %d foreign-key relationship(s)", len(rels)),
			Success:        true,
		}

	case "get_semantic_metrics":
		metrics := services.GetSemanticMetrics()
		return ToolExecutionOutcome{
			Output:         map[string]any{"metrics": metrics},
			SummaryMessage: fmt.Sprintf("Loaded %d governed semantic metric(s)", len(metrics)),
			Success:        true,
		}

	case "validate_sql":
		var args struct {
			SQL string `json:"sql"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return ToolExecutionOutcome{
				Output:         map[string]any{"valid": false, "errors": []string{"Invalid arguments for validate_sql"}},
				SummaryMessage: "Invalid validate_sql arguments",
				Success:        false,
			}
		}

		res := r.validator.Validate(args.SQL)
		msg := "SQL validation passed"
		if !res.Valid && len(res.Errors) > 0 {
			msg = "Validation rejected: " + res.Errors[0]
		}
		return ToolExecutionOutcome{
			Output:         res,
			Validation:     &res,
			SummaryMessage: msg,
			Success:        res.Valid,
		}

	case "execute_query":
		var args struct {
			SQL string `json:"sql"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return ToolExecutionOutcome{
				Output:         map[string]any{"error": "Invalid arguments for execute_query"},
				SummaryMessage: "Invalid execute_query arguments",
				Success:        false,
			}
		}

		res, err := r.executor.Execute(ctx, args.SQL)
		if err != nil {
			return ToolExecutionOutcome{
				Output:         map[string]any{"error": err.Error()},
				SummaryMessage: fmt.Sprintf("Execution failed: %v", err),
				Success:        false,
			}
		}
		return ToolExecutionOutcome{
			Output:         res,
			QueryResult:    res,
			SummaryMessage: fmt.Sprintf("Executed query in %dms (%d rows)", res.ExecutionTimeMs, res.RowCount),
			Success:        true,
		}

	default:
		return ToolExecutionOutcome{
			Output:         map[string]any{"error": fmt.Sprintf("Unknown tool: %s", name)},
			SummaryMessage: fmt.Sprintf("Blocked unknown tool: %s", name),
			Success:        false,
		}
	}
}
