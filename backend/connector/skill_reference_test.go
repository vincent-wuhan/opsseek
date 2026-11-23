package connector

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"opsseek/backend/engine"
	"opsseek/backend/resource"
)

// Synthetic credentials only register closures; no tool or network call is executed.
type skillReferenceReader struct{}

func (skillReferenceReader) Get(context.Context, string) (resource.Resource, error) {
	return resource.Resource{}, fmt.Errorf("reference generation must not read resources")
}
func (skillReferenceReader) RevealSecret(context.Context, string) ([]byte, error) {
	return []byte(`{"username":"fixture","password":"fixture"}`), nil
}

// TestBuiltinSkillToolGuidance keeps each single-file built-in skill aligned
// with its native Direct registration without duplicating runtime schemas.
func TestBuiltinSkillToolGuidance(t *testing.T) {
	s := &Service{resources: skillReferenceReader{}}
	type addTool = func(string, string, json.RawMessage, func(context.Context, map[string]any) (engine.ToolResult, error))
	type resolver = func(context.Context, engine.ContextResource, addTool) error
	resolvers := map[string]resolver{
		"Host": s.resolveHostTools, "Docker": s.resolveDockerTools,
		"Kubernetes": s.resolveKubernetesTools, "PostgreSQL": s.resolvePostgreSQLTools,
		"MySQL": s.resolveMySQLTools, "Oracle": s.resolveOracleTools,
		"OceanBase": s.resolveOceanBaseTools, "MongoDB": s.resolveMongoDBTools,
		"Redis": s.resolveRedisTools, "Nacos": s.resolveNacosTools,
		"Kafka": s.resolveKafkaTools, "RabbitMQ": s.resolveRabbitMQTools,
		"Elasticsearch": s.resolveElasticsearchTools, "MinIO": s.resolveMinIOTools,
		"Repository": func(ctx context.Context, item engine.ContextResource, add addTool) error {
			return s.resolveRepositoryTools(ctx, item, add, func(close func() error) {
				t.Cleanup(func() {
					if err := close(); err != nil {
						t.Error(err)
					}
				})
			})
		},
		"Prometheus": func(_ context.Context, _ engine.ContextResource, add addTool) error {
			add("connector.query_metrics", "Query bounded Prometheus metrics.", metricsSchema, nil)
			add("connector.get_alerts", "Read active Prometheus alerts.", alertsSchema, nil)
			return nil
		},
		"Loki": func(_ context.Context, _ engine.ContextResource, add addTool) error {
			add("connector.query_logs", "Query bounded logs.", logsSchema, nil)
			return nil
		},
	}
	for kind, resolve := range resolvers {
		t.Run(kind, func(t *testing.T) {
			item := engine.ContextResource{ID: "reference-only", Kind: kind, Subtype: "Direct", Config: map[string]any{
				"url": "http://127.0.0.1:1", "host": "127.0.0.1", "database": "fixture", "service_name": "fixture",
			}}
			if kind == "Repository" {
				item.Subtype = "Git"
				item.Config["url"] = "https://example.invalid/fixture.git"
			}
			definitions := map[string]struct{}{}
			add := func(name, description string, schema json.RawMessage, _ func(context.Context, map[string]any) (engine.ToolResult, error)) {
				if _, ok := definitions[name]; ok {
					t.Fatalf("duplicate tool %s", name)
				}
				definitions[name] = struct{}{}
			}
			if err := resolve(context.Background(), item, add); err != nil {
				t.Fatal(err)
			}
			if len(definitions) == 0 {
				t.Fatal("empty native tool reference")
			}
			filename := filepath.Join("..", "skill", "builtin", "packages", strings.ToLower(kind)+"-diagnosis", "SKILL.md")
			got, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			for name := range definitions {
				if !strings.Contains(string(got), "`"+name+"`") {
					t.Errorf("%s does not document native tool %s", kind, name)
				}
			}
		})
	}
}
