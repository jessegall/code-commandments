// Command parity prints what the Go frontend detectors find under a path, its PHP read too for what the server publishes, one `file:line [Detector]` a line, sorted: the form a scan's findings are compared in.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/engine/frontend"
	"github.com/jessegall/code-commandments/engine/php"
	_ "github.com/jessegall/code-commandments/registry"
	"github.com/jessegall/code-commandments/rule"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: parity <path>")
		os.Exit(2)
	}
	scripts, err := frontend.Here().Stream(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	server, err := php.Here().Stream(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	project, err := filepath.Abs(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	codebase := engine.Load(scripts, server)
	codebase.Scanned(os.Args[1])
	codebase.Rooted(project)
	var lines []string
	for _, detector := range rule.OnePerSin(append(rule.Of(catalog.Vue), rule.Of(catalog.TypeScript)...)) {
		for _, finding := range detector.Find(codebase) {
			lines = append(lines, fmt.Sprintf("%s [%s]", finding.Location(), catalog.Name(detector)))
		}
	}
	slices.Sort(lines)
	for _, line := range slices.Compact(lines) {
		fmt.Println(line)
	}
}
