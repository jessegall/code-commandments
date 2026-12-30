package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/contract"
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
		isSkill := path.Dir(file) == "skills" && path.Ext(file) == ".md"
		if !fs.ValidPath(file) || strings.HasPrefix(path.Base(file), ".") || strings.Contains(file, "\\") || !isSkill && file != manifest.Checker.Rules {
			t.Errorf("%q must name a Markdown file directly in skills/, or the rules", file)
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
		if file == manifest.Checker.Rules {
			continue
		}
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
		if !slices.ContainsFunc(manifest.Profiles, func(profile journalProfile) bool { return slices.Contains(profile.Skills, file) }) {
			names[name] = true
		}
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

func TestTheJournal6ManifestAsksOnlyForWhatTheJournalKnows(t *testing.T) {
	manifest := readJournalManifest(t)
	for _, permission := range manifest.Permissions {
		if !slices.Contains([]string{"project.read", "checks.run", "checks.run-image", "skills.publish", "profiles.publish", "tools.run", "dashboard.show"}, permission) {
			t.Errorf("the journal refuses a package that asks for %q", permission)
		}
	}
	if len(manifest.Tools) > 0 && !slices.Contains(manifest.Permissions, "tools.run") {
		t.Error("a package with tools has to ask for tools.run")
	}
	if checker := manifest.Checker; checker.Key != manifest.Key || len(checker.Files) == 0 || checker.Settings == "" || !slices.Contains(manifest.Files, checker.Rules) {
		t.Errorf("the checker does not say what it reads, or names rules the package does not hold: %+v", checker)
	}
	for _, label := range []string{manifest.Checker.Label, manifest.Checker.DetectLabel} {
		if label == "" || len(label) > 30 {
			t.Errorf("the journal shows no button named %q: it takes 1 to 30 characters", label)
		}
	}
	if detect := manifest.Checker.Detect; !slices.Equal(detect, []string{"commandments", "detect-folders", "--json", "{project}"}) {
		t.Errorf("the journal asks the folders of a new project with %v", detect)
	}
	if again := manifest.Checker.DetectAgain; !slices.Equal(again, []string{"commandments", "detect-folders", "--json", "{project}", "--fresh"}) {
		t.Errorf("the journal looks for the folders again with %v", again)
	}
}

func TestTheJournal6CheckerAsksForTheFilesOfEveryLanguageInAnyFolder(t *testing.T) {
	files := readJournalManifest(t).Checker.Files
	for _, language := range contract.Languages {
		for _, extension := range contract.ExtensionsOf(language) {
			if !slices.Contains(files, "**/*."+extension) {
				t.Errorf("a .%s file of %s is never checked", extension, contract.Label(language))
			}
		}
	}
	for _, pattern := range files {
		if folder, _, _ := strings.Cut(pattern, "*."); folder != "**/" {
			t.Errorf("%q fixes a folder, which only the project's own config may", pattern)
		}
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
