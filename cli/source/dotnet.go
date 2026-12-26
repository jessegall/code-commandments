package source

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/walk"
)

var (
	dotnetBuilt = []string{"bin", "obj", "wwwroot/lib"}

	saysTests = regexp.MustCompile(`(?i)<IsTestProject>\s*true|"Microsoft\.NET\.Test\.Sdk"`)
)

func dotnetProjects(root string) []string {
	return walk.Files(root, Excluded{}, func(file string) bool { return strings.HasSuffix(file, ".csproj") })
}

func dotnetOutputs(root string) []string {
	var built []string
	for _, project := range dotnetProjects(root) {
		for _, folder := range dotnetBuilt {
			if walk.IsFolder(filepath.Join(filepath.Dir(project), folder)) && !slices.Contains(built, folder) {
				built = append(built, folder)
			}
		}
	}

	return built
}

func dotnetTestProjects(root string) []string {
	var folders []string
	for _, project := range dotnetProjects(root) {
		folder := filepath.Dir(project)
		name := strings.TrimSuffix(filepath.Base(project), ".csproj")
		text, _ := os.ReadFile(project)
		isTests := strings.HasSuffix(name, "Tests") || strings.HasSuffix(name, ".Test") || saysTests.Match(text)

		if relative := strings.TrimPrefix(folder, strings.TrimRight(root, "/")+"/"); isTests && relative != folder {
			folders = append(folders, relative)
		}
	}

	return folders
}
