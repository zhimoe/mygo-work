package git

import (
	"context"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

const maxListedFiles = 5000

var skippedDirs = map[string]bool{
	"node_modules": true, "dist": true, "build": true, "target": true,
	"vendor": true, "obj": true, "bin": true, "__pycache__": true,
	"venv": true, "coverage": true, "Pods": true,
}

// ListFiles lists mentionable files relative to dir, honoring .gitignore in a
// repository and skipping common dependency and build folders elsewhere.
func ListFiles(ctx context.Context, dir string) ([]string, error) {
	if _, err := TopLevel(ctx, dir); err == nil {
		if out, err := runRaw(ctx, dir, "ls-files", "--cached", "--others", "--exclude-standard", "-z"); err == nil {
			return uniquePaths(out), nil
		}
	}
	return walkFiles(dir)
}

func uniquePaths(out string) []string {
	seen := make(map[string]struct{})
	files := make([]string, 0, 128)
	for _, field := range strings.Split(out, "\x00") {
		if field == "" || !filepath.IsLocal(field) {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		files = append(files, field)
	}
	sort.Strings(files)
	if len(files) > maxListedFiles {
		files = files[:maxListedFiles]
	}
	return files
}

func walkFiles(dir string) ([]string, error) {
	files := make([]string, 0, 128)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != dir && (strings.HasPrefix(name, ".") || skippedDirs[name]) {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || strings.HasPrefix(name, ".") {
			return nil
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil || !filepath.IsLocal(relative) {
			return nil
		}
		files = append(files, filepath.ToSlash(relative))
		if len(files) >= maxListedFiles {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}
