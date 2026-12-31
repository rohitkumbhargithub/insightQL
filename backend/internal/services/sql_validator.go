package services

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// ValidationResult is the outcome of validating a SQL query.
type ValidationResult struct {
	Valid         bool     `json:"valid"`
	NormalizedSQL string   `json:"normalized_sql,omitempty"`
	Errors        []string `json:"errors"`
	TablesUsed    []string `json:"tables_used,omitempty"`
}

// SQLValidator validates SQL queries against strict read-only allowlists.
type SQLValidator struct {
	mu            sync.RWMutex
	allowedTables map[string]map[string]bool
	maxRows       int
}

// SetMaxRows updates the maximum row limit safely at runtime.
func (v *SQLValidator) SetMaxRows(maxRows int) {
	if maxRows <= 0 {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.maxRows = maxRows
}

// RefreshAllowlist replaces the allowed tables & columns dynamically (e.g. when switching DBs).
func (v *SQLValidator) RefreshAllowlist(tables map[string]map[string]bool) {
	if len(tables) == 0 {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.allowedTables = tables
}

func (v *SQLValidator) getAllowedTables() map[string]map[string]bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.allowedTables
}

func (v *SQLValidator) getMaxRows() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.maxRows
}

// NewSQLValidator creates a validator with the allowed business tables, columns, and max row limit.
func NewSQLValidator(maxRows int) *SQLValidator {
	if maxRows <= 0 {
		maxRows = 500
	}

	allowed := map[string]map[string]bool{
		"vendors": {
			"id": true, "vendor_name": true, "city": true,
		},
		"products": {
			"id": true, "product_name": true, "category": true, "price": true,
		},
		"employees": {
			"id": true, "employee_name": true, "department": true, "salary": true,
		},
		"purchase_orders": {
			"id": true, "po_number": true, "vendor_id": true, "product_id": true,
			"order_date": true, "total_amount": true,
		},
		"sales_orders": {
			"id": true, "customer_name": true, "product_id": true, "region": true,
			"order_date": true, "total_amount": true,
		},
	}

	return &SQLValidator{
		allowedTables: allowed,
		maxRows:       maxRows,
	}
}

var forbiddenKeywords = map[string]bool{
	"INSERT": true, "UPDATE": true, "DELETE": true, "DROP": true,
	"ALTER": true, "TRUNCATE": true, "CREATE": true, "REPLACE": true,
	"GRANT": true, "REVOKE": true, "COPY": true, "EXECUTE": true,
	"EXEC": true, "CALL": true, "DO": true, "VACUUM": true,
	"ANALYZE": true, "LOCK": true, "MERGE": true, "INTO": true,
	"SET": true, "RESET": true, "BEGIN": true, "COMMIT": true,
	"ROLLBACK": true, "PREPARE": true, "DEALLOCATE": true,
}

var unsafeFunctions = map[string]bool{
	"pg_sleep": true, "pg_read_file": true, "pg_read_binary_file": true,
	"pg_ls_dir": true, "pg_stat_file": true, "lo_import": true,
	"lo_export": true, "dblink": true, "dblink_exec": true,
	"dblink_connect": true, "query_to_xml": true, "current_setting": true,
	"set_config": true, "pg_terminate_backend": true, "pg_cancel_backend": true,
	"inet_server_addr": true, "inet_client_addr": true,
}

type tokenKind int

const (
	tokWord tokenKind = iota
	tokString
	tokNumber
	tokPunct
)

type sqlToken struct {
	kind  tokenKind
	raw   string
	upper string
}

// Validate parses and checks a SQL string against all security rules.
func (v *SQLValidator) Validate(rawSQL string) ValidationResult {
	trimmed := strings.TrimSpace(rawSQL)
	if trimmed == "" {
		return ValidationResult{Valid: false, Errors: []string{"SQL query cannot be empty"}}
	}

	tokens, err := tokenizeSQL(trimmed)
	if err != nil {
		return ValidationResult{Valid: false, Errors: []string{err.Error()}}
	}
	if len(tokens) == 0 {
		return ValidationResult{Valid: false, Errors: []string{"SQL query contains no executable tokens"}}
	}

	// Reject multiple statements; allow at most one trailing semicolon.
	if tokens[len(tokens)-1].raw == ";" {
		tokens = tokens[:len(tokens)-1]
	}
	for _, tok := range tokens {
		if tok.raw == ";" {
			return ValidationResult{
				Valid:  false,
				Errors: []string{"Multiple SQL statements are not allowed"},
			}
		}
	}
	if len(tokens) == 0 {
		return ValidationResult{Valid: false, Errors: []string{"SQL query cannot be empty"}}
	}

	// Top-level statement must start with SELECT or WITH.
	first := tokens[0].upper
	if first != "SELECT" && first != "WITH" {
		return ValidationResult{
			Valid:  false,
			Errors: []string{fmt.Sprintf("Only SELECT queries are permitted (found %s)", first)},
		}
	}

	var errs []string

	// Block any forbidden DML/DDL/admin keywords anywhere in the token stream.
	for _, tok := range tokens {
		if tok.kind == tokWord && forbiddenKeywords[tok.upper] {
			errs = append(errs, fmt.Sprintf("Forbidden SQL keyword: %s", tok.upper))
		}
	}

	// Block unsafe PostgreSQL functions.
	for i := 0; i < len(tokens)-1; i++ {
		if tokens[i].kind == tokWord && tokens[i+1].raw == "(" {
			fnName := strings.ToLower(tokens[i].raw)
			if unsafeFunctions[fnName] {
				errs = append(errs, fmt.Sprintf("Unsafe SQL function is not allowed: %s", fnName))
			}
		}
	}

	// Collect CTE names if query starts with WITH so we don't reject CTEs as unknown tables.
	cteNames := extractCTENames(tokens)

	// Extract referenced tables and aliases (FROM / JOIN).
	tablesUsed, aliases, tableErrs := v.extractAndValidateTables(tokens, cteNames)
	errs = append(errs, tableErrs...)

	// Validate qualified column references (table_or_alias.column).
	colErrs := v.validateQualifiedColumns(tokens, aliases, cteNames)
	errs = append(errs, colErrs...)

	if len(errs) > 0 {
		return ValidationResult{
			Valid:  false,
			Errors: dedupeStrings(errs),
		}
	}

	// Enforce or cap top-level LIMIT.
	normalized := enforceRowLimit(tokens, trimmed, v.getMaxRows())

	return ValidationResult{
		Valid:         true,
		NormalizedSQL: normalized,
		Errors:        []string{},
		TablesUsed:    tablesUsed,
	}
}

func (v *SQLValidator) extractAndValidateTables(tokens []sqlToken, cteNames map[string]bool) ([]string, map[string]string, []string) {
	var tablesUsed []string
	seenTables := make(map[string]bool)
	aliases := make(map[string]string)
	var errs []string

	allowed := v.getAllowedTables()
	for i := 0; i < len(tokens); i++ {
		if tokens[i].kind != tokWord {
			continue
		}
		kw := tokens[i].upper
		if kw != "FROM" && kw != "JOIN" {
			continue
		}

		// Handle "FROM (" (subquery) or "FROM LATERAL ("
		if i+1 >= len(tokens) {
			errs = append(errs, fmt.Sprintf("Unexpected end of query after %s", kw))
			continue
		}
		next := tokens[i+1]
		if next.raw == "(" || next.upper == "LATERAL" {
			continue
		}
		if next.kind != tokWord {
			errs = append(errs, fmt.Sprintf("Invalid table reference after %s", kw))
			continue
		}

		// Check for schema-qualified table (e.g. pg_catalog.pg_tables or public.vendors)
		tableName := strings.ToLower(unquoteIdent(next.raw))
		aliasIdx := i + 2

		if i+2 < len(tokens) && tokens[i+2].raw == "." && i+3 < len(tokens) && tokens[i+3].kind == tokWord {
			schemaName := tableName
			actualTable := strings.ToLower(unquoteIdent(tokens[i+3].raw))
			if schemaName != "public" {
				errs = append(errs, fmt.Sprintf("Access to schema '%s' is not allowed", schemaName))
				continue
			}
			tableName = actualTable
			aliasIdx = i + 4
		}

		if !cteNames[tableName] {
			if _, ok := allowed[tableName]; !ok {
				errs = append(errs, fmt.Sprintf("Table '%s' is not in the allowed schema", tableName))
				continue
			}
			if !seenTables[tableName] {
				tablesUsed = append(tablesUsed, tableName)
				seenTables[tableName] = true
			}
			aliases[tableName] = tableName
		}

		// Detect optional table alias: FROM vendors AS v | FROM vendors v
		if aliasIdx < len(tokens) {
			cand := tokens[aliasIdx]
			if cand.kind == tokWord && cand.upper == "AS" && aliasIdx+1 < len(tokens) && tokens[aliasIdx+1].kind == tokWord {
				alias := strings.ToLower(unquoteIdent(tokens[aliasIdx+1].raw))
				if !cteNames[tableName] {
					aliases[alias] = tableName
				}
			} else if cand.kind == tokWord && !isClauseKeyword(cand.upper) {
				alias := strings.ToLower(unquoteIdent(cand.raw))
				if !cteNames[tableName] {
					aliases[alias] = tableName
				}
			}
		}
	}

	return tablesUsed, aliases, errs
}

func (v *SQLValidator) validateQualifiedColumns(tokens []sqlToken, aliases map[string]string, cteNames map[string]bool) []string {
	allowed := v.getAllowedTables()
	var errs []string
	for i := 0; i+2 < len(tokens); i++ {
		if tokens[i].kind != tokWord || tokens[i+1].raw != "." || tokens[i+2].kind != tokWord {
			continue
		}
		qualifier := strings.ToLower(unquoteIdent(tokens[i].raw))
		col := strings.ToLower(unquoteIdent(tokens[i+2].raw))

		// Skip schema.table (already checked) and CTE aliases
		if qualifier == "public" || cteNames[qualifier] {
			continue
		}
		// Skip SELECT table.*
		if col == "*" {
			continue
		}

		tableName, ok := aliases[qualifier]
		if !ok {
			// If qualifier is not a known alias or table, it might be an unknown table/schema
			if _, isAllowed := allowed[qualifier]; !isAllowed {
				errs = append(errs, fmt.Sprintf("Unknown table or alias '%s' in '%s.%s'", qualifier, qualifier, col))
			}
			continue
		}

		cols := allowed[tableName]
		if !cols[col] {
			errs = append(errs, fmt.Sprintf("Column '%s' does not exist on table '%s'", col, tableName))
		}
	}
	return errs
}

func extractCTENames(tokens []sqlToken) map[string]bool {
	ctes := make(map[string]bool)
	if len(tokens) == 0 || tokens[0].upper != "WITH" {
		return ctes
	}
	depth := 0
	for i := 1; i < len(tokens); i++ {
		if tokens[i].raw == "(" {
			depth++
			continue
		}
		if tokens[i].raw == ")" {
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth == 0 && tokens[i].kind == tokWord {
			if tokens[i].upper == "SELECT" {
				break
			}
			if i+1 < len(tokens) && tokens[i+1].upper == "AS" {
				ctes[strings.ToLower(unquoteIdent(tokens[i].raw))] = true
			}
		}
	}
	return ctes
}

func enforceRowLimit(tokens []sqlToken, originalSQL string, maxRows int) string {
	clean := strings.TrimSpace(originalSQL)
	clean = strings.TrimSuffix(clean, ";")
	clean = strings.TrimSpace(clean)

	// Find top-level LIMIT (depth == 0)
	depth := 0
	limitIdx := -1
	for i := 0; i < len(tokens); i++ {
		switch tokens[i].raw {
		case "(":
			depth++
		case ")":
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && tokens[i].kind == tokWord && tokens[i].upper == "LIMIT" {
				limitIdx = i
			}
		}
	}

	if limitIdx == -1 {
		return fmt.Sprintf("%s LIMIT %d", clean, maxRows)
	}

	if limitIdx+1 < len(tokens) && tokens[limitIdx+1].kind == tokNumber {
		n, err := strconv.Atoi(tokens[limitIdx+1].raw)
		if err == nil && n > maxRows {
			// Replace the last LIMIT <n> safely
			upperClean := strings.ToUpper(clean)
			pos := strings.LastIndex(upperClean, "LIMIT")
			if pos != -1 {
				return fmt.Sprintf("%sLIMIT %d", clean[:pos], maxRows)
			}
		}
	}

	return clean
}

func tokenizeSQL(sql string) ([]sqlToken, error) {
	var tokens []sqlToken
	n := len(sql)
	i := 0

	for i < n {
		ch := sql[i]

		// Whitespace
		if unicode.IsSpace(rune(ch)) {
			i++
			continue
		}

		// Line comment --
		if ch == '-' && i+1 < n && sql[i+1] == '-' {
			i += 2
			for i < n && sql[i] != '\n' {
				i++
			}
			continue
		}

		// Block comment /* ... */
		if ch == '/' && i+1 < n && sql[i+1] == '*' {
			i += 2
			closed := false
			for i+1 < n {
				if sql[i] == '*' && sql[i+1] == '/' {
					i += 2
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated block comment in SQL")
			}
			continue
		}

		// Single-quoted string literal '...'
		if ch == '\'' {
			start := i
			i++
			closed := false
			for i < n {
				if sql[i] == '\'' {
					if i+1 < n && sql[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated string literal in SQL")
			}
			raw := sql[start:i]
			tokens = append(tokens, sqlToken{kind: tokString, raw: raw, upper: raw})
			continue
		}

		// Double-quoted identifier "..."
		if ch == '"' {
			start := i
			i++
			closed := false
			for i < n {
				if sql[i] == '"' {
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated quoted identifier in SQL")
			}
			raw := sql[start:i]
			tokens = append(tokens, sqlToken{kind: tokWord, raw: raw, upper: strings.ToUpper(unquoteIdent(raw))})
			continue
		}

		// Numbers
		if unicode.IsDigit(rune(ch)) {
			start := i
			for i < n && (unicode.IsDigit(rune(sql[i])) || sql[i] == '.') {
				i++
			}
			raw := sql[start:i]
			tokens = append(tokens, sqlToken{kind: tokNumber, raw: raw, upper: raw})
			continue
		}

		// Words / identifiers
		if unicode.IsLetter(rune(ch)) || ch == '_' {
			start := i
			for i < n && (unicode.IsLetter(rune(sql[i])) || unicode.IsDigit(rune(sql[i])) || sql[i] == '_') {
				i++
			}
			raw := sql[start:i]
			tokens = append(tokens, sqlToken{kind: tokWord, raw: raw, upper: strings.ToUpper(raw)})
			continue
		}

		// Punctuation / operators
		raw := string(ch)
		tokens = append(tokens, sqlToken{kind: tokPunct, raw: raw, upper: raw})
		i++
	}

	return tokens, nil
}

func unquoteIdent(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func isClauseKeyword(upper string) bool {
	switch upper {
	case "ON", "USING", "WHERE", "GROUP", "ORDER", "HAVING", "LIMIT",
		"OFFSET", "JOIN", "INNER", "LEFT", "RIGHT", "FULL", "CROSS",
		"OUTER", "UNION", "INTERSECT", "EXCEPT", "FETCH", "FOR":
		return true
	}
	return false
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
