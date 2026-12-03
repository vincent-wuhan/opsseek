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
		for _, key := range []string{"display", "version", "objects", "tags"} {
			if strings.TrimSpace(pkg.Document.FrontMatter.Metadata[key]) == "" {
				t.Errorf("%s must provide routing metadata %s", pkg.Document.FrontMatter.Name, key)
			}
		}
		if pkg.Document.FrontMatter.License != "MIT" {
			t.Errorf("%s must use the MIT license", pkg.Document.FrontMatter.Name)
		}
		for _, key := range []string{"compatibility", "allowed-tools"} {
			if _, exists := pkg.Document.FrontMatter.Fields[key]; !exists {
				t.Errorf("%s must include %s", pkg.Document.FrontMatter.Name, key)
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
		"alertmanager-builtin", "application-builtin", "artifact-builtin", "docker-builtin", "elasticsearch-builtin", "host-builtin", "jaeger-builtin", "kafka-builtin", "knowledgebase-builtin", "kubernetes-builtin", "loki-builtin", "mcp-builtin", "minio-builtin", "mongodb-builtin", "mysql-builtin", "nacos-builtin", "nats-builtin", "nginx-builtin", "oceanbase-builtin", "oracle-builtin", "postgresql-builtin", "prometheus-builtin", "rabbitmq-builtin", "redis-builtin", "repository-builtin", "skywalking-builtin", "tempo-builtin", "tong-http-server-builtin", "tongrds-builtin",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("built-in skills mismatch\n got: %v\nwant: %v", got, want)
	}
}
