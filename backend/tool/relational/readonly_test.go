package relational

import "testing"

func TestNormalizeReadOnlyQueryRejectsWritesAndAllowsBoundedSelect(t *testing.T) {
	for _, query := range []string{
		"UPDATE orders SET state='done'",
		"SELECT 1; SELECT 2",
		"SELECT * FROM orders FOR UPDATE",
		"WITH changed AS (DELETE FROM orders RETURNING id) SELECT * FROM changed",
		"SELECT * INTO report FROM orders",
	} {
		if _, _, _, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: query}, PostgreSQL); err == nil {
			t.Fatalf("unsafe query unexpectedly accepted: %s", query)
		}
	}
	query, rows, bytes, err := NormalizeReadOnlyQuery(ReadOnlyQueryInput{Query: "SELECT 'delete' AS note", MaxRows: 600, MaxBytes: 999999}, PostgreSQL)
	if err != nil || query == "" || rows != maximumQueryRows || bytes != maximumQueryBytes {
		t.Fatalf("normalized query = %q, rows=%d, bytes=%d, err=%v", query, rows, bytes, err)
	}
}
