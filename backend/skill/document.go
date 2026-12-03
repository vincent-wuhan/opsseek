package skill

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

var skillNamePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

const maxFrontMatterBytes = 64 << 10

// ParseDocument reads standard SKILL.md without requiring platform metadata,
// SemVer, schemas or a particular Markdown structure. It performs no I/O.
func ParseDocument(raw []byte) (ParsedDocument, error) {
	if len(raw) > MaxSkillFileBytes || !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) {
		return ParsedDocument{}, invalid("SKILL.md must be UTF-8 text within the size limit")
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) < 3 || lines[0] != "---" {
		return ParsedDocument{}, invalid("SKILL.md requires YAML frontmatter")
	}
	closing := 1
	for closing < len(lines) && strings.TrimSpace(lines[closing]) != "---" {
		closing++
	}
	if closing == len(lines) {
		return ParsedDocument{}, invalid("SKILL.md frontmatter is not closed")
	}
	front := strings.Join(lines[1:closing], "\n")
	if len(front) > maxFrontMatterBytes {
		return ParsedDocument{}, invalid("SKILL.md frontmatter exceeds 64 KiB")
	}
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(front), &node); err != nil {
		return ParsedDocument{}, invalid(fmt.Sprintf("invalid SKILL.md frontmatter: %v", err))
	}
	if len(node.Content) != 1 || node.Content[0].Kind != yaml.MappingNode {
		return ParsedDocument{}, invalid("SKILL.md frontmatter must be a mapping")
	}
	if err := validateYAMLNode(&node, 0); err != nil {
		return ParsedDocument{}, err
	}
	var fields map[string]any
	if err := node.Decode(&fields); err != nil {
		return ParsedDocument{}, invalid(fmt.Sprintf("invalid SKILL.md fields: %v", err))
	}
	// Extensions are retained, but must remain safe to persist as JSON.
	if _, err := json.Marshal(fields); err != nil {
		return ParsedDocument{}, invalid("SKILL.md fields must be JSON-compatible values")
	}
	name, _ := fields["name"].(string)
	description, _ := fields["description"].(string)
	if len(name) > 64 || !skillNamePattern.MatchString(name) {
		return ParsedDocument{}, invalid("name must contain 1–64 lowercase letters, digits or single internal hyphens")
	}
	if strings.TrimSpace(description) == "" || utf8.RuneCountInString(description) > 1024 {
		return ParsedDocument{}, invalid("description must contain 1–1024 characters")
	}
	fm := FrontMatter{Name: name, Description: description, Fields: fields}
	for _, key := range []string{"license", "compatibility", "allowed-tools"} {
		value, exists := fields[key]
		if !exists {
			continue
		}
		str, ok := value.(string)
		if !ok {
			return ParsedDocument{}, invalid(key + " must be a string")
		}
		switch key {
		case "license":
			fm.License = str
		case "compatibility":
			if utf8.RuneCountInString(str) > 500 {
				return ParsedDocument{}, invalid("compatibility must contain at most 500 characters")
			}
			fm.Compatibility = str
		case "allowed-tools":
			fm.AllowedTools = &str
		}
	}
	if value, exists := fields["metadata"]; exists {
		metadata, ok := value.(map[string]any)
		if !ok {
			return ParsedDocument{}, invalid("metadata must be a string mapping")
		}
		fm.Metadata = make(map[string]string, len(metadata))
		for key, value := range metadata {
			str, ok := value.(string)
			if !ok {
				return ParsedDocument{}, invalid("metadata values must be strings")
			}
			fm.Metadata[key] = str
		}
		if displayName := strings.TrimSpace(fm.Metadata["display"]); displayName != "" && utf8.RuneCountInString(displayName) > 100 {
			return ParsedDocument{}, invalid("metadata.display must contain at most 100 characters")
		}
	}
	return ParsedDocument{FrontMatter: fm, Body: strings.Join(lines[closing+1:], "\n"), ContentSHA256: contentHash(raw)}, nil
}

func validateYAMLNode(node *yaml.Node, depth int) error {
	if depth > 32 || node.Kind == yaml.AliasNode || node.Anchor != "" {
		return invalid("SKILL.md YAML aliases, anchors or nesting beyond 32 levels are unsupported")
	}
	if node.Kind == yaml.MappingNode {
		seen := make(map[string]bool)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.Tag != "!!str" || seen[key.Value] {
				return invalid("SKILL.md YAML keys must be unique strings")
			}
			seen[key.Value] = true
		}
	}
	for _, child := range node.Content {
		if err := validateYAMLNode(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func contentHash(raw []byte) string {
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}
