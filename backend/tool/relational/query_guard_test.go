package relational

import "testing"

func TestQueryRejectsSideEffectsBeforeConnecting(t *testing.T) {
	for _, query := range []string{"SELECT pg_terminate_backend(1)", "SELECT pg_catalog.set_config('a','b',false)", "SELECT \"set_config\"('a','b',false)", "SELECT nextval('seq')", "SELECT custom_mutator()", "SELECT x.NEXTVAL FROM dual", "SELECT 'unterminated", "SELECT 1 INTO OUTFILE '/tmp/a'"} {
		if _, _, _, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: query}, PostgreSQL); err == nil {
			t.Errorf("accepted %s", query)
		}
	}
	for _, query := range []string{"SELECT count(*), max(value) FROM metrics", "WITH sample AS (SELECT 1 AS value) SELECT sum(value) FROM sample", "SELECT 'CREATE TABLE x' AS explanation"} {
		if _, _, _, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: query}, PostgreSQL); err != nil {
			t.Errorf("rejected %s: %v", query, err)
		}
	}
}
