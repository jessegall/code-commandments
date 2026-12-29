package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/walk"
)

// The folders of a project's shared folder that hold nothing but cache. A project the journal drives keeps its cache
// beside its sessions and its settings, so only these are ever measured, trimmed or cleared.
const (
	Lines  = "lines"
	Trees  = "trees"
	Prints = "prints"
	Mypy   = "mypy-cache"
)

const placeFile = ".place"

// Place is where one project keeps what its runs share.
type Place struct {
	Folder  string
	Project string
}

// Register names a project's shared folder among the places the limit and the cache command look at, since a project
// the journal drives keeps it inside the project itself.
func Register(folder, project string) {
	places, err := placesFolder()
	if err != nil {
		return
	}
	named := sha256.Sum256([]byte(folder))
	file := filepath.Join(places, hex.EncodeToString(named[:8])+placeFile)
	if walk.IsFile(file) || os.MkdirAll(places, 0o755) != nil {
		return
	}
	_ = atomic.Write(file, folder+"\n"+project+"\n")
}

func placesFolder() (string, error) {
	ours, err := Ours()
	if err != nil {
		return "", err
	}

	return filepath.Join(ours, "places"), nil
}

// Places are the shared folders of every project judged on this computer that still stand; one whose folder is gone is
// forgotten.
func Places() []Place {
	folder, err := placesFolder()
	if err != nil {
		return nil
	}
	var places []Place
	files, _ := filepath.Glob(filepath.Join(folder, "*"+placeFile))
	for _, file := range files {
		written, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		shared, project, _ := strings.Cut(strings.TrimSpace(string(written)), "\n")
		if !walk.IsFolder(shared) {
			_ = os.Remove(file)

			continue
		}
		places = append(places, Place{Folder: shared, Project: project})
	}

	return places
}

func (p Place) entries() []entry {
	var held []entry
	for _, name := range []string{Lines, Trees, Prints} {
		held = append(held, filesIn(filepath.Join(p.Folder, name))...)
	}
	checkouts, _ := os.ReadDir(filepath.Join(p.Folder, Mypy))
	for _, checkout := range checkouts {
		path := filepath.Join(p.Folder, Mypy, checkout.Name())
		if info, err := checkout.Info(); err == nil && checkout.IsDir() {
			held = append(held, entry{path, info.ModTime(), sizeOf(filesIn(path))})
		}
	}

	return held
}

// Holds is how many bytes the project's cache takes and when it was last used.
func (p Place) Holds() (size int64, used time.Time) {
	for _, each := range p.entries() {
		size += each.size
		if each.used.After(used) {
			used = each.used
		}
	}

	return size, used
}

// Clear removes the project's cache and nothing else its shared folder holds.
func (p Place) Clear() error {
	for _, name := range []string{Lines, Trees, Prints, Mypy} {
		if err := os.RemoveAll(filepath.Join(p.Folder, name)); err != nil {
			return err
		}
	}

	return nil
}
