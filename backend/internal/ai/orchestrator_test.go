package ai

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"insightql/backend/internal/services"
)

type mockLLM struct {
	turns []*LLMResponse
	idx   int
}

func (m *mockLLM) ChatTurn(_ context.Context, _ string, _ []ChatMessage, _ []ToolDefinition) (*LLMResponse, error) {
	if m.idx >= len(m.turns) {
		return &LLMResponse{Content: `{"explanation":"Done","chart_hint":"bar"}`}, nil
	}
	resp := m.turns[m.idx]
	m.idx++
	return resp, nil
}

func TestOrchestratorSelfCorrectionAndStepLimit(t *testing.T) {
	validator := services.NewSQLValidator(500)
	registry := NewToolRegistry(nil, validator, nil)

	t.Run("stops after max validation retries on unsafe SQL", func(t *testing.T) {
		mock := &mockLLM{
			turns: []*LLMResponse{
				{ToolCalls: []ToolCall{{ID: "1", Name: "validate_sql", Arguments: json.RawMessage(`{"sql":"DELETE FROM vendors"}`)}}},
				{ToolCalls: []ToolCall{{ID: "2", Name: "validate_sql", Arguments: json.RawMessage(`{"sql":"DROP TABLE vendors"}`)}}},
				{ToolCalls: []ToolCall{{ID: "3", Name: "validate_sql", Arguments: json.RawMessage(`{"sql":"SELECT * FROM query_history"}`)}}},
			},
		}
		orch := NewOrchestrator(mock, registry, nil)
		_, err := orch.Ask(context.Background(), "Delete all vendors")
		if err == nil {
			t.Fatal("expected error after max validation retries")
		}
	})

	t.Run("enforces max steps when LLM loops", func(t *testing.T) {
		loopCall := &LLMResponse{
			ToolCalls: []ToolCall{{ID: "1", Name: "validate_sql", Arguments: json.RawMessage(`{"sql":"SELECT id, vendor_name FROM vendors"}`)}},
		}
		turns := make([]*LLMResponse, 10)
		for i := range turns {
			turns[i] = loopCall
		}
		orch := NewOrchestrator(&mockLLM{turns: turns}, registry, nil)
		_, err := orch.Ask(context.Background(), "Show vendors")
		if err == nil || !strings.Contains(err.Error(), "maximum execution steps") {
			t.Fatalf("expected max steps error, got %v", err)
		}
	})
}
