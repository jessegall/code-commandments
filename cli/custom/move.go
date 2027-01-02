package custom

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jessegall/code-commandments/cli/binary"
	"github.com/jessegall/code-commandments/cli/git"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/walk"
)

// Move is a file of a project's own commandments in the former folder, and its place in the visible one, both from the
// project's root.
type Move struct {
	From string
	To   string
}

func Moves(root string) []Move {
	former, home := workspace.FormerHomeIn(root), workspace.HomeIn(root)
	folders := []Move{{former.Samples, home.Samples}, {former.Skills, home.Skills}, {former.Lists, home.Lists}}

	var moves []Move
	for _, path := range walk.AllFiles(former.Rules) {
		into := Move{former.Rules, home.Rules}
		for _, folder := range folders {
			if walk.Within(folder.From, path) {
				into = folder
			}
		}

		if into.From == former.Rules && (strings.HasPrefix(filepath.Base(path), ".") || source.OfFile(path) == source.PHP) {
			continue
		}

		moves = append(moves, Move{fromRoot(root, path), fromRoot(root, into.To+strings.TrimPrefix(path, into.From))})
	}

	return moves
}

// Run moves the file, in git too when git tracks it, and never over a file that is already there.
func (m Move) Run(root string) error {
	from, to := filepath.Join(root, m.From), filepath.Join(root, m.To)
	if _, err := os.Lstat(to); err == nil {
		return fmt.Errorf("%s stays: %s is already there; keep one of the two", m.From, m.To)
	}

	if err := os.MkdirAll(filepath.Dir(to), 0o775); err != nil {
		return err
	}

	if err := git.Move(root, m.From, m.To); err != nil {
		return err
	}

	former := workspace.FormerHomeIn(root).Rules
	for dir := filepath.Dir(from); walk.Within(former, dir) && os.Remove(dir) == nil; {
		dir = filepath.Dir(dir)
	}

	return nil
}

func (p Project) MoveNotice() []string {
	if p.ToMove == 0 {
		return nil
	}

	return []string{fmt.Sprintf("ℹ %d file(s) of the project's own rules stand in .commandments/custom/, which is still read: `%s rule move` moves them to commandments/.",
		p.ToMove, binary.Here())}
}
