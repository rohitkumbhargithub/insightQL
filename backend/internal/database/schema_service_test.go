package database

import (
	"reflect"
	"testing"
)

func TestFilterAllowedTables(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty filter returns all allowed tables",
			input:    nil,
			expected: AllowedTables,
		},
		{
			name:     "filters valid tables and deduplicates",
			input:    []string{"Vendors", "products", "vendors"},
			expected: []string{"vendors", "products"},
		},
		{
			name:     "blocks internal query_history and unknown tables",
			input:    []string{"query_history", "pg_catalog.pg_tables", "sales_orders"},
			expected: []string{"sales_orders"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := filterAllowedTables(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("expected %v, got %v", tc.expected, got)
			}
		})
	}
}
