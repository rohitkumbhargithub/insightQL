package services

import "testing"

func TestGenerateChartConfig(t *testing.T) {
	t.Run("detects line chart for monthly time series", func(t *testing.T) {
		cols := []string{"month", "revenue"}
		rows := []map[string]any{
			{"month": "2026-07", "revenue": 12000.50},
			{"month": "2026-08", "revenue": 15400.00},
		}
		cfg := GenerateChartConfig(cols, rows, "")
		if cfg.Type != "line" {
			t.Fatalf("expected line chart, got %s", cfg.Type)
		}
		if len(cfg.Labels) != 2 || len(cfg.Datasets) != 1 {
			t.Fatalf("unexpected labels/datasets: %+v", cfg)
		}
	})

	t.Run("detects doughnut chart for small region breakdown", func(t *testing.T) {
		cols := []string{"region", "total_sales"}
		rows := []map[string]any{
			{"region": "North America", "total_sales": 50000.0},
			{"region": "Europe", "total_sales": 32000.0},
		}
		cfg := GenerateChartConfig(cols, rows, "")
		if cfg.Type != "doughnut" {
			t.Fatalf("expected doughnut chart, got %s", cfg.Type)
		}
	})

	t.Run("returns none for single KPI column", func(t *testing.T) {
		cols := []string{"total_revenue"}
		rows := []map[string]any{{"total_revenue": 99000.0}}
		cfg := GenerateChartConfig(cols, rows, "")
		if cfg.Type != "none" {
			t.Fatalf("expected none, got %s", cfg.Type)
		}
	})
}
