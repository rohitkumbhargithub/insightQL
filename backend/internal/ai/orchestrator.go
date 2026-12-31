package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"insightql/backend/internal/services"
)

const (
	defaultMaxSteps             = 8
	defaultMaxValidationRetries = 3
)

// AgentStep records one tool invocation in the agentic reasoning trace.
type AgentStep struct {
	Step    int    `json:"step"`
	Tool    string `json:"tool"`
	Status  string `json:"status"` // "success" | "failed"
	Summary string `json:"summary"`
}

// OrchestratorResponse is the complete structured output returned to the frontend.
type OrchestratorResponse struct {
	Question         string                     `json:"question"`
	SQL              string                     `json:"sql"`
	ValidationStatus string                     `json:"validation_status"`
	Columns          []string                   `json:"columns"`
	Rows             []map[string]any           `json:"rows"`
	RowCount         int                        `json:"row_count"`
	ExecutionTimeMs  int64                      `json:"execution_time_ms"`
	ChartConfig      services.ChartConfig       `json:"chart_config"`
	Explanation      string                     `json:"explanation"`
	AgentTrace       []AgentStep                `json:"agent_trace"`
	ValidationResult *services.ValidationResult `json:"validation_result,omitempty"`
	DemoFallback     bool                       `json:"demo_fallback,omitempty"`
}

// Orchestrator coordinates the LLM tool-calling loop with step & retry guardrails.
type Orchestrator struct {
	llm                  LLMClient
	tools                *ToolRegistry
	history              *services.HistoryService
	maxSteps             int
	maxValidationRetries int
}

// NewOrchestrator creates an AI Orchestrator.
func NewOrchestrator(llm LLMClient, tools *ToolRegistry, history *services.HistoryService) *Orchestrator {
	return &Orchestrator{
		llm:                  llm,
		tools:                tools,
		history:              history,
		maxSteps:             defaultMaxSteps,
		maxValidationRetries: defaultMaxValidationRetries,
	}
}

// StepCallback is invoked whenever an agentic tool step completes.
type StepCallback func(step AgentStep)

// Ask runs the agentic tool-calling workflow for a natural-language question.
func (o *Orchestrator) Ask(ctx context.Context, question string) (*OrchestratorResponse, error) {
	return o.AskForUser(ctx, 0, question, "", "", nil)
}

// AskForUser runs the agentic workflow scoped to a userID, with optional follow-up context and step streaming.
func (o *Orchestrator) AskForUser(ctx context.Context, userID int, question, prevQuestion, prevSQL string, onStep StepCallback) (*OrchestratorResponse, error) {
	trimmedQ := strings.TrimSpace(question)
	if trimmedQ == "" {
		return nil, fmt.Errorf("question cannot be empty")
	}

	userPrompt := trimmedQ
	if strings.TrimSpace(prevSQL) != "" {
		userPrompt = fmt.Sprintf(
			"FOLLOW-UP REFINEMENT REQUEST.\nPrevious Question: %s\nPrevious SQL: %s\n\nModify or refine the previous SQL query to answer this follow-up request: %s",
			strings.TrimSpace(prevQuestion),
			strings.TrimSpace(prevSQL),
			trimmedQ,
		)
	}

	messages := []ChatMessage{
		{Role: "user", Content: userPrompt},
	}

	var trace []AgentStep
	var lastValidation *services.ValidationResult
	var lastSQL string
	var lastResult *services.QueryResult
	validationFailures := 0
	stepCounter := 0

	toolDefs := o.tools.Definitions()

	for turn := 0; turn < o.maxSteps; turn++ {
		llmResp, err := o.llm.ChatTurn(ctx, SystemPrompt, messages, toolDefs)
		if err != nil {
			o.recordHistory(ctx, userID, trimmedQ, lastSQL, "error", 0, 0, err.Error())
			return nil, fmt.Errorf("AI provider failed: %w", err)
		}

		// Record assistant turn
		messages = append(messages, ChatMessage{
			Role:      "assistant",
			Content:   llmResp.Content,
			ToolCalls: llmResp.ToolCalls,
		})

		// If no tool calls, the agent has finished and provided its final answer
		if len(llmResp.ToolCalls) == 0 {
			explanation, chartHint := parseFinalJSON(llmResp.Content)

			if lastResult == nil {
				errMsg := "AI agent finished without executing a validated SQL query"
				o.recordHistory(ctx, userID, trimmedQ, lastSQL, "error", 0, 0, errMsg)
				return nil, fmt.Errorf("%s", errMsg)
			}

			chartCfg := services.GenerateChartConfig(lastResult.Columns, lastResult.Rows, chartHint)
			o.recordHistory(ctx, userID, trimmedQ, lastResult.SQL, "success", int(lastResult.ExecutionTimeMs), lastResult.RowCount, "")

			return &OrchestratorResponse{
				Question:         trimmedQ,
				SQL:              lastResult.SQL,
				ValidationStatus: "valid",
				Columns:          lastResult.Columns,
				Rows:             lastResult.Rows,
				RowCount:         lastResult.RowCount,
				ExecutionTimeMs:  lastResult.ExecutionTimeMs,
				ChartConfig:      chartCfg,
				Explanation:      explanation,
				AgentTrace:       trace,
				ValidationResult: lastValidation,
			}, nil
		}

		// Execute each tool call requested in this turn
		for _, tc := range llmResp.ToolCalls {
			stepCounter++
			outcome := o.tools.Execute(ctx, tc.Name, tc.Arguments)

			status := "success"
			if !outcome.Success {
				status = "failed"
			}
			step := AgentStep{
				Step:    stepCounter,
				Tool:    tc.Name,
				Status:  status,
				Summary: outcome.SummaryMessage,
			}
			trace = append(trace, step)
			if onStep != nil {
				onStep(step)
			}

			if outcome.Validation != nil {
				lastValidation = outcome.Validation
				if outcome.Validation.Valid {
					lastSQL = outcome.Validation.NormalizedSQL
				} else {
					validationFailures++
				}
			}
			if outcome.QueryResult != nil {
				lastResult = outcome.QueryResult
				lastSQL = outcome.QueryResult.SQL
			}

			outBytes, _ := json.Marshal(outcome.Output)
			messages = append(messages, ChatMessage{
				Role:       "tool",
				Content:    string(outBytes),
				ToolCallID: tc.ID,
				ToolName:   tc.Name,
			})

			if validationFailures >= o.maxValidationRetries {
				errMsg := fmt.Sprintf("SQL validation failed after %d attempts", o.maxValidationRetries)
				if lastValidation != nil && len(lastValidation.Errors) > 0 {
					errMsg = lastValidation.Errors[0]
				}
				o.recordHistory(ctx, userID, trimmedQ, lastSQL, "blocked", 0, 0, errMsg)
				return nil, fmt.Errorf("%s", errMsg)
			}
		}
	}

	errMsg := fmt.Sprintf("AI agent exceeded maximum execution steps (%d)", o.maxSteps)
	o.recordHistory(ctx, userID, trimmedQ, lastSQL, "error", 0, 0, errMsg)
	return nil, fmt.Errorf("%s", errMsg)
}

func (o *Orchestrator) recordHistory(ctx context.Context, userID int, q, sql, status string, execMs, rowCount int, errMsg string) {
	if o.history != nil {
		o.history.Record(ctx, userID, q, sql, status, execMs, rowCount, errMsg)
	}
}

func parseFinalJSON(raw string) (string, string) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed struct {
		Explanation string `json:"explanation"`
		ChartHint   string `json:"chart_hint"`
	}
	if err := json.Unmarshal([]byte(cleaned), &parsed); err == nil && parsed.Explanation != "" {
		return parsed.Explanation, parsed.ChartHint
	}
	return raw, ""
}
