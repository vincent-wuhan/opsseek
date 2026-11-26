package expert

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"opsseek/backend/authorization"
	"opsseek/backend/engine"
)

type ExpertResolver struct {
	Versions ExpertVersionStore
	Catalog  ExpertCatalog
}

// ExpertService provides the management boundary for versioned experts.
type ExpertService struct {
	Versions ExpertVersionStore
	Catalog  ExpertCatalog
}

type Expert struct {
	ID          string         `json:"id"`
	ScopeID     string         `json:"scope_id"`
	Source      string         `json:"source"`
	Identifier  string         `json:"identifier"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Tags        []string       `json:"tags"`
	Config      map[string]any `json:"config"`
	Status      string         `json:"status"`
}

type ExpertCatalog interface {
	GetExpert(context.Context, string) (Expert, error)
	ListExperts(context.Context, string) ([]Expert, error)
}

type ExpertInput struct {
	ScopeID     string
	Identifier  string
	Name        string
	Description string
	Tags        []string
	Config      map[string]any
	Status      string
}

type ExpertPatch struct {
	Description *string
	Tags        *[]string
}

type ExpertCatalogWriter interface {
	ExpertCatalog
	CreateExpert(context.Context, ExpertInput) (Expert, error)
	UpdateExpert(context.Context, string, ExpertPatch) (Expert, error)
}

type expertReferenceCatalog interface {
	ValidateExpertReferences(context.Context, string, expertConfig) error
	ResolveExpertResources(context.Context, string, expertConfig) ([]string, error)
}

type expertReferenceValidator interface {
	ValidateExpertReferences(context.Context, string, expertConfig) error
}

func NewService(versions ExpertVersionStore, catalog ExpertCatalog) *ExpertService {
	return &ExpertService{Versions: versions, Catalog: catalog}
}

func (s *ExpertService) ListExperts(ctx context.Context, scopeID string) ([]Expert, error) {
	if s.Catalog == nil || !allowsScope(ctx, strings.TrimSpace(scopeID)) {
		return nil, authorization.ErrForbidden
	}
	return s.Catalog.ListExperts(ctx, strings.TrimSpace(scopeID))
}

func (s *ExpertService) CreateExpert(ctx context.Context, input ExpertInput) (Expert, error) {
	writer, ok := s.Catalog.(ExpertCatalogWriter)
	if !ok {
		return Expert{}, invalid("Expert catalog is read-only")
	}
	input.ScopeID = strings.TrimSpace(input.ScopeID)
	input.Identifier = strings.TrimSpace(input.Identifier)
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.Status = strings.TrimSpace(input.Status)
	if input.Status == "" {
		input.Status = "active"
	}
	if input.ScopeID == "" || input.Identifier == "" || input.Name == "" {
		return Expert{}, invalid("scope_id, identifier and name are required")
	}
	if len(strings.Fields(input.Identifier)) != 1 || len(strings.Fields(input.Name)) != 1 {
		return Expert{}, invalid("Expert identifier and name must not contain whitespace")
	}
	if input.Status != "active" && input.Status != "disabled" {
		return Expert{}, invalid("Expert status is invalid")
	}
	if input.Config == nil {
		input.Config = map[string]any{}
	}
	encoded, err := json.Marshal(input.Config)
	if err != nil {
		return Expert{}, invalid("Expert config is invalid")
	}
	config, err := parseExpertConfig(encoded)
	if err != nil {
		return Expert{}, err
	}
	if err := normalizeExpertConfig(&config); err != nil {
		return Expert{}, err
	}
	if validator, ok := s.Catalog.(expertReferenceCatalog); ok {
		if err := validator.ValidateExpertReferences(ctx, input.ScopeID, config); err != nil {
			return Expert{}, err
		}
	}
	versionConfig := expertConfigMap(config)
	input.Config = map[string]any{}
	if !allowsScope(ctx, input.ScopeID) {
		return Expert{}, authorization.ErrForbidden
	}
	item, err := writer.CreateExpert(ctx, input)
	if err != nil {
		return Expert{}, err
	}
	if _, err = s.Versions.CreateExpertVersion(ctx, item.ID, versionConfig, ""); err != nil {
		return Expert{}, err
	}
	return item, nil
}

func (s *ExpertService) UpdateExpert(ctx context.Context, id string, patch ExpertPatch) (Expert, error) {
	writer, ok := s.Catalog.(ExpertCatalogWriter)
	if !ok {
		return Expert{}, invalid("Expert catalog is read-only")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return Expert{}, invalid("expert_id is required")
	}
	item, err := s.expert(ctx, id)
	if err != nil {
		return Expert{}, err
	}
	if patch.Description != nil {
		value := strings.TrimSpace(*patch.Description)
		if len(value) > 2000 {
			return Expert{}, invalid("Expert description is too long")
		}
		patch.Description = &value
	}
	if patch.Tags != nil {
		tags := make([]string, 0, len(*patch.Tags))
		seen := make(map[string]struct{}, len(*patch.Tags))
		for _, raw := range *patch.Tags {
			tag := strings.TrimSpace(raw)
			if tag == "" {
				continue
			}
			if len(tag) > 100 {
				return Expert{}, invalid("Expert tag is too long")
			}
			if _, exists := seen[tag]; exists {
				continue
			}
			seen[tag] = struct{}{}
			tags = append(tags, tag)
		}
		patch.Tags = &tags
	}
	if patch.Description == nil && patch.Tags == nil {
		return item, nil
	}
	if item.Source == "built-in" {
		return Expert{}, authorization.ErrForbidden
	}
	return writer.UpdateExpert(ctx, id, patch)
}

func (s *ExpertService) expert(ctx context.Context, id string) (Expert, error) {
	if s == nil || s.Versions == nil {
		return Expert{}, invalid("Expert service is unavailable")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return Expert{}, invalid("expert_id is required")
	}
	if s.Catalog == nil {
		return Expert{}, invalid("Expert catalog is unavailable")
	}
	item, err := s.Catalog.GetExpert(ctx, id)
	if err != nil {
		return Expert{}, err
	}
	if !allowsScope(ctx, item.ScopeID) {
		return Expert{}, authorization.ErrForbidden
	}
	return item, nil
}

func (s *ExpertService) CreateVersion(ctx context.Context, actorID, expertID string, config map[string]any) (ExpertVersion, error) {
	return s.saveVersion(ctx, actorID, expertID, "", config)
}
func (s *ExpertService) UpdateVersion(ctx context.Context, expertID, versionID string, config map[string]any) (ExpertVersion, error) {
	if strings.TrimSpace(versionID) == "" {
		return ExpertVersion{}, invalid("version_id is required")
	}
	return s.saveVersion(ctx, "", expertID, versionID, config)
}
func (s *ExpertService) saveVersion(ctx context.Context, actorID, expertID, versionID string, config map[string]any) (ExpertVersion, error) {
	item, err := s.expert(ctx, expertID)
	if err != nil {
		return ExpertVersion{}, err
	}
	if item.Status != "active" {
		return ExpertVersion{}, invalid("Expert is not active")
	}
	if item.Source == "built-in" {
		return ExpertVersion{}, authorization.ErrForbidden
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		return ExpertVersion{}, invalid("Expert config is invalid")
	}
	parsed, err := parseExpertConfig(encoded)
	if err != nil {
		return ExpertVersion{}, err
	}
	if err := normalizeExpertConfig(&parsed); err != nil {
		return ExpertVersion{}, err
	}
	if validator, ok := s.Catalog.(expertReferenceCatalog); ok {
		if err := validator.ValidateExpertReferences(ctx, item.ScopeID, parsed); err != nil {
			return ExpertVersion{}, err
		}
	}
	if versionID != "" {
		return s.Versions.(interface {
			UpdateExpertVersion(context.Context, string, string, map[string]any) (ExpertVersion, error)
		}).UpdateExpertVersion(ctx, item.ID, versionID, expertConfigMap(parsed))
	}
	return s.Versions.CreateExpertVersion(ctx, item.ID, expertConfigMap(parsed), strings.TrimSpace(actorID))
}

func (s *ExpertService) ListVersions(ctx context.Context, expertID string) ([]ExpertVersion, error) {
	item, err := s.expert(ctx, expertID)
	if err != nil {
		return nil, err
	}
	return s.Versions.ListExpertVersions(ctx, item.ID)
}

func (s *ExpertService) PublishVersion(ctx context.Context, expertID, versionID string) (ExpertVersion, error) {
	item, err := s.expert(ctx, expertID)
	if err != nil {
		return ExpertVersion{}, err
	}
	if item.Source == "built-in" {
		return ExpertVersion{}, authorization.ErrForbidden
	}
	return s.Versions.PublishExpertVersion(ctx, item.ID, strings.TrimSpace(versionID))
}

func (s *ExpertService) DisableVersion(ctx context.Context, expertID, versionID string) (ExpertVersion, error) {
	item, err := s.expert(ctx, expertID)
	if err != nil {
		return ExpertVersion{}, err
	}
	if item.Source == "built-in" {
		return ExpertVersion{}, authorization.ErrForbidden
	}
	return s.Versions.DisableExpertVersion(ctx, item.ID, strings.TrimSpace(versionID))
}

func NewResolver(catalog ExpertCatalog, versions ExpertVersionStore) ExpertResolver {
	return ExpertResolver{Catalog: catalog, Versions: versions}
}

func (r ExpertResolver) Resolve(ctx context.Context, scopeID, expertID string) (engine.Expert, error) {
	return r.resolve(ctx, scopeID, expertID, "")
}

func (r ExpertResolver) ResolveVersion(ctx context.Context, scopeID, expertID, versionID string) (engine.Expert, error) {
	return r.resolve(ctx, scopeID, expertID, strings.TrimSpace(versionID))
}

func (r ExpertResolver) resolve(ctx context.Context, scopeID, expertID, versionID string) (engine.Expert, error) {
	scopeID, expertID = strings.TrimSpace(scopeID), strings.TrimSpace(expertID)
	if scopeID == "" || expertID == "" || r.Catalog == nil {
		return engine.Expert{}, invalid("scope_id and expert_id are required")
	}
	if !allowsScope(ctx, scopeID) {
		return engine.Expert{}, authorization.ErrForbidden
	}
	var item Expert
	var configSource map[string]any
	var err error
	visible, listErr := r.Catalog.ListExperts(ctx, scopeID)
	if listErr != nil {
		return engine.Expert{}, listErr
	}
	for _, candidate := range visible {
		if candidate.ID == expertID {
			item = candidate
			break
		}
	}
	if item.ID == "" {
		return engine.Expert{}, authorization.ErrForbidden
	}
	item, err = r.Catalog.GetExpert(ctx, item.ID)
	if err != nil {
		return engine.Expert{}, err
	}
	if len(strings.Fields(item.Name)) != 1 {
		return engine.Expert{}, invalid("Expert name must not contain whitespace")
	}
	if item.Status != "active" {
		return engine.Expert{}, invalid("Expert is not active")
	}
	if r.Versions == nil {
		return engine.Expert{}, invalid("expert version resolver is unavailable")
	}
	var published ExpertVersion
	var versionErr error
	if versionID != "" {
		reader, ok := r.Versions.(interface {
			GetExpertVersion(context.Context, string, string) (ExpertVersion, error)
		})
		if !ok {
			return engine.Expert{}, invalid("expert version resolver is unavailable")
		}
		published, versionErr = reader.GetExpertVersion(ctx, item.ID, versionID)
		if versionErr == nil && published.Status != "published" {
			versionErr = invalid("expert version is not published")
		}
	} else {
		published, versionErr = r.Versions.GetPublishedExpertVersion(ctx, item.ID)
	}
	if versionErr != nil {
		if errors.Is(versionErr, ErrNotFound) {
			return engine.Expert{}, invalid("Expert has no published version")
		}
		return engine.Expert{}, fmt.Errorf("resolve Expert version: %w", versionErr)
	}
	configSource = published.Config
	encoded, err := json.Marshal(configSource)
	if err != nil {
		return engine.Expert{}, fmt.Errorf("encode Expert config: %w", err)
	}
	config, err := parseExpertConfig(encoded)
	if err != nil {
		return engine.Expert{}, err
	}
	if err := normalizeExpertConfig(&config); err != nil {
		return engine.Expert{}, err
	}
	// Published expert versions are immutable, but their referenced skills and
	// selected objects still need a fresh authorization check for this run.
	// This prevents a previously valid version from retaining access after a
	// skill is disabled or a scope relationship changes.
	if validator, ok := r.Catalog.(expertReferenceValidator); ok {
		if err := validator.ValidateExpertReferences(ctx, scopeID, config); err != nil {
			return engine.Expert{}, err
		}
	}
	resolvedResources := []string(nil)
	if config.ScopeMode == "selected" {
		validator, ok := r.Catalog.(expertReferenceCatalog)
		if !ok {
			return engine.Expert{}, invalid("Expert reference catalog is unavailable")
		}
		resolvedResources, err = validator.ResolveExpertResources(ctx, scopeID, config)
		if err != nil {
			return engine.Expert{}, err
		}
	}
	profile := engine.Expert{
		ExpertID: item.ID, ExpertVersionID: published.ID, Revision: published.Revision, ScopeID: item.ScopeID, Name: item.Name,
		Description: config.Description, Version: config.Version,
		Instruction: config.Instruction, Capabilities: config.Capabilities,
		AllowedTools: config.AllowedTools, InputSchema: config.InputSchema,
		OutputSchema: config.OutputSchema, Enabled: config.Enabled,
		ScopeMode: config.ScopeMode, SkillBindings: toEngineSkillBindings(config.SkillBindings),
		ProjectIDs: config.ProjectIDs, ApplicationIDs: config.ApplicationIDs,
		ResourceIDs: config.ResourceIDs, ResolvedResourceIDs: resolvedResources,
	}
	profile.Version = published.Version
	return profile, nil
}

type expertConfig struct {
	Description    string          `json:"description"`
	Version        int             `json:"version"`
	Instruction    string          `json:"instruction"`
	Capabilities   []string        `json:"capabilities"`
	AllowedTools   []string        `json:"allowed_tools"`
	InputSchema    json.RawMessage `json:"input_schema"`
	OutputSchema   json.RawMessage `json:"output_schema"`
	Enabled        bool            `json:"enabled"`
	ScopeMode      string          `json:"scope_mode"`
	SkillBindings  []skillBinding  `json:"skill_bindings"`
	ProjectIDs     []string        `json:"project_ids"`
	ApplicationIDs []string        `json:"application_ids"`
	ResourceIDs    []string        `json:"resource_ids"`
}

type skillBinding struct {
	SkillID        string `json:"skill_id"`
	SkillVersionID string `json:"skill_version_id"`
}

func parseExpertConfig(encoded []byte) (expertConfig, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &raw); err != nil {
		return expertConfig{}, invalid("Expert config is invalid")
	}
	for _, legacy := range []string{"role", "domain", "worker_expert_ids"} {
		if _, exists := raw[legacy]; exists {
			return expertConfig{}, invalid("Expert config uses retired " + legacy + "")
		}
	}
	var config expertConfig
	if err := json.Unmarshal(encoded, &config); err != nil {
		return expertConfig{}, invalid("Expert config is invalid")
	}
	return config, nil
}

var expertToolNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_-]{0,119}$`)

func normalizeExpertConfig(config *expertConfig) error {
	if strings.TrimSpace(config.Instruction) == "" {
		return invalid("Expert instruction is required")
	}
	if config.Version < 1 {
		return invalid("Expert version must be positive")
	}
	if len(config.Capabilities) > 30 {
		return invalid("Expert declares at most 30 capabilities")
	}
	seen := make(map[string]struct{}, len(config.Capabilities))
	for index, capability := range config.Capabilities {
		capability = strings.TrimSpace(capability)
		if capability == "" || len(capability) > 80 {
			return invalid("Expert capability is invalid")
		}
		if _, exists := seen[capability]; exists {
			return invalid("Expert capabilities must be unique")
		}
		seen[capability] = struct{}{}
		config.Capabilities[index] = capability
	}
	if len(config.AllowedTools) > 50 {
		return invalid("Expert allows at most 50 tools")
	}
	seen = make(map[string]struct{}, len(config.AllowedTools))
	for index, name := range config.AllowedTools {
		name = strings.TrimSpace(name)
		if !expertToolNamePattern.MatchString(name) {
			return invalid("Expert contains an invalid allowed tool")
		}
		if _, exists := seen[name]; exists {
			return invalid("Expert allowed tools must be unique")
		}
		seen[name] = struct{}{}
		config.AllowedTools[index] = name
	}
	if err := validateObjectSchema(config.InputSchema); err != nil {
		return invalid("Expert input_schema must be an object schema")
	}
	if err := validateObjectSchema(config.OutputSchema); err != nil {
		return invalid("Expert output_schema must be an object schema")
	}
	if !config.Enabled {
		return invalid("Expert is disabled")
	}
	config.ScopeMode = strings.ToLower(strings.TrimSpace(config.ScopeMode))
	if config.ScopeMode == "" {
		config.ScopeMode = "inherit"
	}
	if config.ScopeMode != "inherit" && config.ScopeMode != "selected" {
		return invalid("Expert scope_mode must be inherit or selected")
	}
	if len(config.SkillBindings) > 3 || len(config.ProjectIDs) > 200 || len(config.ApplicationIDs) > 500 || len(config.ResourceIDs) > 1000 {
		return invalid("Expert selection exceeds the maximum supported size")
	}
	bindings := make([]skillBinding, 0, len(config.SkillBindings))
	seenBindings := make(map[string]struct{}, len(config.SkillBindings))
	for _, binding := range config.SkillBindings {
		binding.SkillID, binding.SkillVersionID = strings.TrimSpace(binding.SkillID), strings.TrimSpace(binding.SkillVersionID)
		if binding.SkillID == "" || binding.SkillVersionID == "" {
			return invalid("Expert skill bindings require skill_id and skill_version_id")
		}
		key := binding.SkillID + ":" + binding.SkillVersionID
		if _, exists := seenBindings[key]; exists {
			return invalid("Expert skill bindings must be unique")
		}
		seenBindings[key] = struct{}{}
		bindings = append(bindings, binding)
	}
	config.SkillBindings = bindings
	for name, values := range map[string]*[]string{
		"project": &config.ProjectIDs, "application": &config.ApplicationIDs, "resource": &config.ResourceIDs,
	} {
		seenIDs := make(map[string]struct{}, len(*values))
		normalized := make([]string, 0, len(*values))
		for _, value := range *values {
			value = strings.TrimSpace(value)
			if value == "" || len(value) > 128 {
				return invalid("Expert " + name + " selection is invalid")
			}
			if _, exists := seenIDs[value]; exists {
				return invalid("Expert " + name + " selections must be unique")
			}
			seenIDs[value] = struct{}{}
			normalized = append(normalized, value)
		}
		*values = normalized
	}
	return nil
}

func validateExpert(profile engine.Expert, scopeID string) error {
	if strings.TrimSpace(profile.ExpertID) == "" || strings.TrimSpace(profile.Name) == "" {
		return invalid("Expert expert_id and name are required")
	}
	if len(strings.Fields(profile.Name)) != 1 {
		return invalid("Expert name must not contain whitespace")
	}
	if scopeID != "" && profile.ScopeID != "" && profile.ScopeID != scopeID {
		return authorization.ErrForbidden
	}
	return normalizeExpertConfig(&expertConfig{
		Description: profile.Description, Version: profile.Version, Instruction: profile.Instruction,
		Capabilities: profile.Capabilities, AllowedTools: profile.AllowedTools,
		InputSchema: profile.InputSchema, OutputSchema: profile.OutputSchema, Enabled: profile.Enabled,
		ScopeMode: profile.ScopeMode, SkillBindings: fromEngineSkillBindings(profile.SkillBindings),
		ProjectIDs: profile.ProjectIDs, ApplicationIDs: profile.ApplicationIDs, ResourceIDs: profile.ResourceIDs,
	})
}

func expertConfigMap(config expertConfig) map[string]any {
	encoded, _ := json.Marshal(config)
	var value map[string]any
	_ = json.Unmarshal(encoded, &value)
	return value
}

func toEngineSkillBindings(bindings []skillBinding) []engine.SkillBinding {
	result := make([]engine.SkillBinding, 0, len(bindings))
	for _, binding := range bindings {
		result = append(result, engine.SkillBinding{SkillID: binding.SkillID, SkillVersionID: binding.SkillVersionID})
	}
	return result
}

func fromEngineSkillBindings(bindings []engine.SkillBinding) []skillBinding {
	result := make([]skillBinding, 0, len(bindings))
	for _, binding := range bindings {
		result = append(result, skillBinding{SkillID: binding.SkillID, SkillVersionID: binding.SkillVersionID})
	}
	return result
}

func validateObjectSchema(raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		return err
	}
	if root, ok := schema["type"]; ok && root != "object" {
		return fmt.Errorf("schema root must be object")
	}
	return nil
}
