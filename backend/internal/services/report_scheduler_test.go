package services

import (
	"testing"
	"time"
)

func TestComputeNextRun(t *testing.T) {
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	if got := ComputeNextRun(base, "5m"); !got.Equal(base.Add(5 * time.Minute)) {
		t.Fatalf("expected +5m, got %v", got)
	}
	if got := ComputeNextRun(base, "hourly"); !got.Equal(base.Add(time.Hour)) {
		t.Fatalf("expected +1h, got %v", got)
	}
	if got := ComputeNextRun(base, "daily"); !got.Equal(base.Add(24 * time.Hour)) {
		t.Fatalf("expected +24h, got %v", got)
	}
}
