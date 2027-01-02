package judge

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/cli/checklist"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/cores"
	"github.com/jessegall/code-commandments/cli/custom"
	"github.com/jessegall/code-commandments/cli/dashboard"
	"github.com/jessegall/code-commandments/cli/git"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/cli/ledger"
	"github.com/jessegall/code-commandments/cli/natural"
	"github.com/jessegall/code-commandments/cli/reported"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/scope"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/skill"
	"github.com/jessegall/code-commandments/walk"
)

const aRuleCouldNotRun = 3

// Command is `judge`: scan a codebase and report its sins, grouped by the skill that fixes each.
type Command struct {
	Scaffoldable map[string]string

	In string

	Reading func(sources scan.Sources) (*engine.Codebase, error)

	Spending func(Spent)

	Edited scope.Edits

	Telling func(Told)

	Only []string
}

// Spent is where the time of one judging went: reading the sources and running the rules over them.
type Spent struct {
	ReadMs int64
	RuleMs int64
	Rules  int
}

func (c Command) folder() (string, error) {
	if c.In != "" {
		return c.In, nil
	}

	return os.Getwd()
}

func (c Command) read(sources scan.Sources) (*engine.Codebase, error) {
	if c.Reading != nil && sources.Count(source.Languages...) > 0 {
		return c.Reading(sources)
	}

	return sources.Load()
}

func (Command) Names() []string {
	return []string{"judge"}
}

func (Command) Help() help.Help {
	return help.Of("Scan a codebase and report its sins, grouped by the skill that fixes each. Exit code 1 when sins are found, 3 when a rule could not run, 4 when another run was already reading the project.").
		Form("judge [path]", "scan a folder, or one file read with the folder it sits in — or, with none, the source roots declared in .commandments/config.json").
		Form("judge --list", "list every detector, grouped by skill").
		Option("--list", "list every detector grouped by the skill that fixes it, and run none of them").
		Option("--skill=NAME", "only run detectors for one skill (group), e.g. spatie-data").
		Option("--sin=NAME", "only run detectors matching any named sin (lenient match), repeated or comma-separated").
		Option("--tag=TAG", "only run the project's own rules carrying one of these tags, repeated or comma-separated, e.g. --tag testing").
		Option("--exclude=A,B", "skip findings in paths containing any fragment").
		Option("--one-file-rules", "run only the rules that answer from one file, naming the rest as not asked; "+
			"the running service uses it when the tree cannot answer the whole question").
		Adopt(scope.Options()).
		Option("--parallel=N", "judge on N cores at once (default: 4 when the computer has them to spare, else 2; 1 = one at a time)").
		Option("--ignore-package-requirements", "keep package-gated rules even if this project lacks the package (cross-project calibration)").
		Option("--checklist=FILE", "write the checklist here (default: your session's sins/sins.md, in .commandments/sessions/<id>/ or the journal plugin's data folder)").
		Option("--no-checklist", "print only, don't write the checklist file").
		Option("--progress", "say how far the run is on standard error, as the percentage terminals know (OSC 9;4)").
		Option("--benchmark", "time each detector and print the slowest").
		Option("--profile=FILE", "write a CPU profile of the whole judging, the read included, to FILE, read with `go tool pprof`").
		Option("--rule-profile=FILE", "time each detector as --benchmark does, ask every rule in full, no remembered answer, and write each rule's checks to FILE "+
			"as tab-separated lines: how often each was asked, its own and total time, and how it answered").
		Note("With no [path], judge scans the source roots declared under \"paths\" in " +
			".commandments/config.json — auto-detected on first run from your composer.json PSR-4 map (plus " +
			"app/src), so scaffolding like database/, storage/ and config/ is not judged. Run `commandments config " +
			"reindex` to re-detect them, or pass an explicit [path] to scan it directly. Add a path under " +
			"\"exclude\" to subtract it from ANY run: that tree is not read at all, so nothing in it is " +
			"ever reported or rewritten. One rule may be let in anyway with a \"judges\" call under it in " +
			"\"configure\" — `{\"configure\": {\"NoRawSqlDetector\": [{\"judges\": [\"tests\"]}]}}` reads tests/ for " +
			"that rule and no other.").
		Note("A rule that BREAKS is skipped so the rest of the run survives — but the run is not green: it " +
			"names the rules that could not run and exits 3 (rather than 0) when nothing else was found, " +
			"because a run missing a rule has not judged what that rule judges. A bridge that stops partway " +
			"is treated the same: the files it read and every other language are judged, and the run names it.").
		Note("A judge typed in a terminal runs at once and draws what it is doing from its first moment, also in a " +
			"project whose agent journal has this plugin installed: only the runs that journal's agents start wait " +
			"their turn in its queue.").
		Note("Judge writes a Markdown checklist into your session folder (the run prints the exact path). " +
			"A full scan is slow, so judge ONCE and work that file line-by-line, deleting each line as you fix its sin; re-run judge at the end to confirm. Files marked @code-commandments-generated are skipped — they are regenerated, not hand-authored.")
}

func (c Command) Run(in *cli.Input, direct cli.Console) (int, error) {
	if in.HasFlag(cli.ProgressFlag) {
		signal := cli.SignalProgress(direct.Err)
		defer signal.Done()
		direct.Err = signal.Stream()
	}
	_, limited := cores.ContainerMemory()
	tidyLess(limited)
	progress := cli.NewProgress(direct.Err)
	console := progress.Above(direct)
	progress.Status("starting")
	defer progress.Finish()

	cwd, err := c.folder()
	if err != nil {
		return 0, err
	}

	space := workspace.At(workspace.ProjectRoot(cwd), "")
	worklist := worklistSpace(space, cwd)
	options := optionsOf(in, worklist)

	options.path = within(cwd, options.path)

	if options.list {
		return list(cwd, console)
	}

	if remembered, keeps := RememberedFor(space.Root(), console.Warn); keeps && c.Reading == nil {
		progress.Status("recalling what was judged before")
		remembered.Load()
		defer remembered.Save()
	}

	if extra, named := in.Argument(1); named {
		return help.Usage(console.Err, c, "judge takes one path; "+extra+" would never be judged. Name a folder that holds both, or run judge once for each."), nil
	}

	info, err := os.Stat(options.path)
	if err != nil {
		console.Warn("✗ Nothing to judge at " + options.path)

		return 2, nil
	}

	file := ""
	if !info.IsDir() {
		file, options.path = options.path, filepath.Dir(options.path)
	}

	progress.Status("loading the rules")
	project, err := config.Load(cwd)
	if err != nil {
		return 0, err
	}

	installed := config.InstalledIn(options.path)
	if options.ignore {
		installed = config.Everything
	}

	enabled, err := project.Enabled(installed)
	if err != nil {
		return 0, err
	}

	own := custom.InForce(cwd)
	console.Warn(append(own.Warnings(project), own.MoveNotice()...)...)
	enabled = append(enabled, own.Enabled(project)...)
	options.unreadableRules = own.Unreadable

	selected := selectFrom(enabled, options.skill, options.sinQueries, options.tags)
	if len(c.Only) > 0 {
		if selected, err = named(selected, c.Only); err != nil {
			return 0, err
		}
	}

	if options.oneFileRules {
		selected = slices.DeleteFunc(slices.Clone(selected), rule.ReadsBeyondOneFile)
	}

	if len(selected) == 0 {
		console.Warn("✗ No detector matched --skill=" + options.skill + " --sin=" + strings.Join(options.sinQueries, ",") + " --tag=" + strings.Join(options.tags, ","))

		return 2, nil
	}
	for _, detector := range selected {
		if detector.Sin().Definition().Name != "lone-implementer-interface" {
			continue
		}
		var engines []catalog.Engine
		if several, judgesSeveral := detector.(rule.Several); judgesSeveral {
			engines = several.Engines()
		} else if detectorEngine, known := rule.EngineOf(detector); known {
			engines = []catalog.Engine{detectorEngine}
		}
		for _, engine := range engines {
			reasons := project.ContractReasons[engine]
			for _, name := range slices.Sorted(maps.Keys(reasons)) {
				fmt.Fprintf(console.Err, "Public contract %s: %s\n", name, reasons[name])
			}
		}
	}

	configuredAt := options.path
	if c.In != "" {
		configuredAt = c.In
	}

	judged, err := config.Load(configuredAt)
	if err != nil {
		return 0, err
	}
	if missing, isMissing := config.MissingAt(configuredAt); isMissing {
		console.Warn("⚠ There is no config at " + missing + ", so every rule is on and only the built-in folders are left out. A worktree is judged by the config of the project it belongs to, so that has to be readable from here.")
	}

	judged = judged.Judging(selected)
	if c.Telling != nil {
		judged = judged.LeftAsIs()
	}

	progress.Status("choosing the files")
	targets, err := c.Edited.Scope(in.Raw(), options.path, worklist, judged.Excluded)

	if cli.Timed() {
		fmt.Fprintf(console.Err, "· the scope was built over %s, leaving out %v\n", options.path, judged.Excluded)
	}

	if scope.IsUnavailable(err) {
		console.Warn(err.Error())

		return 2, nil
	}

	if file != "" {
		targets = targets.NarrowedTo(file)
	}

	if options.pathGiven {
		targets = targets.And(givenFolder(options.path))
	}

	return c.judge(options, selected, judged, targets, space, progress, console)
}

func (c Command) judge(options options, selected []rule.Detector, judged config.Config, targets scope.Scope, space workspace.Workspace, progress *cli.Progress, console cli.Console) (int, error) {
	defer profiled(options.profile, console)()
	defer rulesProfiled(options.ruleProfile, console)()
	if !options.parallelGiven {
		options.parallel = judged.Parallel
	}
	if options.parallel <= 0 {
		options.parallel = cores.ToSpare()
	}

	if targets.IsEmpty() {
		deleteChecklist(options.checklist)

		return choseNone(targets, console), nil
	}

	roots, err := sourceRoots(options, judged)
	if err != nil {
		return 0, err
	}

	languages := languagesFor(selected, judged, options.path)

	if ofNoLanguage(targets, languages) {
		deleteChecklist(options.checklist)

		return choseNone(targets, console), nil
	}

	languages = source.Reaching(slices.Collect(maps.Keys(targets.Files())), languages)

	progress.Status("listing the files")
	parsing, counted := time.Now(), engine.Counted()

	sources := scan.Walk(roots, judged.Exclusions(options.path)).Only(languages...).ReadingAtOnce(judged.ReadAtOnce)

	walked, withTheirReads := sources, false
	if len(targets.Files()) > 0 {
		if standing := standOnTheTree(selected); len(standing) > 0 {
			sayWhyTheWholeTreeIsRead(standing, len(selected), len(targets.Files()), console)
		} else {
			sources = sources.JustThese(targets.Includes)
			withTheirReads = slices.ContainsFunc(selected, func(detector rule.Detector) bool { return catalog.IsCrossFile(detector) })
		}
	}

	whole, byProject := wholeAndByProject(selected)

	read := sources.Only(slices.DeleteFunc(slices.Clone(languages), scan.ReadInUnits)...)
	progress.Plan(read.Bridged())
	codebase, err := c.read(read.Reporting(progress.Phase("reading")))
	if err == nil && withTheirReads {
		read = walked.JustThese(readByTargetsOr(codebase, targets.Includes)).Only(slices.DeleteFunc(slices.Clone(languages), scan.ReadInUnits)...)
		codebase, err = c.read(read.Reporting(progress.Phase("reading what they read")))
	}
	parseSeconds := time.Since(parsing).Seconds()
	var incomplete scan.Incomplete
	if errors.As(err, &incomplete) {
		err = nil
	}
	if err != nil {
		progress.Finish()

		return 0, err
	}

	readOnly, err := readOnlyRoots(options, judged)
	if err != nil {
		progress.Finish()

		return 0, err
	}
	codebase = reportingOutside(codebase, readOnly)

	progress.Restart(len(whole))

	tasks := make([]Task, len(whole))

	for i, detector := range whole {
		tasks[i] = Task{detector, codebase}
	}

	judging := time.Now()
	judgement := c.run(tasks, options, progress, parseSeconds, console)
	judgement.Skipped = joined(judgement.Skipped, incomplete.Bridges...)
	judgement.Skipped = joined(judgement.Skipped, readNothing(read, codebase)...)
	csharpFiles := 0

	if len(byProject) > 0 {
		projects, files, err := c.judgeUnits(sources, byProject, options, progress, console)
		if err != nil {
			return 0, err
		}

		judgement.Findings = append(judgement.Findings, projects.Findings...)
		judgement.Skipped = joined(judgement.Skipped, projects.Skipped...)
		csharpFiles = files
	}
	judgingTook, work := time.Since(judging), engine.Since(counted)

	progress.Status("sorting what was found")
	targets = targets.WithParsedFiles(codebase.Files())
	judgement.Findings = keep(asWalked(outside(judgement.Findings, readOnly), sources.GivenOf()), options.exclude, targets, judged)

	if space.IsJournalDriven() && c.Telling == nil {
		if err := dashboard.Record(space, judgement.Findings, judgedPaths(targets, sources)); err != nil {
			return 0, err
		}
		defer func() {
			if err := dashboard.Schedule(space); err != nil {
				console.Warn("· could not start the dashboard refresh: " + err.Error())
			}
		}()
	}

	active, filed, readRecord := apart(space.Root(), judgement.Findings)
	if !readRecord {
		console.Warn("✗ " + reported.Path(space.Root()) + " could not be read, so every reported sin is judged as " +
			"an active one. Put it back as the record it was, or delete it and report what is still wrong again.")
	}
	judgement.Findings = active
	progress.Finish()
	cli.SayJudged(console.Err, judging.Sub(parsing), judgingTook, len(judgement.Findings), work)

	skipped := Skipped(joined(judgement.Skipped, options.unreadableRules...))
	if c.Telling != nil {
		c.Telling(Told{Rules: selected, Skipped: skipped, Findings: judgement.Findings, Files: judgedPaths(targets, sources), Languages: readOf(sources, codebase, csharpFiles)})

		return 0, nil
	}

	if len(judgement.Findings) == 0 {
		if len(filed) == 0 {
			deleteChecklist(options.checklist)
		}

		scanned := judgedFiles(sources, csharpFiles, scannedLanguages(selected))
		chosen := scanned
		if targets.IsScoped() {
			chosen = sources.Within(targets, scannedLanguages(selected)...)
		}
		if targets.IsScoped() && chosen == 0 {
			return choseNone(targets, console), nil
		}

		console.Say(skipped.Verdict(nothingActive(filed) + " in " + judgedCount(targets, chosen, scanned)))
		console.Say(unseenNote(targets)...)

		for _, target := range options.checklist {
			if len(filed) > 0 {
				write(target, NewReport(options.path, nil, c.Scaffoldable, skipped).Reporting(filed).Checklist(), space, console)
			}
		}

		if skipped.IsEmpty() {
			return 0, nil
		}

		console.Say(skipped.Console())

		return aRuleCouldNotRun, nil
	}

	report := NewReport(options.path, judgement.Findings, c.Scaffoldable, skipped).Saying(saying(selected)).Reporting(filed)
	if cli.Watched() {
		console.Say(report.Said())
	} else {
		console.Say(report.Console())
	}

	if journal := os.Getenv(cli.JournalReport); journal != "" {
		if err := atomic.Write(journal, string(report.Journal())); err != nil {
			console.Warn("✗ The journal's report could not be written: " + err.Error())
		}
	}
	console.Say(unseenNote(targets)...)

	for _, target := range options.checklist {
		write(target, report.Checklist(), space, console)
	}

	return 1, nil
}

func nothingActive(filed []Reported) string {
	if len(filed) == 0 {
		return "No sins found"
	}

	return "No active sins, " + natural.Counted(len(filed), "reported finding") + " aside,"
}

const chosenNoneInUnseen = 2

func choseNone(targets scope.Scope, console cli.Console) int {
	if len(targets.Unseen()) == 0 {
		return console.Say("\033[32m✓ Nothing to judge: no source file under the path is among " + targets.ChosenBy() + ".\033[0m")
	}
	console.Warn("✗ Nothing was judged: no source file under the path is among " + targets.ChosenBy() + ". Only the repository the path lies in was asked; the repositories under it were not: " + strings.Join(targets.Unseen(), ", ") + ". Name one: --branch=<repo>:<branch> or --pr=<repo>#<n>.")

	return chosenNoneInUnseen
}

func judgedCount(targets scope.Scope, chosen, scanned int) string {
	files := strconv.Itoa(chosen) + " " + plural(chosen, "file", "files")
	if !targets.IsScoped() {
		return files
	}
	if targets.ChosenBy() == "" {
		return files + " of " + strconv.Itoa(scanned) + " read"
	}

	return files + ", " + targets.ChosenBy() + ", of " + strconv.Itoa(scanned) + " read"
}

func unseenNote(targets scope.Scope) []string {
	if len(targets.Unseen()) == 0 {
		return nil
	}

	return []string{"Not looked into: " + strings.Join(targets.Unseen(), ", ") + ", repositories of their own under the path; name one with --branch=<repo>:<branch> or --pr=<repo>#<n>."}
}

func plural(count int, one, many string) string {
	if count == 1 {
		return one
	}

	return many
}

func saying(selected []rule.Detector) map[string]string {
	says := map[string]string{}
	for _, each := range selected {
		definition := each.Sin().Definition()
		says[definition.Name] = definition.Description
	}

	return says
}

func (c Command) run(tasks []Task, options options, progress *cli.Progress, parseSeconds float64, console cli.Console) Judgement {
	if !options.benchmark {
		judging := time.Now()
		before := engine.Counted()
		judgement := c.ran(tasks, options.parallel, progress, console.Err)
		progress.Finish()
		cli.SayWork(console, engine.Since(before))
		countedTheWork(options.path, engine.Since(before))

		if c.Spending != nil {
			c.Spending(Spent{ReadMs: int64(parseSeconds * 1000), RuleMs: time.Since(judging).Milliseconds(), Rules: len(tasks)})
		}

		return judgement
	}

	judgement, profiles := Benchmark(tasks, console.Err)
	progress.Finish()
	fmt.Fprint(console.Err, Profiles(profiles, parseSeconds))

	return judgement
}

func (c Command) ran(tasks []Task, parallel int, progress *cli.Progress, warn io.Writer) Judgement {
	if c.Telling != nil {
		return sparing(tasks, roomForAnalyses(debug.SetMemoryLimit(-1)), progress, warn)
	}

	return Run(tasks, parallel, progress, warn)
}

func selectFrom(list []rule.Detector, skill string, sinQueries, tags []string) []rule.Detector {
	var kept []rule.Detector

	for _, detector := range list {
		definition := detector.Sin().Definition()

		if skill != "" && !matchesSkill(detector, skill) {
			continue
		}

		if len(sinQueries) > 0 && !slices.ContainsFunc(sinQueries, definition.Scopes) {
			continue
		}

		if len(tags) > 0 && !carriesOneOf(detector, tags) {
			continue
		}

		kept = append(kept, detector)
	}

	return kept
}

func named(list []rule.Detector, names []string) ([]rule.Detector, error) {
	isNamed := func(detector rule.Detector, name string) bool {
		known := append(detector.Sin().Definition().Names(), catalog.Name(detector))

		return slices.ContainsFunc(known, func(each string) bool { return catalog.Normalise(each) == catalog.Normalise(name) })
	}
	for _, name := range names {
		if !slices.ContainsFunc(list, func(detector rule.Detector) bool { return isNamed(detector, name) }) {
			return nil, &cli.InvalidConfiguration{Reason: "no rule that is turned on is named " + name}
		}
	}

	return slices.DeleteFunc(slices.Clone(list), func(detector rule.Detector) bool {
		return !slices.ContainsFunc(names, func(name string) bool { return isNamed(detector, name) })
	}), nil
}

func matchesSkill(detector rule.Detector, query string) bool {
	teaching := detector.Sin().Definition().Skill.Definition()
	needle := catalog.Normalise(query)
	if strings.Contains(catalog.Normalise(teaching.Slug), needle) {
		return true
	}
	subject, shared := strings.CutPrefix(teaching.Slug, "shared/")
	engine, known := rule.EngineOf(detector)
	if !shared || !known {
		return false
	}
	if strings.Contains(catalog.Normalise(string(engine)+"/"+subject), needle) {
		return true
	}
	return slices.ContainsFunc(teaching.Related, func(related skill.Relation) bool {
		return strings.HasPrefix(related.Slug, string(engine)+"/") && catalog.Normalise(related.Slug) == needle
	})
}

func sinQueriesOf(in *cli.Input) []string {
	var queries []string
	for _, option := range in.Repeated("sin") {
		for part := range strings.SplitSeq(option, ",") {
			if query := strings.TrimSpace(part); query != "" {
				queries = append(queries, query)
			}
		}
	}

	return queries
}

func tagsOf(in *cli.Input) []string {
	var tags []string
	for _, given := range in.Repeated("tag") {
		tags = append(tags, cli.Commas(given)...)
	}

	return tags
}

func carriesOneOf(detector rule.Detector, tags []string) bool {
	tagged, carries := detector.(rule.Tagged)
	if !carries {
		return false
	}

	for _, tag := range tagged.Tags() {
		if slices.Contains(tags, tag) {
			return true
		}
	}

	return false
}

func writtenIn(engines []catalog.Engine) []source.Language {
	var languages []source.Language
	for _, engine := range engines {
		for _, language := range source.OfEngine(engine) {
			if !slices.Contains(languages, language) {
				languages = append(languages, language)
			}
		}
	}

	return languages
}

func readAlongside(engines []catalog.Engine) []source.Language {
	languages := writtenIn(engines)
	for _, written := range writtenIn(engines) {
		for _, language := range written.ReadAlongside() {
			if !slices.Contains(languages, language) {
				languages = append(languages, language)
			}
		}
	}

	return languages
}

func languagesFor(selected []rule.Detector, project config.Config, root string) []source.Language {
	var languages []source.Language
	asked := map[source.Language]bool{}

	for _, detector := range selected {
		for _, language := range readAlongside(rule.EnginesOf(detector)) {
			if asked[language] {
				continue
			}

			asked[language] = true
			if project.Reads(root, language) {
				languages = append(languages, language)
			}
		}
	}

	return languages
}

// standOnTheTree names the selected rules whose answer for a file can turn on any file of the tree, not only on the
// files it read: a rule whose find reads the whole program, a grouped detector, and a cross-file detector that does not
// say what it reads. A scope reads the whole path for them.
func standOnTheTree(selected []rule.Detector) []string {
	var standing []string
	for _, detector := range selected {
		_, grouped := rule.GroupedBy(detector)
		_, saysWhatItReads := detector.(catalog.ReadsAcrossFiles)
		if rule.StandsOnTheTree(detector) || grouped || catalog.IsCrossFile(detector) && !saysWhatItReads {
			standing = append(standing, catalog.Name(detector))
		}
	}

	return standing
}

// readByTargetsOr holds the targets and every file a target's tree read, its read sets included: what a rule that
// reads across files, but not across the whole tree, needs beside the files it judges. A target whose bridge does not
// name what it read may have read any file, so then it holds every file.
func readByTargetsOr(codebase *engine.Codebase, target func(path string) bool) func(path string) bool {
	read := map[string]bool{}
	for _, file := range codebase.Files() {
		if !target(file.Path) {
			continue
		}
		if !file.NamesItsReads() {
			return func(string) bool { return true }
		}
		for _, path := range file.Reads {
			read[path] = true
		}
		for _, set := range file.Sets {
			for _, path := range set.Files {
				read[path] = true
			}
		}
	}

	return func(path string) bool { return target(path) || read[path] }
}

func sayWhyTheWholeTreeIsRead(standing []string, selected, judged int, console cli.Console) {
	reason := strconv.Itoa(len(standing)) + " of the " + strconv.Itoa(selected) + " rules stand on the whole tree"
	if len(standing) == 1 {
		reason = standing[0] + " stands on the whole tree"
	}

	fmt.Fprintf(console.Err, "· reading the whole path, not only the %d %s judged: %s, so the scope chose what is reported, not what is read\n",
		judged, plural(judged, "file", "files"), reason)
}

func ofNoLanguage(targets scope.Scope, languages []source.Language) bool {
	files := targets.Files()
	if len(files) == 0 || len(languages) == 0 {
		return false
	}

	for path := range files {
		if slices.Contains(languages, source.OfFile(path)) {
			return false
		}
	}

	return true
}

func scannedLanguages(selected []rule.Detector) []source.Language {
	var languages []source.Language

	for _, detector := range selected {
		for _, language := range writtenIn(rule.EnginesOf(detector)) {
			if !slices.Contains(languages, language) {
				languages = append(languages, language)
			}
		}
	}

	return languages
}

func judgedFiles(sources scan.Sources, csharpFiles int, languages []source.Language) int {
	judged := 0

	for _, language := range languages {
		if scan.ReadInUnits(language) {
			judged += csharpFiles

			continue
		}
		judged += sources.Count(language)
	}

	return judged
}

func readNothing(sources scan.Sources, codebase *engine.Codebase) []string {
	var silent []string
	for _, bridge := range scan.Bridges {
		if bridge.InUnits {
			continue
		}

		if sources.Count(bridge.Languages...) == 0 {
			continue
		}

		written := make([]contract.Language, 0, len(bridge.Languages))
		for _, language := range bridge.Languages {
			written = append(written, language.Written())
		}

		if len(codebase.Of(written...).Files()) > 0 {
			continue
		}

		silent = append(silent, "the "+bridge.Label+" bridge")
	}

	return silent
}

// wholeAndByProject splits the rules by how they are judged: a rule judging C# reads each C# project as its own unit,
// and a rule judging any other engine reads the whole tree, so a rule of several engines is judged both ways.
func wholeAndByProject(rules []rule.Detector) (whole, byProject []rule.Detector) {
	for _, each := range rules {
		if rule.Judges(each, catalog.CSharp) {
			byProject = append(byProject, each)
		}
		if slices.ContainsFunc(rule.EnginesOf(each), func(engine catalog.Engine) bool { return engine != catalog.CSharp }) {
			whole = append(whole, each)
		}
	}

	return whole, byProject
}

func givenFolder(path string) scope.Within {
	project := mirrored(path)
	if project == "" {
		return scope.Within{Folders: []string{path}}
	}

	return scope.Within{Folders: []string{path, walk.Counterpart(git.Root(path), project, path)}}
}

func sourceRoots(options options, judged config.Config) ([]string, error) {
	if options.pathGiven {
		return []string{strings.TrimRight(options.path, "/")}, nil
	}

	return judged.WalkedRoots(options.path)
}

func readOnlyRoots(options options, judged config.Config) ([]string, error) {
	if options.pathGiven {
		return nil, nil
	}
	roots, err := judged.ReadOnlyRoots(options.path)
	for at, root := range roots {
		roots[at] = walk.Real(root)
	}

	return roots, err
}

func isReadOnly(path string, readOnly []string) bool {
	return engine.IsDependencyFile(path) || slices.ContainsFunc(readOnly, func(root string) bool { return walk.Within(root, path) })
}

func reportingOutside(codebase *engine.Codebase, readOnly []string) *engine.Codebase {
	if len(readOnly) == 0 {
		return codebase
	}
	var reported []string
	for _, file := range codebase.Files() {
		if !isReadOnly(file.Path, readOnly) {
			reported = append(reported, file.Path)
		}
	}

	return codebase.Reporting(reported...)
}

func outside(findings []engine.Finding, readOnly []string) []engine.Finding {
	return slices.DeleteFunc(findings, func(finding engine.Finding) bool { return isReadOnly(finding.File, readOnly) })
}

func judgedPaths(targets scope.Scope, sources scan.Sources) map[string]bool {
	if files := targets.Files(); files != nil {
		return files
	}

	walked := map[string]bool{}

	for file := range sources.GivenOf() {
		walked[file] = true
	}

	return walked
}

func asWalked(findings []engine.Finding, given scan.Given) []engine.Finding {
	for i, finding := range findings {
		findings[i].File = given.Of(finding.File)
		findings[i].Location = locationAsWalked(finding.Location, given)

		for j, twin := range finding.Twins {
			findings[i].Twins[j] = locationAsWalked(twin, given)
		}
	}

	return findings
}

func locationAsWalked(location string, given scan.Given) string {
	at := strings.LastIndex(location, ":")
	if at < 0 {
		return location
	}

	return given.Of(location[:at]) + location[at:]
}

func keep(findings []engine.Finding, exclude []string, targets scope.Scope, judged config.Config) []engine.Finding {
	var kept []engine.Finding

	for _, finding := range findings {
		if isExcluded(finding.File, exclude) {
			continue
		}
		if !targets.Covers(finding.File, finding.Line) && !judgesItsFolder(judged, finding, targets) {
			continue
		}

		kept = append(kept, finding)
	}

	return kept
}

func judgesItsFolder(judged config.Config, finding engine.Finding, targets scope.Scope) bool {
	folders := judged.Judged(config.RuleNamed(config.Detector, finding.Detector))
	for _, each := range rule.EveryNamedIn(rule.All(), finding.Detector) {
		folders = append(folders, judged.JudgedBy(each, catalog.Engine(finding.Engine))...)
	}
	if len(folders) == 0 {
		return false
	}
	if !targets.CoversJudged(finding.File, finding.Line) {
		return false
	}

	return slices.ContainsFunc(folders, func(folder string) bool { return inFolder(finding.File, folder) })
}

func inFolder(file, folder string) bool {
	return strings.Contains(file, "/"+folder+"/") || strings.HasPrefix(file, folder+"/")
}

func isExcluded(path string, exclude []string) bool {
	for _, fragment := range exclude {
		if fragment != "" && strings.Contains(path, fragment) {
			return true
		}
	}

	return false
}

func write(target, contents string, space workspace.Workspace, console cli.Console) {
	if !checklist.Prepare(target, space) {
		console.Warn("Could not create the checklist folder " + filepath.Dir(target) + " — the findings above were not written.")

		return
	}

	checklist.At(target).Archive()

	if atomic.Write(target, contents) != nil {
		console.Warn("Could not write the checklist to " + target + " — the findings above are all there is.")

		return
	}

	console.Say("\033[2m↳ checklist written to " + target + " — fix each item, then delete its line\033[0m")
}

func deleteChecklist(targets []string) {
	for _, target := range targets {
		checklist.At(target).Delete()
	}
}

func list(cwd string, console cli.Console) (int, error) {
	project, err := config.Load(cwd)
	if err != nil {
		return 0, err
	}

	enabled, err := project.Enabled(config.InstalledIn(cwd))
	if err != nil {
		return 0, err
	}

	enabled = append(config.InClassOrder(config.Detector, enabled), custom.InForce(cwd).Enabled(project)...)
	bySkill := map[string][]string{}

	for _, detector := range enabled {
		slug := detector.Sin().Definition().Slug()
		name := catalog.Name(detector)

		if custom.Owns(detector) {
			name += " (custom)"
		}

		if !slices.Contains(bySkill[slug], name) {
			bySkill[slug] = append(bySkill[slug], name)
		}
	}

	skills := make([]string, 0, len(bySkill))

	for slug := range bySkill {
		skills = append(skills, slug)
	}

	sort.Strings(skills)

	for _, slug := range skills {
		console.Say("\033[1;33m" + slug + "\033[0m")

		for _, name := range bySkill[slug] {
			console.Say("  " + name)
		}
	}

	console.Say("", "\033[1;33mlanguages read here\033[0m", "  "+strings.Join(languagesRead(cwd, project), ", "))

	return 0, nil
}

func languagesRead(root string, project config.Config) []string {
	var named []string
	for _, language := range source.Languages {
		if project.Reads(root, language) {
			named = append(named, language.Label())
		}
	}

	return named
}

// options are what the arguments ask of a run.
type options struct {
	unreadableRules []string
	path            string
	pathGiven       bool
	skill           string
	sinQueries      []string
	list            bool
	exclude         []string
	checklist       []string
	parallel        int
	parallelGiven   bool
	benchmark       bool
	profile         string
	ruleProfile     string
	ignore          bool
	oneFileRules    bool
	tags            []string
}

func within(folder, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}

	return filepath.Clean(filepath.Join(folder, path))
}

func worklistSpace(space workspace.Workspace, cwd string) workspace.Workspace {
	checkout := git.Root(cwd)
	if checkout == "" || !space.IsJournalDriven() {
		return space
	}

	return workspace.At(checkout, "")
}

func optionsOf(in *cli.Input, space workspace.Workspace) options {
	path, given := in.FirstArgument()
	if !given {
		path = "."
	}

	skill, _ := in.Option("skill")
	parallel := 0
	value, parallelGiven := in.Option("parallel")

	if parallelGiven {
		parallel = cli.Intval(value)
	}

	var targets []string

	if !in.HasFlag("no-checklist") {
		target, set := in.Option("checklist")
		if !set {
			target = space.Checklist()
		}

		targets = []string{target}
	}

	return options{
		path:          strings.TrimRight(path, "/"),
		pathGiven:     given,
		skill:         skill,
		sinQueries:    sinQueriesOf(in),
		list:          in.HasFlag("list"),
		exclude:       in.List("exclude"),
		checklist:     targets,
		parallel:      max(1, parallel),
		parallelGiven: parallelGiven,
		benchmark:     in.HasFlag("benchmark") || ruleProfileOf(in) != "",
		profile:       profileOf(in),
		ruleProfile:   ruleProfileOf(in),
		ignore:        in.HasFlag("ignore-package-requirements"),
		oneFileRules:  in.HasFlag("one-file-rules"),
		tags:          tagsOf(in),
	}
}

func countedTheWork(path string, did engine.Work) {
	if workspace.At(path, "").IsJournalDriven() {
		ledger.Of(path).CountsTheWork(did, path)
	}
}
