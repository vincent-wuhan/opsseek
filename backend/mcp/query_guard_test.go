package mcp

import "testing"

func TestAgentQueriesAreValidatedBeforeRemoteCall(t *testing.T) {
	for _, kind := range []string{"PostgreSQL", "MySQL", "Oracle", "OceanBase"} {
		if err := validateAgentQuery(kind, "database_query", map[string]any{"query": "WITH changed AS (DELETE FROM orders RETURNING id) SELECT * FROM changed"}); err == nil {
			t.Errorf("%s accepted write", kind)
		}
		if err := validateAgentQuery(kind, "database_query", map[string]any{"query": "SELECT count(*) FROM orders"}); err != nil {
			t.Errorf("%s rejected read: %v", kind, err)
		}
	}
	for _, kind := range []string{"Redis", "TongRDS"} {
		if err := validateAgentQuery(kind, "redis_query", map[string]any{"command": "FLUSHALL"}); err == nil {
			t.Errorf("%s accepted write", kind)
		}
	}
	if err := validateAgentQuery("MongoDB", "mongodb_query", map[string]any{"filter": map[string]any{"$where": "malicious()"}}); err == nil {
		t.Fatal("MongoDB script accepted")
	}
	if err := validateAgentQuery("Elasticsearch", "elasticsearch_query", map[string]any{"sort": []any{map[string]any{"_script": map[string]any{"script": "x"}}}}); err == nil {
		t.Fatal("Elasticsearch script accepted")
	}
}

func TestAgentQueryUsesDialectAndNormalizesDelimiter(t *testing.T) {
	args := map[string]any{"query": "SELECT sid FROM v$session;", "mode": "oracle"}
	if err := validateAgentQuery("OceanBase", "oceanbase_query", args); err != nil || args["query"] != "SELECT sid FROM v$session" {
		t.Fatalf("Oracle mode: %v %v", args, err)
	}
	if err := validateAgentQuery("OceanBase", "oceanbase_query", map[string]any{"query": "SHOW VARIABLES", "mode": "oracle"}); err == nil {
		t.Fatal("Oracle mode accepted MySQL SHOW")
	}
	if err := validateAgentQuery("PostgreSQL", "postgresql_explain", map[string]any{"query": "/* metadata */ SHOW ALL;"}); err == nil {
		t.Fatal("EXPLAIN accepted SHOW")
	}
}
