package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ToolCall represents a function call requested by the LLM.
type ToolCall struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Arguments        json.RawMessage `json:"arguments"`
	ThoughtSignature string          `json:"thought_signature,omitempty"`
}

// ChatMessage represents a single turn in the conversation history.
type ChatMessage struct {
	Role       string     `json:"role"` // "user", "assistant", "tool"
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolName   string     `json:"tool_name,omitempty"`
}

// LLMResponse is the normalized output from one LLM turn.
type LLMResponse struct {
	Content   string
	ToolCalls []ToolCall
}

// LLMClient abstracts Gemini and OpenAI function-calling APIs.
type LLMClient interface {
	ChatTurn(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDefinition) (*LLMResponse, error)
}

// NewLLMClient creates either a Gemini or OpenAI client based on configuration.
func NewLLMClient(provider, model, geminiKey, openAIKey string) (LLMClient, error) {
	p := strings.ToLower(strings.TrimSpace(provider))
	switch p {
	case "gemini", "":
		if strings.TrimSpace(geminiKey) == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY is not configured in backend/.env")
		}
		if model == "" {
			model = "gemini-3.5-flash-lite"
		}
		return &GeminiClient{
			apiKey:     geminiKey,
			model:      model,
			httpClient: &http.Client{Timeout: 45 * time.Second},
		}, nil

	case "openai":
		if strings.TrimSpace(openAIKey) == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is not configured in backend/.env")
		}
		if model == "" {
			model = "gpt-4o-mini"
		}
		return &OpenAIClient{
			apiKey:     openAIKey,
			model:      model,
			httpClient: &http.Client{Timeout: 45 * time.Second},
		}, nil

	default:
		return nil, fmt.Errorf("unsupported AI_PROVIDER %q (use 'gemini' or 'openai')", provider)
	}
}

// ============================================================
// Gemini REST Client (Function Calling)
// ============================================================

type GeminiClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func (c *GeminiClient) ChatTurn(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDefinition) (*LLMResponse, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", c.model, c.apiKey)

	contents := make([]map[string]any, 0, len(messages))
	for _, m := range messages {
		switch m.Role {
		case "user":
			contents = append(contents, map[string]any{
				"role":  "user",
				"parts": []map[string]any{{"text": m.Content}},
			})
		case "assistant":
			parts := make([]map[string]any, 0)
			if m.Content != "" {
				parts = append(parts, map[string]any{"text": m.Content})
			}
			for _, tc := range m.ToolCalls {
				var argsObj map[string]any
				_ = json.Unmarshal(tc.Arguments, &argsObj)
				if argsObj == nil {
					argsObj = map[string]any{}
				}
				part := map[string]any{
					"functionCall": map[string]any{
						"name": tc.Name,
						"args": argsObj,
					},
				}
				if tc.ThoughtSignature != "" {
					part["thoughtSignature"] = tc.ThoughtSignature
				}
				parts = append(parts, part)
			}
			contents = append(contents, map[string]any{
				"role":  "model",
				"parts": parts,
			})
		case "tool":
			var respObj map[string]any
			_ = json.Unmarshal([]byte(m.Content), &respObj)
			if respObj == nil {
				respObj = map[string]any{"result": m.Content}
			}
			contents = append(contents, map[string]any{
				"role": "user",
				"parts": []map[string]any{
					{
						"functionResponse": map[string]any{
							"name":     m.ToolName,
							"response": respObj,
						},
					},
				},
			})
		}
	}

	funcDecls := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		funcDecls = append(funcDecls, map[string]any{
			"name":        t.Name,
			"description": t.Description,
			"parameters":  t.Parameters,
		})
	}

	payload := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]any{{"text": systemPrompt}},
		},
		"contents": contents,
		"tools": []map[string]any{
			{"functionDeclarations": funcDecls},
		},
		"generationConfig": map[string]any{
			"temperature": 0.1,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Gemini API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Gemini API error (%d): %s", resp.StatusCode, string(respBytes))
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text             string `json:"text"`
					ThoughtSignature string `json:"thoughtSignature"`
					FunctionCall     *struct {
						Name string         `json:"name"`
						Args map[string]any `json:"args"`
					} `json:"functionCall"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse Gemini response: %w", err)
	}
	if len(parsed.Candidates) == 0 {
		return nil, fmt.Errorf("Gemini returned no candidates")
	}

	out := &LLMResponse{}
	for idx, part := range parsed.Candidates[0].Content.Parts {
		if part.Text != "" {
			out.Content += part.Text
		}
		if part.FunctionCall != nil {
			rawArgs, _ := json.Marshal(part.FunctionCall.Args)
			out.ToolCalls = append(out.ToolCalls, ToolCall{
				ID:               fmt.Sprintf("call_%d_%s", idx, part.FunctionCall.Name),
				Name:             part.FunctionCall.Name,
				Arguments:        rawArgs,
				ThoughtSignature: part.ThoughtSignature,
			})
		}
	}
	return out, nil
}

// ============================================================
// OpenAI REST Client (Function Calling)
// ============================================================

type OpenAIClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func (c *OpenAIClient) ChatTurn(ctx context.Context, systemPrompt string, messages []ChatMessage, tools []ToolDefinition) (*LLMResponse, error) {
	apiMessages := make([]map[string]any, 0, len(messages)+1)
	apiMessages = append(apiMessages, map[string]any{
		"role":    "system",
		"content": systemPrompt,
	})

	for _, m := range messages {
		switch m.Role {
		case "user":
			apiMessages = append(apiMessages, map[string]any{
				"role":    "user",
				"content": m.Content,
			})
		case "assistant":
			msg := map[string]any{
				"role": "assistant",
			}
			if m.Content != "" {
				msg["content"] = m.Content
			}
			if len(m.ToolCalls) > 0 {
				tcs := make([]map[string]any, 0, len(m.ToolCalls))
				for _, tc := range m.ToolCalls {
					tcs = append(tcs, map[string]any{
						"id":   tc.ID,
						"type": "function",
						"function": map[string]any{
							"name":      tc.Name,
							"arguments": string(tc.Arguments),
						},
					})
				}
				msg["tool_calls"] = tcs
			}
			apiMessages = append(apiMessages, msg)
		case "tool":
			apiMessages = append(apiMessages, map[string]any{
				"role":         "tool",
				"tool_call_id": m.ToolCallID,
				"content":      m.Content,
			})
		}
	}

	openAITools := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		openAITools = append(openAITools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  t.Parameters,
			},
		})
	}

	payload := map[string]any{
		"model":       c.model,
		"messages":    apiMessages,
		"tools":       openAITools,
		"temperature": 0.1,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("OpenAI API error (%d): %s", resp.StatusCode, string(respBytes))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAI response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("OpenAI returned no choices")
	}

	msg := parsed.Choices[0].Message
	out := &LLMResponse{Content: msg.Content}
	for _, tc := range msg.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: json.RawMessage(tc.Function.Arguments),
		})
	}
	return out, nil
}
