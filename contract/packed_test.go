package contract

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writtenLines(t testing.TB) [][]byte {
	t.Helper()
	trees, _ := filepath.Glob("samples/testdata/expected/*/*.jsonl")
	lines := [][]byte{[]byte(handler)}
	for _, tree := range trees {
		held, err := os.Open(tree)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(held)
		scanner.Buffer(nil, maxLine)
		for scanner.Scan() {
			if strings.HasPrefix(scanner.Text(), `{"file"`) {
				lines = append(lines, []byte(scanner.Text()))
			}
		}
		held.Close()
	}
	if len(lines) < 20 {
		t.Fatalf("only %d file lines to pack", len(lines))
	}

	return lines
}

func unchanged(text string) string { return text }

func TestAPackedLineReadsAsTheLineItWasMadeOf(t *testing.T) {
	for _, raw := range writtenLines(t) {
		written, err := decodedFile(raw)
		if err != nil {
			t.Fatal(err)
		}
		held, err := Pack(raw, unchanged)
		if err != nil {
			t.Fatal(err)
		}
		read, err := unpacked(held, unchanged)
		if err != nil {
			t.Fatalf("%s: %v", written.Path, err)
		}
		if !reflect.DeepEqual(read, written) {
			t.Errorf("%s reads otherwise packed", written.Path)
		}
		line, err := Unpack(held, unchanged, written.ReadSets)
		if err != nil {
			t.Fatal(err)
		}
		if again, err := decodedFile(line); err != nil || !reflect.DeepEqual(again, written) {
			t.Errorf("%s written again reads otherwise: %v", written.Path, err)
		}
	}
}

func TestAPackedLineHoldsEveryFactANodeCanCarry(t *testing.T) {
	facts, rare := &Facts{}, &RareFacts{}
	filled(reflect.ValueOf(facts).Elem())
	filled(reflect.ValueOf(rare).Elem())
	facts.RareFacts = rare
	written := &File{Path: "/a.go", Root: &Node{Kind: "file", Facts: facts, Parts: Parts{{Role: "one", Nodes: []*Node{{ID: 1, Kind: "name"}}}, {Role: "none", List: true, Nodes: []*Node{}}}}, Comments: []Comment{}}
	read, err := unpacked(packing(written).line(unchanged), unchanged)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(read, written) {
		a, _ := json.Marshal(read)
		b, _ := json.Marshal(written)
		t.Errorf("read\n%s\nwritten\n%s", a, b)
	}
}

// filled gives every field of a struct that a line writes a value of its own type.
func filled(value reflect.Value) {
	for at := range value.NumField() {
		field := value.Field(at)
		if !field.CanSet() || value.Type().Field(at).Anonymous {
			continue
		}
		switch field.Interface().(type) {
		case *Value:
			field.Set(reflect.ValueOf(&Value{raw: json.RawMessage(`"told"`)}))
			continue
		}
		switch field.Kind() {
		case reflect.String:
			field.SetString("said " + value.Type().Field(at).Name)
		case reflect.Bool:
			field.SetBool(true)
		case reflect.Int:
			field.SetInt(int64(at) - 20)
		case reflect.Pointer:
			field.Set(reflect.New(field.Type().Elem()))
			if field.Elem().Kind() == reflect.Struct {
				filled(field.Elem())
			}
		case reflect.Slice:
			field.Set(reflect.MakeSlice(field.Type(), 2, 2))
			if field.Type().Elem().Kind() == reflect.Struct {
				filled(field.Index(1))
			}
		}
	}
}

func TestAPackedLineReadsInAnotherCheckout(t *testing.T) {
	held, err := Pack([]byte(handler), func(text string) string { return strings.ReplaceAll(text, "/src", "@") })
	if err != nil || strings.Contains(string(held), "/src") {
		t.Fatalf("the packed line names its checkout: %v", err)
	}
	read, err := unpacked(held, func(text string) string { return strings.ReplaceAll(text, "@", "/a/longer/folder") })
	if err != nil || read.Path != "/a/longer/folder/Reader.php" || read.Reads[0] != "/a/longer/folder/composer.lock" {
		t.Errorf("read in another checkout: %v, %v", read, err)
	}
}

func TestADamagedPackedLineIsRefused(t *testing.T) {
	held, _ := Pack([]byte(handler), unchanged)
	for size := len(packedMark); size < len(held); size++ {
		if _, err := unpacked(held[:size], unchanged); err == nil {
			t.Fatalf("a line cut off after %d of %d bytes was read", size, len(held))
		}
	}
	for at := len(packedMark); at < len(held); at++ {
		damaged := append([]byte{}, held...)
		damaged[at] ^= 0xff
		_, _ = unpacked(damaged, unchanged)
	}
}

func BenchmarkReadingAKeptLine(b *testing.B) {
	lines := writtenLines(b)
	var held [][]byte
	for _, raw := range lines {
		packed, _ := Pack(raw, unchanged)
		held = append(held, packed)
	}
	b.Run("text", func(b *testing.B) {
		for b.Loop() {
			for _, raw := range lines {
				_, _ = decodedFile(raw)
			}
		}
	})
	b.Run("packed", func(b *testing.B) {
		for b.Loop() {
			for _, raw := range held {
				_, _ = unpacked(raw, unchanged)
			}
		}
	})
	b.Run("prepared", func(b *testing.B) {
		kept := KeptUnder(Header{})
		for b.Loop() {
			for _, raw := range held {
				_, _ = kept.Packed(raw, unchanged)
			}
		}
	})
}

func TestALinePackedBeforeAFieldMovedStillReads(t *testing.T) {
	held, _ := Pack([]byte(handler), unchanged)
	want, _ := unpacked(held, unchanged)
	names := fieldNames()
	if !strings.Contains(names, "Resolver Tool Ran\n") {
		t.Fatalf("the fields are named %q", names)
	}
	unknown := []byte(strings.Replace(string(held), "Resolver Tool Ran\n", "Resolver Tool Run\n", 1))
	if read, err := unpacked(unknown, unchanged); err == nil {
		t.Errorf("a line that names a field nobody knows read as %v", read)
	}
	moved := strings.Replace(names, "Span Start End Line\n", "Span End Start Line\n", 1)
	if moved == names {
		t.Fatal("no span is packed")
	}
	read, err := unpacked([]byte(strings.Replace(string(held), names, moved, 1)), unchanged)
	if err != nil {
		t.Fatal(err)
	}
	if read.Root.Span.Start != want.Root.Span.End || read.Root.Span.End != want.Root.Span.Start || read.Root.Span.Line != want.Root.Span.Line {
		t.Errorf("fields named in another order read as %v of %v", read.Root.Span, want.Root.Span)
	}
}

func TestAStreamHandsOverEachFilePackedAsItWasWritten(t *testing.T) {
	var held []byte
	err := NewReader(strings.NewReader(stream(header, handler, trailer))).Each(func(line Line, _ []byte) (failed error) {
		if line.File != nil {
			held, failed = line.Packed(nil, unchanged)
		}

		return failed
	})
	if err != nil {
		t.Fatal(err)
	}
	read, err := unpacked(held, unchanged)
	if err != nil {
		t.Fatal(err)
	}
	if written, _ := decodedFile([]byte(handler)); !reflect.DeepEqual(read, written) {
		t.Error("the file packed while its stream was read holds what the reader made of it, not what the bridge wrote")
	}
}
