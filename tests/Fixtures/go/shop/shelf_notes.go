package shop

import (
	"bufio"
	"net/http"
	"net/url"
)

// ShelfNotes posts each shelf and gathers the lines the board answers.
func ShelfNotes(shelves []string) map[string][]string {
	notes := map[string][]string{}
	for _, shelf := range shelves {
		// @sin UncheckedReply
		if board, err := http.PostForm("https://board.test/notes", url.Values{"shelf": {shelf}}); err == nil {
			for lines := bufio.NewScanner(board.Body); lines.Scan(); {
				notes[shelf] = append(notes[shelf], lines.Text())
			}
		}
	}

	return notes
}
