package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"
)

func TestJournal6PackageIsGeneratedFromTodaysSources(t *testing.T) {
	stale, err := generateJournal6(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range stale {
		t.Errorf("%s is stale: go run ./skill/render/generate --journal-6", file)
	}
}

func TestJournal6ManifestFilesAreRegularAndWithinPackageLimits(t *testing.T) {
	content, err := os.ReadFile(journalManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var manifest journalManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		t.Fatal(err)
	}
	if count := len(manifest.Files); count == 0 || count > 200 {
		t.Fatalf("manifest lists %d files, want 1–200", count)
	}
	directory, err := os.Lstat("skills")
	if err != nil {
		t.Fatal(err)
	}
	if !directory.IsDir() {
		t.Fatal("skills must be a directory")
	}

	seen := map[string]bool{}
	var total int64
	for _, file := range manifest.Files {
		if !fs.ValidPath(file) || path.Dir(file) != "skills" ||
			strings.HasPrefix(path.Base(file), ".") || strings.Contains(file, "\\") || path.Ext(file) != ".md" {
			t.Errorf("%q must name a Markdown file directly in skills/", file)
			continue
		}
		if seen[file] {
			t.Errorf("manifest lists %s twice", file)
			continue
		}
		seen[file] = true
		info, err := os.Lstat(file)
		if err != nil {
			t.Error(err)
			continue
		}
		if !info.Mode().IsRegular() {
			t.Errorf("%s must be a regular file", file)
			continue
		}
		if info.Size() > 256*1024 {
			t.Errorf("%s is %d bytes, over 256 KiB", file, info.Size())
		}
		total += info.Size()
	}
	if total > 1024*1024 {
		t.Errorf("package is %d bytes, over 1 MiB", total)
	}
}
