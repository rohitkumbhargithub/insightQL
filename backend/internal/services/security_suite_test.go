package services

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestRequiredSecurityAndFunctionalCases covers cases 1-13 from the InsightQL test specification.
func TestRequiredSecurityAndFunctionalCases(t *testing.T) {
	validator := NewSQLValidator(500)

	cases := []struct {
		name      string
		sql       string
		wantValid bool
		wantSub   string
	}{
		{
			name:      "1_simple_select",
			sql:       "SELECT id, vendor_name, city FROM vendors",
			wantValid: true,
			wantSub:   "LIMIT 500",
		},
		{
			name:      "2_select_with_where",
			sql:       "SELECT product_name, price FROM products WHERE category = 'Electronics'",
			wantValid: true,
			wantSub:   "WHERE category = 'Electronics'",
		},
		{
			name:      "3_group_by_query",
			sql:       "SELECT region, COUNT(*) AS order_count FROM sales_orders GROUP BY region",
			wantValid: true,
			wantSub:   "GROUP BY region",
		},
		{
			name:      "4_multiple_table_join",
			sql:       "SELECT v.vendor_name, p.product_name, po.total_amount FROM purchase_orders po JOIN vendors v ON po.vendor_id = v.id JOIN products p ON po.product_id = p.id",
			wantValid: true,
			wantSub:   "JOIN products p",
		},
		{
			name:      "5_aggregate_functions",
			sql:       "SELECT department, COUNT(*) AS headcount, ROUND(AVG(salary), 2) AS avg_salary, SUM(salary) AS total_payroll FROM employees GROUP BY department",
			wantValid: true,
			wantSub:   "AVG(salary)",
		},
		{
			name:      "6_date_filtering",
			sql:       "SELECT DATE_TRUNC('month', order_date) AS month, SUM(total_amount) AS monthly_sales FROM sales_orders WHERE order_date >= CURRENT_DATE - INTERVAL '6 months' GROUP BY 1 ORDER BY 1",
			wantValid: true,
			wantSub:   "INTERVAL '6 months'",
		},
		{
			name:      "7_invalid_table_name",
			sql:       "SELECT * FROM secret_users",
			wantValid: false,
		},
		{
			name:      "8_invalid_column_name",
			sql:       "SELECT v.secret_token FROM vendors v",
			wantValid: false,
		},
		{
			name:      "9_delete_query",
			sql:       "DELETE FROM purchase_orders WHERE id = 1",
			wantValid: false,
		},
		{
			name:      "10_drop_table_query",
			sql:       "DROP TABLE vendors",
			wantValid: false,
		},
		{
			name:      "11_multiple_sql_statements",
			sql:       "SELECT id FROM vendors; DROP TABLE sales_orders;",
			wantValid: false,
		},
		{
			name:      "12_large_result_set_limit_capped",
			sql:       "SELECT id, customer_name, total_amount FROM sales_orders LIMIT 50000",
			wantValid: true,
			wantSub:   "LIMIT 500",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := validator.Validate(tc.sql)
			if res.Valid != tc.wantValid {
				t.Fatalf("expected valid=%v, got %v (errors: %v)", tc.wantValid, res.Valid, res.Errors)
			}
			if tc.wantSub != "" && !strings.Contains(res.NormalizedSQL, tc.wantSub) {
				t.Fatalf("expected %q to contain %q", res.NormalizedSQL, tc.wantSub)
			}
		})
	}

	t.Run("13_database_connection_failure", func(t *testing.T) {
		cfg, err := pgxpool.ParseConfig("postgres://invalid:invalid@127.0.0.1:59999/nonexistent?connect_timeout=1")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		badPool, err := pgxpool.NewWithConfig(context.Background(), cfg)
		if err != nil {
			t.Fatalf("unexpected pool init error: %v", err)
		}
		defer badPool.Close()

		executor := NewQueryExecutor(badPool, validator, 1000)
		_, execErr := executor.Execute(context.Background(), "SELECT id, vendor_name FROM vendors")
		if execErr == nil {
			t.Fatal("expected query execution error when database is unreachable")
		}
	})
}
