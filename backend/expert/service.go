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
	var config expertConfig
	if err := json.Unmarshal(encoded, &config); err != nil {
		return Expert{}, invalid("Expert config is invalid")
	}
	if err := validateExpertConfig(config); err != nil {
		return Expert{}, err
	}
	if !allowsScope(ctx, input.ScopeID) {
		return Expert{}, authorization.ErrForbidden
	}
	return writer.CreateExpert(ctx, input)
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
	item, err := s.expert(ctx, expertID)
	if err != nil {
		return ExpertVersion{}, err
	}
	if item.Status != "active" {
		return ExpertVersion{}, invalid("Expert is not active")
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		return ExpertVersion{}, invalid("Expert config is invalid")
	}
	var parsed expertConfig
	if err := json.Unmarshal(encoded, &parsed); err != nil {
		return ExpertVersion{}, invalid("Expert config is invalid")
	}
	if err := validateExpertConfig(parsed); err != nil {
		return ExpertVersion{}, err
	}
	return s.Versions.CreateExpertVersion(ctx, item.ID, config, strings.TrimSpace(actorID))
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
	return s.Versions.PublishExpertVersion(ctx, item.ID, strings.TrimSpace(versionID))
}

func (s *ExpertService) DisableVersion(ctx context.Context, expertID, versionID string) (ExpertVersion, error) {
	item, err := s.expert(ctx, expertID)
	if err != nil {
		return ExpertVersion{}, err
	}
	return s.Versions.DisableExpertVersion(ctx, item.ID, strings.TrimSpace(versionID))
}

func NewResolver(catalog ExpertCatalog, versions ExpertVersionStore) ExpertResolver {
	return ExpertResolver{Catalog: catalog, Versions: versions}
}

func (r ExpertResolver) Resolve(ctx context.Context, scopeID, expertID string) (engine.Expert, error) {
	scopeID, expertID = strings.TrimSpace(scopeID), strings.TrimSpace(expertID)
	if scopeID == "" || expertID == "" || r.Catalog == nil {
		return engine.Expert{}, invalid("scope_id and expert_id are required")
	}
	var item Expert
	var configSource map[string]any
	var err error
	item, err = r.Catalog.GetExpert(ctx, expertID)
	if err != nil {
		return engine.Expert{}, err
	}
	if !allowsScope(ctx, item.ScopeID) {
		return engine.Expert{}, authorization.ErrForbidden
	}
	if len(strings.Fields(item.Name)) != 1 {
		return engine.Expert{}, invalid("Expert name must not contain whitespace")
	}
	configSource = item.Config
	if item.Status != "active" {
		return engine.Expert{}, invalid("Expert is not active")
	}
	if item.ScopeID != scopeID && !allowsScope(ctx, item.ScopeID) {
		return engine.Expert{}, authorization.ErrForbidden
	}
	publishedVersion := 0
	if r.Versions != nil {
		if published, versionErr := r.Versions.GetPublishedExpertVersion(ctx, item.ID); versionErr == nil {
			configSource = published.Config
			publishedVersion = published.Version
		} else if !errors.Is(versionErr, ErrNotFound) {
			return engine.Expert{}, fmt.Errorf("resolve Expert version: %w", versionErr)
		}
	}
	encoded, err := json.Marshal(configSource)
	if err != nil {
		return engine.Expert{}, fmt.Errorf("encode Expert config: %w", err)
	}
	var config expertConfig
	if err := json.Unmarshal(encoded, &config); err != nil {
		return engine.Expert{}, invalid("Expert config is invalid")
	}
	config.Role = strings.ToLower(strings.TrimSpace(config.Role))
	config.Domain = strings.TrimSpace(config.Domain)
	for index := range config.WorkerExpertIDs {
		config.WorkerExpertIDs[index] = strings.TrimSpace(config.WorkerExpertIDs[index])
	}
	if err := validateExpertConfig(config); err != nil {
		return engine.Expert{}, err
	}
	profile := engine.Expert{
		ExpertID: item.ID, ScopeID: item.ScopeID, Name: item.Name,
		Description: config.Description, Version: config.Version,
		Instruction: config.Instruction, Capabilities: config.Capabilities,
		AllowedTools: config.AllowedTools, InputSchema: config.InputSchema,
		OutputSchema: config.OutputSchema, Enabled: config.Enabled,
		Role: config.Role, Domain: config.Domain,
		WorkerExpertIDs: config.WorkerExpertIDs,
	}
	if profile.Role == "" {
		profile.Role = "worker"
	}
	if publishedVersion > 0 {
		profile.Version = publishedVersion
	}
	return profile, nil
}

type expertConfig struct {
	Description     string          `json:"description"`
	Version         int             `json:"version"`
	Instruction     string          `json:"instruction"`
	Capabilities    []string        `json:"capabilities"`
	AllowedTools    []string        `json:"allowed_tools"`
	InputSchema     json.RawMessage `json:"input_schema"`
	OutputSchema    json.RawMessage `json:"output_schema"`
	Enabled         bool            `json:"enabled"`
	Role            string          `json:"role"`
	Domain          string          `json:"domain"`
	WorkerExpertIDs []string        `json:"worker_expert_ids"`
}

var expertToolNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_-]{0,119}$`)

func validateExpertConfig(config expertConfig) error {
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
	for _, capability := range config.Capabilities {
		capability = strings.TrimSpace(capability)
		if capability == "" || len(capability) > 80 {
			return invalid("Expert capability is invalid")
		}
		if _, exists := seen[capability]; exists {
			return invalid("Expert capabilities must be unique")
		}
		seen[capability] = struct{}{}
	}
	if len(config.AllowedTools) > 50 {
		return invalid("Expert allows at most 50 tools")
	}
	seen = make(map[string]struct{}, len(config.AllowedTools))
	for _, name := range config.AllowedTools {
		name = strings.TrimSpace(name)
		if !expertToolNamePattern.MatchString(name) {
			return invalid("Expert contains an invalid allowed tool")
		}
		if _, exists := seen[name]; exists {
			return invalid("Expert allowed tools must be unique")
		}
		seen[name] = struct{}{}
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
	role := strings.TrimSpace(config.Role)
	explicitRole := role != ""
	if role == "" {
		role = "worker"
	}
	config.Role = role
	if role != "worker" && role != "manager" {
		return invalid("Expert role must be worker or manager")
	}
	if role == "worker" && explicitRole && strings.TrimSpace(config.Domain) == "" {
		return invalid("worker Expert domain is required")
	}
	if role == "worker" && len(config.WorkerExpertIDs) > 0 {
		return invalid("worker Expert cannot configure dispatch")
	}
	if len(config.Domain) > 100 {
		return invalid("Expert domain is too long")
	}
	if role == "manager" {
		if len(config.AllowedTools) > 0 {
			return invalid("manager Expert cannot directly allow resource tools")
		}
		if len(config.WorkerExpertIDs) == 0 || len(config.WorkerExpertIDs) > 10 {
			return invalid("manager Expert must configure between 1 and 10 worker experts")
		}
		seenWorkers := make(map[string]struct{}, len(config.WorkerExpertIDs))
		for _, id := range config.WorkerExpertIDs {
			id = strings.TrimSpace(id)
			if id == "" || len(id) > 128 {
				return invalid("manager Expert worker expert id is required")
			}
			if _, exists := seenWorkers[id]; exists {
				return invalid("manager Expert worker experts must be unique")
			}
			seenWorkers[id] = struct{}{}
		}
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
	return validateExpertConfig(expertConfig{
		Description: profile.Description, Version: profile.Version, Instruction: profile.Instruction,
		Capabilities: profile.Capabilities, AllowedTools: profile.AllowedTools,
		InputSchema: profile.InputSchema, OutputSchema: profile.OutputSchema, Enabled: profile.Enabled,
		Role: profile.Role, Domain: profile.Domain,
		WorkerExpertIDs: profile.WorkerExpertIDs,
	})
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
