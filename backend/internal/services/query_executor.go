package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// QueryResult holds the structured result of a validated SQL execution.
type QueryResult struct {
	SQL             string           `json:"sql"`
	Columns         []string         `json:"columns"`
	Rows            []map[string]any `json:"rows"`
	RowCount        int              `json:"row_count"`
	ExecutionTimeMs int64            `json:"execution_time_ms"`
}

// QueryExecutor runs validated read-only SQL queries against PostgreSQL.
type QueryExecutor struct {
	mu        sync.RWMutex
	roPool    *pgxpool.Pool
	validator *SQLValidator
	timeout   time.Duration
}

// SetPool updates the read-only/target database pool safely at runtime.
func (e *QueryExecutor) SetPool(pool *pgxpool.Pool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.roPool = pool
}

func (e *QueryExecutor) getPool() *pgxpool.Pool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.roPool
}

// SetTimeoutMs updates the query statement timeout safely at runtime.
func (e *QueryExecutor) SetTimeoutMs(timeoutMs int) {
	if timeoutMs <= 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.timeout = time.Duration(timeoutMs) * time.Millisecond
}

func (e *QueryExecutor) getTimeout() time.Duration {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.timeout
}

// NewQueryExecutor creates a QueryExecutor backed by the read-only pool.
func NewQueryExecutor(roPool *pgxpool.Pool, validator *SQLValidator, timeoutMs int) *QueryExecutor {
	if timeoutMs <= 0 {
		timeoutMs = 5000
	}
	return &QueryExecutor{
		roPool:    roPool,
		validator: validator,
		timeout:   time.Duration(timeoutMs) * time.Millisecond,
	}
}

// Execute validates and executes a read-only SQL query.
func (e *QueryExecutor) Execute(ctx context.Context, rawSQL string) (*QueryResult, error) {
	val := e.validator.Validate(rawSQL)
	if !val.Valid {
		return nil, fmt.Errorf("SQL validation failed: %s", val.Errors[0])
	}

	execCtx, cancel := context.WithTimeout(ctx, e.getTimeout())
	defer cancel()

	start := time.Now()
	rows, err := e.getPool().Query(execCtx, val.NormalizedSQL)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	fieldDescs := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescs))
	for i, fd := range fieldDescs {
		columns[i] = string(fd.Name)
	}

	results := make([]map[string]any, 0)
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("failed to read row values: %w", err)
		}
		rowMap := make(map[string]any, len(columns))
		for i, col := range columns {
			rowMap[col] = normalizePGValue(values[i])
		}
		results = append(results, rowMap)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	elapsed := time.Since(start).Milliseconds()
	return &QueryResult{
		SQL:             val.NormalizedSQL,
		Columns:         columns,
		Rows:            results,
		RowCount:        len(results),
		ExecutionTimeMs: elapsed,
	}, nil
}

// ExplainResult summarizes PostgreSQL's EXPLAIN (FORMAT JSON) output.
type ExplainResult struct {
	SQL         string   `json:"sql"`
	TotalCost   float64  `json:"total_cost"`
	PlanRows    float64  `json:"plan_rows"`
	NodeTypes   []string `json:"node_types"`
	IndexesUsed []string `json:"indexes_used"`
	RawPlan     any      `json:"raw_plan"`
}

// Explain validates rawSQL and runs EXPLAIN (FORMAT JSON) on the read-only pool.
func (e *QueryExecutor) Explain(ctx context.Context, rawSQL string) (*ExplainResult, error) {
	val := e.validator.Validate(rawSQL)
	if !val.Valid {
		return nil, fmt.Errorf("SQL validation failed: %s", val.Errors[0])
	}

	execCtx, cancel := context.WithTimeout(ctx, e.getTimeout())
	defer cancel()

	var planJSON string
	if err := e.getPool().QueryRow(execCtx, "EXPLAIN (FORMAT JSON) "+val.NormalizedSQL).Scan(&planJSON); err != nil {
		return nil, fmt.Errorf("EXPLAIN failed: %w", err)
	}

	var parsed []map[string]any
	if err := json.Unmarshal([]byte(planJSON), &parsed); err != nil || len(parsed) == 0 {
		return nil, fmt.Errorf("failed to parse EXPLAIN output")
	}

	rootPlan, _ := parsed[0]["Plan"].(map[string]any)
	totalCost, _ := rootPlan["Total Cost"].(float64)
	planRows, _ := rootPlan["Plan Rows"].(float64)

	nodeSet := make(map[string]bool)
	indexSet := make(map[string]bool)
	collectPlanNodes(rootPlan, nodeSet, indexSet)

	nodes := make([]string, 0, len(nodeSet))
	for k := range nodeSet {
		nodes = append(nodes, k)
	}
	indexes := make([]string, 0, len(indexSet))
	for k := range indexSet {
		indexes = append(indexes, k)
	}

	return &ExplainResult{
		SQL:         val.NormalizedSQL,
		TotalCost:   math.Round(totalCost*100) / 100,
		PlanRows:    planRows,
		NodeTypes:   nodes,
		IndexesUsed: indexes,
		RawPlan:     rootPlan,
	}, nil
}

func collectPlanNodes(node map[string]any, nodeSet, indexSet map[string]bool) {
	if node == nil {
		return
	}
	if nt, ok := node["Node Type"].(string); ok && nt != "" {
		nodeSet[nt] = true
	}
	if idx, ok := node["Index Name"].(string); ok && strings.TrimSpace(idx) != "" {
		indexSet[idx] = true
	}
	if plans, ok := node["Plans"].([]any); ok {
		for _, p := range plans {
			if child, ok := p.(map[string]any); ok {
				collectPlanNodes(child, nodeSet, indexSet)
			}
		}
	}
}

func normalizePGValue(val any) any {
	switch v := val.(type) {
	case pgtype.Numeric:
		if !v.Valid {
			return nil
		}
		f, err := v.Float64Value()
		if err == nil && f.Valid {
			return math.Round(f.Float64*100) / 100
		}
		return v
	case time.Time:
		if v.Hour() == 0 && v.Minute() == 0 && v.Second() == 0 {
			return v.Format("2006-01-02")
		}
		return v.Format(time.RFC3339)
	case []byte:
		return string(v)
	default:
		return v
	}
}
