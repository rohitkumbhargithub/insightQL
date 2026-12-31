package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PinnedChartRecord represents a saved chart definition in PostgreSQL.
type PinnedChartRecord struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Title     string    `json:"title"`
	Question  string    `json:"question"`
	SQLQuery  string    `json:"sql_query"`
	ChartType string    `json:"chart_type"`
	ChartHint string    `json:"chart_hint,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// PinnedChartLive includes the freshly executed ChartConfig for the Dashboard.
type PinnedChartLive struct {
	ID              int         `json:"id"`
	Title           string      `json:"title"`
	Question        string      `json:"question"`
	SQLQuery        string      `json:"sql_query"`
	ChartType       string      `json:"chart_type"`
	ChartConfig     ChartConfig `json:"chart_config"`
	ExecutionTimeMs int64       `json:"execution_time_ms"`
	Error           string      `json:"error,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
}

// PinnedChartService manages user-pinned dashboard charts with live SQL re-execution.
type PinnedChartService struct {
	appPool   *pgxpool.Pool
	validator *SQLValidator
	executor  *QueryExecutor
}

// NewPinnedChartService creates a PinnedChartService.
func NewPinnedChartService(appPool *pgxpool.Pool, validator *SQLValidator, executor *QueryExecutor) *PinnedChartService {
	return &PinnedChartService{
		appPool:   appPool,
		validator: validator,
		executor:  executor,
	}
}

// Pin validates the SQL and saves a chart to pinned_charts for the user.
func (s *PinnedChartService) Pin(ctx context.Context, userID int, title, question, rawSQL, chartType string) (*PinnedChartRecord, error) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		cleanTitle = "Pinned AI Chart"
	}
	if len(cleanTitle) > 180 {
		cleanTitle = cleanTitle[:180]
	}

	val := s.validator.Validate(rawSQL)
	if !val.Valid {
		return nil, fmt.Errorf("cannot pin invalid SQL: %s", val.Errors[0])
	}

	ct := strings.ToLower(strings.TrimSpace(chartType))
	if ct != "bar" && ct != "line" && ct != "doughnut" {
		ct = "bar"
	}

	var rec PinnedChartRecord
	query := `
		INSERT INTO pinned_charts (user_id, title, question, sql_query, chart_type, chart_hint)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id, user_id, title, COALESCE(question, ''), sql_query, chart_type, COALESCE(chart_hint, ''), created_at
	`
	if err := s.appPool.QueryRow(ctx, query, userID, cleanTitle, question, val.NormalizedSQL, ct).Scan(
		&rec.ID, &rec.UserID, &rec.Title, &rec.Question, &rec.SQLQuery, &rec.ChartType, &rec.ChartHint, &rec.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &rec, nil
}

// ListLiveForUser loads all pinned charts for a user and re-executes each SQL query live.
func (s *PinnedChartService) ListLiveForUser(ctx context.Context, userID int) ([]PinnedChartLive, error) {
	query := `
		SELECT id, title, COALESCE(question, ''), sql_query, chart_type, created_at
		FROM pinned_charts
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 20
	`
	rows, err := s.appPool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []PinnedChartLive
	for rows.Next() {
		var item PinnedChartLive
		if err := rows.Scan(&item.ID, &item.Title, &item.Question, &item.SQLQuery, &item.ChartType, &item.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range records {
		res, execErr := s.executor.Execute(ctx, records[i].SQLQuery)
		if execErr != nil {
			records[i].Error = execErr.Error()
			records[i].ChartConfig = ChartConfig{Type: "none"}
			continue
		}
		records[i].ExecutionTimeMs = res.ExecutionTimeMs
		cfg := GenerateChartConfig(res.Columns, res.Rows, records[i].ChartType)
		cfg.Title = records[i].Title
		records[i].ChartConfig = cfg
	}

	if records == nil {
		records = []PinnedChartLive{}
	}
	return records, nil
}

// DeleteForUser removes a pinned chart owned by userID.
func (s *PinnedChartService) DeleteForUser(ctx context.Context, userID, chartID int) error {
	tag, err := s.appPool.Exec(ctx, `DELETE FROM pinned_charts WHERE id = $1 AND user_id = $2`, chartID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("pinned chart not found")
	}
	return nil
}
