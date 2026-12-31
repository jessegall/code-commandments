package contract

import (
	"fmt"
	"sync"
)

// Kept reads file lines a cache kept between runs, as the reader of the stream that wrote them read them: decoded,
// linked and checked under the stream's header. Lines may be read side by side, and every file it reads shares one
// copy of each value the files repeat.
type Kept struct {
	reader  Reader
	keeping sync.Mutex
}

func KeptUnder(header Header) *Kept {
	return &Kept{reader: Reader{header: &header}}
}

func (k *Kept) File(raw []byte) (*File, error) {
	file, err := decodedFile(raw)
	if err != nil {
		return nil, err
	}

	return k.taken(file)
}

// Packed is the file of a line Pack wrote, each of its strings as unmarked reads it.
func (k *Kept) Packed(raw []byte, unmarked func(string) string) (*File, error) {
	file, err := unpacked(raw, unmarked)
	if err != nil {
		return nil, err
	}

	return k.taken(file)
}

func (k *Kept) taken(file *File) (*File, error) {
	if err := prepared(file); err != nil {
		return nil, err
	}
	k.keeping.Lock()
	defer k.keeping.Unlock()
	k.reader.keep(file)

	return file, nil
}

func decodedFile(raw []byte) (*File, error) {
	line, err := decode(raw)
	if err != nil {
		return nil, err
	}
	if line.File == nil {
		return nil, fmt.Errorf("a kept line holds no file")
	}

	return line.File, nil
}
