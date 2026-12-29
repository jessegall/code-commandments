package scan

import (
	"bytes"
	"compress/gzip"
	"io"
	"sync"
)

// zippers are the writers kept lines are compressed with, at the fastest level: a line is written once for every time
// its file changes, and a fifth of its size is nearly all there is to gain.
var zippers = sync.Pool{New: func() any {
	zipper, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)

	return zipper
}}

// zipped writes a kept line to a file, compressed.
func zipped(into io.Writer, line string) error {
	zipper := zippers.Get().(*gzip.Writer)
	defer zippers.Put(zipper)
	zipper.Reset(into)
	if _, err := io.WriteString(zipper, line); err != nil {
		return err
	}

	return zipper.Close()
}

// usedLine reads a kept line and renews its clock as used does. A line an older release kept is not compressed, and is
// read as it stands.
func usedLine(path string) ([]byte, error) {
	raw, err := used(path)
	if err != nil || !bytes.HasPrefix(raw, []byte{0x1f, 0x8b}) {
		return raw, err
	}
	unzipped, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}

	return io.ReadAll(unzipped)
}
