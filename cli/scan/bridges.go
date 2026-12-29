package scan

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	syncatomic "sync/atomic"
	"time"

	"github.com/jessegall/code-commandments/bridge"
	"github.com/jessegall/code-commandments/bridge/gotree"
	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/git"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/engine/frontend"
	"github.com/jessegall/code-commandments/engine/php"
	"github.com/jessegall/code-commandments/engine/php/laravel"
	"github.com/jessegall/code-commandments/walk"
)

// Bridge describes the parser, its source context, and how a scan reaches and caches it.
type Bridge struct {
	Kind          string
	Word          string
	Languages     []source.Language
	Label         string
	Projects      *bridge.Projects
	InOwnOrder    bool
	InUnits       bool
	KeepsDeclared bool
	// Threads is whether the bridge's one process reads files side by side itself, told how many by --at-once.
	Threads bool
	// LeastShare is the fewest files worth a process of their own, where several processes read sooner than one: each
	// loads the whole program first. It is nought where one process reads soonest.
	LeastShare   int
	Reach        Reach
	Notice       func() string
	ContextFiles func(string) []string
	Prepare      func() (string, error)
	Identity     func() string
}

// identity is what the bridge's kept lines are keyed on: its own code where it can name it, else the whole binary, and
// the tree it writes, so a change of contract or schema keeps no line of the tree before it, whatever the bridge.
func (b Bridge) identity() string {
	return keyedOn(b.code(), treeIdentity())
}

// treeIdentity names the tree this binary reads; a test swaps it for the tree of another contract.
var treeIdentity = contract.Identity

func (b Bridge) code() string {
	if b.Identity == nil {
		return bridge.Build()
	}

	return b.Identity()
}

// keyedOn is a kept line's key: the code that wrote it and the tree it was written in.
func keyedOn(code, tree string) string {
	return code + "+" + tree
}

// RunsAsAProcess says whether the bridge is a program of its own, which a service can keep up; one the binary carries
// answers from this very process.
func (b Bridge) RunsAsAProcess() bool {
	_, process := b.Reach.(Process)

	return process
}

// readBy is the bridge as so many readers read its files, and how many processes that takes: a bridge that reads side by
// side in one process is told so on its command, any other is started that many times.
func (b Bridge) readBy(readers int) (Bridge, int) {
	reach, runs := b.Reach.(Process)
	if !b.Threads || !runs {
		return b, readers
	}
	start := reach.Command
	reach.Command = func(roots []string) ([]string, error) {
		command, err := start(roots)
		if err != nil {
			return nil, err
		}

		return append(slices.Clone(command), "--at-once="+strconv.Itoa(readers)), nil
	}
	b.Reach = reach

	return b, 1
}

// HeldIn says whether a project holds any language this bridge reads.
func (b Bridge) HeldIn(holds func(source.Language) bool) bool {
	return slices.ContainsFunc(b.Languages, holds)
}

// ReadInUnits says whether a language's bridge reads it a project at a time rather than file by file.
func ReadInUnits(language source.Language) bool {
	return slices.ContainsFunc(Bridges, func(held Bridge) bool {
		return held.InUnits && slices.Contains(held.Languages, language)
	})
}

// Reach is how a bridge is reached.
type Reach interface {
	Open(held Bridge, roots []string) (bridge.Asker, error)
	Own(held Bridge, roots []string) (bridge.Asker, bool, error)
}

// Process is the reach of a bridge that runs as a process: the command that starts it, and, for a bridge whose absence a person must be told about by name, how its failures are named.
type Process struct {
	Command func(roots []string) ([]string, error)
	Named   func(err error) error
}

func (p Process) Open(held Bridge, roots []string) (bridge.Asker, error) {
	return &process{held: held, reach: p, roots: roots}, nil
}

func (p Process) Own(held Bridge, roots []string) (bridge.Asker, bool, error) {
	command, err := p.Command(roots)
	if err != nil {
		return nil, true, p.named(err)
	}

	server, err := bridge.Serve(command)
	if err != nil {
		return nil, true, p.named(err)
	}

	return &kept{held: held, reach: p, roots: roots, server: server}, true, nil
}

func (p Process) named(err error) error {
	if err == nil || p.Named == nil {
		return err
	}

	return p.Named(err)
}

// InProcess is the reach of a bridge the binary carries: it answers from this very process, so there is no command to start, no socket to dial and no service to keep up, and a run of the tool leaves nothing behind.
type InProcess struct {
	Stream func(paths, write []string) (*contract.Stream, error)
}

func (p InProcess) Open(held Bridge, roots []string) (bridge.Asker, error) {
	return inProcess{reach: p}, nil
}

func (p InProcess) Own(held Bridge, roots []string) (bridge.Asker, bool, error) {
	return nil, false, nil
}

// inProcess answers a request by building the tree here and now.
type inProcess struct {
	reach InProcess
}

func (p inProcess) AskTallied(request bridge.Request, tally func()) (*contract.Stream, error) {
	stream, err := p.reach.Stream(request.Paths, request.Write)
	if err != nil {
		return nil, err
	}
	for range stream.Files {
		tally()
	}

	return stream, nil
}

func (p inProcess) AskEach(request bridge.Request, each func(line contract.Line, raw []byte) error) error {
	stream, err := p.reach.Stream(request.Paths, request.Write)
	if err != nil {
		return err
	}
	lines := []contract.Line{{Header: &stream.Header}}
	for _, file := range stream.Files {
		lines = append(lines, contract.Line{File: file})
	}
	lines = append(lines, contract.Line{Program: stream.Program}, contract.Line{Trailer: &stream.Trailer})
	for _, line := range lines {
		raw, err := contract.Encoded(line)
		if err != nil {
			return err
		}
		if err := each(line, raw); err != nil {
			return err
		}
	}

	return nil
}

func (p inProcess) Close() error {
	return nil
}

// kept is the bridge a service holds for the whole session: asked while it answers, and started afresh once it has gone.
type kept struct {
	held   Bridge
	reach  Process
	roots  []string
	server *bridge.Server
	mu     sync.Mutex
}

func (k *kept) AskTallied(request bridge.Request, tally func()) (*contract.Stream, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	server, err := k.serving()
	if err != nil {
		return nil, err
	}

	stream, err := server.AskTallied(request, tally)
	if err == nil {
		return stream, nil
	}
	k.gone(err)

	if server, err = k.serving(); err != nil {
		return nil, err
	}

	stream, err = server.AskTallied(request, tally)
	if err != nil {
		k.gone(err)
	}

	return stream, k.reach.named(err)
}

func (k *kept) AskEach(request bridge.Request, each func(line contract.Line, raw []byte) error) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	server, err := k.serving()
	if err != nil {
		return err
	}

	if err := server.AskEach(request, each); err != nil {
		k.gone(err)

		return k.reach.named(err)
	}

	return nil
}

func (k *kept) serving() (*bridge.Server, error) {
	if k.server != nil {
		return k.server, nil
	}

	command, err := k.reach.Command(k.roots)
	if err != nil {
		return nil, k.reach.named(err)
	}

	server, err := bridge.Serve(command)
	if err != nil {
		return nil, k.reach.named(err)
	}
	k.server = server

	return server, nil
}

func (k *kept) gone(err error) {
	if k.server == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "the %s bridge went and a fresh one answers from here: %v\n", k.held.Label, err)
	k.server.Close()
	k.server = nil
}

func (k *kept) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()

	if k.server == nil {
		return nil
	}
	server := k.server
	k.server = nil

	return server.Close()
}

// process is a bridge that runs as a process, as a run asks it: every ask goes to the warm bridge a session keeps up for this project, and to one started for this run when there is none.
type process struct {
	held    Bridge
	reach   Process
	roots   []string
	own     *bridge.Server
	missed  sync.Once
	reached sync.Once
}

func (p *process) sayWarmBridgeUsed() {
	if !cli.Timed() {
		return
	}

	p.reached.Do(func() {
		fmt.Fprintf(os.Stderr, "· the %s bridge answered from the service this session keeps up\n", p.held.Kind)
	})
}

func (p *process) sayWarmBridgeMissed(err error) {
	p.missed.Do(func() {
		fmt.Fprintf(os.Stderr, "⚠ the %s bridge this session keeps up could not answer, so this run starts its own and pays its start-up: %v\n", p.held.Kind, err)
	})
}

const sharedAsk = 25

func shares(request bridge.Request) bool {
	return len(request.Write) <= sharedAsk
}

func (p *process) AskTallied(request bridge.Request, tally func()) (*contract.Stream, error) {
	if server, kept := p.warm(request); kept {
		defer server.Close()

		stream, err := server.AskTallied(request, tally)
		if err == nil {
			p.sayWarmBridgeUsed()

			return stream, nil
		}

		p.sayWarmBridgeMissed(err)
	}

	server, err := p.start()
	if err != nil {
		return nil, err
	}

	stream, err := server.AskTallied(request, tally)

	return stream, p.reach.named(err)
}

func (p *process) warm(request bridge.Request) (*bridge.Server, bool) {
	if !shares(request) {
		return nil, false
	}

	return keptFor(p.held.Kind, p.roots)
}

func (p *process) AskEach(request bridge.Request, each func(line contract.Line, raw []byte) error) error {
	if server, kept := p.warm(request); kept {
		defer server.Close()

		handed := false
		err := server.AskEach(request, func(line contract.Line, raw []byte) error {
			handed = true

			return each(line, raw)
		})
		var refused *contract.VersionRefused
		if handed || !errors.As(err, &refused) {
			return p.reach.named(err)
		}
		p.sayWarmBridgeMissed(err)
	}

	server, err := p.start()
	if err != nil {
		return err
	}

	return p.reach.named(server.AskEach(request, each))
}

func (p *process) start() (*bridge.Server, error) {
	if p.own != nil {
		return p.own, nil
	}

	command, err := p.reach.Command(p.roots)
	if err != nil {
		return nil, p.reach.named(err)
	}

	if notice := p.held.Notice(); notice != "" {
		fmt.Fprintf(os.Stderr, "⚠ %s\n", notice)
	}

	server, err := bridge.Serve(command)
	if err != nil {
		return nil, p.reach.named(err)
	}
	p.own = server

	return server, nil
}

func (p *process) Close() error {
	if p.own == nil {
		return nil
	}

	return p.own.Close()
}

var Bridges = []Bridge{PHPBridge, Frontend, CSharp, Python, GoBridge}

var PHPBridge = Bridge{Kind: "php", Word: "php", Languages: []source.Language{source.PHP}, Label: "PHP",
	Reach:         Process{Command: phpKeepingTrees},
	Notice:        nothingToSay,
	ContextFiles:  laravel.RouteContextFiles,
	Identity:      bridge.PHPIdentity,
	KeepsDeclared: true,
}

func phpKeepingTrees(roots []string) ([]string, error) {
	command, err := php.Here().Command()
	if err != nil || len(roots) == 0 {
		return command, err
	}
	shared := workspace.SharedFolder(roots[0])
	if shared == "" {
		return command, nil
	}
	trees := filepath.Join(shared, cache.Trees, "php")
	cache.Sweep(trees, time.Now())

	return append(command, "--trees="+trees), nil
}

var Frontend = Bridge{Kind: "frontend", Word: "frontend", Languages: []source.Language{source.Vue, source.TypeScript}, Label: "Vue and TypeScript",
	LeastShare: 250,
	Reach:      Process{Command: func([]string) ([]string, error) { return frontend.Here().Command() }},
	Notice:     nothingToSay,
	Identity:   bridge.FrontendIdentity,
}

var CSharp = Bridge{Kind: "roslyn", Word: "csharp", Languages: []source.Language{source.CSharp}, Label: "C#",
	Projects:   bridge.CSharpProjects,
	InOwnOrder: true,
	InUnits:    true,
	Threads:    true,
	Reach:      Process{Command: func(roots []string) ([]string, error) { return bridge.Roslyn(roots...) }, Named: bridge.RoslynFailure},
	Notice:     bridge.RoslynNotice,
	Prepare:    bridge.FetchRoslyn,
	Identity:   bridge.RoslynIdentity,
}

var GoBridge = Bridge{Kind: "go", Word: "go", Languages: []source.Language{source.Go}, Label: "Go",
	Reach:    InProcess{Stream: gotree.Stream},
	Notice:   nothingToSay,
	Identity: gotree.Identity,
}

var Python = Bridge{Kind: "mypy", Word: "python", Languages: []source.Language{source.Python}, Label: "Python",
	Reach:    Process{Command: mypyFor},
	Notice:   nothingToSay,
	Identity: bridge.MypyIdentity,
}

// mypyFor is the Python bridge for the roots, told the checkout they lie in and its project as git answers them.
func mypyFor(roots []string) ([]string, error) {
	if len(roots) == 0 {
		return bridge.Mypy()
	}

	return bridge.MypyCachedIn(mypyCacheOf(roots), git.Root(roots[0]), git.ProjectRoot(roots[0]))
}

// mypyCacheOf is where mypy keeps what it checked for the project the roots lie in: beside the project's other kept
// reads, so every run of it, whatever started it, shares one, and a sandboxed run writes only inside the project.
func mypyCacheOf(roots []string) string {
	if len(roots) == 0 {
		return ""
	}
	shared := workspace.SharedFolder(roots[0])
	if shared == "" {
		return ""
	}

	return filepath.Join(shared, cache.Mypy)
}

func nothingToSay() string {
	return ""
}

func Named(kind string) (Bridge, bool) {
	for _, held := range Bridges {
		if held.Kind == kind {
			return held, true
		}
	}

	return Bridge{}, false
}

var read = func(b Bridge, kept *keptLines, roots, files, written []string, tally func()) (*contract.Stream, error) {
	return b.ask(kept, walk.RealEach(roots), walk.RealEach(files), walk.RealEach(written), tally)
}

func (b Bridge) Read(roots, files []string, tally func()) (*contract.Stream, error) {
	kept := linesKeptFor(b, walk.RealEach(roots))
	defer kept.settle()

	return b.readHalving(kept, roots, files, files, tally, halvingsAtMost)
}

func (b Bridge) ReadWriting(roots, files, written []string) (*contract.Stream, error) {
	return read(b, &keptLines{}, roots, files, written, func() {})
}

func (b Bridge) Serving(roots []string) (bridge.Asker, error) {
	if asker, owned, err := b.Reach.Own(b, walk.RealEach(roots)); owned || err != nil {
		return asker, err
	}

	return b.Reach.Open(b, walk.RealEach(roots))
}

const halvingsAtMost = 8

// wavesAtMost is how many times a read starts the bridge for its misses: each wave reads the misses that import no
// other miss, and the next takes what still misses once those stand, so a change spreads only as far as an outline
// changed. The last wave reads whatever is left.
const wavesAtMost = 12

// ReadShared serves every file whose kept line still stands from the one cache every checkout shares, and has the
// bridge read the rest, in as many shares as processes side by side; one process, or a single file, is one read.
func (b Bridge) ReadShared(roots, files []string, tally func(), processes int) (*contract.Stream, error) {
	kept := linesKeptFor(b, walk.RealEach(roots))
	var found syncatomic.Int64
	hits, header, misses := kept.split(walk.RealEach(files), func() {
		found.Add(1)
		tally()
	})
	var owed syncatomic.Int64
	owed.Store(int64(len(files)) - found.Load())
	tallyOwed := func() {
		if owed.Add(-1) >= 0 {
			tally()
		}
	}
	engine.CountedKept(len(hits))
	if cli.Timed() {
		fmt.Fprintf(os.Stderr, "· %s: %d files from the cache, %d for the bridge to read\n", b.Kind, len(hits), len(misses))
		for _, miss := range misses[:min(len(misses), 5)] {
			fmt.Fprintf(os.Stderr, "  read by the bridge: %s\n", miss)
		}
	}
	if len(misses) == 0 {
		return &contract.Stream{Header: kept.standing(*header, walk.RealEach(roots), hits), Files: hits, Program: outsideOnly(kept.program(nil), hits),
			Trailer: contract.Trailer{Files: len(hits)}}, nil
	}

	first, later := kept.deferred(misses)
	if len(first) == 0 {
		first, later = later, nil
	}
	started := time.Now()
	stream, err := b.readMisses(kept, roots, files, first, tallyOwed, processes)
	b.timedWave(1, len(first), started)
	kept.settle()
	kept.forget(first)
	for wave := 2; len(later) > 0 && stream != nil; wave++ {
		standing, _, still := kept.split(later, func() {})
		for range standing {
			tallyOwed()
		}
		engine.CountedKept(len(standing))
		hits = append(hits, standing...)
		next, rest := kept.deferred(still)
		switch {
		case wave == wavesAtMost:
			next, rest = still, nil
		case len(next) == 0:
			var standing []*contract.File
			standing, next = kept.ownLines(rest)
			rest = nil
			for range standing {
				tallyOwed()
			}
			engine.CountedKept(len(standing))
			hits = append(hits, standing...)
		}
		if len(next) > 0 {
			started := time.Now()
			read, readErr := b.readMisses(kept, roots, files, next, tallyOwed, processes)
			b.timedWave(wave, len(next), started)
			stream, err = joined(stream, read), errors.Join(err, readErr)
			kept.settle()
			kept.forget(next)
		}
		later = rest
	}
	if stream == nil {
		return stream, err
	}
	stream.Files = append(hits, stream.Files...)
	stream.Header.Language = languageOf(stream.Header, stream.Files)
	stream.Trailer.Files = len(stream.Files)
	stream.Program = outsideOnly(kept.program(outsideOnly(stream.Program, stream.Files)), stream.Files)

	return stream, err
}

// timedWave says, on a timed run, how long a wave of misses took the bridge.
func (b Bridge) timedWave(wave, misses int, started time.Time) {
	if cli.Timed() {
		fmt.Fprintf(os.Stderr, "· %s: wave %d read %d files in %s, and its bridge has parsed %d files so far to learn what they declare\n", b.Kind, wave, misses, time.Since(started).Round(time.Millisecond), parsedToDeclare.Load())
	}
}

var parsedToDeclare syncatomic.Int64

// outsideOnly is the program line without what a file of the stream declares: a program symbol is a declaration
// outside the scan, and a bridge asked to write only some files names what the others declare as outside them.
func outsideOnly(program *contract.Program, files []*contract.File) *contract.Program {
	if program == nil {
		return nil
	}
	declared := map[string]bool{}
	for _, file := range files {
		for node := range file.Nodes() {
			if node.Facts != nil && node.Symbol != "" {
				declared[node.Symbol] = true
			}
		}
	}
	outside := *program
	outside.Symbols = slices.DeleteFunc(slices.Clone(program.Symbols), func(symbol contract.OutsideSymbol) bool { return declared[symbol.Symbol] })
	outside.Unreadable = slices.DeleteFunc(slices.Clone(program.Unreadable), func(symbol contract.UnreadableSymbol) bool { return declared[symbol.Symbol] })

	return &outside
}

// readMisses has the bridge write the misses, in shares side by side. The caller settles the lines once every share has
// ended, so a line is keyed on the outline another share kept of a file it read.
func (b Bridge) readMisses(kept *keptLines, roots, files, misses []string, tally func(), processes int) (*contract.Stream, error) {
	keptMissed(misses)
	if b.LeastShare > 0 {
		processes = min(processes, len(misses)/b.LeastShare)
	}
	if processes <= 1 || len(misses) < 2 {
		return b.readHalving(kept, roots, files, misses, tally, halvingsAtMost)
	}

	files = misses
	shares := min(processes, len(files))
	streams := make([]*contract.Stream, shares)
	failures := make([]error, shares)
	var reading sync.WaitGroup
	for share := range shares {
		reading.Add(1)
		go func() {
			defer reading.Done()
			from, to := share*len(files)/shares, (share+1)*len(files)/shares
			streams[share], failures[share] = b.readHalving(kept, roots, files, files[from:to], tally, halvingsAtMost)
		}()
	}
	reading.Wait()

	var whole *contract.Stream
	for _, stream := range streams {
		whole = joined(whole, stream)
	}

	return onceEach(whole), errors.Join(failures...)
}

// onceEach keeps one line per file: a share writes the files it was asked for and reads others beside them as
// context, so a file one share wrote and another read is kept as written.
func onceEach(stream *contract.Stream) *contract.Stream {
	if stream == nil {
		return nil
	}

	at := map[string]int{}
	var kept []*contract.File
	for _, file := range stream.Files {
		earlier, met := at[file.Path]
		switch {
		case !met:
			at[file.Path] = len(kept)
			kept = append(kept, file)
		case kept[earlier].Context && !file.Context:
			kept[earlier] = file
		}
	}
	stream.Files, stream.Trailer.Files = kept, len(kept)

	return stream
}

// readHalving reads the files and writes those asked; when that fails it retries each half of what it writes, read
// on its own, so one file the bridge cannot read costs only itself.
func (b Bridge) readHalving(kept *keptLines, roots, files, written []string, tally func(), halvings int) (*contract.Stream, error) {
	stream, err := read(b, kept, roots, files, written, tally)
	if err == nil || halvings <= 0 || len(written) < 2 || isUnavailable(err) || errors.As(err, new(*contract.RefusedLine)) {
		return stream, err
	}

	first, second := written[:len(written)/2], written[len(written)/2:]
	read, firstErr := b.readHalving(kept, roots, first, first, tally, halvings-1)
	rest, secondErr := b.readHalving(kept, roots, second, second, tally, halvings-1)

	if firstErr != nil && secondErr != nil {
		return stream, err
	}

	return joined(read, rest), errors.Join(firstErr, secondErr)
}

// ask has the bridge write the files and stages each line it writes in the cache, for the caller to settle.
func (b Bridge) ask(kept *keptLines, roots, files, written []string, tally func()) (*contract.Stream, error) {
	asker, err := b.Reach.Open(b, roots)
	if err != nil {
		return nil, err
	}
	defer asker.Close()

	kept.printedFirst(files)

	stream := &contract.Stream{}
	asked := make(map[string]bool, len(written))
	for _, file := range written {
		asked[file] = true
	}
	request := bridge.AskedOf(b.Projects, files, written).Request()
	if b.KeepsDeclared && kept.folder != "" {
		request.Keeps, request.Declared = true, kept.declaredOf(files, written)
	}
	err = asker.AskEach(request, func(line contract.Line, raw []byte) error {
		switch {
		case line.Header != nil:
			stream.Header = *line.Header
		case line.Declared != nil:
			parsedToDeclare.Add(1)
			kept.keepDeclared(*line.Declared)
		case line.File != nil:
			line.File.Context = line.File.Context || !(asked[line.File.Path] || contract.AskedToWrite(line.File.Path, written))
			stream.Files = append(stream.Files, line.File)
			kept.keep(stream.Header, line.File, raw)
			if !line.File.Context {
				tally()
			}
		case line.Program != nil:
			stream.Program = line.Program
		case line.Trailer != nil:
			stream.Trailer = *line.Trailer
		}

		return nil
	})
	if err != nil && stream.Header.Contract == "" {
		return nil, err
	}

	return stream, err
}

func joined(read, rest *contract.Stream) *contract.Stream {
	switch {
	case read == nil:
		return rest
	case rest == nil:
		return read
	}

	read.Files = append(read.Files, rest.Files...)
	read.Trailer.Files = len(read.Files)
	if read.Program == nil {
		read.Program = rest.Program
	} else if rest.Program != nil {
		program := joinedPrograms(*read.Program, rest.Program)
		read.Program = &program
	}

	return read
}

func (b Bridge) Request(files []string) bridge.Request {
	return bridge.AskedOf(b.Projects, files, files).Request()
}
