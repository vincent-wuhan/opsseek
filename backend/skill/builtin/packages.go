package builtin

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"opsseek/backend/skill"
)

//go:embed all:packages
var packageFiles embed.FS

// Packages returns the platform's standard skills after running the same
// parser and validation used for uploaded skill archives.
func Packages() ([]skill.Package, error) {
	entries, err := fs.ReadDir(packageFiles, "packages")
	if err != nil {
		return nil, fmt.Errorf("read built-in skills: %w", err)
	}
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		root := path.Join("packages", entry.Name())
		err = fs.WalkDir(packageFiles, root, func(filename string, item fs.DirEntry, walkErr error) error {
			if walkErr != nil || item.IsDir() {
				return walkErr
			}
			content, readErr := packageFiles.ReadFile(filename)
			if readErr != nil {
				return readErr
			}
			entry, createErr := writer.Create(strings.TrimPrefix(filename, "packages/"))
			if createErr != nil {
				return createErr
			}
			_, writeErr := entry.Write(content)
			return writeErr
		})
		if err != nil {
			return nil, fmt.Errorf("read built-in skill %s: %w", entry.Name(), err)
		}
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	packages, err := skill.ParsePackages("opsseek-builtins.zip", archive.Bytes())
	if err != nil {
		return nil, fmt.Errorf("parse built-in skills: %w", err)
	}
	return packages, nil
}
