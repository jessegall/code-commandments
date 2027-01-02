package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/bridge/bridgetest"
)

// consumer is a project the binary works in with no PHP anywhere on its PATH: only git, the binary itself, and the Python the project's own language needs.
type consumer struct {
	t      *testing.T
	root   string
	binary string
	env    []string
}

func newConsumer(t *testing.T) consumer {
	t.Helper()

	python := bridgetest.MypyPython(t)

	bin := t.TempDir()
	binary := filepath.Join(bin, "commandments")

	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(git, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	c := consumer{t, root, binary, []string{
		"PATH=" + bin,
		"HOME=" + t.TempDir(),
		"XDG_CACHE_HOME=" + t.TempDir(),
		"COMMANDMENTS_MYPY_PYTHON=" + python,
		"GOMAXPROCS=2",
		"GOMEMLIMIT=3GiB",
	}}

	c.run(0, "git", "init", "-q")
	c.run(0, "git", "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "--allow-empty", "-m", "init")
	c.write("src/app.py", "def run(expression: str) -> object:\n    return eval(expression)\n")

	return c
}

func (c consumer) write(path, contents string) {
	c.t.Helper()

	full := filepath.Join(c.root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		c.t.Fatal(err)
	}

	if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
		c.t.Fatal(err)
	}
}

func (c consumer) read(path string) string {
	c.t.Helper()

	contents, err := os.ReadFile(filepath.Join(c.root, path))
	if err != nil {
		c.t.Fatalf("%s: %v", path, err)
	}

	return string(contents)
}

func (c consumer) run(exit int, program string, args ...string) string {
	c.t.Helper()

	return c.feed(exit, "", program, args...)
}

func (c consumer) feed(exit int, stdin, program string, args ...string) string {
	c.t.Helper()

	if program == "commandments" {
		program = c.binary
	}

	command := exec.Command(program, args...)
	command.Dir, command.Env, command.Stdin = c.root, c.env, strings.NewReader(stdin)

	out, err := command.CombinedOutput()

	code := 0
	if exited, isExit := err.(*exec.ExitError); isExit {
		code = exited.ExitCode()
	} else if err != nil {
		c.t.Fatalf("%s %v: %v", program, args, err)
	}

	if code != exit {
		c.t.Fatalf("%s %v exited %d, want %d:\n%s", filepath.Base(program), args, code, exit, out)
	}

	return string(out)
}

func TestAProjectWithOnlyTheBinaryIsWiredJudgedAndKeepsItsOwnRules(t *testing.T) {
	c := newConsumer(t)

	if _, found := lookIn(c.env, "php"); found {
		t.Fatal("php is on the consumer's PATH")
	}

	synced := c.run(0, "commandments", "sync")
	if !strings.Contains(synced, "skills published to .agents/skills, read by Claude Code, Codex.") {
		t.Errorf("sync said\n%s", synced)
	}

	for _, published := range []string{".agents/skills/commandments/SKILL.md", ".agents/skills/commandments-shared-absence/SKILL.md", ".claude/skills/commandments-shared-absence/SKILL.md"} {
		c.read(published)
	}

	if mapped := c.read(".agents/skills/commandments/SKILL.md"); !strings.Contains(mapped, "commandments-shared-absence") {
		t.Error("the map skill does not list the Python disciplines")
	}

	if briefing := c.read("COMMANDMENTS.md"); !strings.Contains(briefing, "`commandments`") || !strings.Contains(c.read("AGENTS.md"), "COMMANDMENTS.md") {
		t.Error("the briefing does not point at the map skill, or AGENTS.md does not point at the briefing")
	}

	if settings := c.read(".claude/settings.json"); !strings.Contains(settings, `"command": "commandments hooks # @code-commandments-managed"`) || strings.Contains(settings, "php") {
		t.Errorf("the hooks are not wired to the binary:\n%s", settings)
	}

	if config := c.read(".commandments/config.json"); !strings.Contains(config, `"src"`) {
		t.Errorf("config.json names no source root:\n%s", config)
	}

	c.read(".commandments/config.schema.json")

	made := c.run(0, "commandments", "make", "NoEval", "--engine=python")
	if !strings.Contains(made, "NoEvalDetector.json") {
		t.Errorf("make said\n%s", made)
	}

	c.write("commandments/detectors/NoEvalDetector.json", `{"$schema": "commandments:generic-rule/v2", "engine": ["python"], "sin": {"name": "no-eval", "description": "eval runs text as code", "skill": "no-eval"}, "find": {"select": "call", "as": "c", "where": ["=", "$c.callee.name", "eval"], "emit": "$c"}}`)

	if synced := c.run(0, "commandments", "sync"); !strings.Contains(synced, "synced") {
		t.Errorf("resync said\n%s", synced)
	}

	if mapped := c.read(".agents/skills/commandments/SKILL.md"); !strings.Contains(mapped, "commandments-no-eval") || !strings.Contains(mapped, "this project's own") {
		t.Error("the map skill does not list the project's own skill as its own")
	}

	judged := c.run(1, "commandments", "judge", "--changes", "--no-checklist", "--parallel=2")
	if !strings.Contains(judged, "[NoEvalDetector (custom)]") || !strings.Contains(judged, "app.py:2") {
		t.Errorf("judge said\n%s", judged)
	}

	hooked := c.feed(0, `{"hook_event_name":"PostToolUse","session_id":"s1","tool_name":"Write","tool_input":{"file_path":"src/app.py"}}`, "commandments", "hooks")
	for _, said := range []string{"src/app.py:2", "no-eval", "commandments-no-eval", "at its source"} {
		if !strings.Contains(hooked, said) {
			t.Errorf("the per-edit hook does not say %q:\n%s", said, hooked)
		}
	}

	stopped := c.feed(0, `{"hook_event_name":"Stop","session_id":"s1"}`, "commandments", "hooks")
	if !strings.Contains(stopped, `"decision":"block"`) {
		t.Errorf("the stop hook said\n%s", stopped)
	}

	for said, text := range map[string]string{
		"AGENTS.md":                            c.read("AGENTS.md"),
		"COMMANDMENTS.md":                      c.read("COMMANDMENTS.md"),
		".agents/skills/commandments/SKILL.md": c.read(".agents/skills/commandments/SKILL.md"),
		"judge":                                judged,
		"the per-edit hook":                    hooked,
		"the stop hook":                        stopped,
	} {
		if strings.Contains(text, "vendor/bin") {
			t.Errorf("%s names vendor/bin, which the project does not have", said)
		}
	}

	if !strings.Contains(c.read("COMMANDMENTS.md"), "`commandments judge`") || !strings.Contains(stopped, "`commandments judge --changes`") {
		t.Error("the briefing or the stop hook does not name the binary")
	}
}

func lookIn(env []string, program string) (string, bool) {
	for _, entry := range env {
		if path, isPath := strings.CutPrefix(entry, "PATH="); isPath {
			for _, dir := range filepath.SplitList(path) {
				if _, err := os.Stat(filepath.Join(dir, program)); err == nil {
					return filepath.Join(dir, program), true
				}
			}
		}
	}

	return "", false
}

func TestSyncNamesAnAgentTheToolDoesNotShip(t *testing.T) {
	c := newConsumer(t)
	c.write(".commandments/config.json", `{"agents": ["CursorAgent"]}`+"\n")

	if synced := c.run(0, "commandments", "sync"); !strings.Contains(synced, "the agent CursorAgent, which the tool does not ship") {
		t.Errorf("sync said\n%s", synced)
	}
}

func TestSyncNamesAPhpRuleTheBinaryCannotRun(t *testing.T) {
	c := newConsumer(t)
	c.write(".commandments/custom/NoRawSqlDetector.php", "<?php\n\nfinal class NoRawSqlDetector {}\n")

	if synced := c.run(0, "commandments", "sync"); !strings.Contains(synced, "NoRawSqlDetector.php is a PHP class the binary cannot run") {
		t.Errorf("sync said\n%s", synced)
	}
}

func TestAProjectWithNoJournalIsUntouchedByTheWorkerJudging(t *testing.T) {
	c := newConsumer(t)

	c.run(0, "commandments", "sync")

	c.write("src/order.py", "def refund(order) -> int:\n    if order.late:\n        raise ValueError(order)\n    else:\n        return order.total\n")

	judged := c.run(1, "commandments", "judge", "--no-checklist", "--parallel=2")

	for _, named := range []string{"redundant-else", "src/order.py"} {
		if !strings.Contains(judged, named) {
			t.Errorf("a project with no journal does not have its sins named: %s is missing from\n%s", named, judged)
		}
	}

	for _, journalOnly := range []string{"judge_workers", "judge_merges", "lane", "worktree", "the service already holds"} {
		if strings.Contains(judged, journalOnly) {
			t.Errorf("a project with no journal is told about %q, which belongs to the journal's side alone:\n%s", journalOnly, judged)
		}
	}

	why := c.run(2, "commandments", "why")
	if !strings.Contains(why, "nothing has been judged in this session") && !strings.Contains(why, "judged by nobody") {
		t.Errorf("a project with no journal cannot read its own record back: %s", why)
	}
}
