package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAWorktreeOfAJournalProjectKeepsItsStateInTheProjectsPluginData(t *testing.T) {
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	manifest := filepath.Join(project, ".journal", "plugins", JournalPlugin, ".journal-plugin", "plugin.json")
	if err := os.MkdirAll(filepath.Dir(manifest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	worktree := filepath.Join(project, ".journal", "worktrees", "story-engine-grace")
	for _, line := range [][]string{
		{"init", "-q"},
		{"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "one"},
		{"worktree", "add", "-q", "-b", "grace", worktree},
	} {
		if out, err := exec.Command("git", append([]string{"-C", project}, line...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", line, out)
		}
	}

	space := At(worktree, "")

	if !space.IsJournalDriven() {
		t.Error("a worktree of a project whose journal runs the plugin is not taken as journal driven")
	}

	if want := filepath.Join(project, ".journal", "plugin-data", JournalPlugin); space.StateDir() != want {
		t.Errorf("the worktree keeps its state in %s, not the project's plugin data %s", space.StateDir(), want)
	}

	if At(worktree, "agent-7").Checklist() != At(worktree, "a-claude-session").Checklist() {
		t.Error("the agent's stop and its judge look for the worktree's worklist in different places")
	}

	if At(worktree, "s").Checklist() == At(project, "s").Checklist() {
		t.Error("a worktree and its project share one worklist")
	}
}

// A Claude Code worktree the journal runs as a project of its own, with the plugin installed in it and the journal's
// variables naming it, shares the main checkout's folder: the cache keys lines on contents, so the main checkout's
// lines serve the worktree too, and a folder of its own would start every new worktree cold.
func TestAWorktreeTheJournalRunsAsItsOwnProjectSharesTheMainCheckoutsFolder(t *testing.T) {
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(project, ".claude", "worktrees", "a-session")
	for _, line := range [][]string{
		{"init", "-q"},
		{"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "one"},
		{"worktree", "add", "-q", "-b", "a-session", worktree},
	} {
		if out, err := exec.Command("git", append([]string{"-C", project}, line...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", line, out)
		}
	}
	for _, checkout := range []string{project, worktree} {
		manifest := filepath.Join(checkout, ".journal", "plugins", JournalPlugin, ".journal-plugin", "plugin.json")
		if err := os.MkdirAll(filepath.Dir(manifest), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	main := SharedFolder(project)

	t.Setenv("JOURNAL_CHECKOUT_ROOT", worktree)
	t.Setenv("JOURNAL_PROJECT_ROOT", worktree)
	if shared := SharedFolder(worktree); shared != main {
		t.Errorf("the worktree the journal runs as its own project keeps its cache in %s, not the main checkout's %s", shared, main)
	}
}
