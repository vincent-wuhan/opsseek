package builtin

import (
	"slices"
	"testing"

	"opsseek/backend/skill"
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
		got = append(got, pkg.Document.FrontMatter.Name)
	}
	slices.Sort(got)
	want := []string{
		"alertmanager-diagnosis", "application-diagnosis", "artifact-diagnosis", "docker-diagnosis", "elasticsearch-diagnosis", "host-diagnosis", "jaeger-diagnosis", "kafka-diagnosis", "knowledgebase-diagnosis", "kubernetes-diagnosis", "loki-diagnosis", "mcpserver-diagnosis", "minio-diagnosis", "mongodb-diagnosis", "mysql-diagnosis", "nacos-diagnosis", "nginx-diagnosis", "oceanbase-diagnosis", "oracle-diagnosis", "postgresql-diagnosis", "prometheus-diagnosis", "rabbitmq-diagnosis", "redis-diagnosis", "repository-diagnosis", "skywalking-diagnosis", "tempo-diagnosis", "tong-http-server-diagnosis", "tongrds-diagnosis",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("built-in skills mismatch\n got: %v\nwant: %v", got, want)
	}
	for _, pkg := range packages {
		switch pkg.Document.FrontMatter.Name {
		case "application-diagnosis", "mcpserver-diagnosis", "artifact-diagnosis", "knowledgebase-diagnosis", "tongrds-diagnosis", "nginx-diagnosis", "tong-http-server-diagnosis", "tempo-diagnosis", "jaeger-diagnosis", "skywalking-diagnosis", "alertmanager-diagnosis":
			continue
		}
		if !slices.ContainsFunc(pkg.Files, func(file skill.PackageFile) bool { return file.Path == "references/tools.md" }) {
			t.Errorf("%s is missing generated tool reference", pkg.Document.FrontMatter.Name)
		}
	}
}
