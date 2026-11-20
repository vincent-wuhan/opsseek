package skill

import (
	"context"
	"strings"
	"testing"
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
}

func (s planStore) GetVersion(context.Context, string) (Version, error) { return s.version, nil }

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
		if err != nil || plan.RestrictTools != (decl != "") {
			t.Fatalf("declaration %q: %+v %v", decl, plan, err)
		}
		if strings.Contains(decl, "read_resource") && len(plan.AllowedTools) != 2 {
			t.Fatalf("tools: %+v", plan)
		}
	}
}
