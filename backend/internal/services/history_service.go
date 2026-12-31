package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// QueryHistoryItem represents a logged query execution.
type QueryHistoryItem struct {
	ID              int       `json:"id"`
	Question        string    `json:"question"`
	GeneratedSQL    string    `json:"generated_sql"`
	Status          string    `json:"status"`
	ExecutionTimeMs int       `json:"execution_time_ms"`
	RowCount        int       `json:"row_count"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// MonthlyRevenuePoint represents one month on the dashboard revenue chart.
type MonthlyRevenuePoint struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
}

// DashboardSummary holds the top-level KPIs and chart data for the Analytics Dashboard.
type DashboardSummary struct {
	TotalRevenue        float64               `json:"total_revenue"`
	TotalPurchaseAmount float64               `json:"total_purchase_amount"`
	TotalOrders         int                   `json:"total_orders"`
	ActiveVendors       int                   `json:"active_vendors"`
	MonthlyRevenue      []MonthlyRevenuePoint `json:"monthly_revenue"`
	RecentQueries       []QueryHistoryItem    `json:"recent_queries"`
}

// HistoryService manages query_history persistence and dashboard summaries.
type HistoryService struct {
	appPool *pgxpool.Pool
}

// NewHistoryService creates a HistoryService backed by AppPool.
func NewHistoryService(appPool *pgxpool.Pool) *HistoryService {
	return &HistoryService{appPool: appPool}
}

// Record inserts a query execution record into query_history scoped to userID (nullable if 0).
func (s *HistoryService) Record(ctx context.Context, userID int, question, sql, status string, execMs, rowCount int, errMsg string) {
	var uid any
	if userID > 0 {
		uid = userID
	}
	query := `
		INSERT INTO query_history (user_id, question, generated_sql, status, execution_time_ms, row_count, error_message)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''))
	`
	_, _ = s.appPool.Exec(ctx, query, uid, question, sql, status, execMs, rowCount, errMsg)
}

// Clear deletes query_history records for the given user.
func (s *HistoryService) Clear(ctx context.Context, userID int) error {
	_, err := s.appPool.Exec(ctx, "DELETE FROM query_history WHERE user_id = $1", userID)
	return err
}

// List returns the most recent query history items for a user.
func (s *HistoryService) List(ctx context.Context, userID, limit int) ([]QueryHistoryItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	query := `
		SELECT id, COALESCE(question, ''), generated_sql, status, execution_time_ms, row_count, COALESCE(error_message, ''), created_at
		FROM query_history
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := s.appPool.Query(ctx, query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]QueryHistoryItem, 0)
	for rows.Next() {
		var item QueryHistoryItem
		if err := rows.Scan(
			&item.ID,
			&item.Question,
			&item.GeneratedSQL,
			&item.Status,
			&item.ExecutionTimeMs,
			&item.RowCount,
			&item.ErrorMessage,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetDashboardSummary computes KPIs, 6-month revenue trend, and recent queries for a user.
func (s *HistoryService) GetDashboardSummary(ctx context.Context, userID int) (*DashboardSummary, error) {
	summary := &DashboardSummary{
		MonthlyRevenue: []MonthlyRevenuePoint{},
		RecentQueries:  []QueryHistoryItem{},
	}

	kpiQuery := `
		SELECT
			COALESCE((SELECT SUM(total_amount)::float8 FROM sales_orders), 0),
			COALESCE((SELECT SUM(total_amount)::float8 FROM purchase_orders), 0),
			(SELECT COUNT(*) FROM sales_orders) + (SELECT COUNT(*) FROM purchase_orders),
			(SELECT COUNT(*) FROM vendors)
	`
	if err := s.appPool.QueryRow(ctx, kpiQuery).Scan(
		&summary.TotalRevenue,
		&summary.TotalPurchaseAmount,
		&summary.TotalOrders,
		&summary.ActiveVendors,
	); err != nil {
		return nil, err
	}

	trendQuery := `
		SELECT
			TO_CHAR(DATE_TRUNC('month', order_date), 'YYYY-MM') AS month,
			ROUND(SUM(total_amount)::numeric, 2)::float8 AS revenue
		FROM sales_orders
		WHERE order_date >= DATE_TRUNC('month', CURRENT_DATE) - INTERVAL '5 months'
		GROUP BY DATE_TRUNC('month', order_date)
		ORDER BY DATE_TRUNC('month', order_date) ASC
	`
	rows, err := s.appPool.Query(ctx, trendQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var pt MonthlyRevenuePoint
		if err := rows.Scan(&pt.Month, &pt.Revenue); err != nil {
			return nil, err
		}
		summary.MonthlyRevenue = append(summary.MonthlyRevenue, pt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	recent, err := s.List(ctx, userID, 5)
	if err == nil {
		summary.RecentQueries = recent
	}

	return summary, nil
}
