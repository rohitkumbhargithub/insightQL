package services

import (
	"fmt"
	"strings"
)

// ChartDataset represents a single Chart.js dataset.
type ChartDataset struct {
	Label string    `json:"label"`
	Data  []float64 `json:"data"`
}

// ChartConfig holds a Chart.js-ready visualization configuration.
type ChartConfig struct {
	Type     string         `json:"type"` // "bar", "line", "doughnut", "none"
	Title    string         `json:"title,omitempty"`
	Labels   []string       `json:"labels,omitempty"`
	Datasets []ChartDataset `json:"datasets,omitempty"`
}

// GenerateChartConfig deterministically maps query results into a Chart.js configuration.
func GenerateChartConfig(columns []string, rows []map[string]any, hint string) ChartConfig {
	if len(columns) < 2 || len(rows) == 0 {
		return ChartConfig{Type: "none"}
	}

	// Find first non-numeric (label) column and up to 2 numeric columns.
	labelCol := ""
	var numericCols []string

	for _, col := range columns {
		if isNumericColumn(rows, col) {
			numericCols = append(numericCols, col)
		} else if labelCol == "" {
			labelCol = col
		}
	}

	if labelCol == "" || len(numericCols) == 0 {
		return ChartConfig{Type: "none"}
	}
	if len(numericCols) > 2 {
		numericCols = numericCols[:2]
	}

	labels := make([]string, 0, len(rows))
	for _, r := range rows {
		labels = append(labels, fmt.Sprintf("%v", r[labelCol]))
	}

	datasets := make([]ChartDataset, 0, len(numericCols))
	for _, numCol := range numericCols {
		vals := make([]float64, 0, len(rows))
		for _, r := range rows {
			vals = append(vals, toFloat64(r[numCol]))
		}
		datasets = append(datasets, ChartDataset{
			Label: formatColumnLabel(numCol),
			Data:  vals,
		})
	}

	chartType := pickChartType(labelCol, len(rows), len(numericCols), hint)
	return ChartConfig{
		Type:     chartType,
		Title:    fmt.Sprintf("%s by %s", formatColumnLabel(numericCols[0]), formatColumnLabel(labelCol)),
		Labels:   labels,
		Datasets: datasets,
	}
}

func pickChartType(labelCol string, rowCount, numSeries int, hint string) string {
	lowerHint := strings.ToLower(strings.TrimSpace(hint))
	switch lowerHint {
	case "line", "bar", "doughnut", "pie":
		if lowerHint == "pie" {
			return "doughnut"
		}
		return lowerHint
	}

	lowerLabel := strings.ToLower(labelCol)
	if strings.Contains(lowerLabel, "date") || strings.Contains(lowerLabel, "month") ||
		strings.Contains(lowerLabel, "year") || strings.Contains(lowerLabel, "week") {
		return "line"
	}

	if numSeries == 1 && rowCount <= 6 && (strings.Contains(lowerLabel, "region") || strings.Contains(lowerLabel, "category") || strings.Contains(lowerLabel, "department")) {
		return "doughnut"
	}

	return "bar"
}

func isNumericColumn(rows []map[string]any, col string) bool {
	seenValue := false
	for _, r := range rows {
		val, ok := r[col]
		if !ok || val == nil {
			continue
		}
		seenValue = true
		switch val.(type) {
		case int, int32, int64, float32, float64:
			continue
		default:
			return false
		}
	}
	return seenValue
}

func toFloat64(val any) float64 {
	switch v := val.(type) {
	case int:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case float32:
		return float64(v)
	case float64:
		return v
	default:
		return 0
	}
}

func formatColumnLabel(col string) string {
	parts := strings.Split(col, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}
