package skill

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"opsseek/backend/authorization"
	"opsseek/backend/engine"
	"opsseek/backend/resource"
)

type ResourceReader interface {
	Get(context.Context, string) (resource.Resource, error)
}
type Service struct {
	store     Store
	resources ResourceReader
	catalog   SkillReader
}

func NewService(store Store, catalog SkillReader, resources ResourceReader) *Service {
	return &Service{store: store, catalog: catalog, resources: resources}
}
func (s *Service) ListSkills(ctx context.Context, scopeID string) ([]Skill, error) {
	scopeID = strings.TrimSpace(scopeID)
	if s.catalog == nil || scopeID == "" || !allowsScope(ctx, scopeID) {
		return nil, authorization.ErrForbidden
	}
	return s.catalog.ListSkills(ctx, scopeID)
}
func (s *Service) Preview(ctx context.Context, input ImportInput) ([]Package, error) {
	if input.ScopeID == "" || !allowsScope(ctx, input.ScopeID) {
		return nil, authorization.ErrForbidden
	}
	return ParsePackages(input.Filename, input.Content)
}
func (s *Service) Import(ctx context.Context, actorID string, input ImportInput) ([]Version, error) {
	candidates, err := s.Preview(ctx, input)
	if err != nil {
		return nil, err
	}
	if len(input.Selections) == 0 || len(input.Selections) > MaxImportSkills {
		return nil, invalid("select between 1 and 64 skills")
	}
	selected := make([]packageImport, 0, len(input.Selections))
	roots := map[string]bool{}
	targets := map[string]bool{}
	for _, selection := range input.Selections {
		i := slices.IndexFunc(candidates, func(p Package) bool { return p.Root == selection.Root })
		if i < 0 || roots[selection.Root] {
			return nil, invalid("invalid or repeated skill selection")
		}
		roots[selection.Root] = true
		p := candidates[i]
		if p.HasErrors() {
			return nil, invalid("selected skill has validation errors: " + selection.Root)
		}
		identifier := strings.TrimSpace(selection.Identifier)
		if identifier == "" {
			identifier = p.Document.FrontMatter.Name
		}
		if !skillNamePattern.MatchString(identifier) || len(identifier) > 64 {
			return nil, invalid("skill identifier must use 1–64 lowercase letters, digits or single internal hyphens")
		}
		if selection.SkillID != "" {
			item, err := s.mutableSkill(ctx, selection.SkillID)
			if err != nil {
				return nil, err
			}
			if item.ScopeID != input.ScopeID {
				return nil, authorization.ErrForbidden
			}
			if targets[item.ID] {
				return nil, invalid("cannot update a skill twice in one import")
			}
			targets[item.ID] = true
		}
		selected = append(selected, packageImport{Package: p, SkillID: selection.SkillID, Identifier: identifier})
	}
	return s.store.Import(ctx, input.ScopeID, actorID, path.Base(input.Filename), selected)
}
func (s *Service) CreateVersion(ctx context.Context, actorID string, input CreateVersionInput) (Version, error) {
	item, err := s.mutableSkill(ctx, input.SkillID)
	if err != nil {
		return Version{}, err
	}
	p, err := packageFromInput(input.Files)
	if err != nil {
		return Version{}, err
	}
	versions, err := s.store.Import(ctx, item.ScopeID, actorID, "editor", []packageImport{{Package: p, SkillID: item.ID}})
	if err != nil {
		return Version{}, err
	}
	return versions[0], nil
}
func packageFromInput(input []FileInput) (Package, error) {
	if len(input) == 0 || len(input) > MaxPackageEntries {
		return Package{}, invalid("invalid skill file count")
	}
	files := map[string][]byte{}
	seen := map[string]bool{}
	total := 0
	for _, file := range input {
		name, err := packagePath(file.Path, false)
		if err != nil {
			return Package{}, err
		}
		if name != file.Path || seen[strings.ToLower(name)] {
			return Package{}, invalid("skill file paths must be canonical and unique")
		}
		seen[strings.ToLower(name)] = true
		total += len(file.Content)
		if len(file.Content) > MaxPackageFileBytes || total > MaxExpandedBytes {
			return Package{}, invalid("skill package exceeds file or total size limit")
		}
		files[name] = file.Content
	}
	for name := range files {
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if _, exists := files[parent]; exists {
				return Package{}, invalid("skill file is also a parent directory")
			}
		}
	}
	packages, err := packagesFromFiles(files)
	if err != nil {
		return Package{}, err
	}
	if len(packages) != 1 || packages[0].Root != "." || packages[0].HasErrors() {
		return Package{}, invalid("version must contain one valid SKILL.md at its root")
	}
	return packages[0], nil
}
func (s *Service) ListVersions(ctx context.Context, id string) ([]Version, error) {
	item, err := s.skill(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.store.ListVersions(ctx, item.ID)
}
func (s *Service) GetVersion(ctx context.Context, id string) (Version, error) {
	v, err := s.store.GetVersion(ctx, id)
	if err != nil {
		return Version{}, err
	}
	if _, err = s.skill(ctx, v.SkillID); err != nil {
		return Version{}, err
	}
	return v, nil
}
func (s *Service) ReadFile(ctx context.Context, versionID, name string) (PackageFile, error) {
	if _, err := s.GetVersion(ctx, versionID); err != nil {
		return PackageFile{}, err
	}
	normalized, err := packagePath(name, false)
	if err != nil || name != normalized {
		return PackageFile{}, invalid("invalid skill file path")
	}
	return s.store.ReadFile(ctx, versionID, name)
}
func (s *Service) Export(ctx context.Context, versionID string) (string, []byte, error) {
	v, err := s.GetVersion(ctx, versionID)
	if err != nil {
		return "", nil, err
	}
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, f := range v.Files {
		file, err := s.store.ReadFile(ctx, v.ID, f.Path)
		if err != nil {
			return "", nil, err
		}
		entry, err := writer.Create(v.Document.FrontMatter.Name + "/" + file.Path)
		if err != nil {
			return "", nil, err
		}
		if _, err = entry.Write(file.Content); err != nil {
			return "", nil, err
		}
	}
	if err = writer.Close(); err != nil {
		return "", nil, err
	}
	return v.Document.FrontMatter.Name + ".zip", buf.Bytes(), nil
}
func (s *Service) Copy(ctx context.Context, actorID, versionID, scopeID, identifier string) (Version, error) {
	if scopeID == "" || !allowsScope(ctx, scopeID) {
		return Version{}, authorization.ErrForbidden
	}
	if !skillNamePattern.MatchString(identifier) || len(identifier) > 64 {
		return Version{}, invalid("invalid destination identifier")
	}
	v, err := s.GetVersion(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	files := make([]FileInput, 0, len(v.Files))
	for _, meta := range v.Files {
		f, err := s.store.ReadFile(ctx, versionID, meta.Path)
		if err != nil {
			return Version{}, err
		}
		files = append(files, FileInput{Path: f.Path, Content: f.Content})
	}
	p, err := packageFromInput(files)
	if err != nil {
		return Version{}, err
	}
	versions, err := s.store.Import(ctx, scopeID, actorID, "copy:"+v.ID, []packageImport{{Package: p, Identifier: identifier, Source: "user"}})
	if err != nil {
		return Version{}, err
	}
	return versions[0], nil
}
func (s *Service) Publish(ctx context.Context, id, versionID string) (Version, error) {
	if _, err := s.mutableSkill(ctx, id); err != nil {
		return Version{}, err
	}
	return s.store.PublishVersion(ctx, id, versionID)
}
func (s *Service) Disable(ctx context.Context, id, versionID string) (Version, error) {
	if _, err := s.mutableSkill(ctx, id); err != nil {
		return Version{}, err
	}
	return s.store.DisableVersion(ctx, id, versionID)
}
func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.mutableSkill(ctx, id); err != nil {
		return err
	}
	return s.store.DeleteSkill(ctx, id)
}
func (s *Service) SetDefault(ctx context.Context, actorID, scopeID, id, versionID string) (Default, error) {
	if scopeID == "" || !allowsScope(ctx, scopeID) {
		return Default{}, authorization.ErrForbidden
	}
	v, err := s.GetVersion(ctx, versionID)
	if err != nil {
		return Default{}, err
	}
	if v.SkillID != id || v.Status != "published" {
		return Default{}, invalid("default version must be published and belong to the skill")
	}
	return s.store.SetDefault(ctx, Default{ScopeID: scopeID, SkillID: id, SkillVersionID: versionID}, actorID)
}
func (s *Service) Resolve(ctx context.Context, scopeID, id, versionID string) (Version, error) {
	if scopeID == "" || !allowsScope(ctx, scopeID) {
		return Version{}, authorization.ErrForbidden
	}
	if versionID == "" && id != "" {
		item, err := s.skill(ctx, id)
		if err != nil {
			return Version{}, err
		}
		versionID = item.DefaultVersionID
		if versionID == "" {
			return Version{}, ErrNotFound
		}
	} else if versionID == "" {
		binding, err := s.store.ResolveDefault(ctx, scopeID)
		if err != nil {
			return Version{}, err
		}
		versionID = binding.SkillVersionID
	}
	v, err := s.GetVersion(ctx, versionID)
	if err != nil {
		return Version{}, err
	}
	if id != "" && v.SkillID != id {
		return Version{}, ErrNotFound
	}
	item, err := s.skill(ctx, v.SkillID)
	if err != nil {
		return Version{}, err
	}
	if v.Status != "published" || item.Status != "active" {
		return Version{}, invalid("skill version is not available")
	}
	// Visibility from the execution scope is independent of management permission.
	visible, err := s.catalog.ListSkills(ctx, scopeID)
	if err != nil {
		return Version{}, err
	}
	if !slices.ContainsFunc(visible, func(s Skill) bool { return s.ID == v.SkillID }) {
		return Version{}, authorization.ErrForbidden
	}
	return v, nil
}
func (s *Service) ResolvePlan(ctx context.Context, scopeID, id, versionID string) (engine.ExecutionPlan, error) {
	v, err := s.Resolve(ctx, scopeID, id, versionID)
	if err != nil {
		return engine.ExecutionPlan{}, err
	}
	fm := v.Document.FrontMatter
	tools := []string(nil)
	if fm.AllowedTools != nil {
		tools = strings.Fields(*fm.AllowedTools)
	}
	return engine.ExecutionPlan{SourceSkillID: v.SkillID, SourceVersionID: v.ID, Name: fm.Name, Description: fm.Description, Instruction: v.Document.Body, AllowedTools: tools, RestrictTools: fm.AllowedTools != nil}, nil
}
func (s *Service) ValidateTarget(ctx context.Context, v Version, id string) (resource.Resource, error) {
	if id == "" {
		return resource.Resource{}, invalid("target_resource_id is required")
	}
	if s.resources == nil {
		return resource.Resource{}, fmt.Errorf("resource reader unavailable")
	}
	item, err := s.resources.Get(ctx, id)
	if err != nil {
		return resource.Resource{}, err
	}
	if filter, ok := authorization.ResourceFilterFromContext(ctx); ok && !filter.Allows(item.ScopeID, item.ID) {
		return resource.Resource{}, authorization.ErrForbidden
	}
	return item, nil
}
func (s *Service) skill(ctx context.Context, id string) (Skill, error) {
	if s.catalog == nil || strings.TrimSpace(id) == "" {
		return Skill{}, invalid("skill_id is required")
	}
	item, err := s.catalog.GetSkill(ctx, id)
	if err != nil {
		return Skill{}, err
	}
	if !allowsScope(ctx, item.ScopeID) {
		return Skill{}, authorization.ErrForbidden
	}
	return item, nil
}
func (s *Service) mutableSkill(ctx context.Context, id string) (Skill, error) {
	item, err := s.skill(ctx, id)
	if err != nil {
		return Skill{}, err
	}
	if item.Source == "built-in" {
		return Skill{}, authorization.ErrForbidden
	}
	return item, nil
}
func allowsScope(ctx context.Context, id string) bool {
	filter, ok := authorization.ScopeFilterFromContext(ctx)
	return !ok || filter.Allows(id)
}
