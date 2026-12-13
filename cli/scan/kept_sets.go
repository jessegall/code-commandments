package scan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/contract"
)

// readVariant is what one kept tree of a file read: the reads its own line named, and the read sets it named, each
// set held once however many files name it. Every path is marked with the checkout's place.
type readVariant struct {
	own  []string
	sets []*keptSet
}

// keptSet is a read set as the cache keeps it: its files marked and sorted, filed once under their digest.
type keptSet struct {
	digest string
	reads  []string
	served *contract.ReadSet
}

// keptOutline is the key part a read set gives a record: its files and the outline of each, as of one generation of
// the outlines this run holds.
type keptOutline struct {
	generation int64
	key        string
}

// standingLine is the record of a file whose kept line stands, and the variant it was kept under.
type standingLine struct {
	record  string
	variant readVariant
}

// indexLine is a line of a file's variant index: its own reads and the digests of the read sets it named.
type indexLine struct {
	Own  []string `json:"own,omitempty"`
	Sets []string `json:"sets,omitempty"`
}

// readsAnyOnce says whether the variant read a path that match accepts, asking each read set once across the calls
// that share asked.
func (v readVariant) readsAnyOnce(match func(string) bool, asked map[*keptSet]bool) bool {
	if slices.ContainsFunc(v.own, match) {
		return true
	}

	return slices.ContainsFunc(v.sets, func(set *keptSet) bool {
		answer, known := asked[set]
		if !known {
			answer = slices.ContainsFunc(set.reads, match)
			asked[set] = answer
		}

		return answer
	})
}

func (v readVariant) equal(other readVariant) bool {
	return slices.Equal(v.own, other.own) && slices.EqualFunc(v.sets, other.sets, func(a, b *keptSet) bool { return a.digest == b.digest })
}

func (v readVariant) index() indexLine {
	line := indexLine{Own: v.own}
	for _, set := range v.sets {
		line.Sets = append(line.Sets, set.digest)
	}

	return line
}

// variantOf is what a file line read, its paths marked and sorted, each read set taken once per run.
func (k *keptLines) variantOf(file *contract.File) readVariant {
	variant := readVariant{own: k.markedSorted(file.Reads)}
	for _, set := range file.Sets {
		variant.sets = append(variant.sets, k.setOf(set))
	}

	return variant
}

func (k *keptLines) markedSorted(paths []string) []string {
	marked := make([]string, 0, len(paths))
	for _, path := range paths {
		marked = append(marked, k.marked(path))
	}
	slices.Sort(marked)

	return slices.Compact(marked)
}

// setOf is the kept set of a read set a stream wrote, made once however many of its lines name it.
func (k *keptLines) setOf(set *contract.ReadSet) *keptSet {
	if held, ok := k.streamSets.Load(set); ok {
		return held.(*keptSet)
	}
	reads := k.markedSorted(set.Files)
	digest := named(append([]string{"read set"}, reads...)...)
	kept := k.heldSet(digest, reads)
	k.streamSets.Store(set, kept)

	return kept
}

// heldSet is the one kept set this run holds for a digest, so two streams naming the same files share it.
func (k *keptLines) heldSet(digest string, reads []string) *keptSet {
	held, _ := k.sets.LoadOrStore(digest, &keptSet{digest: digest, reads: reads})

	return held.(*keptSet)
}

// storedSet is the kept set filed under a digest, read once a run; a set whose file is gone reads as nothing.
func (k *keptLines) storedSet(digest string) *keptSet {
	if held, ok := k.sets.Load(digest); ok {
		return held.(*keptSet)
	}
	raw, err := used(k.setPath(digest))
	if err != nil {
		return nil
	}
	var reads []string
	if json.Unmarshal(raw, &reads) != nil {
		return nil
	}

	return k.heldSet(digest, reads)
}

// fileSet files a kept set under its digest once: its contents are its name, so a set already filed is the same set.
func (k *keptLines) fileSet(set *keptSet) {
	path := k.setPath(set.digest)
	if _, err := os.Stat(path); err == nil {
		return
	}
	raw, _ := json.Marshal(set.reads)
	_ = atomic.Write(path, string(raw))
}

func (k *keptLines) setPath(digest string) string {
	return filepath.Join(k.folder, digest+".readset")
}

// servedSets are the read sets of a variant as a served line names them, its paths in this checkout.
func (k *keptLines) servedSets(variant readVariant) []*contract.ReadSet {
	served := make([]*contract.ReadSet, 0, len(variant.sets))
	for _, set := range variant.sets {
		k.serving.Lock()
		if set.served == nil {
			files := make([]string, 0, len(set.reads))
			for _, read := range set.reads {
				files = append(files, k.unmarkedPath(read))
			}
			set.served = &contract.ReadSet{ID: set.digest, Files: files}
		}
		k.serving.Unlock()
		served = append(served, set.served)
	}

	return served
}

// heldContestedOutline is a contested file's outline, taken once for every generation of the outlines this run holds:
// it names every file the file's kept lines read, and a read set names many contested files.
func (k *keptLines) heldContestedOutline(file string) string {
	generation := k.generation.Load()
	if held, ok := k.contestedOutlines.Load(file); ok && held.(keptOutline).generation == generation {
		return held.(keptOutline).key
	}
	key := k.contestedOutline(file)
	k.contestedOutlines.Store(file, keptOutline{generation, key})

	return key
}

// setOwnOutline is a read set's part of a contested outline: each of its files by its own outline, or its contents when
// that is contested too, taken once for every generation of the outlines this run holds.
func (k *keptLines) setOwnOutline(set *keptSet) string {
	generation := k.generation.Load()
	if held, ok := k.setOwnOutlines.Load(set.digest); ok && held.(keptOutline).generation == generation {
		return held.(keptOutline).key
	}
	parts := []string{"read set, unchained", set.digest}
	for _, read := range set.reads {
		parts = append(parts, read, k.unchainedOutline(read))
	}
	key := named(parts...)
	k.setOwnOutlines.Store(set.digest, keptOutline{generation, key})

	return key
}

// setOutline is a read set's part of a record key: each of its files with its outline, taken once for every
// generation of the outlines this run holds.
func (k *keptLines) setOutline(set *keptSet) string {
	generation := k.generation.Load()
	if held, ok := k.setOutlines.Load(set.digest); ok && held.(keptOutline).generation == generation {
		return held.(keptOutline).key
	}
	parts := []string{"read set", set.digest}
	for _, read := range set.reads {
		parts = append(parts, read, k.outlineOf(k.unmarkedPath(read)))
	}
	key := named(parts...)
	k.setOutlines.Store(set.digest, keptOutline{generation, key})

	return key
}

// digestsOf names a file line's read sets by digest: a set the cache served is named by its own digest, and a set a
// bridge just wrote by the digest of its files.
func (k *keptLines) digestsOf(file *contract.File) []string {
	digests := make([]string, 0, len(file.Sets))
	for _, set := range file.Sets {
		if held, ok := k.sets.Load(set.ID); ok && held.(*keptSet).served == set {
			digests = append(digests, set.ID)

			continue
		}
		digests = append(digests, k.setOf(set).digest)
	}

	return digests
}

// namingDigests is a file line whose readSets name its read sets by digest, so a line kept by one run and a line a
// later run wrote never share an id for different files.
func namingDigests(raw []byte, digests []string) ([]byte, error) {
	var line map[string]json.RawMessage
	if err := json.Unmarshal(raw, &line); err != nil {
		return nil, err
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(line["file"], &file); err != nil {
		return nil, err
	}
	named, _ := json.Marshal(digests)
	file["readSets"] = named
	line["file"], _ = json.Marshal(file)

	return json.Marshal(line)
}
