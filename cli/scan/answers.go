package scan

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/contract"
)

// savedAnswer is what judging one project, or the solution as a whole, gave: the answer as the judge wrote it, and how
// many bytes of lines it was judged from, by which a run that cuts nothing still knows whether the solution fits whole.
type savedAnswer struct {
	Bytes  int             `json:"bytes"`
	Answer json.RawMessage `json:"answer"`
}

// answerPath is where an answer is kept: beside the lines it was judged from, so the same sweep forgets it and every
// checkout of the project finds it.
func (k *keptLines) answerPath(key string) string {
	return filepath.Join(k.folder, key+".answer")
}

func (k *keptLines) answerOf(key string) *savedAnswer {
	if key == "" {
		return nil
	}
	raw, err := used(k.answerPath(key))
	if err != nil {
		return nil
	}
	var held savedAnswer
	if json.Unmarshal([]byte(strings.ReplaceAll(string(raw), checkoutMark, jsonText(k.root))), &held) != nil {
		return nil
	}

	return &held
}

func (k *keptLines) keepAnswer(key string, bytes int, answer any) {
	if key == "" {
		return
	}
	written, err := json.Marshal(answer)
	if err != nil {
		return
	}
	raw, err := json.Marshal(savedAnswer{Bytes: bytes, Answer: written})
	if err != nil {
		return
	}
	_ = atomic.Write(k.answerPath(key), strings.ReplaceAll(string(raw), jsonText(k.root), checkoutMark))
}

// renew marks the lines an answer stands on as used, though none is read, so the sweep keeps them with their answer and
// an edit still reads one file again and not the project.
func renew(lines []standingLine) {
	for _, line := range lines {
		if info, err := os.Stat(line.record); err == nil {
			cache.Renew(line.record, info.ModTime())
		}
	}
}

// jsonText is a text as it stands inside a JSON string.
func jsonText(text string) string {
	raw, _ := json.Marshal(text)

	return strings.Trim(string(raw), `"`)
}

// keyOf names everything a project's findings stand on: the rules asked, what the run knows of code outside the
// project, and the exact version of every file, each kept line being named by the file's contents and by what the files
// it read declare. It is empty where nothing is kept.
func (c *cutter) keyOf(owner string, lines []standingLine) string {
	if c.standsOn == "" || c.kept.folder == "" {
		return ""
	}
	parts := []string{"answer", c.standsOn, c.programPrint, c.kept.marked(owner)}
	for _, root := range c.roots {
		parts = append(parts, c.kept.marked(root))
	}
	for _, line := range lines {
		parts = append(parts, filepath.Base(line.record))
	}

	return named(parts...)
}

// wholeKey names a solution judged as one codebase, empty when one of its projects has no key.
func wholeKey(keys map[string]string) string {
	parts := []string{"whole"}
	for _, owner := range slices.Sorted(maps.Keys(keys)) {
		if keys[owner] == "" {
			return ""
		}
		parts = append(parts, keys[owner])
	}

	return named(parts...)
}

// nameRead gives each project whose files were read in this run the key the next run finds it by, now that the lines of
// those files are kept.
func (c *cutter) nameRead(files []string) {
	unnamed := map[string]bool{}
	for _, each := range c.units.units {
		if each.key == "" {
			unnamed[each.owner] = true
		}
	}
	if len(unnamed) == 0 || c.standsOn == "" {
		return
	}
	ofUnnamed := slices.DeleteFunc(slices.Clone(files), func(file string) bool { return !unnamed[c.ownerOf(file)] })
	records, _, _ := c.kept.standingRecords(ofUnnamed)
	lines := c.linesByOwner(records)
	for at := range c.units.units {
		each := &c.units.units[at]
		if each.key == "" && len(lines[each.owner]) == each.files {
			each.key = c.keyOf(each.owner, lines[each.owner])
		}
	}
}

func (c *cutter) linesByOwner(records map[string]standingLine) map[string][]standingLine {
	lines := map[string][]standingLine{}
	for _, file := range slices.Sorted(maps.Keys(records)) {
		owner := c.ownerOf(file)
		lines[owner] = append(lines[owner], records[file])
	}

	return lines
}

// printOfProgram names what a program line holds whatever the order its entries were joined in, since a run that reads
// a file again writes that file's entries first.
func (k *keptLines) printOfProgram(program *contract.Program) string {
	raw, _ := json.Marshal(program)
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		entries, isList := fields[name].([]any)
		if !isList {
			entries = []any{fields[name]}
		}
		written := make([]string, len(entries))
		for at, entry := range entries {
			text, _ := json.Marshal(entry)
			written[at] = strings.ReplaceAll(string(text), jsonText(k.root), checkoutMark)
		}
		slices.Sort(written)
		parts = append(append(parts, name), written...)
	}

	return named(parts...)
}

// Answered reads into the given value what an earlier run gave for a project whose files are all as they were then.
func (u *Units) Answered(at int, into any) bool {
	held := u.units[at].answer

	return held != nil && json.Unmarshal(held.Answer, into) == nil
}

// Keep saves what judging a project gave, for the next run that finds its files as they are.
func (u *Units) Keep(at int, answer any) {
	u.kept.keepAnswer(u.units[at].key, u.units[at].bytes, answer)
}

// AnsweredWhole reads what an earlier run gave for the solution judged as one codebase.
func (u *Units) AnsweredWhole(into any) bool {
	return u.whole != nil && json.Unmarshal(u.whole.Answer, into) == nil
}

func (u *Units) KeepWhole(answer any) {
	keys := map[string]string{}
	for _, each := range u.units {
		keys[each.owner] = each.key
	}
	u.kept.keepAnswer(wholeKey(keys), u.bytes(), answer)
}
