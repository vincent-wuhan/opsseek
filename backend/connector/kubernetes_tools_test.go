package connector

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"opsseek/backend/engine"
	kclient "opsseek/backend/mcpserver/kubernetes/client"
	ktool "opsseek/backend/tool/kubernetes"
	"opsseek/backend/toolcatalog"
)

func TestKubernetesDirectToolsMatchMCPToolCatalog(t *testing.T) {
	direct := map[string]bool{}
	schemas := map[string]map[string]any{}
	err := (&Service{}).resolveKubernetesTools(context.Background(), engine.ContextResource{}, engineToolAdder(func(name string, _ func(context.Context, map[string]any) (engine.ToolResult, error)) {
		direct[name] = true
		contract, ok := toolcatalog.LookupObject("Kubernetes", name)
		if !ok {
			t.Fatalf("tool %s has no canonical contract", name)
		}
		var schema map[string]any
		if err := json.Unmarshal(contract.InputSchema, &schema); err != nil {
			t.Fatalf("decode %s schema: %v", name, err)
		}
		schemas[name] = schema
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range ktool.AvailableTools() {
		contract, ok := toolcatalog.LookupObject("Kubernetes", tool.Name)
		if !ok || !strings.HasPrefix(tool.Description, contract.ShortDescription) {
			t.Errorf("tool %q direct description=%q MCP description=%q", tool.Name, contract.ShortDescription, tool.Description)
		}
		delete(direct, tool.Name)
		properties := schemas[tool.Name]["properties"].(map[string]any)
		if _, ok := properties["context"]; !ok {
			t.Errorf("tool %q does not expose context", tool.Name)
		}
	}
	for name := range direct {
		t.Errorf("Kubernetes tool missing from MCP catalog %q", name)
	}
	getProperties := schemas["kubernetes_resource_get"]["properties"].(map[string]any)
	if _, ok := getProperties["name"]; ok {
		t.Fatal("Kubernetes resource lookup should not expose the ambiguous name parameter")
	}
	objectName, ok := getProperties["object_name"].(map[string]any)
	if !ok || objectName["description"] == "" {
		t.Fatalf("Kubernetes resource lookup needs a described object_name parameter: %#v", getProperties)
	}
}

func TestKubernetesToolContextOverridesResourceDefault(t *testing.T) {
	base := kclient.ConnectionInput{Context: "resource-default"}
	if got := kubernetesToolConnection(base, map[string]any{"context": " alternate "}); got.Context != "alternate" {
		t.Fatalf("explicit context = %q, want alternate", got.Context)
	}
	if got := kubernetesToolConnection(base, map[string]any{}); got.Context != "resource-default" {
		t.Fatalf("default context = %q, want resource-default", got.Context)
	}
	if got := kubernetesToolConnection(base, map[string]any{"context": "  "}); got.Context != "resource-default" {
		t.Fatalf("blank context = %q, want resource-default", got.Context)
	}
}
