package skill

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

type archiveEntry struct {
	name    string
	content string
	mode    fs.FileMode
}

func zipSkills(t *testing.T, entries ...archiveEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, item := range entries {
		header := &zip.FileHeader{Name: item.name, Method: zip.Deflate}
		header.SetMode(item.mode)
		f, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(item.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func tarSkills(t *testing.T, entries ...archiveEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	w := tar.NewWriter(gz)
	for _, item := range entries {
		kind := byte(tar.TypeReg)
		if item.mode&fs.ModeSymlink != 0 {
			kind = tar.TypeSymlink
		}
		if item.mode.IsDir() {
			kind = tar.TypeDir
		}
		size := int64(len(item.content))
		if kind != tar.TypeReg {
			size = 0
		}
		if err := w.WriteHeader(&tar.Header{Name: item.name, Mode: 0600, Typeflag: kind, Size: size}); err != nil {
			t.Fatal(err)
		}
		if size > 0 {
			if _, err := w.Write([]byte(item.content)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func hasIssue(item Package, code string) bool {
	return slices.ContainsFunc(item.Issues, func(issue PackageIssue) bool { return issue.Code == code })
}

func TestParsePackagesPortableArchivesAndOriginalBytes(t *testing.T) {
	entries := []archiveEntry{
		{"repository/skills/demo-skill/SKILL.md", testSkillDocument, 0},
		{"repository/skills/demo-skill/references/tools.md", "# Actual tools\r\n", 0},
		{"repository/skills/demo-skill/assets/binary.dat", "\x00\xff", 0},
		{"repository/skills/demo-skill/examples/incident.md", "# Example\n", 0},
		{"repository/skills/demo-skill/scripts/check.sh", "exit 99", 0755},
		{"repository/README.md", "not imported", 0},
	}
	var digest string
	for _, test := range []struct {
		name string
		raw  []byte
	}{
		{"skills.zip", zipSkills(t, entries...)}, {"example.skill", zipSkills(t, entries...)}, {"repo.tgz", tarSkills(t, entries...)},
	} {
		t.Run(test.name, func(t *testing.T) {
			packages, err := ParsePackages(test.name, test.raw)
			if err != nil {
				t.Fatal(err)
			}
			if len(packages) != 1 || packages[0].HasErrors() {
				t.Fatalf("unexpected packages: %#v", packages)
			}
			item := packages[0]
			if len(item.Files) != 5 || hasIssue(item, "missing_reference") || !hasIssue(item, "script_not_executable") {
				t.Fatalf("incomplete package: %#v", item)
			}
			if item.Files[0].Path != "SKILL.md" || !bytes.Equal(item.Files[0].Content, []byte(testSkillDocument)) {
				t.Fatal("source was not preserved")
			}
			if digest != "" && digest != item.SHA256 {
				t.Fatal("same content in different archives must have same package hash")
			}
			digest = item.SHA256
		})
	}
}

func TestParsePackagesSingleFileAndPerCandidateErrors(t *testing.T) {
	packages, err := ParsePackages("SKILL.md", []byte(testSkillDocument))
	if err != nil || len(packages) != 1 || !hasIssue(packages[0], "missing_reference") {
		t.Fatalf("single: %v %#v", err, packages)
	}
	raw := zipSkills(t,
		archiveEntry{"demo-skill/SKILL.md", testSkillDocument, 0},
		archiveEntry{"broken/SKILL.md", "invalid", 0},
	)
	packages, err = ParsePackages("demo.zip", raw)
	if err != nil || len(packages) != 2 || !packages[0].HasErrors() || packages[1].HasErrors() {
		t.Fatalf("candidate errors: %v %#v", err, packages)
	}
}

func TestParsePackagesRejectsUnsafeArchives(t *testing.T) {
	for name, entries := range map[string][]archiveEntry{
		"parent":         {{"../SKILL.md", testSkillDocument, 0}},
		"absolute":       {{"/demo/SKILL.md", testSkillDocument, 0}},
		"windows":        {{"C:\\demo\\SKILL.md", testSkillDocument, 0}},
		"duplicate":      {{"SKILL.md", testSkillDocument, 0}, {"./SKILL.md", testSkillDocument, 0}},
		"case collision": {{"SKILL.md", testSkillDocument, 0}, {"skill.md", testSkillDocument, 0}},
		"file parent":    {{"demo", "file", 0}, {"demo/SKILL.md", testSkillDocument, 0}},
		"symlink":        {{"SKILL.md", testSkillDocument, fs.ModeSymlink}},
		"deep":           {{strings.Repeat("dir/", 17) + "SKILL.md", testSkillDocument, 0}},
		"large file":     {{"SKILL.md", strings.Repeat("a", MaxPackageFileBytes+1), 0}},
	} {
		t.Run(name, func(t *testing.T) {
			for _, raw := range [][]byte{zipSkills(t, entries...), tarSkills(t, entries...)} {
				if _, err := ParsePackages("unsafe", raw); err == nil {
					t.Fatal("unsafe archive accepted")
				}
			}
		})
	}
	if _, err := ParsePackages("archive.tar", []byte("unknown")); err == nil {
		t.Fatal("unknown format")
	}
	if _, err := ParsePackages("archive.zip", zipSkills(t, archiveEntry{"README.md", "none", 0})); err == nil {
		t.Fatal("missing SKILL.md")
	}
	if _, err := ParsePackages("SKILL.md", make([]byte, MaxImportBytes+1)); err == nil {
		t.Fatal("upload size limit")
	}
	raw := tarSkills(t, archiveEntry{"SKILL.md", testSkillDocument, 0})
	if _, err := ParsePackages("archive.tgz", raw[:len(raw)-4]); err == nil {
		t.Fatal("truncated gzip")
	}
	raw[len(raw)-8] ^= 0xff
	if _, err := ParsePackages("archive.tgz", raw); err == nil {
		t.Fatal("gzip checksum not checked")
	}
}

func TestParsePackagesReportsAmbiguityAndReadiness(t *testing.T) {
	for name, entries := range map[string][]archiveEntry{
		"name_mismatch":    {{"wrong/SKILL.md", testSkillDocument, 0}},
		"duplicate_name":   {{"one/demo-skill/SKILL.md", testSkillDocument, 0}, {"two/demo-skill/SKILL.md", testSkillDocument, 0}},
		"nested_skill":     {{"SKILL.md", testSkillDocument, 0}, {"demo-skill/SKILL.md", testSkillDocument, 0}},
		"empty_body":       {{"SKILL.md", "---\nname: minimal\ndescription: test\n---", 0}},
		"unsafe_reference": {{"SKILL.md", testSkillDocument + "[secret](../outside)", 0}},
	} {
		t.Run(name, func(t *testing.T) {
			packages, err := ParsePackages("test.zip", zipSkills(t, entries...))
			if err != nil {
				t.Fatal(err)
			}
			if !hasIssue(packages[0], name) {
				t.Fatalf("missing %s: %#v", name, packages)
			}
		})
	}
}

func TestParsePackagesCountsDirectoriesAndAggregateBytes(t *testing.T) {
	entries := make([]archiveEntry, 0, MaxPackageEntries+1)
	for i := 0; i <= MaxPackageEntries; i++ {
		entries = append(entries, archiveEntry{strings.Repeat("a", 1) + string(rune(0x400+i)) + "/", "", fs.ModeDir})
	}
	for _, raw := range [][]byte{zipSkills(t, entries...), tarSkills(t, entries...)} {
		if _, err := ParsePackages("too-many", raw); err == nil {
			t.Fatal("entry count limit")
		}
	}
	entries = nil
	for i := 0; i < 9; i++ {
		entries = append(entries, archiveEntry{string(rune('a' + i)), strings.Repeat("x", MaxPackageFileBytes), 0})
	}
	for _, raw := range [][]byte{zipSkills(t, entries...), tarSkills(t, entries...)} {
		if _, err := ParsePackages("too-large", raw); err == nil {
			t.Fatal("aggregate limit")
		}
	}
}

func FuzzParsePackages(f *testing.F) {
	f.Add("SKILL.md", []byte(testSkillDocument))
	f.Add("x.zip", []byte("PK\x03\x04"))
	f.Fuzz(func(t *testing.T, name string, raw []byte) {
		if len(raw) > MaxSkillFileBytes || len(name) > 1024 {
			t.Skip()
		}
		_, _ = ParsePackages(name, raw)
	})
}
