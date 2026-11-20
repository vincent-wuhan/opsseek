package skill

import (
	"encoding/json"
	"time"
)

const Kind = "Skill"

type Skill struct {
	ID         string    `json:"id"`
	ScopeID    string    `json:"scope_id"`
	Name       string    `json:"name"`
	Identifier string    `json:"identifier"`
	Category   string    `json:"category"`
	Tags       []string  `json:"tags"`
	Maintainer string    `json:"maintainer"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

const (
	CategoryDiagnosis    = "diagnosis"
	CategoryMonitoring   = "monitoring"
	CategoryOptimization = "optimization"
	CategoryMaintenance  = "maintenance"
)

// FrontMatter contains portable Agent Skills fields, never Scope or grants.
// Fields preserves extensions; the original SKILL.md is the source of truth.
type FrontMatter struct {
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	License       string            `json:"license,omitempty"`
	Compatibility string            `json:"compatibility,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	AllowedTools  *string           `json:"allowed_tools,omitempty"`
	Fields        map[string]any    `json:"fields"`
}

type ParsedDocument struct {
	FrontMatter   FrontMatter `json:"frontmatter"`
	Body          string      `json:"body"`
	ContentSHA256 string      `json:"content_sha256"`
}

type ToolSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type Manifest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Instruction string `json:"instruction"`
}

type Version struct {
	ID           string          `json:"id"`
	SkillID      string          `json:"skill_id"`
	Version      int             `json:"version"`
	Manifest     Manifest        `json:"manifest"`
	InputSchema  json.RawMessage `json:"input_schema"`
	OutputSchema json.RawMessage `json:"output_schema"`
	Tools        []ToolSpec      `json:"tools"`
	RiskLevel    string          `json:"risk_level"`
	Status       string          `json:"status"`
	CreatedBy    *string         `json:"created_by,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	PublishedAt  *time.Time      `json:"published_at,omitempty"`
}

type CreateVersionInput struct {
	SkillID      string
	Manifest     Manifest
	InputSchema  json.RawMessage
	OutputSchema json.RawMessage
	Tools        []ToolSpec
	RiskLevel    string
	CreatedBy    string
}

type Default struct {
	ScopeID        string    `json:"scope_id"`
	SkillID        string    `json:"skill_id"`
	SkillVersionID string    `json:"skill_version_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
