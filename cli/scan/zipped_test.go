package scan

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAKeptLineIsCompressedAndReadBackAsItWas(t *testing.T) {
	line := strings.Repeat(`{"kind":"call","name":"total"},`, 200)
	path := filepath.Join(t.TempDir(), "a.line")
	for range 2 {
		var held bytes.Buffer
		if err := zipped(&held, []byte(line)); err != nil {
			t.Fatal(err)
		}
		if held.Len() > len(line)/4 {
			t.Errorf("a line of %d bytes takes %d", len(line), held.Len())
		}
		if err := os.WriteFile(path, held.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		if read, err := usedLine(path); err != nil || string(read) != line {
			t.Errorf("read back %d bytes of %d: %v", len(read), len(line), err)
		}
	}
}

func TestALineAnOlderReleaseKeptPlainIsStillRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.line")
	if err := os.WriteFile(path, []byte(`{"file":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if read, err := usedLine(path); err != nil || string(read) != `{"file":{}}` {
		t.Errorf("read %q: %v", read, err)
	}
}

func TestACompressedLineCutShortIsNotRead(t *testing.T) {
	var held bytes.Buffer
	if err := zipped(&held, []byte(strings.Repeat("a line", 100))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "a.line")
	if err := os.WriteFile(path, held.Bytes()[:held.Len()/2], 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := usedLine(path); err == nil {
		t.Error("half a line was read as a whole one")
	}
}
