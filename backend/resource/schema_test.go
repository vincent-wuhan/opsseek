package resource

import (
	"strings"
	"testing"
)

func TestValidateConfigRequiredAndPropertyTypes(t *testing.T) {
	schema := Schema{Kind: "Test", Schema: map[string]any{
		"type":                 "object",
		"required":             []any{"endpoint"},
		"additionalProperties": false,
		"properties": map[string]any{
			"endpoint": map[string]any{"type": "string"},
			"secure":   map[string]any{"type": "boolean"},
		},
	}}
	if err := validateConfig(map[string]any{"endpoint": "https://example.test", "secure": true}, schema); err != nil {
		t.Fatalf("validateConfig(valid) error = %v", err)
	}
	if err := validateConfig(map[string]any{}, schema); err == nil {
		t.Fatal("validateConfig(missing required) error = nil")
	}
	if err := validateConfig(map[string]any{"endpoint": 3}, schema); err == nil {
		t.Fatal("validateConfig(wrong type) error = nil")
	}
	if err := validateConfig(map[string]any{"endpoint": "ok", "unknown": true}, schema); err == nil {
		t.Fatal("validateConfig(unknown property) error = nil")
	}
}

func TestValidateConfigAllowsRegisteredPermissiveSchema(t *testing.T) {
	schema := Schema{Kind: "Redis", Schema: map[string]any{"type": "object", "additionalProperties": true}}
	if err := validateConfig(map[string]any{"address": "redis:6379", "database": 0}, schema); err != nil {
		t.Fatalf("validateConfig(permissive) error = %v", err)
	}
}

func TestValidateConfigEnforcesNestedSchemaConstraints(t *testing.T) {
	schema := Schema{Kind: "Nested", Schema: map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object", "additionalProperties": false,
		"required": []any{"models"},
		"properties": map[string]any{
			"models": map[string]any{
				"type": "array", "minItems": 1,
				"items": map[string]any{
					"type": "object", "additionalProperties": false,
					"required":   []any{"name"},
					"properties": map[string]any{"name": map[string]any{"type": "string", "minLength": 1}},
				},
			},
		},
	}}
	if err := validateConfig(map[string]any{"models": []any{map[string]any{"name": "gpt"}}}, schema); err != nil {
		t.Fatalf("validateConfig(valid nested) error = %v", err)
	}
	if err := validateConfig(map[string]any{"models": []any{map[string]any{}}}, schema); err == nil {
		t.Fatal("validateConfig(missing nested required) error = nil")
	}
	if err := validateConfig(map[string]any{"models": []any{}}, schema); err == nil {
		t.Fatal("validateConfig(nested minItems) error = nil")
	}
}

func TestValidateConfigErrorDoesNotExposeLocalSchemaPath(t *testing.T) {
	schema := Schema{Kind: "Kubernetes", Schema: map[string]any{
		"type": "object", "properties": map[string]any{"skip_tls_verify": map[string]any{"type": "boolean"}},
		"additionalProperties": false,
	}}
	err := validateConfig(map[string]any{"skip_tls_verify": "yes"}, schema)
	if err == nil {
		t.Fatal("validateConfig() error = nil")
	}
	if got := err.Error(); strings.Contains(got, "file://") || !strings.Contains(got, "skip_tls_verify") {
		t.Fatalf("validateConfig() error = %q, want complete portable validation detail", got)
	}
}

func TestResourceSubtypeDirectAgentKinds(t *testing.T) {
	for _, kind := range []string{"Kafka", "RocketMQ"} {
		if got := normalizeResourceSubtype(kind, ""); got != "Direct" {
			t.Fatalf("normalizeResourceSubtype(%s, empty) = %q, want Direct", kind, got)
		}
	}
	for _, subtype := range []string{"Direct", "Agent"} {
		if err := validateResourceSubtype("Host", subtype); err != nil {
			t.Fatalf("validateResourceSubtype(Host, %q) error = %v", subtype, err)
		}
		for _, kind := range []string{"Prometheus", "Loki", "Tempo", "Jaeger", "Skywalking", "Alertmanager"} {
			if err := validateResourceSubtype(kind, subtype); err != nil {
				t.Errorf("validateResourceSubtype(%s, %q) error = %v", kind, subtype, err)
			}
		}
	}
	if err := validateResourceSubtype("PostgreSQL", "API"); err == nil {
		t.Fatal("validateResourceSubtype(PostgreSQL, API) error = nil")
	}
}

func TestValidateAccessConfigForNATS(t *testing.T) {
	if err := validateAccessConfig("NATS", AccessModeDirect, map[string]any{}); err == nil {
		t.Fatal("validateAccessConfig(NATS Direct without url) error = nil")
	}
	if err := validateAccessConfig("NATS", AccessModeDirect, map[string]any{"url": "nats://nats.example:4222"}); err != nil {
		t.Fatalf("validateAccessConfig(NATS Direct with url) error = %v", err)
	}
	if err := validateAccessConfig("NATS", AccessModeAgent, map[string]any{}); err != nil {
		t.Fatalf("validateAccessConfig(NATS Agent) error = %v", err)
	}
}

func TestValidateAccessConfigForObservabilityHealthResources(t *testing.T) {
	for _, kind := range []string{"Tempo", "Jaeger", "Skywalking", "Alertmanager"} {
		if err := validateAccessConfig(kind, AccessModeDirect, map[string]any{}); err == nil {
			t.Errorf("validateAccessConfig(%s Direct without url) error = nil", kind)
		}
		if err := validateAccessConfig(kind, AccessModeDirect, map[string]any{"url": "https://example.test"}); err != nil {
			t.Errorf("validateAccessConfig(%s Direct with url) error = %v", kind, err)
		}
		if err := validateAccessConfig(kind, AccessModeAgent, map[string]any{}); err != nil {
			t.Errorf("validateAccessConfig(%s Agent) error = %v", kind, err)
		}
	}
}
