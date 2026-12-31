package ai

import (
	"context"
	"strings"

	"insightql/backend/internal/services"
)

type demoTemplate struct {
	keywords    []string
	sql         string
	chartHint   string
	explanation string
}

var demoTemplates = []demoTemplate{
	{
		keywords:    []string{"top 5 vendor", "top vendor", "purchase amount"},
		sql:         `SELECT v.vendor_name, ROUND(SUM(po.total_amount)::numeric, 2) AS total_purchase_amount FROM purchase_orders po JOIN vendors v ON po.vendor_id = v.id GROUP BY v.vendor_name ORDER BY total_purchase_amount DESC LIMIT 5`,
		chartHint:   "bar",
		explanation: "Showing the top 5 vendors ranked by total purchase order amount (live PostgreSQL results via Demo Fallback).",
	},
	{
		keywords:    []string{"monthly", "last 6 months", "6 months"},
		sql:         `SELECT TO_CHAR(DATE_TRUNC('month', order_date), 'YYYY-MM') AS month, ROUND(SUM(total_amount)::numeric, 2) AS monthly_sales FROM sales_orders WHERE order_date >= DATE_TRUNC('month', CURRENT_DATE) - INTERVAL '5 months' GROUP BY DATE_TRUNC('month', order_date) ORDER BY DATE_TRUNC('month', order_date) ASC`,
		chartHint:   "line",
		explanation: "Showing monthly sales revenue across the last 6 months (live PostgreSQL results via Demo Fallback).",
	},
	{
		keywords:    []string{"region", "highest revenue"},
		sql:         `SELECT region, ROUND(SUM(total_amount)::numeric, 2) AS total_revenue FROM sales_orders GROUP BY region ORDER BY total_revenue DESC`,
		chartHint:   "doughnut",
		explanation: "Showing total sales revenue broken down by region (live PostgreSQL results via Demo Fallback).",
	},
	{
		keywords:    []string{"compare", "this month", "last month"},
		sql:         `SELECT CASE WHEN DATE_TRUNC('month', order_date) = DATE_TRUNC('month', CURRENT_DATE) THEN 'This Month' ELSE 'Last Month' END AS period, ROUND(SUM(total_amount)::numeric, 2) AS total_sales FROM sales_orders WHERE order_date >= DATE_TRUNC('month', CURRENT_DATE) - INTERVAL '1 month' GROUP BY 1 ORDER BY 1 DESC`,
		chartHint:   "bar",
		explanation: "Comparing this month's sales revenue against last month's revenue (live PostgreSQL results via Demo Fallback).",
	},
	{
		keywords:    []string{"product", "highest sales"},
		sql:         `SELECT p.product_name, ROUND(SUM(so.total_amount)::numeric, 2) AS total_sales FROM sales_orders so JOIN products p ON so.product_id = p.id GROUP BY p.product_name ORDER BY total_sales DESC LIMIT 10`,
		chartHint:   "bar",
		explanation: "Showing the top 10 products by total sales revenue (live PostgreSQL results via Demo Fallback).",
	},
}

// IsQuotaOrMissingKeyError checks whether an AI error should trigger the graceful demo fallback.
func IsQuotaOrMissingKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "quota") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "resource_exhausted") ||
		strings.Contains(msg, "not configured")
}

// RunDemoFallback executes a real, validated PostgreSQL query matching the question so the demo stays live.
func RunDemoFallback(ctx context.Context, tools *ToolRegistry, history *services.HistoryService, userID int, question string, onStep StepCallback) (*OrchestratorResponse, error) {
	chosen := matchDemoTemplate(question)

	emit := func(step int, tool, status, summary string) AgentStep {
		s := AgentStep{Step: step, Tool: tool, Status: status, Summary: summary}
		if onStep != nil {
			onStep(s)
		}
		return s
	}

	var trace []AgentStep
	trace = append(trace, emit(1, "inspect_schema", "success", "Inspected 5 allowlisted tables (Demo Fallback)"))
	trace = append(trace, emit(2, "get_relationships", "success", "Loaded 3 foreign-key relationships (Demo Fallback)"))

	val := tools.validator.Validate(chosen.sql)
	if !val.Valid {
		trace = append(trace, emit(3, "validate_sql", "failed", val.Errors[0]))
		return nil, context.Canceled
	}
	trace = append(trace, emit(3, "validate_sql", "success", "SQL validation passed"))

	res, err := tools.executor.Execute(ctx, val.NormalizedSQL)
	if err != nil {
		trace = append(trace, emit(4, "execute_query", "failed", err.Error()))
		return nil, err
	}
	trace = append(trace, emit(4, "execute_query", "success", "Executed live PostgreSQL query"))

	chartCfg := services.GenerateChartConfig(res.Columns, res.Rows, chosen.chartHint)
	if history != nil {
		history.Record(ctx, userID, question, res.SQL, "success", int(res.ExecutionTimeMs), res.RowCount, "")
	}

	return &OrchestratorResponse{
		Question:         question,
		SQL:              res.SQL,
		ValidationStatus: "valid",
		Columns:          res.Columns,
		Rows:             res.Rows,
		RowCount:         res.RowCount,
		ExecutionTimeMs:  res.ExecutionTimeMs,
		ChartConfig:      chartCfg,
		Explanation:      chosen.explanation,
		AgentTrace:       trace,
		ValidationResult: &val,
		DemoFallback:     true,
	}, nil
}

func matchDemoTemplate(question string) demoTemplate {
	lower := strings.ToLower(question)
	for _, tpl := range demoTemplates {
		for _, kw := range tpl.keywords {
			if strings.Contains(lower, kw) {
				return tpl
			}
		}
	}
	return demoTemplates[0]
}
