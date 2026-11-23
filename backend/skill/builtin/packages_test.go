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
		for _, heading := range []string{"适用范围", "调查路径", "工具协同", "证据边界", "巡检要点", "报告口径"} {
			if !strings.Contains(pkg.Document.Body, "\n## "+heading+"\n") {
				t.Errorf("%s must document %s", pkg.Document.FrontMatter.Name, heading)
			}
		}
		got = append(got, pkg.Document.FrontMatter.Name)
	}
	slices.Sort(got)
	want := []string{
		"alertmanager-diagnosis", "application-diagnosis", "artifact-diagnosis", "docker-diagnosis", "elasticsearch-diagnosis", "host-diagnosis", "jaeger-diagnosis", "kafka-diagnosis", "knowledgebase-diagnosis", "kubernetes-diagnosis", "loki-diagnosis", "mcpserver-diagnosis", "minio-diagnosis", "mongodb-diagnosis", "mysql-diagnosis", "nacos-diagnosis", "nginx-diagnosis", "oceanbase-diagnosis", "oracle-diagnosis", "postgresql-diagnosis", "prometheus-diagnosis", "rabbitmq-diagnosis", "redis-diagnosis", "repository-diagnosis", "skywalking-diagnosis", "tempo-diagnosis", "tong-http-server-diagnosis", "tongrds-diagnosis",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("built-in skills mismatch\n got: %v\nwant: %v", got, want)
	}
}
