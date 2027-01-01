package database

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AllowedTables defines the default business tables for unit tests and initial allowlists.
var AllowedTables = []string{
	"vendors",
	"products",
	"employees",
	"purchase_orders",
	"sales_orders",
}

// internalExcludedTables are never exposed to the AI agent or Schema Explorer.
var internalExcludedTables = map[string]bool{
	"users":                true,
	"query_history":        true,
	"pinned_charts":        true,
	"app_settings":         true,
	"database_connections": true,
	"scheduled_reports":    true,
	"report_runs":          true,
}

// ColumnInfo describes a single database column.
type ColumnInfo struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	IsNullable   bool   `json:"is_nullable"`
	IsPrimaryKey bool   `json:"is_primary_key"`
	IsForeignKey bool   `json:"is_foreign_key"`
}

// TableSchema describes a table and its columns.
type TableSchema struct {
	TableName string       `json:"table_name"`
	Columns   []ColumnInfo `json:"columns"`
}

// Relationship describes a foreign key link between two tables.
type Relationship struct {
	ConstraintName string `json:"constraint_name"`
	SourceTable    string `json:"source_table"`
	SourceColumn   string `json:"source_column"`
	TargetTable    string `json:"target_table"`
	TargetColumn   string `json:"target_column"`
}

// SchemaService introspects PostgreSQL metadata for public tables.
type SchemaService struct {
	mu   sync.RWMutex
	pool *pgxpool.Pool
}

// NewSchemaService creates a SchemaService backed by the given pool.
func NewSchemaService(pool *pgxpool.Pool) *SchemaService {
	return &SchemaService{pool: pool}
}

// SetPool updates the target database pool safely at runtime.
func (s *SchemaService) SetPool(pool *pgxpool.Pool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pool = pool
}

func (s *SchemaService) getPool() *pgxpool.Pool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pool
}

// DiscoverPublicTables returns a map of table_name -> column_name -> true for all public base tables.
func (s *SchemaService) DiscoverPublicTables(ctx context.Context) (map[string]map[string]bool, error) {
	query := `
		SELECT c.table_name, c.column_name
		FROM information_schema.columns c
		JOIN information_schema.tables t
		  ON c.table_schema = t.table_schema AND c.table_name = t.table_name
		WHERE c.table_schema = 'public'
		  AND t.table_type = 'BASE TABLE'
	`
	rows, err := s.getPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	discovered := make(map[string]map[string]bool)
	for rows.Next() {
		var tbl, col string
		if err := rows.Scan(&tbl, &col); err != nil {
			return nil, err
		}
		lowerTbl := strings.ToLower(tbl)
		if internalExcludedTables[lowerTbl] {
			continue
		}
		if discovered[lowerTbl] == nil {
			discovered[lowerTbl] = make(map[string]bool)
		}
		discovered[lowerTbl][strings.ToLower(col)] = true
	}
	return discovered, rows.Err()
}

// GetSchema returns table and column metadata for all public tables (or a filtered subset).
func (s *SchemaService) GetSchema(ctx context.Context, tableFilter []string) ([]TableSchema, error) {
	discovered, err := s.DiscoverPublicTables(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to discover tables: %w", err)
	}

	targetTables := filterDiscoveredTables(discovered, tableFilter)
	if len(targetTables) == 0 {
		return []TableSchema{}, nil
	}

	relationships, err := s.GetRelationships(ctx)
	if err != nil {
		return nil, err
	}

	fkSet := make(map[string]bool)
	for _, rel := range relationships {
		fkSet[rel.SourceTable+"."+rel.SourceColumn] = true
	}

	pkSet, err := s.getPrimaryKeys(ctx, targetTables)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT
			table_name,
			column_name,
			data_type,
			is_nullable = 'YES' AS is_nullable
		FROM information_schema.columns
		WHERE table_schema = 'public'
		  AND table_name = ANY($1)
		ORDER BY table_name, ordinal_position
	`

	rows, err := s.getPool().Query(ctx, query, targetTables)
	if err != nil {
		return nil, fmt.Errorf("failed to query columns: %w", err)
	}
	defer rows.Close()

	tableMap := make(map[string][]ColumnInfo)
	for rows.Next() {
		var tbl, col, dtype string
		var nullable bool
		if err := rows.Scan(&tbl, &col, &dtype, &nullable); err != nil {
			return nil, fmt.Errorf("failed to scan column row: %w", err)
		}

		key := tbl + "." + col
		tableMap[tbl] = append(tableMap[tbl], ColumnInfo{
			Name:         col,
			DataType:     dtype,
			IsNullable:   nullable,
			IsPrimaryKey: pkSet[key],
			IsForeignKey: fkSet[key],
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]TableSchema, 0, len(tableMap))
	for _, tbl := range targetTables {
		if cols, ok := tableMap[tbl]; ok {
			result = append(result, TableSchema{
				TableName: tbl,
				Columns:   cols,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].TableName < result[j].TableName
	})

	return result, nil
}

// GetRelationships returns all foreign key relationships among public non-internal tables.
func (s *SchemaService) GetRelationships(ctx context.Context) ([]Relationship, error) {
	discovered, err := s.DiscoverPublicTables(ctx)
	if err != nil {
		return nil, err
	}
	targetTables := filterDiscoveredTables(discovered, nil)
	if len(targetTables) == 0 {
		return []Relationship{}, nil
	}

	query := `
		SELECT
			tc.constraint_name,
			tc.table_name AS source_table,
			kcu.column_name AS source_column,
			ccu.table_name AS target_table,
			ccu.column_name AS target_column
		FROM information_schema.table_constraints AS tc
		JOIN information_schema.key_column_usage AS kcu
		  ON tc.constraint_name = kcu.constraint_name
		 AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage AS ccu
		  ON ccu.constraint_name = tc.constraint_name
		 AND ccu.table_schema = tc.table_schema
		WHERE tc.constraint_type = 'FOREIGN KEY'
		  AND tc.table_schema = 'public'
		  AND tc.table_name = ANY($1)
		  AND ccu.table_name = ANY($1)
		ORDER BY tc.table_name, kcu.column_name
	`

	rows, err := s.getPool().Query(ctx, query, targetTables)
	if err != nil {
		return nil, fmt.Errorf("failed to query foreign keys: %w", err)
	}
	defer rows.Close()

	var rels []Relationship
	for rows.Next() {
		var r Relationship
		if err := rows.Scan(&r.ConstraintName, &r.SourceTable, &r.SourceColumn, &r.TargetTable, &r.TargetColumn); err != nil {
			return nil, fmt.Errorf("failed to scan relationship row: %w", err)
		}
		rels = append(rels, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if rels == nil {
		rels = []Relationship{}
	}
	return rels, nil
}

func (s *SchemaService) getPrimaryKeys(ctx context.Context, tables []string) (map[string]bool, error) {
	query := `
		SELECT
			tc.table_name,
			kcu.column_name
		FROM information_schema.table_constraints AS tc
		JOIN information_schema.key_column_usage AS kcu
		  ON tc.constraint_name = kcu.constraint_name
		 AND tc.table_schema = kcu.table_schema
		WHERE tc.constraint_type = 'PRIMARY KEY'
		  AND tc.table_schema = 'public'
		  AND tc.table_name = ANY($1)
	`

	rows, err := s.getPool().Query(ctx, query, tables)
	if err != nil {
		return nil, fmt.Errorf("failed to query primary keys: %w", err)
	}
	defer rows.Close()

	pks := make(map[string]bool)
	for rows.Next() {
		var tbl, col string
		if err := rows.Scan(&tbl, &col); err != nil {
			return nil, err
		}
		pks[tbl+"."+col] = true
	}
	return pks, rows.Err()
}

func filterDiscoveredTables(discovered map[string]map[string]bool, requested []string) []string {
	if len(requested) == 0 {
		out := make([]string, 0, len(discovered))
		for t := range discovered {
			out = append(out, t)
		}
		sort.Strings(out)
		return out
	}

	var filtered []string
	seen := make(map[string]bool)
	for _, req := range requested {
		clean := strings.ToLower(strings.TrimSpace(req))
		if _, ok := discovered[clean]; ok && !seen[clean] {
			filtered = append(filtered, clean)
			seen[clean] = true
		}
	}
	return filtered
}

func filterAllowedTables(requested []string) []string {
	if len(requested) == 0 {
		out := make([]string, len(AllowedTables))
		copy(out, AllowedTables)
		return out
	}

	allowedSet := make(map[string]bool, len(AllowedTables))
	for _, t := range AllowedTables {
		allowedSet[t] = true
	}

	var filtered []string
	seen := make(map[string]bool)
	for _, req := range requested {
		clean := strings.ToLower(strings.TrimSpace(req))
		if allowedSet[clean] && !seen[clean] {
			filtered = append(filtered, clean)
			seen[clean] = true
		}
	}
	return filtered
}
