package contract

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

var SupportedVersions = []int{5}

const maxLine = 256 << 20

// Line is one line of a stream; exactly one of its fields is set.
type Line struct {
	Header   *Header   `json:"header,omitempty"`
	File     *File     `json:"file,omitempty"`
	Declared *Declared `json:"declared,omitempty"`
	ReadSet  *ReadSet  `json:"readSet,omitempty"`
	Program  *Program  `json:"program,omitempty"`
	Trailer  *Trailer  `json:"trailer,omitempty"`

	packs *packer
}

// Packed is the file this line holds in the form a cache keeps, each of its strings as marked writes it: as Each packed
// it, or for a line made in this process, from what was written of it.
func (l Line) Packed(raw []byte, marked func(string) string) ([]byte, error) {
	if l.packs == nil {
		return Pack(raw, marked)
	}

	return l.packs.line(marked), nil
}

// Declared is what a bridge parsed a file to learn before it could read the files asked for, in the bridge's own
// writing: handed back with a later request, it stands in for parsing that file again while its contents stand.
type Declared struct {
	Path string `json:"path"`
	Kept string `json:"kept"`
}

// ReadSet is files that shaped the trees of every file line naming it, such as a project's settings and sources: a
// bridge writes it once, before the first line that names it, so a list every file of a project shares is written and
// held once.
type ReadSet struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
}

// Stream is a whole stream, read to its trailer.
type Stream struct {
	Header  Header
	Files   []*File
	Program *Program
	Trailer Trailer
	// WrittenBy names the code of the bridge that wrote the stream and the tree it writes. No line carries it.
	WrittenBy string
}

// Reader reads a stream line by line and refuses one that breaks the contract.
type Reader struct {
	scanner *bufio.Scanner
	number  int
	header  *Header
	files   int
	program bool
	done    bool
	held    *interned
	sets    map[string]*ReadSet
	packs   bool
}

func NewReader(r io.Reader) *Reader {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1<<20), maxLine)

	return &Reader{scanner: scanner}
}

func (r *Reader) Next() (Line, error) {
	if r.done {
		return Line{}, io.EOF
	}
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return Line{}, err
		}

		return Line{}, fmt.Errorf("the stream ends after line %d without a trailer", r.number)
	}
	r.number++
	raw := r.scanner.Bytes()
	if r.header == nil {
		if refused := refusedVersion(raw); refused != nil {
			return Line{}, refused
		}
	}
	if checksSchema() {
		if err := Validate(raw); err != nil {
			return Line{}, &RefusedLine{Number: r.number, Path: pathOf(raw), Reason: err}
		}
	}
	line, err := decode(raw)
	if err != nil {
		return Line{}, fmt.Errorf("line %d: %w", r.number, err)
	}
	if r.packs && line.File != nil {
		line.packs = packing(line.File)
	}
	if err := r.accept(line); err != nil {
		return Line{}, fmt.Errorf("line %d: %w", r.number, err)
	}

	return line, nil
}

func ReadAll(r io.Reader) (*Stream, error) {
	return NewReader(r).Stream()
}

func (r *Reader) Stream() (*Stream, error) {
	return r.Tallied(func() {})
}

func (r *Reader) Tallied(tally func()) (*Stream, error) {
	stream := &Stream{}
	err := r.each(false, func(line Line, _ []byte) error {
		switch {
		case line.Header != nil:
			stream.Header = *line.Header
		case line.File != nil:
			stream.Files = append(stream.Files, line.File)
			if !line.File.Context {
				tally()
			}
		case line.Program != nil:
			stream.Program = line.Program
		case line.Trailer != nil:
			stream.Trailer = *line.Trailer
		}

		return nil
	})
	if err != nil && stream.Header.Contract == "" {
		return nil, err
	}

	return stream, err
}

// Each hands over every line as it was written and, of a file line, packed as well.
func (r *Reader) Each(each func(line Line, raw []byte) error) error {
	return r.each(true, each)
}

func (r *Reader) each(packs bool, each func(line Line, raw []byte) error) error {
	*r = Reader{scanner: r.scanner, number: r.number, packs: packs}
	for {
		line, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := each(line, r.scanner.Bytes()); err != nil {
			return err
		}
	}
}

func decode(raw []byte) (Line, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var line Line
	if err := decoder.Decode(&line); err != nil {
		return Line{}, err
	}

	return line, nil
}

func (r *Reader) accept(line Line) error {
	if line.Header != nil {
		return r.acceptHeader(line.Header)
	}
	if r.header == nil {
		return fmt.Errorf("a stream opens with its header")
	}
	switch {
	case line.File != nil:
		return r.acceptFile(line.File)
	case line.Program != nil:
		return r.acceptProgram(line.Program)
	case line.Declared != nil:
		return nil
	case line.ReadSet != nil:
		return r.acceptReadSet(line.ReadSet)
	default:
		return r.acceptTrailer(line.Trailer)
	}
}

func (r *Reader) acceptHeader(header *Header) error {
	if r.header != nil {
		return fmt.Errorf("a stream has one header")
	}
	if !slices.Contains(SupportedVersions, header.Version) {
		return &VersionRefused{Bridge: header.Bridge.Name, Written: header.Version}
	}
	r.header = header

	return nil
}

func (r *Reader) acceptFile(file *File) error {
	if r.program {
		return fmt.Errorf("%s comes after the program line, which follows every file", file.Path)
	}
	if err := prepared(file); err != nil {
		return err
	}
	if err := r.resolveSets(file); err != nil {
		return err
	}
	r.keep(file)

	return nil
}

// acceptReadSet holds a read set for the lines after it. A set written again names the same files, as streams joined
// one after the other each write the sets their lines name.
func (r *Reader) acceptReadSet(set *ReadSet) error {
	if written, held := r.sets[set.ID]; held {
		if !slices.Equal(written.Files, set.Files) {
			return fmt.Errorf("read set %s is written twice with different files", set.ID)
		}

		return nil
	}
	if r.sets == nil {
		r.sets = map[string]*ReadSet{}
	}
	r.sets[set.ID] = set

	return nil
}

// resolveSets points a file line at the read sets it names, each shared with every other line that names it.
func (r *Reader) resolveSets(file *File) error {
	file.Sets = make([]*ReadSet, 0, len(file.ReadSets))
	for _, id := range file.ReadSets {
		set, written := r.sets[id]
		if !written {
			return fmt.Errorf("%s names read set %s, which no earlier line wrote", file.Path, id)
		}
		file.Sets = append(file.Sets, set)
	}

	return nil
}

func prepared(file *File) error {
	if err := resolveTypes(file); err != nil {
		return fmt.Errorf("%s: %w", file.Path, err)
	}
	if err := link(file); err != nil {
		return fmt.Errorf("%s: %w", file.Path, err)
	}

	return nil
}

func (r *Reader) keep(file *File) {
	if r.held == nil {
		r.held = newInterned()
	}
	r.held.file(file)
	r.files++
}

func (r *Reader) acceptProgram(program *Program) error {
	if r.program {
		return fmt.Errorf("a stream has at most one program line")
	}
	r.program = true

	return nil
}

func (r *Reader) acceptTrailer(trailer *Trailer) error {
	if trailer.Files != r.files {
		return fmt.Errorf("the trailer counts %d files, the stream holds %d", trailer.Files, r.files)
	}
	r.done = true

	return nil
}

func resolveTypes(file *File) error {
	var walk func(node *Node) error
	walk = func(node *Node) error {
		if node == nil {
			return nil
		}
		if node.Facts == nil {
			node.Facts = none
		}
		node.Facts.settled()
		if node.ResolvedType != nil {
			if *node.ResolvedType < 0 || *node.ResolvedType >= len(file.Types) {
				return fmt.Errorf("node %d resolves to type %d, and the file names %d", node.ID, *node.ResolvedType, len(file.Types))
			}
			node.Resolved, node.ResolvedType = file.Types[*node.ResolvedType], nil
		}
		for _, part := range node.Parts {
			for _, child := range part.Nodes {
				if err := walk(child); err != nil {
					return err
				}
			}
		}

		return nil
	}
	err := walk(file.Root)
	file.Types = nil

	return err
}

// Linked links a file built in code rather than read, as the reader links every file it reads: each node knows its
// parent and its number, and a node with no facts holds the shared empty ones. A file already linked is left alone.
func (f *File) Linked() error {
	if len(f.nodes) > 0 || f.Root == nil {
		return nil
	}

	return link(f)
}

func link(file *File) error {
	file.nodes, file.reaches = nil, 0
	var walk func(node, parent *Node) error
	walk = func(node, parent *Node) error {
		if node.ID != len(file.nodes) {
			return fmt.Errorf("node %d is number %d in a pre-order walk", node.ID, len(file.nodes))
		}
		if parent == nil && node.Kind != "file" {
			return fmt.Errorf("a file's root is a file node, not a %s", node.Kind)
		}
		if node.Span.Start > node.Span.End {
			return fmt.Errorf("node %d's span starts after it ends", node.ID)
		}
		node.parent = parent
		if node.Facts == nil {
			node.Facts = none
		}
		node.Facts.settled()
		if node.Span.End > file.reaches {
			file.reaches = node.Span.End
		}
		file.nodes = append(file.nodes, node)
		for _, part := range node.Parts {
			for _, child := range part.Nodes {
				child.role = part.Role
			}
		}
		for _, child := range node.Children() {
			if err := walk(child, node); err != nil {
				return err
			}
		}

		return nil
	}
	file.Root.role = ""
	if err := walk(file.Root, nil); err != nil {
		return err
	}
	for position, comment := range file.Comments {
		if comment.ID != position {
			return fmt.Errorf("comment %d stands at position %d", comment.ID, position)
		}
		if comment.Span.Start > comment.Span.End {
			return fmt.Errorf("comment %d's span starts after it ends", comment.ID)
		}
		if comment.Attached != nil && *comment.Attached >= len(file.nodes) {
			return fmt.Errorf("comment %d is attached to node %d, which the file does not hold", comment.ID, *comment.Attached)
		}
		if comment.Span.End > file.reaches {
			file.reaches = comment.Span.End
		}
	}
	derive(file)

	return nil
}

// refusedVersion reads only the version of a stream's first line, so a stream of another version is refused by name
// before anything else about it is checked.
func refusedVersion(raw []byte) *VersionRefused {
	var opening struct {
		Header *struct {
			Version int `json:"version"`
			Bridge  struct {
				Name string `json:"name"`
			} `json:"bridge"`
		} `json:"header"`
	}
	if json.Unmarshal(raw, &opening) != nil || opening.Header == nil || slices.Contains(SupportedVersions, opening.Header.Version) {
		return nil
	}

	return &VersionRefused{Bridge: opening.Header.Bridge.Name, Written: opening.Header.Version}
}

// VersionRefused is a stream written in a contract version this reader does not read. It is refused before a single
// file of it is read, so nothing it holds can become a finding.
type VersionRefused struct {
	Bridge  string
	Written int
}

func (v *VersionRefused) Error() string {
	return fmt.Sprintf("the %s stream is written in contract version %d, and this reader reads only version %d", v.Bridge, v.Written, SupportedVersions[len(SupportedVersions)-1])
}

// RefusedLine is a line of a bridge's stream the tree's schema refuses: the bridge wrote a fact the contract does not
// declare, so reading it again, or a part of it, refuses it again.
type RefusedLine struct {
	Number int
	Path   string
	Reason error
}

func (r *RefusedLine) Error() string {
	if r.Path == "" {
		return fmt.Sprintf("line %d is refused by the tree's schema: %v", r.Number, r.Reason)
	}

	return fmt.Sprintf("line %d, the tree of %s, is refused by the tree's schema: %v", r.Number, r.Path, r.Reason)
}

func (r *RefusedLine) Unwrap() error {
	return r.Reason
}

func pathOf(raw []byte) string {
	var line struct {
		File *struct {
			Path string `json:"path"`
		} `json:"file"`
	}
	if json.Unmarshal(raw, &line) != nil || line.File == nil {
		return ""
	}

	return line.File.Path
}
