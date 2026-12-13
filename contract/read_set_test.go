package contract

import (
	"strings"
	"testing"
)

const setFile = `{"file": {"path": "/src/A.php", "language": "php", "errors": 0, "readSets": ["s"], "root": {"id": 0, "kind": "file", "span": [0, 0, 1], "parts": {}}, "comments": []}}`

func readSets(sets ...string) (*Stream, error) {
	lines := append([]string{header}, sets...)
	lines = append(lines, setFile, `{"trailer": {"files": 1}}`)

	return ReadAll(strings.NewReader(strings.Join(lines, "\n") + "\n"))
}

func TestAFileLineSharesTheReadSetItNames(t *testing.T) {
	stream, err := readSets(`{"readSet": {"id": "s", "files": ["/src/B.php", "/src/C.php"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	sets := stream.Files[0].Sets
	if len(sets) != 1 || len(sets[0].Files) != 2 {
		t.Errorf("the file reads the sets %v", sets)
	}
}

func TestAReadSetWrittenAgainWithTheSameFilesIsRead(t *testing.T) {
	set := `{"readSet": {"id": "s", "files": ["/src/B.php"]}}`
	if _, err := readSets(set, set); err != nil {
		t.Errorf("a set joined streams write twice is refused: %v", err)
	}
}

func TestAReadSetWrittenAgainWithOtherFilesIsRefused(t *testing.T) {
	_, err := readSets(`{"readSet": {"id": "s", "files": ["/src/B.php"]}}`, `{"readSet": {"id": "s", "files": ["/src/C.php"]}}`)
	if err == nil {
		t.Error("one id naming two lists of files is read")
	}
}

func TestAFileNamingAReadSetNoLineWroteIsRefused(t *testing.T) {
	if _, err := readSets(); err == nil {
		t.Error("a file naming an unwritten read set is read")
	}
}
