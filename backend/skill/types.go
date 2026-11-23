package skill

import (
	"time"
)

const Kind = "Skill"

type Skill struct {
	ID               string    `json:"id"`
	ScopeID          string    `json:"scope_id"`
	Name             string    `json:"name"`
	Identifier       string    `json:"identifier"`
	Description      string    `json:"description"`
	Source           string    `json:"source"`
	DefaultVersionID string    `json:"default_version_id"`
	Category         string    `json:"category"`
	Tags             []string  `json:"tags"`
	Maintainer       string    `json:"maintainer"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// SkillPatch changes management metadata only. Portable skill content remains
// inside the versioned SKILL.md package.
type SkillPatch struct {
	Identifier *string
	Category   *string
	Tags       *[]string
	Status     *string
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

type Version struct {
	ID              string         `json:"id"`
	SkillID         string         `json:"skill_id"`
	SourceVersionID string         `json:"source_version_id,omitempty"`
	Version         int            `json:"version"`
	Document        ParsedDocument `json:"document"`
	ContentSHA256   string         `json:"content_sha256"`
	Origin          string         `json:"origin"`
	ReleaseNote     string         `json:"release_note,omitempty"`
	Issues          []PackageIssue `json:"issues"`
	Files           []PackageFile  `json:"files"`
	Status          string         `json:"status"`
	CreatedBy       *string        `json:"created_by,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	PublishedAt     *time.Time     `json:"published_at,omitempty"`
}

type CreateVersionInput struct {
	SkillID         string
	VersionID       string
	SourceVersionID string
	ReleaseNote     string
	Files           []FileInput
	CreatedBy       string
}

type FileInput struct {
	Path    string `json:"path"`
	Content []byte `json:"content"`
}

type ImportSelection struct {
	Root       string `json:"root"`
	SkillID    string `json:"skill_id,omitempty"`
	Identifier string `json:"identifier,omitempty"`
}

type ImportInput struct {
	ScopeID    string
	Filename   string
	Content    []byte
	Selections []ImportSelection
}

type packageImport struct {
	Package         Package
	SkillID         string
	Identifier      string
	Source          string
	SourceVersionID string
	ReleaseNote     string
}

type Default struct {
	ScopeID        string    `json:"scope_id"`
	SkillID        string    `json:"skill_id"`
	SkillVersionID string    `json:"skill_version_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
