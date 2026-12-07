package migrations

import (
	"strings"
	"testing"
)

func TestLoadOrdersEmbeddedMigrations(t *testing.T) {
	items, err := load()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("load() returned %d migrations, want baseline and instance listener migration", len(items))
	}
	if items[0].version != 1 || items[0].name != "initial" {
		t.Fatalf("loaded migrations = %#v, want initial baseline", items)
	}
	for _, item := range items {
		if item.sql == "" || item.checksum == "" {
			t.Fatalf("migration is missing SQL or checksum: %#v", item)
		}
		if item.checksum != migrationChecksum([]byte(item.sql)) {
			t.Fatalf("migration checksum does not match SQL: %#v", item)
		}
	}
	for index := 1; index < len(items); index++ {
		if items[index-1].version >= items[index].version {
			t.Fatalf("migrations are not ordered: %#v", items)
		}
	}
}

func TestInitialSkillCatalogUsesStandardSkillName(t *testing.T) {
	items, err := load()
	if err != nil {
		t.Fatal(err)
	}
	sql := items[0].sql
	for _, expected := range []string{
		"CREATE UNIQUE INDEX skills_name_unique",
		"ON skills USING btree (lower(name))",
	} {
		if !strings.Contains(sql, expected) {
			t.Errorf("initial skill catalog missing %q", expected)
		}
	}
	start := strings.Index(sql, "CREATE TABLE skills (")
	if start < 0 {
		t.Fatal("skills table definition is missing")
	}
	end := strings.Index(sql[start:], "\n);\n\nCREATE TABLE teams")
	if end < 0 {
		t.Fatal("skills table definition is incomplete")
	}
	if strings.Contains(sql[start:start+end], "identifier") {
		t.Error("skills table still defines obsolete identifier")
	}
}

func TestMongoDBResourceSchema(t *testing.T) {
	items, err := load()
	if err != nil {
		t.Fatal(err)
	}
	sql := items[0].sql
	mongoIndex := strings.Index(sql, "'MongoDB'")
	if mongoIndex < 0 {
		t.Fatal("MongoDB schema missing")
	}
	start := strings.LastIndex(sql[:mongoIndex], "INSERT INTO resource_schemas")
	if start < 0 {
		t.Fatal("MongoDB schema missing")
	}
	end := strings.Index(sql[start:], "\n")
	if end < 0 {
		t.Fatal("MongoDB schema missing")
	}
	mongo := sql[start : start+end]
	for _, expected := range []string{"\"port\": {\"type\": \"integer\", \"title\": \"端口\", \"default\": 27017", "\"username\": {\"type\": \"string\", \"title\": \"用户名\", \"sensitive\": true}", "\"password\": {\"type\": \"string\", \"title\": \"密码\", \"sensitive\": true}", "MongoDB 文档数据库资源，支持 Direct 和 Agent 只读诊断工具。"} {
		if !strings.Contains(mongo, expected) {
			t.Errorf("MongoDB schema missing %q", expected)
		}
	}
	if strings.Contains(mongo, "\"required\"") {
		t.Error("MongoDB schema still requires host")
	}
}

func TestEndpointResourceSchemasAllowTimeoutSeconds(t *testing.T) {
	items, err := load()
	if err != nil {
		t.Fatal(err)
	}
	sql := items[0].sql
	for _, kind := range []string{
		"Kubernetes", "Nacos", "Prometheus", "Loki", "Tempo", "Jaeger", "Skywalking", "Alertmanager",
		"PostgreSQL", "Oracle", "RabbitMQ", "NATS", "MinIO", "MySQL", "Redis", "Kafka", "RocketMQ",
	} {
		var schema string
		for _, line := range strings.Split(sql, "\n") {
			if strings.Contains(line, "INSERT INTO resource_schemas") && strings.Contains(line, "'"+kind+"', 1,") {
				schema = line
				break
			}
		}
		if schema == "" {
			t.Errorf("%s schema missing", kind)
			continue
		}
		if !strings.Contains(schema, "\"timeout_seconds\"") {
			t.Errorf("%s schema does not allow timeout_seconds", kind)
		}
	}
}

func TestBaselineDefinesLatestColumnsWithoutIncrementalChanges(t *testing.T) {
	items, err := load()
	if err != nil {
		t.Fatal(err)
	}
	sql := items[0].sql
	for _, forbidden := range []string{"ADD COLUMN", "DROP COLUMN", "Consolidated from", "UPDATE resource_schemas", "UPDATE resources", "UPDATE diagnosis_sessions"} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("baseline contains historical change %q", forbidden)
		}
	}
	for _, expected := range []string{"CREATE TABLE project_topology_annotations", "CREATE TABLE project_topology_positions", "CREATE TABLE project_topology_edges", "scope_shared boolean", "collaboration smallint", "lease_owner text", "listening_address text", "listening_address_pending boolean", "\"default\": 2883", "'Elasticsearch'", "Elasticsearch 文档数据库资源，支持集群、索引和分片诊断。", "'MongoDB'"} {
		if !strings.Contains(sql, expected) {
			t.Errorf("baseline missing final definition %q", expected)
		}
	}
}

func TestLoadPriorActiveMigrations(t *testing.T) {
	items, err := loadPriorActive()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 {
		t.Fatalf("loadPriorActive() returned %d migrations, want 5", len(items))
	}
	for index, item := range items {
		if item.version != int64(index+1) || item.sql == "" || item.checksum == "" {
			t.Fatalf("unexpected archived migration: %#v", item)
		}
	}
	if items[0].name != "initial" || items[4].name != "mongodb_agent_toolkit" {
		t.Fatalf("unexpected archived migration names: %#v", items)
	}
}

func TestResourceTypeLabelsMigrationCoversRequestedKinds(t *testing.T) {
	items, err := loadLegacy()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	for _, item := range items {
		if item.version == 91 {
			for _, expected := range []string{"'Artifact' THEN '制品仓库'", "'Repository' THEN '代码仓库'", "'Nacos' THEN '注册中心和配置中心'", "'TongHttpServer' THEN '前端代理'", "'Kafka' THEN '消息队列'", "'Elasticsearch' THEN '文档检索'", "'MinIO' THEN '对象存储'", "'MCP' THEN '工具接入'", "'Monitor' THEN '可观察性'"} {
				if !strings.Contains(item.sql, expected) {
					t.Errorf("migration 91 does not contain %q", expected)
				}
			}
			return
		}
	}
	t.Fatal("migration 91 was not loaded")
}

func TestObservabilityModesMigrationAddsSkywalkingAndNormalizesLegacyModes(t *testing.T) {
	items, err := loadLegacy()
	if err != nil {
		t.Fatalf("load() error = %v", err)
	}
	for _, item := range items {
		if item.version == 95 {
			for _, expected := range []string{"'Skywalking'", "'Prometheus'", "'Alertmanager'", "SET subtype = 'Direct'"} {
				if !strings.Contains(item.sql, expected) {
					t.Errorf("migration 95 does not contain %q", expected)
				}
			}
			return
		}
	}
	t.Fatal("migration 95 was not loaded")
}
