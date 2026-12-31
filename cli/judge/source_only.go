package judge

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/bridge"
	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/engine/php"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/walk"
)

// sourceReportVersion is the version of the report's shape: it goes up when a reader of the last one would misread it.
const sourceReportVersion = 1

// Why a rule was skipped, or a file was not checked.
const (
	readsBeyondOneFile = "reads-beyond-one-file"
	packageNotRequired = "package-not-required"
	ruleFailed         = "rule-failed"
	fileMissing        = "file-missing"
	fileNotPHP         = "file-not-php"
	fileUnreadable     = "file-unreadable"
	fileOutside        = "file-outside-project"
)

type sourceOutcome string

const (
	sourcePassed     sourceOutcome = "passed"
	sourceFindings   sourceOutcome = "findings"
	sourceIncomplete sourceOutcome = "incomplete"
)

// SourceOnly judges changed PHP files by reading their source alone: it runs no code of the project, so it loads no
// autoloader, no rule of the project's own and none of its settings.
type SourceOnly struct {
	Version string
}

// changedFile is a file to check and the first and last line of each changed part; no parts is the whole file.
type changedFile struct {
	Path  string   `json:"path"`
	Lines [][2]int `json:"lines"`
}

func (f changedFile) holds(line int) bool {
	return len(f.Lines) == 0 || slices.ContainsFunc(f.Lines, func(part [2]int) bool { return part[0] <= line && line <= part[1] })
}

// with is this file with the changed parts of the other too.
func (f changedFile) with(other changedFile) changedFile {
	if len(f.Lines) == 0 || len(other.Lines) == 0 {
		return changedFile{Path: f.Path}
	}

	return changedFile{Path: f.Path, Lines: slices.Concat(f.Lines, other.Lines)}
}

type skippedRule struct {
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

type uncheckedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type sourceFinding struct {
	ID   string `json:"id"`
	Rule string `json:"rule"`
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type sourceRules struct {
	Checked []string      `json:"checked"`
	Skipped []skippedRule `json:"skipped"`
}

type sourceFiles struct {
	Checked   []string        `json:"checked"`
	Unchecked []uncheckedFile `json:"unchecked"`
}

// sourceReport says what one run checked, what it could not check and why, and what it found.
type sourceReport struct {
	Version  int           `json:"version"`
	Checker  string        `json:"checker"`
	Revision string        `json:"revision"`
	Mode     string        `json:"mode"`
	Outcome  sourceOutcome `json:"outcome"`
	Complete bool          `json:"complete"`
	Rules    sourceRules   `json:"rules"`
	Files    sourceFiles   `json:"files"`
	// Languages is only in the report of a whole project: one that reads source alone reads PHP and nothing else.
	Languages []languageRead  `json:"languages,omitzero"`
	Findings  []sourceFinding `json:"findings"`
}

func emptyReport(mode, version string) sourceReport {
	return sourceReport{
		Version: sourceReportVersion, Checker: version, Revision: builtFrom(), Mode: mode,
		Rules:    sourceRules{Checked: []string{}, Skipped: []skippedRule{}},
		Files:    sourceFiles{Checked: []string{}, Unchecked: []uncheckedFile{}},
		Findings: []sourceFinding{},
	}
}

func (SourceOnly) Names() []string {
	return []string{"check-source"}
}

func (SourceOnly) Help() help.Help {
	return help.Of("Check changed PHP files by reading their source alone, and print a JSON report of every rule and file checked or skipped. No code of the project runs. Exit code 0 when the report is complete, whatever it found, and 3 when it is incomplete.").
		Form("check-source <project> --changes=FILE", "check the files FILE names, as [{\"path\": \"app/Order.php\", \"lines\": [[3, 9]]}]; without lines the whole file is checked").
		Option("--changes=FILE", "the JSON file with the changed files, their paths relative to the project")
}

func (s SourceOnly) Run(in *cli.Input, console cli.Console) (int, error) {
	project, given := in.FirstArgument()
	changes, named := in.Option("changes")
	if !given || !named {
		return 0, &cli.InvalidConfiguration{Reason: "check-source needs a project folder and --changes=FILE"}
	}
	absolute, err := filepath.Abs(project)
	if err != nil {
		return 0, err
	}
	root, err := walk.Resolved(absolute)
	if err != nil {
		return 0, err
	}
	changed, err := changedFilesIn(changes)
	if err != nil {
		return 0, err
	}
	report, err := s.check(root, changed, console)
	if err != nil {
		return 0, err
	}
	written, err := json.Marshal(report)
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(console.Out, string(written))
	if !report.Complete {
		return aRuleCouldNotRun, nil
	}

	return 0, nil
}

func changedFilesIn(path string) ([]changedFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	changed := []changedFile{}
	if err := json.Unmarshal(raw, &changed); err != nil {
		return nil, &cli.InvalidConfiguration{Reason: "--changes holds no list of files: " + err.Error()}
	}

	return changed, nil
}

func (s SourceOnly) check(root string, changed []changedFile, console cli.Console) (sourceReport, error) {
	report := emptyReport("source-only", s.Version)
	byPath := map[string]changedFile{}
	for _, file := range changed {
		path, reason := sourceFileIn(root, file.Path)
		if reason != "" {
			report.Files.Unchecked = append(report.Files.Unchecked, uncheckedFile{file.Path, reason})
			continue
		}
		if held, twice := byPath[path]; twice {
			file = held.with(file)
		}
		byPath[path] = file
	}

	selected, skipped := sourceRulesFor(root)
	report.Rules.Skipped = skipped
	var judgement Judgement
	if len(byPath) > 0 {
		codebase, err := readSourceOnly(byPath)
		if err != nil {
			return sourceReport{}, err
		}
		for _, file := range codebase.Files() {
			if file.Unread != "" || file.Errors > 0 {
				report.Files.Unchecked = append(report.Files.Unchecked, uncheckedFile{byPath[file.Path].Path, fileUnreadable})
				continue
			}
			report.Files.Checked = append(report.Files.Checked, byPath[file.Path].Path)
		}
		tasks := make([]Task, len(selected))
		for i, detector := range selected {
			tasks[i] = Task{detector, codebase}
		}
		judgement = Run(tasks, runtime.GOMAXPROCS(0), cli.NewProgress(console.Err), console.Err)
	}

	for _, detector := range selected {
		name := catalog.Name(detector)
		if slices.Contains(judgement.Skipped, name) {
			report.Rules.Skipped = append(report.Rules.Skipped, skippedRule{name, ruleFailed})
			continue
		}
		report.Rules.Checked = append(report.Rules.Checked, name)
	}
	for _, finding := range judgement.Findings {
		file, isChanged := byPath[finding.File]
		if isChanged && file.holds(finding.Line) {
			report.Findings = append(report.Findings, sourceFinding{Rule: finding.Detector, Path: file.Path, Line: finding.Line, Text: finding.Rule()})
		}
	}

	return report.settled().identified(root), nil
}

// settled is the report in a fixed order with its outcome: findings when there are any, else incomplete when a file or
// a rule of the set could not be checked. A rule left out by the mode itself was never promised.
func (r sourceReport) settled() sourceReport {
	slices.Sort(r.Rules.Checked)
	slices.Sort(r.Files.Checked)
	slices.SortFunc(r.Rules.Skipped, func(a, b skippedRule) int { return strings.Compare(a.Rule, b.Rule) })
	slices.SortFunc(r.Findings, func(a, b sourceFinding) int {
		if a.Path != b.Path {
			return strings.Compare(a.Path, b.Path)
		}
		if a.Line != b.Line {
			return a.Line - b.Line
		}

		return cmp.Or(strings.Compare(a.Rule, b.Rule), strings.Compare(a.Text, b.Text))
	})
	r.Complete = len(r.Files.Unchecked) == 0 &&
		!slices.ContainsFunc(r.Languages, func(read languageRead) bool { return read.Reason != "" }) &&
		!slices.ContainsFunc(r.Rules.Skipped, func(skipped skippedRule) bool { return skipped.Reason == ruleFailed })
	switch {
	case len(r.Findings) > 0:
		r.Outcome = sourceFindings
	case !r.Complete:
		r.Outcome = sourceIncomplete
	default:
		r.Outcome = sourcePassed
	}

	return r
}

// identified gives each finding an id that stays when other lines move: its rule, its path, the code of its line, and a
// number for the ones that are equal in all of those.
func (r sourceReport) identified(root string) sourceReport {
	written := map[string][]string{}
	seen := map[string]int{}
	for at, found := range r.Findings {
		lines, isRead := written[found.Path]
		if !isRead {
			content, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(found.Path)))
			lines = strings.Split(string(content), "\n")
			written[found.Path] = lines
		}
		code := ""
		if found.Line > 0 && found.Line <= len(lines) {
			code = strings.TrimSpace(lines[found.Line-1])
		}
		key := strings.Join([]string{found.Rule, found.Path, code}, "\x00")
		seen[key]++
		sum := sha256.Sum256(fmt.Appendf(nil, "%s\x00%d", key, seen[key]))
		r.Findings[at].ID = hex.EncodeToString(sum[:8])
	}

	return r
}

// sourceFileIn is the real path of a changed file, or why it is not checked. A link that leads out of the project is
// outside it.
func sourceFileIn(root, path string) (string, string) {
	if filepath.IsLocal(path) && (filepath.Ext(path) != ".php" || strings.HasSuffix(path, ".blade.php")) {
		return "", fileNotPHP
	}

	return projectFileIn(root, path)
}

func projectFileIn(root, path string) (string, string) {
	if !filepath.IsLocal(path) {
		return "", fileOutside
	}
	real, err := walk.Resolved(filepath.Join(root, path))
	if errors.Is(err, os.ErrNotExist) {
		return "", fileMissing
	}
	if err != nil {
		return "", fileUnreadable
	}
	if held, err := filepath.Rel(root, real); err != nil || !filepath.IsLocal(held) {
		return "", fileOutside
	}
	if info, err := os.Stat(real); err != nil || !info.Mode().IsRegular() {
		return "", fileUnreadable
	}

	return real, ""
}

// sourceRulesFor is the rule set of this mode, the shipped PHP rules that answer from one file, and why each other PHP
// rule is left out.
func sourceRulesFor(root string) ([]rule.Detector, []skippedRule) {
	installed := config.InstalledIn(root)
	var selected []rule.Detector
	skipped := []skippedRule{}
	for _, detector := range rule.Of(catalog.PHP) {
		switch {
		case rule.ReadsBeyondOneFile(detector):
			skipped = append(skipped, skippedRule{catalog.Name(detector), readsBeyondOneFile})
		case len(config.Packaged([]rule.Detector{detector}, installed)) == 0:
			skipped = append(skipped, skippedRule{catalog.Name(detector), packageNotRequired})
		default:
			selected = append(selected, detector)
		}
	}

	return selected, skipped
}

func readSourceOnly(byPath map[string]changedFile) (*engine.Codebase, error) {
	arguments := []string{"--source-only"}
	for path := range byPath {
		arguments = append(arguments, path)
	}
	slices.Sort(arguments[1:])
	stream, err := php.Here().Stream(arguments...)
	if err != nil {
		return nil, err
	}

	stream.WrittenBy = bridge.PHPIdentity() + " " + arguments[0]

	return engine.Load(stream), nil
}

// builtFrom is the commit this binary was built from, or none when the build did not record it.
func builtFrom() string {
	built, _ := debug.ReadBuildInfo()
	if built == nil {
		return ""
	}
	for _, setting := range built.Settings {
		if setting.Key == "vcs.revision" {
			return setting.Value
		}
	}

	return ""
}
