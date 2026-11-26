package connector

import (
	"context"
	"strings"
	"testing"

	"opsseek/backend/engine"
	"opsseek/backend/toolcatalog"
)

func TestHostToolDescriptionsExplainEvidenceScope(t *testing.T) {
	service := &Service{}
	definitions := map[string]bool{}
	add := engineToolAdder(func(name string, _ func(context.Context, map[string]any) (engine.ToolResult, error)) {
		definitions[name] = true
	})
	if err := service.resolveHostTools(context.Background(), engine.ContextResource{ID: "host-1"}, add); err != nil {
		t.Fatal(err)
	}
	for name, terms := range map[string][]string{
		"host_metrics":   {"整台 Linux 主机", "不是单个进程"},
		"host_processes": {"进程", "启动时间", "CPU 和内存"},
		"host_file_logs": {"普通文件", "stdout"},
	} {
		if !definitions[name] {
			t.Fatalf("missing tool definition %q", name)
		}
		definition, ok := toolcatalog.LookupObject("Host", name)
		if !ok {
			t.Fatalf("missing tool contract %q", name)
		}
		for _, term := range terms {
			if !strings.Contains(definition.ShortDescription, term) {
				t.Errorf("%s description missing %q: %s", name, term, definition.ShortDescription)
			}
		}
	}
}
