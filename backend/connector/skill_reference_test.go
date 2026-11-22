package connector

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

// Run OPSK_UPDATE_SKILL_REFERENCES=1 go test ./connector -run TestBuiltinSkillToolReferences
// after an intentional tool contract change; review the generated Markdown diff.
func TestBuiltinSkillToolReferences(t *testing.T) {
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
			definitions := map[string]string{}
			add := func(name, description string, schema json.RawMessage, _ func(context.Context, map[string]any) (engine.ToolResult, error)) {
				if _, ok := definitions[name]; ok {
					t.Fatalf("duplicate tool %s", name)
				}
				raw := engine.DescribeToolParameters(kind, schema)
				var parsed map[string]any
				if err := json.Unmarshal(raw, &parsed); err != nil {
					t.Fatal(err)
				}
				pretty, err := json.MarshalIndent(parsed, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				definitions[name] = "## " + name + "\n\n" + description + "\n\n```json\n" + string(pretty) + "\n```\n"
			}
			if err := resolve(context.Background(), item, add); err != nil {
				t.Fatal(err)
			}
			if len(definitions) == 0 {
				t.Fatal("empty native tool reference")
			}
			names := make([]string, 0, len(definitions))
			for name := range definitions {
				names = append(names, name)
			}
			slices.Sort(names)
			var out strings.Builder
			fmt.Fprintf(&out, "# %s 工具参数参考\n\n由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。\n连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。\n结果含义、能力差异及调查步骤见上级 SKILL.md。\n\n", kind)
			for index, name := range names {
				if index > 0 {
					out.WriteString("\n")
				}
				out.WriteString(definitions[name])
			}
			filename := filepath.Join("..", "skill", "builtin", "packages", strings.ToLower(kind)+"-diagnosis", "references", "tools.md")
			if os.Getenv("OPSK_UPDATE_SKILL_REFERENCES") == "1" {
				if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filename, []byte(out.String()), 0644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != out.String() {
				t.Fatal("tool reference drift; regenerate and review the documented contract")
			}
		})
	}
}
