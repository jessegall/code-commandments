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
	manifest := readJournalManifest(t)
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

func TestJournal6SkillNamesMatchTheirFilesAndIndex(t *testing.T) {
	manifest := readJournalManifest(t)
	names := map[string]bool{}
	var index string
	for _, file := range manifest.Files {
		name := strings.TrimSuffix(path.Base(file), ".md")
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(content), "---\nname: "+name+"\n") {
			t.Errorf("%s front matter must name %q", file, name)
		}
		if name == manifest.Key {
			_, index, _ = strings.Cut(string(content), "\n## PHP skills\n\n")
			continue
		}
		if !strings.HasPrefix(name, manifest.Key+"-") {
			t.Errorf("%s must start with %q", file, manifest.Key+"-")
		}
		names[name] = true
	}
	if index == "" {
		t.Fatal("opening skill is missing its PHP skills index")
	}
	for _, line := range strings.Split(strings.TrimSpace(index), "\n") {
		entry, bullet := strings.CutPrefix(line, "- `")
		name, _, labelled := strings.Cut(entry, "` — ")
		if !bullet || !labelled || !names[name] {
			t.Errorf("index entry %q must name a packaged skill once", line)
			continue
		}
		delete(names, name)
	}
	for name := range names {
		t.Errorf("index omits %q", name)
	}
}

func readJournalManifest(t *testing.T) journalManifest {
	t.Helper()
	content, err := os.ReadFile(journalManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var manifest journalManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		t.Fatal(err)
	}

	return manifest
}
