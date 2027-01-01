package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ScheduledReport defines a recurring SQL report and optional webhook delivery target.
type ScheduledReport struct {
	ID               int        `json:"id"`
	UserID           int        `json:"user_id"`
	Title            string     `json:"title"`
	SQLQuery         string     `json:"sql_query"`
	ScheduleInterval string     `json:"schedule_interval"` // "5m", "hourly", "daily"
	WebhookURL       string     `json:"webhook_url,omitempty"`
	IsActive         bool       `json:"is_active"`
	LastRunAt        *time.Time `json:"last_run_at,omitempty"`
	NextRunAt        time.Time  `json:"next_run_at"`
	CreatedAt        time.Time  `json:"created_at"`
}

// ReportRun records one execution of a scheduled report.
type ReportRun struct {
	ID              int              `json:"id"`
	ReportID        int              `json:"report_id"`
	Status          string           `json:"status"`
	RowCount        int              `json:"row_count"`
	ExecutionTimeMs int64            `json:"execution_time_ms"`
	SampleRows      []map[string]any `json:"sample_rows"`
	WebhookStatus   string           `json:"webhook_status,omitempty"`
	ErrorMessage    string           `json:"error_message,omitempty"`
	RanAt           time.Time        `json:"ran_at"`
}

// ReportScheduler manages scheduled SQL reports and executes them on an in-app ticker.
type ReportScheduler struct {
	appPool    *pgxpool.Pool
	validator  *SQLValidator
	executor   *QueryExecutor
	httpClient *http.Client
}

// NewReportScheduler creates a ReportScheduler.
func NewReportScheduler(appPool *pgxpool.Pool, validator *SQLValidator, executor *QueryExecutor) *ReportScheduler {
	return &ReportScheduler{
		appPool:    appPool,
		validator:  validator,
		executor:   executor,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// EnsureTables creates scheduled_reports and report_runs if they do not exist.
func (s *ReportScheduler) EnsureTables(ctx context.Context) error {
	ddl := `
		CREATE TABLE IF NOT EXISTS scheduled_reports (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			title VARCHAR(180) NOT NULL,
			sql_query TEXT NOT NULL,
			schedule_interval VARCHAR(20) NOT NULL DEFAULT 'daily',
			webhook_url TEXT,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			last_run_at TIMESTAMPTZ,
			next_run_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS report_runs (
			id SERIAL PRIMARY KEY,
			report_id INTEGER NOT NULL REFERENCES scheduled_reports(id) ON DELETE CASCADE,
			status VARCHAR(20) NOT NULL,
			row_count INTEGER NOT NULL DEFAULT 0,
			execution_time_ms BIGINT NOT NULL DEFAULT 0,
			sample_rows JSONB NOT NULL DEFAULT '[]'::jsonb,
			webhook_status VARCHAR(50),
			error_message TEXT,
			ran_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`
	_, err := s.appPool.Exec(ctx, ddl)
	return err
}

// ComputeNextRun calculates the next execution timestamp for an interval.
func ComputeNextRun(from time.Time, interval string) time.Time {
	switch strings.ToLower(strings.TrimSpace(interval)) {
	case "5m":
		return from.Add(5 * time.Minute)
	case "hourly":
		return from.Add(1 * time.Hour)
	default:
		return from.Add(24 * time.Hour)
	}
}

// CreateReport validates the SQL and saves a new scheduled report.
func (s *ReportScheduler) CreateReport(ctx context.Context, userID int, title, rawSQL, interval, webhookURL string) (*ScheduledReport, error) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return nil, fmt.Errorf("report title is required")
	}

	val := s.validator.Validate(rawSQL)
	if !val.Valid {
		return nil, fmt.Errorf("invalid report SQL: %s", val.Errors[0])
	}

	normInterval := strings.ToLower(strings.TrimSpace(interval))
	if normInterval != "5m" && normInterval != "hourly" && normInterval != "daily" {
		normInterval = "daily"
	}

	cleanWebhook := strings.TrimSpace(webhookURL)
	if cleanWebhook != "" && !strings.HasPrefix(cleanWebhook, "http://") && !strings.HasPrefix(cleanWebhook, "https://") {
		return nil, fmt.Errorf("webhook_url must start with http:// or https://")
	}

	nextRun := ComputeNextRun(time.Now(), normInterval)
	var rec ScheduledReport
	err := s.appPool.QueryRow(ctx, `
		INSERT INTO scheduled_reports (user_id, title, sql_query, schedule_interval, webhook_url, is_active, next_run_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), TRUE, $6)
		RETURNING id, user_id, title, sql_query, schedule_interval, COALESCE(webhook_url, ''), is_active, last_run_at, next_run_at, created_at
	`, userID, cleanTitle, val.NormalizedSQL, normInterval, cleanWebhook, nextRun).Scan(
		&rec.ID, &rec.UserID, &rec.Title, &rec.SQLQuery, &rec.ScheduleInterval, &rec.WebhookURL, &rec.IsActive, &rec.LastRunAt, &rec.NextRunAt, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// ListReports returns all scheduled reports.
func (s *ReportScheduler) ListReports(ctx context.Context) ([]ScheduledReport, error) {
	rows, err := s.appPool.Query(ctx, `
		SELECT id, user_id, title, sql_query, schedule_interval, COALESCE(webhook_url, ''), is_active, last_run_at, next_run_at, created_at
		FROM scheduled_reports
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]ScheduledReport, 0)
	for rows.Next() {
		var r ScheduledReport
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.SQLQuery, &r.ScheduleInterval, &r.WebhookURL, &r.IsActive, &r.LastRunAt, &r.NextRunAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// DeleteReport deletes a scheduled report by ID.
func (s *ReportScheduler) DeleteReport(ctx context.Context, reportID int) error {
	tag, err := s.appPool.Exec(ctx, `DELETE FROM scheduled_reports WHERE id = $1`, reportID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("scheduled report not found")
	}
	return nil
}

// ListRuns returns the 20 most recent runs for a scheduled report.
func (s *ReportScheduler) ListRuns(ctx context.Context, reportID int) ([]ReportRun, error) {
	rows, err := s.appPool.Query(ctx, `
		SELECT id, report_id, status, row_count, execution_time_ms, sample_rows, COALESCE(webhook_status, ''), COALESCE(error_message, ''), ran_at
		FROM report_runs
		WHERE report_id = $1
		ORDER BY ran_at DESC
		LIMIT 20
	`, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	runs := make([]ReportRun, 0)
	for rows.Next() {
		var run ReportRun
		var sampleBytes []byte
		if err := rows.Scan(&run.ID, &run.ReportID, &run.Status, &run.RowCount, &run.ExecutionTimeMs, &sampleBytes, &run.WebhookStatus, &run.ErrorMessage, &run.RanAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(sampleBytes, &run.SampleRows)
		if run.SampleRows == nil {
			run.SampleRows = []map[string]any{}
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

// RunReportNow executes a scheduled report immediately, logs to report_runs, and optionally posts to webhook_url.
func (s *ReportScheduler) RunReportNow(ctx context.Context, reportID int) (*ReportRun, error) {
	var r ScheduledReport
	err := s.appPool.QueryRow(ctx, `
		SELECT id, user_id, title, sql_query, schedule_interval, COALESCE(webhook_url, ''), is_active, last_run_at, next_run_at, created_at
		FROM scheduled_reports WHERE id = $1
	`, reportID).Scan(&r.ID, &r.UserID, &r.Title, &r.SQLQuery, &r.ScheduleInterval, &r.WebhookURL, &r.IsActive, &r.LastRunAt, &r.NextRunAt, &r.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("scheduled report not found")
	}
	return s.executeAndRecord(ctx, &r), nil
}

// StartScheduler runs a background loop every 30s to execute due scheduled reports.
func (s *ReportScheduler) StartScheduler(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runDueReports(ctx)
			}
		}
	}()
}

func (s *ReportScheduler) runDueReports(ctx context.Context) {
	rows, err := s.appPool.Query(ctx, `
		SELECT id, user_id, title, sql_query, schedule_interval, COALESCE(webhook_url, ''), is_active, last_run_at, next_run_at, created_at
		FROM scheduled_reports
		WHERE is_active = TRUE AND next_run_at <= NOW()
		LIMIT 10
	`)
	if err != nil {
		return
	}
	defer rows.Close()

	var due []ScheduledReport
	for rows.Next() {
		var r ScheduledReport
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.SQLQuery, &r.ScheduleInterval, &r.WebhookURL, &r.IsActive, &r.LastRunAt, &r.NextRunAt, &r.CreatedAt); err == nil {
			due = append(due, r)
		}
	}
	for i := range due {
		s.executeAndRecord(ctx, &due[i])
	}
}

func (s *ReportScheduler) executeAndRecord(ctx context.Context, r *ScheduledReport) *ReportRun {
	now := time.Now()
	nextRun := ComputeNextRun(now, r.ScheduleInterval)

	res, err := s.executor.Execute(ctx, r.SQLQuery)
	status := "success"
	rowCount := 0
	var execMs int64
	errMsg := ""
	sample := make([]map[string]any, 0)

	if err != nil {
		status = "error"
		errMsg = err.Error()
	} else {
		rowCount = res.RowCount
		execMs = res.ExecutionTimeMs
		limit := len(res.Rows)
		if limit > 5 {
			limit = 5
		}
		sample = res.Rows[:limit]
	}

	webhookStatus := ""
	if r.WebhookURL != "" {
		webhookStatus = s.sendWebhook(ctx, r, status, rowCount, execMs, sample, errMsg)
	}

	sampleJSON, _ := json.Marshal(sample)
	var run ReportRun
	_ = s.appPool.QueryRow(ctx, `
		INSERT INTO report_runs (report_id, status, row_count, execution_time_ms, sample_rows, webhook_status, error_message, ran_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, NULLIF($6, ''), NULLIF($7, ''), $8)
		RETURNING id, report_id, status, row_count, execution_time_ms, COALESCE(webhook_status, ''), COALESCE(error_message, ''), ran_at
	`, r.ID, status, rowCount, execMs, string(sampleJSON), webhookStatus, errMsg, now).Scan(
		&run.ID, &run.ReportID, &run.Status, &run.RowCount, &run.ExecutionTimeMs, &run.WebhookStatus, &run.ErrorMessage, &run.RanAt,
	)
	run.SampleRows = sample

	_, _ = s.appPool.Exec(ctx, `UPDATE scheduled_reports SET last_run_at = $1, next_run_at = $2 WHERE id = $3`, now, nextRun, r.ID)
	return &run
}

func (s *ReportScheduler) sendWebhook(ctx context.Context, r *ScheduledReport, status string, rowCount int, execMs int64, sample []map[string]any, errMsg string) string {
	summary := fmt.Sprintf("InsightQL Report '%s' (%s): %d rows in %dms", r.Title, status, rowCount, execMs)
	if errMsg != "" {
		summary += " — Error: " + errMsg
	}
	payload := map[string]any{
		"text":              summary,
		"report_id":         r.ID,
		"title":             r.Title,
		"status":            status,
		"row_count":         rowCount,
		"execution_time_ms": execMs,
		"sample_rows":       sample,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return "invalid_url"
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		log.Printf("Webhook delivery failed for report %d: %v", r.ID, err)
		return "failed"
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Sprintf("http_%d", resp.StatusCode)
	}
	return "delivered"
}
