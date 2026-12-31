package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/dashboard"
	"github.com/jessegall/code-commandments/cli/doc"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/skill/render"
)

const (
	journalManifestPath = "manifest.json"
	journalRulesPath    = "rules/rules.json"
	journalPluginKey    = "code-commandments"
)

// journalManifest describes the package that Agent Journal 6 copies.
type journalManifest struct {
	Key             string           `json:"key"`
	Name            string           `json:"name"`
	Version         string           `json:"version"`
	ManifestVersion int              `json:"manifestVersion"`
	ProtocolVersion int              `json:"protocolVersion"`
	Files           []string         `json:"files"`
	Permissions     []string         `json:"permissions"`
	Checker         journalChecker   `json:"checker"`
	Tools           []journalTool    `json:"tools"`
	Profiles        []journalProfile `json:"profiles"`
	Dashboard       journalDashboard `json:"dashboard"`
}

// journalDashboard is the page the plugin draws for a project: the words on its tab, and the command that prints it from
// the newest scan.
type journalDashboard struct {
	Title   string   `json:"title"`
	Command []string `json:"command"`
}

// journalChecker tells Agent Journal which of its checkers reads the package, the words on the button that starts it,
// the command that checks a project in the image the release names, which files of a project it needs, where the project keeps its settings, which file of the package describes the
// rules, the command that says which folders of a new project to check, and the one that looks again with the words on
// the button that starts it.
type journalChecker struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Command     []string `json:"command"`
	Files       []string `json:"files"`
	Settings    string   `json:"settings"`
	Rules       string   `json:"rules"`
	Detect      []string `json:"detect"`
	DetectAgain []string `json:"detect_again"`
	DetectLabel string   `json:"detect_label"`
}

// journalProfile is an agent the plugin brings: the skills it reads first, the plugin's tools it has, and what else it
// may do.
type journalProfile struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Skills      []string `json:"skills"`
	Tools       []string `json:"tools"`
	May         []string `json:"may"`
}

func journalProfiles() []journalProfile {
	return []journalProfile{{
		Key:         render.SinCleanser,
		Name:        "Sin cleanser",
		Description: "Repairs the sins of the last scan one by one, and does nothing else.",
		Skills:      []string{"skills/" + journalPluginKey + "-" + render.SinCleanser + ".md"},
		Tools:       []string{"next", "verify", "sins"},
		May:         []string{"files.read", "files.edit", "git.commit"},
	}}
}

func generateJournal6(check bool) ([]string, error) {
	_, version, err := doc.ReadPlugin(".")
	if err != nil {
		return nil, err
	}
	documents := map[string]string{}
	for name, content := range render.SourceOnlySkills(journalPluginKey) {
		documents["skills/"+name+".md"] = content
	}
	rules, err := written(render.RuleBookOf(catalog.Engines...))
	if err != nil {
		return nil, err
	}
	documents[journalRulesPath] = rules

	detect := []string{"commandments", config.DetectCommand{}.Names()[0], "--json", "{project}"}
	manifest := journalManifest{
		Key:             journalPluginKey,
		Name:            "Code Commandments",
		Version:         version,
		ManifestVersion: 2,
		ProtocolVersion: 1,
		Files:           slices.Sorted(maps.Keys(documents)),
		Permissions:     []string{"project.read", "checks.run", "checks.run-image", "skills.publish", "profiles.publish", "tools.run", "dashboard.show"},
		Checker:         journalChecker{Key: journalPluginKey, Label: "Scan for sins", Command: []string{"commandments", "check", "{project}", "--changes={changes}", "--project={projectId}", "--progress"}, Files: filesJudged(), Settings: ".commandments/config.json", Rules: journalRulesPath, Detect: detect, DetectAgain: append(slices.Clone(detect), "--fresh"), DetectLabel: "Auto detect"},
		Tools:           journalTools(),
		Profiles:        journalProfiles(),
		Dashboard:       journalDashboard{Title: "Sins", Command: []string{"commandments", dashboard.ProjectCommand{}.Names()[0], "{input}"}},
	}
	if documents[journalManifestPath], err = written(manifest); err != nil {
		return nil, err
	}

	var stale []string
	for _, path := range slices.Sorted(maps.Keys(documents)) {
		different, err := writeDocument(path, documents[path], check)
		if err != nil {
			return nil, err
		}
		if check && different {
			stale = append(stale, path)
		}
	}

	return stale, nil
}

func filesJudged() []string {
	var patterns []string
	for _, language := range contract.Languages {
		for _, extension := range contract.ExtensionsOf(language) {
			patterns = append(patterns, "**/*."+extension)
		}
	}

	return patterns
}

// written is a document as JSON a person reads: its code and its quotes as they are, not escaped for a web page.
func written(document any) (string, error) {
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(document)

	return text.String(), err
}
