package services

import (
	"context"
	"fmt"
	"math"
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
	rows, err := e.roPool.Query(execCtx, val.NormalizedSQL)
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
