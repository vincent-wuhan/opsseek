package inspection

import (
	"context"
	"errors"
	"testing"
	"time"

	"opsseek/backend/authorization"
	"opsseek/backend/engine"
	"opsseek/backend/resource"
)

type memoryStore struct{ policy Policy }

func (m *memoryStore) CreatePolicy(_ context.Context, policy Policy, _ string) (Policy, error) {
	policy.ID = "policy-1"
	m.policy = policy
	return policy, nil
}
func (m *memoryStore) ListPolicies(context.Context, string) ([]Policy, error) {
	return []Policy{m.policy}, nil
}
func (*memoryStore) ScheduleDue(context.Context, time.Time) (int, error) { return 0, nil }
func (*memoryStore) CreateScheduledRun(context.Context, Policy, time.Time, time.Time, []string) (string, bool, error) {
	return "", false, nil
}
func (*memoryStore) ClaimJob(context.Context, string, time.Duration) (Job, bool, error) {
	return Job{}, false, nil
}
func (*memoryStore) Heartbeat(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}
func (*memoryStore) FinishJob(context.Context, string, string, error) error { return nil }

type policyResourceReader map[string]resource.Resource

func (r policyResourceReader) Get(_ context.Context, id string) (resource.Resource, error) {
	item, ok := r[id]
	if !ok {
		return resource.Resource{}, resource.ErrNotFound
	}
	return item, nil
}

func TestCreatePolicyRequiresAuthorizedActiveTargetAndOptionalExpert(t *testing.T) {
	store := &memoryStore{}
	resources := policyResourceReader{"target": {ID: "target", ScopeID: "scope", Kind: "PostgreSQL"}, "profile": {ID: "profile", ScopeID: "scope", Kind: "Expert"}}
	service := NewService(store, resources).WithExecutionResolver(&policyExecutionResolver{})
	ctx := authorization.WithScopeFilter(context.Background(), authorization.ScopeFilter{ScopeIDs: []string{"scope"}})
	policy, err := service.CreatePolicy(ctx, Policy{ScopeID: "scope", Name: "health", Cron: "0 * * * *", Timezone: "UTC", TargetResourceIDs: []string{"target"}, ExpertID: "profile", Timeout: time.Minute, MaxConcurrent: 1, MaxToolCalls: 1, MaxTokens: 1}, "actor")
	if err != nil || policy.ID != "policy-1" {
		t.Fatalf("CreatePolicy()=%#v,%v", policy, err)
	}
	resources["target"] = resource.Resource{ID: "target", ScopeID: "other", Kind: "PostgreSQL"}
	if _, err := service.CreatePolicy(ctx, policy, "actor"); !errors.Is(err, authorization.ErrForbidden) {
		t.Fatalf("wrong scope error=%v", err)
	}
}

type policyPlanResolver struct {
	skillID        string
	skillVersionID string
	empty          bool
}

func (r *policyPlanResolver) ResolvePlan(_ context.Context, _ string, skillID, skillVersionID string) (engine.ExecutionPlan, error) {
	r.skillID, r.skillVersionID = skillID, skillVersionID
	if r.empty {
		return engine.ExecutionPlan{Instruction: "inspect"}, nil
	}
	return engine.ExecutionPlan{SourceSkillID: "resolved-skill", SourceVersionID: "resolved-skill-v2", Instruction: "inspect"}, nil
}

type policyExecutionResolver struct {
	defaultExpertCalls int
	defaultGroupCalls  int
	expertVersionID    string
	groupVersionID     string
	emptyExpert        bool
	emptyGroup         bool
}

func (r *policyExecutionResolver) Resolve(_ context.Context, _ string, _ string) (engine.Expert, error) {
	r.defaultExpertCalls++
	if r.emptyExpert {
		return engine.Expert{}, nil
	}
	return engine.Expert{ExpertVersionID: "resolved-expert-default"}, nil
}

func (r *policyExecutionResolver) ResolveVersion(_ context.Context, _ string, _ string, versionID string) (engine.Expert, error) {
	r.expertVersionID = versionID
	if r.emptyExpert {
		return engine.Expert{}, nil
	}
	return engine.Expert{ExpertVersionID: "resolved-expert-v3"}, nil
}

func (r *policyExecutionResolver) ResolveGroup(_ context.Context, _ string, _ string) (engine.ExpertGroup, error) {
	r.defaultGroupCalls++
	if r.emptyGroup {
		return engine.ExpertGroup{}, nil
	}
	return engine.ExpertGroup{ExpertGroupVersionID: "resolved-group-default"}, nil
}

func (r *policyExecutionResolver) ResolveGroupVersion(_ context.Context, _ string, _ string, versionID string) (engine.ExpertGroup, error) {
	r.groupVersionID = versionID
	if r.emptyGroup {
		return engine.ExpertGroup{}, nil
	}
	return engine.ExpertGroup{ExpertGroupVersionID: "resolved-group-v4"}, nil
}

func TestCreatePolicyPinsResolvedSkillAndExpertVersions(t *testing.T) {
	store := &memoryStore{}
	resources := policyResourceReader{
		"target": {ID: "target", ScopeID: "scope", Kind: "PostgreSQL"},
		"expert": {ID: "expert", ScopeID: "scope", Kind: "Expert"},
		"group":  {ID: "group", ScopeID: "scope", Kind: "ExpertGroup"},
	}
	plans := &policyPlanResolver{}
	execution := &policyExecutionResolver{}
	service := NewService(store, resources).WithPlanResolver(plans).WithExecutionResolver(execution)
	ctx := authorization.WithScopeFilter(context.Background(), authorization.ScopeFilter{ScopeIDs: []string{"scope"}})
	base := Policy{ScopeID: "scope", Name: "health", Cron: "0 * * * *", Timezone: "UTC", TargetResourceIDs: []string{"target"}, Timeout: time.Minute, MaxConcurrent: 1, MaxToolCalls: 1, MaxTokens: 1}

	created, err := service.CreatePolicy(ctx, Policy{SkillID: "skill", SkillVersionID: "skill-v1", ExpertID: "expert", ExpertVersionID: "expert-v2", TargetLabels: base.TargetLabels, ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor")
	if err != nil {
		t.Fatalf("CreatePolicy() error = %v", err)
	}
	if created.SkillID != "resolved-skill" || created.SkillVersionID != "resolved-skill-v2" || created.ExpertVersionID != "resolved-expert-v3" {
		t.Fatalf("policy versions were not pinned: %+v", created)
	}
	if plans.skillID != "skill" || plans.skillVersionID != "skill-v1" || execution.expertVersionID != "expert-v2" || execution.defaultExpertCalls != 0 {
		t.Fatalf("explicit versions were not resolved exactly: plans=%+v execution=%+v", plans, execution)
	}

	created, err = service.CreatePolicy(ctx, Policy{ExpertGroupID: "group", ExpertGroupVersionID: "group-v3", ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor")
	if err != nil {
		t.Fatalf("CreatePolicy() group error = %v", err)
	}
	if created.ExpertGroupVersionID != "resolved-group-v4" || execution.groupVersionID != "group-v3" || execution.defaultGroupCalls != 0 {
		t.Fatalf("expert group version was not pinned exactly: policy=%+v resolver=%+v", created, execution)
	}
}

func TestCreatePolicyRejectsUnpinnedSkillAndExpertReferences(t *testing.T) {
	store := &memoryStore{}
	resources := policyResourceReader{
		"target": {ID: "target", ScopeID: "scope", Kind: "PostgreSQL"},
		"expert": {ID: "expert", ScopeID: "scope", Kind: "Expert"},
	}
	service := NewService(store, resources)
	ctx := authorization.WithScopeFilter(context.Background(), authorization.ScopeFilter{ScopeIDs: []string{"scope"}})
	base := Policy{ScopeID: "scope", Name: "health", Cron: "0 * * * *", Timezone: "UTC", TargetResourceIDs: []string{"target"}, Timeout: time.Minute, MaxConcurrent: 1, MaxToolCalls: 1, MaxTokens: 1}
	if _, err := service.CreatePolicy(ctx, Policy{SkillID: "skill", ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor"); !IsInvalid(err) {
		t.Fatalf("skill without resolver error = %v", err)
	}
	if _, err := service.CreatePolicy(ctx, Policy{ExpertID: "expert", ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor"); !IsInvalid(err) {
		t.Fatalf("expert without resolver error = %v", err)
	}
	service = NewService(store, resources).WithPlanResolver(&policyPlanResolver{empty: true})
	if _, err := service.CreatePolicy(ctx, Policy{SkillID: "skill", ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor"); !IsInvalid(err) {
		t.Fatalf("skill without resolved version error = %v", err)
	}
	service = NewService(store, resources).WithExecutionResolver(&policyExecutionResolver{emptyExpert: true})
	if _, err := service.CreatePolicy(ctx, Policy{ExpertID: "expert", ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor"); !IsInvalid(err) {
		t.Fatalf("expert without resolved version error = %v", err)
	}
	service = NewService(store, resources).WithExecutionResolver(&policyExecutionResolver{emptyGroup: true})
	if _, err := service.CreatePolicy(ctx, Policy{ExpertGroupID: "group", ScopeID: base.ScopeID, Name: base.Name, Cron: base.Cron, Timezone: base.Timezone, TargetResourceIDs: base.TargetResourceIDs, Timeout: base.Timeout, MaxConcurrent: base.MaxConcurrent, MaxToolCalls: base.MaxToolCalls, MaxTokens: base.MaxTokens}, "actor"); !IsInvalid(err) {
		t.Fatalf("expert group without resolved version error = %v", err)
	}
}
