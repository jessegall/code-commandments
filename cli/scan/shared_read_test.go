package scan

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/cli/cores"
	"github.com/jessegall/code-commandments/cli/source"
)

// A language's files read in shares, each by a bridge process of its own, write what one process reading them all
// writes: a file's tree must not depend on which other files were asked beside it.
func TestFilesReadInSharesWriteWhatOneReadWrites(t *testing.T) {
	for _, fixture := range []string{"backend", "frontend", "python", "csharp", "go"} {
		t.Run(fixture, func(t *testing.T) {
			root, err := filepath.Abs(filepath.Join("..", "..", "tests", "Fixtures", fixture))
			if err != nil {
				t.Fatal(err)
			}
			sources := Walk([]string{root}, source.Excluded{})

			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			whole := streamsOf(t, sources.ReadingAtOnce(1))
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			shared := streamsOf(t, sources.ReadingAtOnce(3))
			if len(whole) == 0 {
				t.Skip("no bridge could read this fixture here")
			}
			for file, line := range whole {
				if shared[file] != line {
					one, other := fromTheFirstDifference(line, shared[file])
					t.Errorf("%s is written otherwise when its language is read in shares:\n one read: %s\n in shares: %s", file, one, other)
				}
			}
			if len(shared) != len(whole) {
				t.Errorf("a read in shares wrote %d files, one read %d", len(shared), len(whole))
			}
		})
	}
}

func fromTheFirstDifference(one, other string) (string, string) {
	at := 0
	for at < min(len(one), len(other)) && one[at] == other[at] {
		at++
	}
	from := max(0, at-120)

	return one[from:min(len(one), at+200)], other[min(from, len(other)):min(len(other), at+200)]
}

func streamsOf(t *testing.T, sources Sources) map[string]string {
	t.Helper()
	written := map[string]string{}
	for _, answer := range sources.bridge() {
		if answer.err != nil || answer.stream == nil {
			continue
		}
		for _, file := range answer.stream.Files {
			line, err := json.Marshal(file)
			if err != nil {
				t.Fatal(err)
			}
			written[file.Path] = string(line)
		}
	}

	return written
}

func TestReadersStandSideBySideWhereThatIsSoonerOrWasAskedFor(t *testing.T) {
	t.Setenv("COMMANDMENTS_ROSLYN", "roslyn-bridge")
	spare := cores.ToSpare()
	for _, each := range []struct {
		read      Bridge
		asked     int
		processes int
		share     int
	}{
		{Python, 0, 1, 0}, {PHPBridge, 0, 1, 0}, {Frontend, 0, spare, Frontend.LeastShare}, {CSharp, 0, 1, 0},
		{Python, 3, 3, 0}, {Frontend, 3, 3, 0}, {CSharp, 3, 1, 0},
	} {
		read, processes := Sources{}.ReadingAtOnce(each.asked).readersOf(each.read)
		if processes != each.processes || read.LeastShare != each.share {
			t.Errorf("%s asked for %d: %d processes of at least %d files, not %d of %d", each.read.Label, each.asked, processes, read.LeastShare, each.processes, each.share)
		}
	}
	csharp, _ := Sources{}.ReadingAtOnce(3).readersOf(CSharp)
	if command, err := csharp.Reach.(Process).Command(nil); err != nil || !slices.Contains(command, "--at-once=3") {
		t.Errorf("the C# bridge is started as %v: %v", command, err)
	}
	if command, _ := CSharp.Reach.(Process).Command(nil); len(command) != 1 {
		t.Errorf("asking one run for three readers changed every run's: %v", command)
	}
}
