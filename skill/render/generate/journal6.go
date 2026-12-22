package main

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/jessegall/code-commandments/skill/render"
)

const journalManifestPath = "manifest.json"

// journalManifest describes the package that Agent Journal 6 copies.
type journalManifest struct {
	Key             string         `json:"key"`
	Name            string         `json:"name"`
	Version         string         `json:"version"`
	ManifestVersion int            `json:"manifestVersion"`
	ProtocolVersion int            `json:"protocolVersion"`
	Files           []string       `json:"files"`
	Permissions     []string       `json:"permissions"`
	Checks          []journalCheck `json:"checks"`
}

// journalCheck tells Agent Journal which paths to send to its checker.
type journalCheck struct {
	ID    string   `json:"id"`
	Paths []string `json:"paths"`
}

func generateJournal6(check bool) ([]string, error) {
	documents := map[string]string{}
	for name, content := range render.SourceOnlySkills() {
		documents["skills/"+name+".md"] = content
	}

	manifest := journalManifest{
		Key:             "code-commandments",
		Name:            "Code Commandments",
		Version:         "8.20.4",
		ManifestVersion: 1,
		ProtocolVersion: 1,
		Files:           slices.Sorted(maps.Keys(documents)),
		Permissions:     []string{"project.read", "checks.run", "skills.publish"},
		Checks:          []journalCheck{{ID: "php", Paths: []string{"**/*.php"}}},
	}
	content, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	documents[journalManifestPath] = string(content) + "\n"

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
