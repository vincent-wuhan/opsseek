package skill

import (
	"bytes"
	"strings"
	"testing"
)

const testSkillDocument = "---\nname: demo-skill\ndescription: Inspect application evidence.\nmetadata:\n  version: \"1.0.0\"\n  author: example\nallowed-tools: Read Bash(git:*)\nx-extension:\n  enabled: true\n---\n# Investigation\nRead [tool docs](references/tools.md).\n"

func TestParseDocumentPreservesStandardMetadata(t *testing.T) {
	parsed, err := ParseDocument([]byte(testSkillDocument))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.FrontMatter.Name != "demo-skill" || parsed.FrontMatter.Metadata["version"] != "1.0.0" || *parsed.FrontMatter.AllowedTools != "Read Bash(git:*)" {
		t.Fatalf("unexpected metadata: %#v", parsed.FrontMatter)
	}
	if parsed.FrontMatter.Fields["x-extension"] == nil || !strings.Contains(parsed.Body, "# Investigation") {
		t.Fatalf("lost extension or body: %#v", parsed)
	}
	if parsed.ContentSHA256 != contentHash([]byte(testSkillDocument)) {
		t.Fatal("hash must cover original bytes")
	}
	crlf := strings.ReplaceAll(testSkillDocument, "\n", "\r\n")
	windows, err := ParseDocument([]byte("\ufeff" + crlf))
	if err != nil || windows.Body != parsed.Body {
		t.Fatalf("BOM/CRLF: %v %#v", err, windows)
	}
	if windows.ContentSHA256 == parsed.ContentSHA256 {
		t.Fatal("raw source changes must change hash")
	}
}

func TestParseDocumentAllowsMinimalStandardWithoutSchemas(t *testing.T) {
	parsed, err := ParseDocument([]byte("---\nname: a\ndescription: minimal\n---"))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Body != "" || parsed.FrontMatter.AllowedTools != nil {
		t.Fatal("omitted tools must remain distinct from an empty restriction")
	}
}

func TestParseDocumentPreservesEmptyCompatibility(t *testing.T) {
	parsed, err := ParseDocument([]byte("---\nname: a\ndescription: minimal\ncompatibility: ''\n---"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := parsed.FrontMatter.Fields["compatibility"]; !ok || parsed.FrontMatter.Compatibility != "" {
		t.Fatalf("empty compatibility was not preserved: %#v", parsed.FrontMatter)
	}
}

func TestParseDocumentRejectsInvalidBoundary(t *testing.T) {
	for name, raw := range map[string]string{
		"missing frontmatter":   "# SKILL",
		"unclosed":              "---\nname: demo",
		"root list":             "---\n- a\n---",
		"uppercase name":        "---\nname: Demo\ndescription: test\n---",
		"double hyphen":         "---\nname: demo--skill\ndescription: test\n---",
		"long name":             "---\nname: " + strings.Repeat("a", 65) + "\ndescription: test\n---",
		"empty description":     "---\nname: demo\ndescription: '  '\n---",
		"long description":      "---\nname: demo\ndescription: " + strings.Repeat("测", 1025) + "\n---",
		"duplicate field":       "---\nname: demo\nname: other\ndescription: test\n---",
		"duplicate nested":      "---\nname: demo\ndescription: test\nx: {a: 1, a: 2}\n---",
		"numeric key":           "---\nname: demo\ndescription: test\nx: {1: test}\n---",
		"alias":                 "---\nname: demo\ndescription: test\nx: &x [*x]\n---",
		"metadata types":        "---\nname: demo\ndescription: test\nmetadata: {version: 1.0}\n---",
		"tools array":           "---\nname: demo\ndescription: test\nallowed-tools: [Read]\n---",
		"too much nesting":      "---\nname: demo\ndescription: test\nx: " + strings.Repeat("[", 34) + "0" + strings.Repeat("]", 34) + "\n---",
		"non finite number":     "---\nname: demo\ndescription: test\nx: .nan\n---",
		"oversized frontmatter": "---\nname: demo\ndescription: test\nx: " + strings.Repeat("a", maxFrontMatterBytes) + "\n---",
		"NUL":                   testSkillDocument + "\x00",
		"invalid UTF8":          testSkillDocument + "\xff",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseDocument([]byte(raw)); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	if _, err := ParseDocument(bytes.Repeat([]byte("a"), MaxSkillFileBytes+1)); err == nil {
		t.Fatal("expected size limit")
	}
}
