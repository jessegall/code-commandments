package contract

import (
	"path/filepath"
	"slices"
)

// TwiceOver is the stream with every file in it a second time under a twin path. A file that was scanned as a root of
// its own has its twin scanned as a root too, so the twin is judged from the same folder as the file it copies.
func (s *Stream) TwiceOver() *Stream {
	doubled := *s
	doubled.Files = make([]*File, 0, len(s.Files)*2)
	doubled.Files = append(doubled.Files, s.Files...)
	doubled.Header.Roots = slices.Clone(s.Header.Roots)

	for _, file := range s.Files {
		again := *file
		again.Path = twinOf(file.Path)
		doubled.Files = append(doubled.Files, &again)

		if slices.Contains(s.Header.Roots, file.Path) {
			doubled.Header.Roots = append(doubled.Header.Roots, again.Path)
		}
	}

	return &doubled
}

func twinOf(path string) string {
	return path + ".twin" + filepath.Ext(path)
}
