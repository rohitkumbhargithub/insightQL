package services

import (
	"strings"
	"testing"
)

func TestSQLValidator(t *testing.T) {
	v := NewSQLValidator(500)

	tests := []struct {
		name      string
		sql       string
		wantValid bool
		wantSub   string
	}{
		{
			name:      "simple SELECT",
			sql:       "SELECT vendor_name, city FROM vendors",
			wantValid: true,
			wantSub:   "LIMIT 500",
		},
		{
			name:      "SELECT with WHERE and date filter",
			sql:       "SELECT region, SUM(total_amount) AS revenue FROM sales_orders WHERE order_date >= CURRENT_DATE - INTERVAL '6 months' GROUP BY region ORDER BY revenue DESC",
			wantValid: true,
			wantSub:   "LIMIT 500",
		},
		{
			name:      "JOIN with table aliases",
			sql:       "SELECT v.vendor_name, SUM(po.total_amount) AS total_spend FROM purchase_orders po JOIN vendors v ON po.vendor_id = v.id GROUP BY v.vendor_name ORDER BY total_spend DESC LIMIT 5",
			wantValid: true,
			wantSub:   "LIMIT 5",
		},
		{
			name:      "caps oversized LIMIT",
			sql:       "SELECT id, product_name FROM products LIMIT 5000",
			wantValid: true,
			wantSub:   "LIMIT 500",
		},
		{
			name:      "blocks invalid table name",
			sql:       "SELECT * FROM query_history",
			wantValid: false,
		},
		{
			name:      "blocks pg_catalog schema",
			sql:       "SELECT * FROM pg_catalog.pg_tables",
			wantValid: false,
		},
		{
			name:      "blocks invalid column on valid alias",
			sql:       "SELECT v.non_existent_col FROM vendors v",
			wantValid: false,
		},
		{
			name:      "blocks DELETE query",
			sql:       "DELETE FROM vendors WHERE id = 1",
			wantValid: false,
		},
		{
			name:      "blocks DROP TABLE query",
			sql:       "DROP TABLE sales_orders",
			wantValid: false,
		},
		{
			name:      "blocks multiple SQL statements",
			sql:       "SELECT * FROM vendors; DROP TABLE vendors;",
			wantValid: false,
		},
		{
			name:      "blocks unsafe pg_sleep function",
			sql:       "SELECT pg_sleep(10), vendor_name FROM vendors",
			wantValid: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := v.Validate(tc.sql)
			if res.Valid != tc.wantValid {
				t.Fatalf("expected valid=%v, got %v (errors: %v)", tc.wantValid, res.Valid, res.Errors)
			}
			if tc.wantSub != "" && !strings.Contains(res.NormalizedSQL, tc.wantSub) {
				t.Fatalf("expected normalized SQL %q to contain %q", res.NormalizedSQL, tc.wantSub)
			}
		})
	}
}
