package services

import "testing"

func TestDetectMonthlyAnomalies(t *testing.T) {
	points := []MonthlyRevenuePoint{
		{Month: "2026-07", Revenue: 10000},
		{Month: "2026-08", Revenue: 10500},
		{Month: "2026-09", Revenue: 15000}, // +42.9% spike
		{Month: "2026-10", Revenue: 9000},  // -40.0% drop
	}

	alerts := DetectMonthlyAnomalies(points)
	if len(alerts) != 2 {
		t.Fatalf("expected 2 anomaly alerts, got %d", len(alerts))
	}
	if alerts[0].Severity != "spike" || alerts[0].Period != "2026-09" {
		t.Fatalf("unexpected first alert: %+v", alerts[0])
	}
	if alerts[1].Severity != "drop" || alerts[1].Period != "2026-10" {
		t.Fatalf("unexpected second alert: %+v", alerts[1])
	}
}
