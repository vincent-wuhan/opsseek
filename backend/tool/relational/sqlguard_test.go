package relational

import (
	"strings"
	"testing"
)

func TestReadQueryDialectExamples(t *testing.T) {
	for _, tc := range []struct {
		dialect SQLDialect
		query   string
	}{
		{PostgreSQL, "SELECT 1; -- report"},
		{PostgreSQL, "SELECT /* report */ 'a;b' AS message, '$100' AS amount"},
		{PostgreSQL, "SELECT $body$DELETE FROM t; /* literal */$body$"},
		{PostgreSQL, "SELECT CAST(amount AS DECIMAL(10,2)) FROM orders"},
		{PostgreSQL, "SELECT amount::numeric(10,2), now()::date FROM orders"},
		{PostgreSQL, "WITH sample(value) AS (SELECT 1) SELECT value FROM sample"},
		{PostgreSQL, "WITH a AS MATERIALIZED (SELECT 1 AS n), b AS (SELECT n FROM a) SELECT * FROM b"},
		{PostgreSQL, "WITH RECURSIVE t(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM t WHERE n<3) SELECT * FROM t"},
		{PostgreSQL, "SELECT CASE WHEN (amount>0) THEN 'yes' ELSE 'no' END FROM orders"},
		{PostgreSQL, "SELECT pg_catalog.pg_database_size('opsseek'), pg_blocking_pids(pid) FROM pg_stat_activity"},
		{PostgreSQL, "SELECT \"pg_catalog\".\"pg_database_size\"('opsseek')"},
		{PostgreSQL, "SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY latency) FROM requests"},
		{PostgreSQL, "SELECT row_number() OVER (PARTITION BY customer_id ORDER BY id) FROM orders"},
		{PostgreSQL, "SELECT DATE '2020-01-01', INTERVAL '1 day', 'x' LIKE '%x%'"},
		{PostgreSQL, "SELECT id FROM orders ORDER BY id OFFSET 0 ROWS FETCH NEXT 10 ROWS ONLY"},
		{MySQL, "SELECT GROUP_CONCAT(name), REPLACE(name, ';', '-') FROM customers"},
		{MySQL, "SELECT JSON_EXTRACT(payload, '$.data'), CAST(amount AS DECIMAL(10,2)) FROM orders;"},
		{MySQL, "SELECT 1 # ordinary comment\n"},
		{MySQL, "SHOW GLOBAL VARIABLES LIKE 'max_connections'"},
		{PostgreSQL, "SHOW statement_timeout;"},
		{Oracle, "SELECT sid, status FROM v$session"},
		{Oracle, "SELECT SYS.SYS_CONTEXT('USERENV', 'DB_NAME') FROM dual"},
		{Oracle, "SELECT NVL(x,0), TO_CHAR(SYSDATE, 'YYYY-MM-DD') FROM t FETCH NEXT 10 ROWS ONLY"},
	} {
		t.Run(string(tc.dialect)+"/"+tc.query, func(t *testing.T) {
			query, _, _, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: tc.query}, tc.dialect)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(query, ";") {
				t.Fatal("trailing delimiter not normalized")
			}
		})
	}
}

func TestReadQueryRejectsUnsafeStructures(t *testing.T) {
	for _, dialect := range []SQLDialect{PostgreSQL, MySQL, Oracle} {
		for _, query := range []string{
			"SELECT 1; DELETE FROM t", "SELECT 1;;", "SELECT 1 /* unterminated", "SELECT (1", "SELECT 1)",
			"SELECT 1 -- comment\r INTO OUTFILE '/tmp/a'", "SELECT 1; -- comment\r DELETE FROM t",
			"SELECT /*!50000 INTO OUTFILE '/tmp/a' */ 1", "SELECT /*M! INTO OUTFILE '/tmp/a' */ 1",
			"WITH x(id) AS (DELETE FROM t RETURNING id) SELECT * FROM x", "WITH x AS (SELECT 1) DELETE FROM t",
			"WITH x AS (SHOW STATUS) SELECT * FROM x", "SELECT (SHOW STATUS)",
			"WITH x AS (WITH y AS (INSERT INTO t VALUES(1) RETURNING id) SELECT * FROM y) SELECT * FROM x",
			"SELECT * FROM t FOR UPDATE", "SELECT * FROM t FOR KEY SHARE", "SELECT * INTO new_table FROM t",
			"SELECT NEXT VALUE FOR seq", "SELECT s.NEXTVAL FROM dual", "SELECT arbitrary_mutator()",
			"SELECT evil.count(*) FROM t", "SELECT public.cast(x) FROM t", "SELECT nextval('seq')",
			"SELECT pg_advisory_lock(1)", "SELECT pg_catalog.set_config('x','y',false)",
			"SELECT (SELECT arbitrary_mutator())", "SELECT CAST(x AS custom_type) FROM t",
			"SELECT CAST(x AS public.text) FROM t", "SELECT 'x\\' ; DELETE FROM t --'",
			"SELECT public.custom_type 'payload'", "SELECT custom_type 'payload'", "SELECT \"custom_type\" 'payload'",
		} {
			if _, _, _, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: query}, dialect); err == nil {
				t.Errorf("%s accepted %s", dialect, query)
			}
		}
	}
	for _, query := range []string{"SELECT x::evil.type FROM t", "SELECT \"PG_DATABASE_SIZE\"('x')", "SELECT x::public.text FROM t", "SELECT U&'\\0061'", "SELECT U&'d!0061' UESCAPE '!'", "SELECT CAST(x AS \"INT\") FROM t", "SELECT x::\"TEXT\" FROM t"} {
		if _, _, _, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: query}, PostgreSQL); err == nil {
			t.Errorf("accepted %s", query)
		}
	}
}

func TestExplainOnlySelect(t *testing.T) {
	for _, query := range []string{"SHOW statement_timeout", "/* comment */ SHOW ALL;"} {
		if _, err := NormalizeReadOnlySelect(ReadOnlyQueryInput{Query: query}, PostgreSQL); err == nil {
			t.Fatalf("EXPLAIN accepted %s", query)
		}
	}
	if _, err := NormalizeReadOnlySelect(ReadOnlyQueryInput{Query: "/* comment */ WITH t(n) AS (SELECT 1) SELECT n FROM t;"}, PostgreSQL); err != nil {
		t.Fatal(err)
	}
}

func FuzzReadOnlySQL(f *testing.F) {
	for _, q := range []string{"SELECT 1", "WITH t(n) AS (SELECT 1) SELECT n FROM t", "SELECT 'a;b'", "SELECT /* report */ 1;"} {
		f.Add(q)
	}
	f.Fuzz(func(t *testing.T, q string) {
		for _, dialect := range []SQLDialect{PostgreSQL, MySQL, Oracle} {
			_, _, _, _ = NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: q}, dialect)
		}
	})
}
