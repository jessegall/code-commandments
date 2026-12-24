// Command generate writes every skills/commandments/<slug>/ from the catalog: each skill's hand-written lesson as its SKILL.md, and the reference documents beside it.
package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	_ "github.com/jessegall/code-commandments/registry"
	"github.com/jessegall/code-commandments/skill"
	"github.com/jessegall/code-commandments/skill/render"
)

const published = "skills/commandments"

func main() {
	check := slices.Contains(os.Args[1:], "--check")
	journalStale, err := generateJournal6(check)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗", err)
		os.Exit(1)
	}
	if len(journalStale) > 0 {
		fmt.Fprintln(os.Stderr, "✗ Stale Agent Journal 6 package (run the generator with `--journal-6`):")
		for _, path := range journalStale {
			fmt.Fprintln(os.Stderr, "  -", path)
		}
		os.Exit(1)
	}
	if slices.Contains(os.Args[1:], "--journal-6") {
		fmt.Println("✓ Agent Journal 6 package is current.")

		return
	}

	key, keyed := writtenFrom(published)
	if keyed == nil && alreadyWrittenFrom(key) {
		fmt.Println("✓ All SKILL.md are current — nothing the skills are written from has changed.")

		return
	}

	stale, written, err := generate(published, check)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗", err)
		os.Exit(1)
	}
	if !check {
		if keyed == nil {
			rememberWrittenFrom(key)
		} else {
			forgetWrittenFrom()
		}
		fmt.Printf("SKILL.md regenerated (%d written, %d skills).\n", written, len(skill.All()))

		return
	}
	if len(stale) == 0 {
		if keyed == nil {
			rememberWrittenFrom(key)
		}
		fmt.Println("✓ All SKILL.md are current.")

		return
	}
	forgetWrittenFrom()
	fmt.Fprintln(os.Stderr, "✗ Stale SKILL.md (run `composer sins`):")
	for _, file := range stale {
		fmt.Fprintln(os.Stderr, "  -", file)
	}
	os.Exit(1)
}

func generate(into string, check bool) (stale []string, written int, err error) {
	for _, teaching := range skill.All() {
		slug := teaching.Definition().Slug
		folder := filepath.Join(into, slug)
		documents := render.Documents(teaching)
		for _, name := range slices.Sorted(maps.Keys(documents)) {
			path := filepath.Join(folder, name)
			different, err := writeDocument(path, documents[name], check)
			if err != nil {
				return nil, written, err
			}
			if !different {
				continue
			}
			if check {
				stale = append(stale, filepath.Join(slug, name))
				continue
			}
			written++
		}
		leftovers, _ := filepath.Glob(filepath.Join(folder, "reference", "*.md"))
		for _, path := range leftovers {
			if _, generated := documents[filepath.Join("reference", filepath.Base(path))]; generated {
				continue
			}
			if check {
				stale = append(stale, filepath.Join(slug, "reference", filepath.Base(path))+" (orphaned)")
				continue
			}
			if err := os.Remove(path); err != nil {
				return nil, written, err
			}
			written++
		}
	}
	slices.Sort(stale)

	return stale, written, nil
}

func writeDocument(path, content string, check bool) (bool, error) {
	if current, err := os.ReadFile(path); err == nil && string(current) == content {
		return false, nil
	}
	if check {
		return true, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}

	return true, os.WriteFile(path, []byte(content), 0o644)
}
