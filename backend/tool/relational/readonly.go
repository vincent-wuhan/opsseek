package relational

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

const (
	defaultQueryRows  = 100
	maximumQueryRows  = 500
	defaultQueryBytes = 64 * 1024
	maximumQueryBytes = 256 * 1024
)

// ReadOnlyQueryInput describes one bounded SQL statement supplied by the
// caller. Credentials, database selection and transaction settings remain
// adapter-owned.
type ReadOnlyQueryInput struct {
	Query    string `json:"query"`
	MaxRows  int    `json:"max_rows,omitempty"`
	MaxBytes int    `json:"max_bytes,omitempty"`
}

// ReadOnlyQueryOutput is shared by relational database tools so model-facing
// callers receive the same tabular response from every supported engine.
type ReadOnlyQueryOutput struct {
	Columns   []string `json:"columns"`
	Rows      [][]any  `json:"rows"`
	Truncated bool     `json:"truncated"`
}

// NormalizeReadOnlyQuery validates one bounded read-only query for the resource dialect.
func NormalizeReadOnlyQuery(input ReadOnlyQueryInput, dialect SQLDialect) (string, int, int, error) {
	query := strings.TrimSpace(input.Query)
	if query == "" {
		return "", 0, 0, errors.New("query is required")
	}
	if len(query) > 10000 {
		return "", 0, 0, errors.New("query must not exceed 10000 bytes")
	}
	query, err := guardReadQuery(query, dialect)
	if err != nil {
		return "", 0, 0, err
	}
	return query, bounded(input.MaxRows, defaultQueryRows, maximumQueryRows), bounded(input.MaxBytes, defaultQueryBytes, maximumQueryBytes), nil
}

// EXPLAIN accepts query expressions, not the metadata-only SHOW forms.
func NormalizeReadOnlySelect(input ReadOnlyQueryInput, dialect SQLDialect) (string, error) {
	query, _, _, err := NormalizeReadOnlyQuery(input, dialect)
	if err != nil {
		return "", err
	}
	parts, _, err := lexSQL(query, dialect)
	if err != nil {
		return "", err
	}
	if parts[0].word("SHOW") {
		return "", errors.New("EXPLAIN requires SELECT or read-only WITH")
	}
	return query, nil
}

func bounded(value, fallback, maximum int) int {
	if value <= 0 {
		return fallback
	}
	if value > maximum {
		return maximum
	}
	return value
}

// Oracle drivers reject TxOptions.ReadOnly; establish the same protection in
// the database before allowing caller SQL. Failure must never fall back to writes.
func BeginReadOnlyTx(ctx context.Context, db *sql.DB, dialect SQLDialect) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: dialect != Oracle})
	if err != nil {
		return nil, err
	}
	if dialect == Oracle {
		if _, err := tx.ExecContext(ctx, "SET TRANSACTION READ ONLY"); err != nil {
			_ = tx.Rollback()
			return nil, fmt.Errorf("establish read-only transaction: %w", err)
		}
	}
	return tx, nil
}

// CollectQueryRows converts database/sql rows into a bounded JSON-safe table.
func CollectQueryRows(rows *sql.Rows, maxRows, maxBytes int) (ReadOnlyQueryOutput, error) {
	columns, err := rows.Columns()
	if err != nil {
		return ReadOnlyQueryOutput{}, err
	}
	out := ReadOnlyQueryOutput{Columns: columns, Rows: make([][]any, 0, maxRows)}
	usedBytes := 0
	for rows.Next() {
		if len(out.Rows) >= maxRows {
			out.Truncated = true
			break
		}
		values := make([]any, len(columns))
		targets := make([]any, len(values))
		for index := range values {
			targets[index] = &values[index]
		}
		if err := rows.Scan(targets...); err != nil {
			return out, err
		}
		for index, value := range values {
			values[index] = normalizeQueryValue(value)
		}
		size, err := json.Marshal(values)
		if err != nil {
			return out, err
		}
		if usedBytes+len(size) > maxBytes {
			out.Truncated = true
			break
		}
		usedBytes += len(size)
		out.Rows = append(out.Rows, values)
	}
	return out, rows.Err()
}

// CollectPGXRows is the PostgreSQL equivalent of CollectQueryRows.
func CollectPGXRows(rows pgx.Rows, maxRows, maxBytes int) (ReadOnlyQueryOutput, error) {
	fields := rows.FieldDescriptions()
	columns := make([]string, len(fields))
	for index, field := range fields {
		columns[index] = field.Name
	}
	out := ReadOnlyQueryOutput{Columns: columns, Rows: make([][]any, 0, maxRows)}
	usedBytes := 0
	for rows.Next() {
		if len(out.Rows) >= maxRows {
			out.Truncated = true
			break
		}
		values, err := rows.Values()
		if err != nil {
			return out, err
		}
		for index, value := range values {
			values[index] = normalizeQueryValue(value)
		}
		size, err := json.Marshal(values)
		if err != nil {
			return out, err
		}
		if usedBytes+len(size) > maxBytes {
			out.Truncated = true
			break
		}
		usedBytes += len(size)
		out.Rows = append(out.Rows, values)
	}
	return out, rows.Err()
}

func normalizeQueryValue(value any) any {
	if bytes, ok := value.([]byte); ok {
		return string(bytes)
	}
	return value
}
