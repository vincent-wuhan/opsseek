//go:build integration

package postgresql

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// These queries read constants and server settings only, never application data.
func TestReadOnlyQueryDialectIntegration(t *testing.T) {
	dsn := os.Getenv("OPSK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("OPSK_TEST_DATABASE_URL is required")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	input := ConnectionInput{Host: config.Host, Port: int(config.Port), Username: config.User, Password: config.Password, Database: config.Database, TimeoutSeconds: 5}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, query := range []string{
		"SHOW transaction_read_only; -- verify database protection",
		"WITH RECURSIVE t(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM t WHERE n<3) SELECT sum(n)::numeric(10,2) FROM t;",
		"SELECT row_number() OVER (ORDER BY n) FROM (SELECT 1 AS n UNION ALL SELECT 2) AS t",
		"SELECT /* report */ $txt$delete; $100$txt$ AS note, pg_catalog.pg_backend_pid()",
		"SELECT CAST(1 AS INTEGER) OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY",
	} {
		out, err := Query(ctx, input, ReadOnlyQueryInput{Query: query})
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		if len(out.Rows) == 0 {
			t.Fatalf("no rows: %s", query)
		}
		if out.Columns[0] == "transaction_read_only" && fmt.Sprint(out.Rows[0][0]) != "on" {
			t.Fatal("query transaction is not read-only")
		}
	}
	out, err := Query(ctx, input, ReadOnlyQueryInput{Query: "SELECT 1 UNION ALL SELECT 2", MaxRows: 1})
	if err != nil || !out.Truncated || len(out.Rows) != 1 {
		t.Fatalf("row limit: %+v %v", out, err)
	}
}
