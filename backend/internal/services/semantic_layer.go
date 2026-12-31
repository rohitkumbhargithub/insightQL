package services

// SemanticMetric defines a governed business KPI formula for both humans and the AI agent.
type SemanticMetric struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	SQLFormula  string `json:"sql_formula"`
	Table       string `json:"table"`
	Unit        string `json:"unit"`
}

// GetSemanticMetrics returns the governed business metrics dictionary for insightql_demo.
func GetSemanticMetrics() []SemanticMetric {
	return []SemanticMetric{
		{
			Name:        "gross_revenue",
			DisplayName: "Gross Revenue",
			Description: "Total dollar value of all completed sales orders.",
			SQLFormula:  "ROUND(SUM(sales_orders.total_amount)::numeric, 2)",
			Table:       "sales_orders",
			Unit:        "USD",
		},
		{
			Name:        "total_purchase_spend",
			DisplayName: "Total Purchase Spend",
			Description: "Total dollar amount spent across all vendor purchase orders.",
			SQLFormula:  "ROUND(SUM(purchase_orders.total_amount)::numeric, 2)",
			Table:       "purchase_orders",
			Unit:        "USD",
		},
		{
			Name:        "average_order_value",
			DisplayName: "Average Sales Order Value (AOV)",
			Description: "Mean dollar value per sales order.",
			SQLFormula:  "ROUND(AVG(sales_orders.total_amount)::numeric, 2)",
			Table:       "sales_orders",
			Unit:        "USD",
		},
		{
			Name:        "active_vendor_count",
			DisplayName: "Active Vendors",
			Description: "Count of distinct vendors with at least one purchase order.",
			SQLFormula:  "COUNT(DISTINCT purchase_orders.vendor_id)",
			Table:       "purchase_orders",
			Unit:        "count",
		},
		{
			Name:        "department_payroll",
			DisplayName: "Department Payroll",
			Description: "Total employee salary cost grouped by department.",
			SQLFormula:  "ROUND(SUM(employees.salary)::numeric, 2)",
			Table:       "employees",
			Unit:        "USD",
		},
	}
}
