package expert

import (
	"context"
	"errors"
	"strings"
	"testing"

	"opsseek/backend/authorization"
	"opsseek/backend/engine"
)

type fakeExpertCatalog struct{ items map[string]Expert }

func (f fakeExpertCatalog) GetExpert(_ context.Context, id string) (Expert, error) {
	item, ok := f.items[id]
	if !ok {
		return Expert{}, ErrNotFound
	}
	return item, nil
}
func (f fakeExpertCatalog) ListExperts(context.Context, string) ([]Expert, error) { return nil, nil }

func TestExpertResolverValidatesAndReturnsContract(t *testing.T) {
	catalog := fakeExpertCatalog{items: map[string]Expert{
		"profile-1": {ID: "profile-1", ScopeID: "scope-1", Status: "active", Name: "PostgreSQL-expert", Config: map[string]any{
			"version": 2, "instruction": "Inspect database evidence and explain the findings.",
			"description": "Database specialist", "capabilities": []any{"text", "tool_calling"},
			"allowed_tools": []any{"connector_postgresql_inspect"}, "enabled": true,
			"input_schema": map[string]any{"type": "object"},
		}},
	}}
	profile, err := NewResolver(catalog, nil).Resolve(context.Background(), "scope-1", "profile-1")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if profile.Name != "PostgreSQL-expert" || profile.Version != 2 || len(profile.AllowedTools) != 1 {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestExpertResolverRejectsWhitespaceName(t *testing.T) {
	catalog := fakeExpertCatalog{items: map[string]Expert{
		"profile-1": {ID: "profile-1", ScopeID: "scope-1", Status: "active", Name: "PostgreSQL expert", Config: map[string]any{"version": 1, "instruction": "x", "enabled": true}},
	}}
	if _, err := NewResolver(catalog, nil).Resolve(context.Background(), "scope-1", "profile-1"); err == nil || !strings.Contains(err.Error(), "must not contain whitespace") {
		t.Fatalf("whitespace expert name error = %v", err)
	}
}

func TestExpertResolverRejectsUnauthorizedAndDisabledProfiles(t *testing.T) {
	catalog := fakeExpertCatalog{items: map[string]Expert{
		"profile-1": {ID: "profile-1", ScopeID: "scope-1", Status: "active", Config: map[string]any{"version": 1, "instruction": "x", "enabled": true}},
		"profile-2": {ID: "profile-2", ScopeID: "scope-1", Status: "disabled", Config: map[string]any{"version": 1, "instruction": "x", "enabled": true}},
	}}
	resolver := NewResolver(catalog, nil)
	denied := authorization.WithScopeFilter(context.Background(), authorization.ScopeFilter{ScopeIDs: []string{"other"}})
	if _, err := resolver.Resolve(denied, "scope-1", "profile-1"); !errors.Is(err, authorization.ErrForbidden) {
		t.Fatalf("unauthorized Resolve() error = %v", err)
	}
	if _, err := resolver.Resolve(context.Background(), "scope-1", "profile-2"); err == nil {
		t.Fatal("disabled profile was accepted")
	}
}

func TestExpertResolverRejectsInvalidContract(t *testing.T) {
	catalog := fakeExpertCatalog{items: map[string]Expert{
		"profile-1": {ID: "profile-1", ScopeID: "scope-1", Status: "active", Name: "expert", Config: map[string]any{"version": 1, "instruction": "x", "allowed_tools": []any{"bad tool"}, "enabled": true}},
	}}
	_, err := NewResolver(catalog, nil).Resolve(context.Background(), "scope-1", "profile-1")
	if err == nil || !strings.Contains(err.Error(), "invalid allowed tool") {
		t.Fatalf("invalid contract error = %v", err)
	}
}

func TestExpertResolverUsesPublishedVersion(t *testing.T) {
	catalog := fakeExpertCatalog{items: map[string]Expert{
		"profile-1": {ID: "profile-1", ScopeID: "scope-1", Status: "active", Name: "expert", Config: map[string]any{"version": 1, "instruction": "old", "enabled": true}},
	}}
	versions := fakeExpertVersionStore{published: ExpertVersion{ID: "version-2", ExpertID: "profile-1", Version: 2, Config: map[string]any{"version": 1, "instruction": "new", "enabled": true}}}
	profile, err := NewResolver(catalog, versions).Resolve(context.Background(), "scope-1", "profile-1")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if profile.Version != 2 || profile.Instruction != "new" {
		t.Fatalf("published profile = %+v", profile)
	}
}

func TestExpertResolverReturnsManagerDelegationContract(t *testing.T) {
	catalog := fakeExpertCatalog{items: map[string]Expert{
		"manager": {ID: "manager", ScopeID: "scope-1", Status: "active", Name: "OperationsLead", Config: map[string]any{
			"version": 1, "instruction": "Delegate diagnosis and summarize.", "enabled": true,
			"role": "manager", "worker_expert_ids": []any{"worker-1"},
		}},
	}}
	profile, err := NewResolver(catalog, nil).Resolve(context.Background(), "scope-1", "manager")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if profile.Role != "manager" || len(profile.WorkerExpertIDs) != 1 || profile.WorkerExpertIDs[0] != "worker-1" {
		t.Fatalf("resolved manager contract = %+v", profile)
	}
}

func TestExpertResolverRejectsManagerResourceToolsAndDuplicateWorkers(t *testing.T) {
	for name, config := range map[string]map[string]any{
		"resource tools":        {"version": 1, "instruction": "x", "enabled": true, "role": "manager", "worker_expert_ids": []any{"worker-1"}, "allowed_tools": []any{"connector_postgresql_inspect"}},
		"duplicate workers":     {"version": 1, "instruction": "x", "enabled": true, "role": "manager", "worker_expert_ids": []any{"worker-1", "worker-1"}},
		"worker without domain": {"version": 1, "instruction": "x", "enabled": true, "role": "worker"},
	} {
		t.Run(name, func(t *testing.T) {
			catalog := fakeExpertCatalog{items: map[string]Expert{
				"manager": {ID: "manager", ScopeID: "scope-1", Status: "active", Name: "OperationsLead", Config: config},
			}}
			if _, err := NewResolver(catalog, nil).Resolve(context.Background(), "scope-1", "manager"); err == nil {
				t.Fatal("invalid manager config was accepted")
			}
		})
	}
}

func TestValidateExpertChecksDirectRunnerProfiles(t *testing.T) {
	profile := engine.Expert{ExpertID: "profile-1", ScopeID: "scope-1", Name: "expert", Version: 1, Instruction: "x", Enabled: false}
	if err := validateExpert(profile, "scope-1"); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("expected disabled profile error, got %v", err)
	}
	profile.Enabled = true
	profile.ScopeID = "scope-2"
	if err := validateExpert(profile, "scope-1"); !errors.Is(err, authorization.ErrForbidden) {
		t.Fatalf("expected scope mismatch forbidden, got %v", err)
	}
}

type fakeExpertVersionStore struct{ published ExpertVersion }

func (f fakeExpertVersionStore) CreateExpertVersion(context.Context, string, map[string]any, string) (ExpertVersion, error) {
	return ExpertVersion{}, nil
}
func (f fakeExpertVersionStore) ListExpertVersions(context.Context, string) ([]ExpertVersion, error) {
	return nil, nil
}
func (f fakeExpertVersionStore) GetPublishedExpertVersion(context.Context, string) (ExpertVersion, error) {
	return f.published, nil
}
func (f fakeExpertVersionStore) PublishExpertVersion(context.Context, string, string) (ExpertVersion, error) {
	return f.published, nil
}
func (f fakeExpertVersionStore) DisableExpertVersion(context.Context, string, string) (ExpertVersion, error) {
	return f.published, nil
}
