package skill

import (
	"context"
	"strings"
	"testing"

	"opsseek/backend/authorization"
)

func TestPackageFromInputRejectsInvalidFileSets(t *testing.T) {
	doc := FileInput{Path: "SKILL.md", Content: []byte(testSkillDocument)}
	for name, files := range map[string][]FileInput{
		"empty":          nil,
		"missing root":   {{Path: "README.md", Content: []byte("hello")}},
		"duplicate":      {doc, doc},
		"case collision": {doc, {Path: "skill.md", Content: doc.Content}},
		"noncanonical":   {doc, {Path: "references/../secret", Content: nil}},
		"parent":         {doc, {Path: "references", Content: nil}, {Path: "references/tools.md", Content: nil}},
		"too large":      {doc, {Path: "assets/large", Content: make([]byte, MaxPackageFileBytes+1)}},
		"nested skill":   {doc, {Path: "child/SKILL.md", Content: doc.Content}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := packageFromInput(files); err == nil {
				t.Fatal("accepted invalid files")
			}
		})
	}
}

type planStore struct {
	Store
	version Version
	builtin Skill
}

type draftStore struct {
	Store
	called bool
	input  CreateVersionInput
}

type patchStore struct {
	Store
	patch SkillPatch
}

func (s *patchStore) UpdateSkill(_ context.Context, id string, patch SkillPatch) (Skill, error) {
	s.patch = patch
	return Skill{ID: id, Identifier: *patch.Identifier, Tags: *patch.Tags, Status: *patch.Status}, nil
}

func (s *draftStore) UpdateVersion(_ context.Context, skillID, versionID, sourceVersionID, releaseNote string, pkg Package) (Version, error) {
	s.called = true
	s.input = CreateVersionInput{SkillID: skillID, VersionID: versionID, SourceVersionID: sourceVersionID, ReleaseNote: releaseNote, Files: []FileInput{{Path: "SKILL.md", Content: pkg.Files[0].Content}}}
	return Version{ID: versionID, SkillID: skillID, Status: "draft", ReleaseNote: releaseNote}, nil
}

func (s planStore) GetVersion(context.Context, string) (Version, error) { return s.version, nil }
func (s planStore) FindBuiltin(context.Context, string, string) (Skill, error) {
	if s.builtin.ID == "" {
		return Skill{}, ErrNotFound
	}
	return s.builtin, nil
}

type planCatalog struct{ item Skill }

func (c planCatalog) GetSkill(context.Context, string) (Skill, error) { return c.item, nil }
func (c planCatalog) ListSkills(context.Context, string) ([]Skill, error) {
	return []Skill{c.item}, nil
}

func TestResolvePlanDistinguishesAbsentAndEmptyTools(t *testing.T) {
	for _, decl := range []string{"", "allowed-tools: ''\n", "allowed-tools: read_resource list_resources\n"} {
		doc, err := ParseDocument([]byte("---\nname: demo-skill\ndescription: Inspect evidence.\n" + decl + "---\nUse evidence."))
		if err != nil {
			t.Fatal(err)
		}
		v := Version{ID: "version", SkillID: "skill", Status: "published", Document: doc}
		s := NewService(planStore{version: v}, planCatalog{Skill{ID: "skill", ScopeID: "scope", Status: "active", DefaultVersionID: "version"}}, nil)
		plan, err := s.ResolvePlan(context.Background(), "scope", "skill", "")
		if err != nil || plan.RestrictTools {
			t.Fatalf("declaration %q: %+v %v", decl, plan, err)
		}
		if strings.Contains(decl, "read_resource") && len(plan.ToolHints) != 2 {
			t.Fatalf("tools: %+v", plan)
		}
	}
}

func TestResolveBuiltinPlanUsesOnlyVisibleBuiltinSkill(t *testing.T) {
	doc, err := ParseDocument([]byte("---\nname: application-operations\ndescription: Inspect an application.\n---\nUse application context."))
	if err != nil {
		t.Fatal(err)
	}
	version := Version{ID: "version", SkillID: "builtin", Status: "published", Document: doc}
	for _, source := range []string{"built-in", "user"} {
		t.Run(source, func(t *testing.T) {
			catalog := planCatalog{Skill{ID: "builtin", ScopeID: "scope", Identifier: "application-operations", Source: source, Status: "active", DefaultVersionID: "version"}}
			service := NewService(planStore{version: version, builtin: catalog.item}, catalog, nil)
			ctx := authorization.WithScopeFilter(context.Background(), authorization.ScopeFilter{ScopeIDs: []string{"scope"}})
			plan, resolveErr := service.ResolveBuiltinPlan(ctx, "scope", "application-operations")
			if source == "built-in" {
				if resolveErr != nil || plan.SourceSkillID != "builtin" || plan.Instruction != "Use application context." {
					t.Fatalf("plan=%+v err=%v", plan, resolveErr)
				}
				return
			}
			if resolveErr == nil {
				t.Fatal("user skill must not satisfy an automatic built-in route")
			}
		})
	}
}

func TestUpdateVersionReplacesTheExistingDraft(t *testing.T) {
	store := &draftStore{}
	catalog := planCatalog{item: Skill{ID: "skill", ScopeID: "scope", Source: "user", Status: "active"}}
	service := NewService(store, catalog, nil)
	updated, err := service.UpdateVersion(context.Background(), "actor", CreateVersionInput{SkillID: "skill", VersionID: "draft", ReleaseNote: "补充边界", Files: []FileInput{{Path: "SKILL.md", Content: []byte(testSkillDocument)}}})
	if err != nil || !store.called || updated.ID != "draft" || store.input.ReleaseNote != "补充边界" || len(store.input.Files) != 1 {
		t.Fatalf("UpdateVersion() = %#v, %v; store=%#v", updated, err, store)
	}
}

func (s *draftStore) GetVersion(_ context.Context, id string) (Version, error) {
	return Version{ID: id, SkillID: "skill", Status: "draft"}, nil
}

func TestUpdateSkillNormalizesPlatformMetadata(t *testing.T) {
	store := &patchStore{}
	catalog := planCatalog{item: Skill{ID: "skill", ScopeID: "scope", Source: "user", Status: "active"}}
	service := NewService(store, catalog, nil)
	identifier, status := " demo-skill ", " active "
	tags := []string{" database ", "database", "", "incident "}
	updated, err := service.Update(context.Background(), "skill", SkillPatch{Identifier: &identifier, Tags: &tags, Status: &status})
	if err != nil || updated.Identifier != "demo-skill" || updated.Status != "active" || len(updated.Tags) != 2 || store.patch.Identifier == nil || *store.patch.Identifier != "demo-skill" {
		t.Fatalf("Update() = %#v, %v; patch=%#v", updated, err, store.patch)
	}
}
