package custom_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli/custom"
	"github.com/jessegall/code-commandments/walk"
)

const ownSkillText = "---\nname: Docs\ndescription: before a docstring.\n---\n"

func holding(t *testing.T, files ...string) string {
	t.Helper()

	root := repository(t)
	for _, file := range files {
		contents := strings.ReplaceAll(ownRule, "docstring-in-method", strings.ToLower(strings.TrimSuffix(filepath.Base(file), "Detector.json")))
		switch {
		case strings.HasSuffix(file, "SKILL.md"):
			contents = ownSkillText
		case strings.HasSuffix(file, "lists.json"):
			contents = `{"poetic": ["sublime"]}`
		case !strings.HasSuffix(file, ".json"):
			contents = "x = 1\n"
		}
		write(t, filepath.Join(root, file), contents)
	}

	return root
}

func read(t *testing.T, root string) (names, skills []string, own custom.Project) {
	t.Helper()

	own = custom.Load(root)
	for _, each := range own.Rules {
		names = append(names, each.Name())
	}
	for _, each := range own.Skills {
		skills = append(skills, each.Definition().Slug)
	}
	slices.Sort(names)
	slices.Sort(skills)

	return names, skills, own
}

func TestTheRulesOfBothFoldersAreRead(t *testing.T) {
	old := []string{".commandments/custom/core/OldDetector.json", ".commandments/custom/skills/old/SKILL.md"}
	visible := []string{"commandments/detectors/core/NewDetector.json", "commandments/skills/new/SKILL.md", "commandments/lists.json"}

	for _, each := range []struct {
		name          string
		files         []string
		rules, skills string
		noticed       bool
	}{
		{"only the old folder", old, "OldDetector", "old", true},
		{"only the new folder", visible, "NewDetector", "new", false},
		{"both", append(slices.Clone(old), visible...), "NewDetector OldDetector", "new old", true},
	} {
		names, skills, own := read(t, holding(t, each.files...))
		if strings.Join(names, " ") != each.rules || strings.Join(skills, " ") != each.skills || len(own.Unreadable) != 0 {
			t.Errorf("%s: read %v and %v, and not %v", each.name, names, skills, own.Unreadable)
		}
		if noticed := len(own.MoveNotice()) == 1 && strings.Contains(own.MoveNotice()[0], "rule move"); noticed != each.noticed {
			t.Errorf("%s: the command that moves them is named: %v", each.name, own.MoveNotice())
		}
	}
}

func TestOneNameInBothFoldersIsRefusedWithBothPaths(t *testing.T) {
	_, _, own := read(t, holding(t,
		".commandments/custom/SameDetector.json", "commandments/detectors/SameDetector.json",
		".commandments/custom/skills/same/SKILL.md", "commandments/skills/same/SKILL.md",
		".commandments/custom/lists.json", "commandments/lists.json"))

	said := strings.Join(own.Unreadable, "\n")
	for _, path := range []string{".commandments/custom/SameDetector.json", "commandments/detectors/SameDetector.json",
		".commandments/custom/skills/same", "commandments/skills/same", ".commandments/custom/lists.json", "commandments/lists.json"} {
		if !strings.Contains(said, path) {
			t.Errorf("%s is not named:\n%s", path, said)
		}
	}
	if len(own.Rules) != 1 || len(own.Skills) != 1 {
		t.Errorf("%d rules and %d skills are read of one name each", len(own.Rules), len(own.Skills))
	}
}

func moveAll(root string) (failed []string) {
	for _, each := range custom.Moves(root) {
		if err := each.Run(root); err != nil {
			failed = append(failed, err.Error())
		}
	}

	return failed
}

func TestTheFormerFolderIsMovedOnceAndASecondRunChangesNothing(t *testing.T) {
	root := holding(t,
		".commandments/custom/AtTheRootDetector.json", ".commandments/custom/core/DeeperDetector.json", ".commandments/custom/lists.json",
		".commandments/custom/samples/wrong.py", ".commandments/custom/skills/old/SKILL.md", ".commandments/custom/skills/old/reference/words.json")
	run(t, root, "add", "-A")
	run(t, root, "commit", "-m", "own rules")
	write(t, filepath.Join(root, ".commandments", "custom", "NotCommittedDetector.json"), strings.ReplaceAll(ownRule, "docstring-in-method", "not-committed"))

	before, skillsBefore, _ := read(t, root)
	if failed := moveAll(root); len(failed) != 0 {
		t.Fatal(failed)
	}

	for _, file := range []string{"detectors/AtTheRootDetector.json", "detectors/core/DeeperDetector.json", "detectors/NotCommittedDetector.json",
		"lists.json", "samples/wrong.py", "skills/old/SKILL.md", "skills/old/reference/words.json"} {
		if !walk.IsFile(filepath.Join(root, "commandments", file)) {
			t.Errorf("commandments/%s is not there", file)
		}
	}
	if walk.Exists(filepath.Join(root, ".commandments", "custom")) {
		t.Error("the empty folder stays")
	}

	status, _ := exec.Command("git", "-C", root, "status", "--porcelain").Output()
	if moved := strings.Count(string(status), "R  "); moved != 6 || strings.Count(string(status), "?? ") != 1 {
		t.Errorf("git sees %d files renamed, want the 6 it tracks, and the seventh still untracked:\n%s", moved, status)
	}

	after, skillsAfter, own := read(t, root)
	if !slices.Equal(before, after) || !slices.Equal(skillsBefore, skillsAfter) || len(own.Unreadable) != 0 || len(own.MoveNotice()) != 0 {
		t.Errorf("read %v %v before and %v %v after: %v", before, skillsBefore, after, skillsAfter, own.Unreadable)
	}

	if again := custom.Moves(root); len(again) != 0 {
		t.Errorf("a second run moves %v", again)
	}
}

func TestAFileThatIsAlreadyThereIsNeverWrittenOver(t *testing.T) {
	root := holding(t, ".commandments/custom/SameDetector.json", ".commandments/custom/OtherDetector.json")
	kept := filepath.Join(root, "commandments", "detectors", "SameDetector.json")
	write(t, kept, "mine")

	failed := moveAll(root)
	if len(failed) != 1 || !strings.Contains(failed[0], "commandments/detectors/SameDetector.json is already there") {
		t.Errorf("said %v", failed)
	}
	if text, _ := os.ReadFile(kept); string(text) != "mine" || !walk.IsFile(filepath.Join(root, ".commandments", "custom", "SameDetector.json")) {
		t.Errorf("one of the two is lost: %q", text)
	}
	if !walk.IsFile(filepath.Join(root, "commandments", "detectors", "OtherDetector.json")) {
		t.Error("the other file is not moved")
	}
}
