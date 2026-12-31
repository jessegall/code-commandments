// Package cache says how long whatever the tool keeps between runs is kept once nothing uses it: the parsed trees, the
// detectors' memory, mypy's cache and the edit windows. Every use resets an entry's clock, so only an entry untouched
// for the whole time is pruned. A project chooses the hours in its config; the run that reads the config hands them on
// through the environment, so the bridges it starts prune by the same hours.
package cache

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

const (
	Variable = "COMMANDMENTS_CACHE_HOURS"

	Folder = "COMMANDMENTS_CACHE_FOLDER"

	DefaultHours = 24

	Default = DefaultHours * time.Hour

	sweepsPerLifetime = 12

	renewalsPerLifetime = 4

	renewedAtMostEvery = 15 * time.Minute

	// answersAtLeast is how long a rule's answer is kept unused whatever hours the project chose: an answer is a few
	// bytes and stands on contents alone, where asking a rule again takes the time.
	answersAtLeast = 30 * 24 * time.Hour

	// AnswersRenewedAfter is how old an answer's last use must be before the next one is written down.
	AnswersRenewedAfter = 2 * time.Hour
)

func SweptEvery() time.Duration {
	return KeptFor() / sweepsPerLifetime
}

// RenewedAfter is how old a use must be before the next one is written down: seldom enough to cost nothing, and often
// enough that the limit can tell what was used longest ago.
func RenewedAfter() time.Duration {
	return min(KeptFor()/renewalsPerLifetime, renewedAtMostEvery)
}

// Renew marks a kept file as used now, when its last use is old enough to write down.
func Renew(path string, last time.Time) {
	if now := time.Now(); now.Sub(last) > RenewedAfter() {
		_ = os.Chtimes(path, now, now)
	}
}

func KeptFor() time.Duration {
	hours, err := strconv.ParseFloat(os.Getenv(Variable), 64)
	if err != nil || hours <= 0 {
		return Default
	}

	return time.Duration(hours * float64(time.Hour))
}

// AnswersKeptFor is how long what a rule answered for a file stays once nothing uses it.
func AnswersKeptFor() time.Duration {
	return max(KeptFor(), answersAtLeast)
}

func KeepFor(hours float64) {
	if hours > 0 {
		os.Setenv(Variable, strconv.FormatFloat(hours, 'f', -1, 64))
	}
}

func KeepIn(folder string) {
	if folder != "" {
		os.Setenv(Folder, folder)
	}
}

func KeptIn() string {
	return os.Getenv(Folder)
}

// UserFolder is the user's cache folder: $XDG_CACHE_HOME, else %LOCALAPPDATA% on Windows, else ~/.cache.
func UserFolder() (string, error) {
	if folder := os.Getenv("XDG_CACHE_HOME"); folder != "" {
		return folder, nil
	}
	if folder := os.Getenv("LOCALAPPDATA"); folder != "" && runtime.GOOS == "windows" {
		return folder, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".cache"), nil
}

// Ours is the folder in the user's cache where the tool keeps what it fetches, unpacks and builds. Where nothing can be
// written there, as in a container that mounts it read-only, a folder of this user's own in the system's temporary
// folder stands in for it.
func Ours() (string, error) {
	user, err := UserFolder()
	if err != nil {
		return "", err
	}
	ours := filepath.Join(user, "code-commandments")
	if Writable(ours) {
		return ours, nil
	}
	if instead := standIn(); isOurOwn(instead) && Writable(instead) {
		return instead, nil
	}

	return ours, nil
}

func standIn() string {
	return filepath.Join(os.TempDir(), "code-commandments-"+strconv.Itoa(os.Getuid()))
}

// isOurOwn makes a folder nobody else may enter. The tool runs what it unpacks there and every user of the machine may
// write beside it, so one that someone else made, or that a link leads to, is refused.
func isOurOwn(folder string) bool {
	_ = os.Mkdir(folder, 0o700)
	held, err := os.Lstat(folder)

	return err == nil && held.IsDir() && os.Chmod(folder, 0o700) == nil
}

// written holds whether each folder this run asked about takes a file.
var written sync.Map

// Writable answers whether a folder, made when it isn't there, takes a file. A run asks each folder once.
func Writable(folder string) bool {
	if known, asked := written.Load(folder); asked {
		return known.(bool)
	}
	takes := takesAFile(folder)
	written.Store(folder, takes)

	return takes
}

func takesAFile(folder string) bool {
	if os.MkdirAll(folder, 0o755) != nil {
		return false
	}
	draft, err := os.CreateTemp(folder, ".writing-")
	if err != nil {
		return false
	}

	return errors.Join(draft.Close(), os.Remove(draft.Name())) == nil
}
