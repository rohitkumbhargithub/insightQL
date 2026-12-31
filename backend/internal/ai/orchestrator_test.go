package ai

import (
	"context"
	"encoding/json"
	"errors"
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

type failingLLM struct{}

func (f *failingLLM) ChatTurn(_ context.Context, _ string, _ []ChatMessage, _ []ToolDefinition) (*LLMResponse, error) {
	return nil, errors.New("upstream 503 service unavailable")
}

// TestAIProviderFailure covers case 14 from the InsightQL test specification.
func TestAIProviderFailure(t *testing.T) {
	validator := services.NewSQLValidator(500)
	registry := NewToolRegistry(nil, validator, nil)

	t.Run("14_ai_provider_error_handled_safely", func(t *testing.T) {
		orch := NewOrchestrator(&failingLLM{}, registry, nil)
		_, err := orch.Ask(context.Background(), "Show top 5 vendors")
		if err == nil || !strings.Contains(err.Error(), "AI provider failed") {
			t.Fatalf("expected AI provider failed error, got %v", err)
		}
	})

	t.Run("14_missing_api_key_returns_clear_error", func(t *testing.T) {
		if _, err := NewLLMClient("gemini", "gemini-3.5-flash-lite", "", ""); err == nil {
			t.Fatal("expected error when GEMINI_API_KEY is empty")
		}
		if _, err := NewLLMClient("openai", "gpt-4o-mini", "", ""); err == nil {
			t.Fatal("expected error when OPENAI_API_KEY is empty")
		}
	})
}

func TestDemoFallbackMatching(t *testing.T) {
	if !IsQuotaOrMissingKeyError(errors.New("Gemini API error (429): RESOURCE_EXHAUSTED")) {
		t.Fatal("expected 429 error to trigger demo fallback")
	}
	tpl := matchDemoTemplate("Which region generated the highest revenue?")
	if tpl.chartHint != "doughnut" {
		t.Fatalf("expected doughnut hint for region query, got %s", tpl.chartHint)
	}
}
