package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/cli/jsonfile"
)

const (
	keptSins = "sins"

	// placesShown keeps the whole dashboard below the megabyte the journal takes, and placesOfASin below its longest table.
	placesShown  = 2500
	placesOfASin = 1000
	pagesShown   = 400
	longestLabel = 120
	longestCell  = 160
	longestPath  = 500
)

// scanned is what the journal hands a dashboard: the newest scan of the project, none before the first.
type scanned struct {
	Check *struct {
		Files    int `json:"files"`
		Findings []struct {
			Rule  string `json:"rule"`
			Path  string `json:"path"`
			Line  int    `json:"line"`
			Text  string `json:"text"`
			IsNew bool   `json:"isNew"`
		} `json:"findings"`
	} `json:"check"`
}

// ProjectCommand draws the dashboard on the page of a project from the newest scan, which the journal hands it as a file.
type ProjectCommand struct{}

func (ProjectCommand) Names() []string { return []string{"dashboard"} }

func (ProjectCommand) Help() help.Help {
	return help.Of("Print the dashboard of a project's newest scan, for the journal to draw. Nothing is scanned.").
		Form("dashboard FILE", "the newest scan as the journal wrote it, as JSON").
		In(help.Hooks)
}

func (ProjectCommand) Run(in *cli.Input, console cli.Console) (int, error) {
	files := in.Arguments()
	if len(files) != 1 {
		return 0, &cli.InvalidConfiguration{Reason: "name the one file that holds the newest scan"}
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		return 0, err
	}
	var newest scanned
	if err := json.Unmarshal(raw, &newest); err != nil {
		return 0, fmt.Errorf("%s holds no scan: %w", files[0], err)
	}
	drawn, err := jsonfile.Compact(projectPages(newest), true)
	if err != nil {
		return 0, err
	}
	console.Say(drawn)

	return 0, nil
}

func projectPages(newest scanned) *jsonfile.Object {
	if newest.Check == nil {
		return projectDashboard(jsonfile.NewObject("overview", page("Overview", block("text", "text", "No scan yet. The sins show here after the first one."))))
	}

	var findings []Stored
	fresh := 0
	for _, found := range newest.Check.Findings {
		findings = append(findings, Stored{Sin: found.Rule, File: found.Path, Line: found.Line, Scope: found.Text})
		if found.IsNew {
			fresh++
		}
	}
	groups := bySin(findings)
	groups = groups[:min(pagesShown, len(groups))]

	pages := jsonfile.NewObject("overview", page("Overview", projectOverview(findings, groups, fresh, newest.Check.Files)...))
	for _, g := range groups {
		drawn := page(shortened(spelled(g.sin), longestLabel), sinBlocks(g, min(placesOfASin, placesShown/len(groups)))...)
		drawn.Set("parent", "overview")
		pages.Set("sin/"+g.sin, drawn)
	}
	drawn := projectDashboard(pages)
	drawn.Set("keep", jsonfile.NewObject(keptSins, len(findings)))

	return drawn
}

func projectDashboard(pages *jsonfile.Object) *jsonfile.Object {
	return jsonfile.NewObject("version", 1, "start", "overview", "pages", pages)
}

func page(title string, blocks ...any) *jsonfile.Object {
	return jsonfile.NewObject("title", title, "blocks", blocks)
}

func block(kind string, fields ...any) *jsonfile.Object {
	return jsonfile.NewObject(append([]any{"type", kind}, fields...)...)
}

func projectOverview(findings []Stored, groups []group, fresh, files int) []any {
	tone := "warn"
	if len(findings) == 0 {
		tone = "good"
	}
	holding := distinct(findings, func(s Stored) string { return s.File })
	blocks := []any{block("row", "blocks", []any{
		block("number", "label", "Sins", "value", len(findings), "tone", tone, "note", counted(len(groups), "kind")),
		block("number", "label", "New", "value", fresh, "note", "since the scan before"),
		block("number", "label", "Files with a sin", "value", holding, "note", "of "+counted(files, "file")),
	})}
	if len(findings) == 0 {
		return append(blocks, block("text", "text", "The newest scan found no sins."), block("trend", "title", "Sins over time", "of", keptSins, "lessIsBetter", true))
	}

	bars := []any{}
	for _, g := range groups {
		bars = append(bars, jsonfile.NewObject("label", shortened(spelled(g.sin), longestLabel), "value", g.count(), "note", counted(len(g.files), "file"), "open", "sin/"+g.sin))
	}

	return append(blocks,
		block("trend", "title", "Sins over time", "of", keptSins, "lessIsBetter", true),
		block("bars", "title", "Sins by kind", "items", bars),
	)
}

func sinBlocks(g group, most int) []any {
	facts := []any{}
	if rule, shipped := definitionOf(g.sin); shipped {
		for _, fact := range [][2]string{{"What it is", rule.Description}, {"How to fix it", rule.Suggestion}, {"When it is none", rule.Unless}} {
			if fact[1] != "" {
				facts = append(facts, block("card", "title", fact[0], "blocks", []any{block("text", "text", fact[1])}))
			}
		}
	}

	rows := []any{}
	for _, file := range g.filesByCount() {
		places := g.found[file]
		sort.SliceStable(places, func(i, j int) bool { return places[i].Line < places[j].Line })
		for _, place := range places {
			if len(rows) < most {
				rows = append(rows, jsonfile.NewObject("path", shortened(file, longestPath), "line", place.Line, "text", shortened(place.Scope, longestCell)))
			}
		}
	}
	title := "Where"
	if len(rows) < g.count() {
		title = "Where: the first " + grouped(len(rows)) + " of " + grouped(g.count())
	}

	return append(facts, block("table", "title", title, "columns", []any{
		jsonfile.NewObject("key", "path", "label", "File", "type", "path"),
		jsonfile.NewObject("key", "line", "label", "Line", "type", "number"),
		jsonfile.NewObject("key", "text", "label", "What"),
	}, "rows", rows))
}

func counted(count int, thing string) string {
	if count == 1 {
		return "1 " + thing
	}

	return grouped(count) + " " + thing + "s"
}

// grouped is a count with a comma between its thousands, as the journal writes one.
func grouped(count int) string {
	digits := strconv.Itoa(count)
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "," + digits[at:]
	}

	return digits
}

var capitals = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// spelled is a rule's name as the shipped rules write theirs: a project may name its own after a class.
func spelled(rule string) string {
	return strings.ToLower(capitals.ReplaceAllString(strings.TrimSuffix(rule, "Detector"), "$1-$2"))
}

func shortened(text string, most int) string {
	if letters := []rune(text); len(letters) > most {
		return string(letters[:most-1]) + "…"
	}

	return text
}
