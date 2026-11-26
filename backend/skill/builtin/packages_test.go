package builtin

import (
	"slices"
	"strings"
	"testing"
)

func TestPackagesCoverApplicationAndEveryResourceKind(t *testing.T) {
	packages, err := Packages()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(packages))
	for _, pkg := range packages {
		if pkg.HasErrors() || pkg.Document.Body == "" {
			t.Fatalf("invalid built-in package %s: %#v", pkg.Root, pkg.Issues)
		}
		if len(pkg.Files) != 1 || pkg.Files[0].Path != "SKILL.md" {
			t.Errorf("%s must contain only SKILL.md, got %#v", pkg.Document.FrontMatter.Name, pkg.Files)
		}
		for _, key := range []string{"applicable-objects", "usage-tags"} {
			if strings.TrimSpace(pkg.Document.FrontMatter.Metadata[key]) == "" {
				t.Errorf("%s must provide routing metadata %s", pkg.Document.FrontMatter.Name, key)
			}
		}
		for _, heading := range []string{"适用范围", "调查路径", "工具协同", "证据边界", "巡检要点", "报告口径"} {
			if !strings.Contains(pkg.Document.Body, "\n## "+heading+"\n") {
				t.Errorf("%s must document %s", pkg.Document.FrontMatter.Name, heading)
			}
		}
		got = append(got, pkg.Document.FrontMatter.Name)
	}
	slices.Sort(got)
	want := []string{
		"alertmanager-operations", "application-operations", "artifact-operations", "docker-operations", "elasticsearch-operations", "host-operations", "jaeger-operations", "kafka-operations", "knowledgebase-operations", "kubernetes-operations", "loki-operations", "mcp-operations", "minio-operations", "mongodb-operations", "mysql-operations", "nacos-operations", "nats-operations", "nginx-operations", "oceanbase-operations", "oracle-operations", "postgresql-operations", "prometheus-operations", "rabbitmq-operations", "redis-operations", "repository-operations", "skywalking-operations", "tempo-operations", "tong-http-server-operations", "tongrds-operations",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("built-in skills mismatch\n got: %v\nwant: %v", got, want)
	}
}
