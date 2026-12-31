package contract

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"reflect"
	"slices"
	"strings"
	"sync"
)

// packedMark opens a packed file, so a line kept as text is told apart from one.
const packedMark = "packed 1\n"

// packer writes a value in a compact form a cache keeps between runs: every string once in a table ahead of the value,
// and of a struct only the fields that hold something, named once by the shape of its type.
type packer struct {
	body    []byte
	strings []string
	places  map[string]int
}

// fieldNames names the fields of every struct a line packs, in the order their places in it count, so a line packed
// before a struct gained or moved a field still reads.
var fieldNames = sync.OnceValue(func() string {
	fileShape()
	var structs []*shape
	for of, each := range shapesOf {
		if len(each.fields) > 0 {
			structs = append(structs, shapesOf[of])
		}
	}
	slices.SortFunc(structs, func(a, b *shape) int { return strings.Compare(a.of.Name(), b.of.Name()) })
	var lines strings.Builder
	for _, each := range structs {
		lines.WriteString(each.of.Name())
		for _, field := range each.fields {
			lines.WriteString(" " + field.name)
		}
		lines.WriteByte('\n')
	}

	return lines.String()
})

// unpacker reads what a packer wrote. Every read past the end or outside the table fails, so a damaged line is refused.
type unpacker struct {
	left    []byte
	strings []string
	// moved are the fields of each struct as the line names them, when it names others than this build does.
	moved  map[*shape][]*packedField
	failed error
}

// shape is how one type is packed: what it writes and reads of a value of it.
type shape struct {
	of     reflect.Type
	write  func(*packer, reflect.Value)
	read   func(*unpacker, reflect.Value)
	fields []*packedField
}

// packedField is one field of a struct a packer writes.
type packedField struct {
	name string
	at   int
	held *shape
}

var shapesOf = map[reflect.Type]*shape{}

var fileShape = sync.OnceValue(func() *shape { return shapeOf(reflect.TypeFor[File]()) })

var factsShape = sync.OnceValue(func() *shape {
	fileShape()

	return shapesOf[reflect.TypeFor[Facts]()]
})

// Pack is a file line as a cache keeps it, each of its strings as marked writes it.
func Pack(raw []byte, marked func(string) string) ([]byte, error) {
	file, err := decodedFile(raw)
	if err != nil {
		return nil, err
	}

	return packing(file).line(marked), nil
}

// Unpack is the file line a packed one was made of, as a bridge writes it, naming its read sets by the ids given.
func Unpack(raw []byte, unmarked func(string) string, readSets []string) ([]byte, error) {
	file, err := unpacked(raw, unmarked)
	if err != nil {
		return nil, err
	}

	file.ReadSets = readSets

	return json.Marshal(Line{File: file})
}

func IsPacked(raw []byte) bool {
	return bytes.HasPrefix(raw, []byte(packedMark))
}

func packing(file *File) *packer {
	p := newPacker()
	fileShape().write(p, reflect.ValueOf(file).Elem())

	return p
}

func (p *packer) line(marked func(string) string) []byte {
	out := appendText([]byte(packedMark), fieldNames())
	out = binary.AppendUvarint(out, uint64(len(p.strings)))
	for _, text := range p.strings {
		out = appendText(out, marked(text))
	}

	return append(out, p.body...)
}

func newPacker() *packer {
	return &packer{places: map[string]int{}}
}

func appendText(out []byte, text string) []byte {
	return append(binary.AppendUvarint(out, uint64(len(text))), text...)
}

func unpacked(raw []byte, unmarked func(string) string) (*File, error) {
	u := &unpacker{left: raw[len(packedMark):]}
	whole := fileShape()
	if named := u.text(); named != fieldNames() {
		u.movedAs(named)
	}
	u.strings = make([]string, u.count())
	for at := range u.strings {
		u.strings[at] = unmarked(u.text())
	}
	file := &File{}
	whole.read(u, reflect.ValueOf(file).Elem())
	if u.failed == nil && len(u.left) > 0 {
		u.fail("holds %d bytes too many", len(u.left))
	}
	if u.failed != nil {
		return nil, u.failed
	}

	return file, nil
}

func (u *unpacker) movedAs(named string) {
	u.moved = map[*shape][]*packedField{}
	byName := map[string]*shape{}
	for _, each := range shapesOf {
		if len(each.fields) > 0 {
			byName[each.of.Name()] = each
		}
	}
	for line := range strings.Lines(named) {
		words := strings.Fields(line)
		if len(words) == 0 || byName[words[0]] == nil {
			u.fail("names fields of a type that is not known: %q", line)

			return
		}
		held := byName[words[0]]
		for _, word := range words[1:] {
			at := slices.IndexFunc(held.fields, func(field *packedField) bool { return field.name == word })
			if at < 0 {
				u.fail("holds a field %q that %s does not have", word, words[0])

				return
			}
			u.moved[held] = append(u.moved[held], held.fields[at])
		}
	}
}

func (u *unpacker) fail(format string, values ...any) {
	if u.failed == nil {
		u.failed = fmt.Errorf("a packed line "+format, values...)
	}
	u.left = nil
}

func (u *unpacker) number() uint64 {
	number, size := binary.Uvarint(u.left)
	if size <= 0 {
		u.fail("ends too early")

		return 0
	}
	u.left = u.left[size:]

	return number
}

func (u *unpacker) count() int {
	count := u.number()
	if count > uint64(len(u.left)) {
		u.fail("counts %d where %d bytes are left", count, len(u.left))

		return 0
	}

	return int(count)
}

func (u *unpacker) text() string {
	size := u.count()
	text := string(u.left[:size])
	u.left = u.left[size:]

	return text
}

func (u *unpacker) told() string {
	at := u.number()
	if at >= uint64(len(u.strings)) {
		u.fail("names string %d of %d", at, len(u.strings))

		return ""
	}

	return u.strings[at]
}

func (p *packer) tell(text string) {
	at, known := p.places[text]
	if !known {
		at = len(p.strings)
		p.places[text] = at
		p.strings = append(p.strings, text)
	}
	p.body = binary.AppendUvarint(p.body, uint64(at))
}

func shapeOf(of reflect.Type) *shape {
	if known, shaped := shapesOf[of]; shaped {
		return known
	}
	made := &shape{of: of}
	shapesOf[of] = made
	if of == reflect.TypeFor[Value]() {
		made.write = func(p *packer, value reflect.Value) { p.tell(string(value.Interface().(Value).raw)) }
		made.read = func(u *unpacker, into reflect.Value) { into.Addr().Interface().(*Value).raw = []byte(u.told()) }

		return made
	}
	switch of.Kind() {
	case reflect.String:
		made.write = func(p *packer, value reflect.Value) { p.tell(value.String()) }
		made.read = func(u *unpacker, into reflect.Value) { into.SetString(u.told()) }
	case reflect.Int:
		made.write = func(p *packer, value reflect.Value) { p.body = binary.AppendVarint(p.body, value.Int()) }
		made.read = func(u *unpacker, into reflect.Value) {
			number := u.number()
			into.SetInt(int64(number>>1) ^ -int64(number&1))
		}
	case reflect.Bool:
		made.write = func(p *packer, value reflect.Value) {
			said := uint64(0)
			if value.Bool() {
				said = 1
			}
			p.body = binary.AppendUvarint(p.body, said)
		}
		made.read = func(u *unpacker, into reflect.Value) { into.SetBool(u.number() == 1) }
	case reflect.Pointer:
		held := shapeOf(of.Elem())
		made.write = func(p *packer, value reflect.Value) { held.write(p, value.Elem()) }
		made.read = func(u *unpacker, into reflect.Value) {
			fresh := reflect.New(of.Elem())
			held.read(u, fresh.Elem())
			into.Set(fresh)
		}
	case reflect.Slice:
		held := shapeOf(of.Elem())
		made.write = func(p *packer, value reflect.Value) {
			p.body = binary.AppendUvarint(p.body, uint64(value.Len()))
			for at := range value.Len() {
				held.write(p, value.Index(at))
			}
		}
		made.read = func(u *unpacker, into reflect.Value) {
			size := u.count()
			into.Set(reflect.MakeSlice(of, size, size))
			for at := range size {
				held.read(u, into.Index(at))
			}
		}
	case reflect.Struct:
		made.asStruct()
	default:
		panic("contract: a " + of.String() + " cannot be packed")
	}

	return made
}

func (s *shape) asStruct() {
	for at := range s.of.NumField() {
		field := s.of.Field(at)
		if field.IsExported() && !strings.HasPrefix(field.Tag.Get("json"), "-") {
			s.fields = append(s.fields, &packedField{name: field.Name, at: at, held: shapeOf(field.Type)})
		}
	}
	if len(s.fields) > 64 {
		panic("contract: " + s.of.String() + " has more fields than a packed line can name")
	}
	s.write = func(p *packer, value reflect.Value) {
		held := uint64(0)
		for at, field := range s.fields {
			if !value.Field(field.at).IsZero() {
				held |= 1 << at
			}
		}
		p.body = binary.AppendUvarint(p.body, held)
		for left := held; left != 0; left &= left - 1 {
			field := s.fields[bits.TrailingZeros64(left)]
			field.held.write(p, value.Field(field.at))
		}
	}
	s.read = func(u *unpacker, into reflect.Value) {
		fields := s.fields
		if u.moved != nil {
			fields = u.moved[s]
		}
		for left := u.number(); left != 0; left &= left - 1 {
			at := bits.TrailingZeros64(left)
			if at >= len(fields) {
				u.fail("names field %d of %s", at, s.of.Name())

				return
			}
			fields[at].held.read(u, into.Field(fields[at].at))
		}
	}
}
