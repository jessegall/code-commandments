package contract

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unsafe"
)

// interned holds one copy of every value a stream repeats: its strings, its lists of strings, its types and its call targets.
type interned struct {
	strings map[string]string
	lists   map[string][]string
	types   map[string]*Type
	targets map[string]*Target
	facts   map[string]*Facts
	// packs writes the key a node's facts are held under, its strings numbered once for the whole stream.
	packs *packer
}

func newInterned() *interned {
	return &interned{strings: map[string]string{}, lists: map[string][]string{}, types: map[string]*Type{}, targets: map[string]*Target{}, facts: map[string]*Facts{}, packs: newPacker()}
}

func (in *interned) file(file *File) {
	file.Path = in.string(file.Path)
	file.Module = in.string(file.Module)
	file.Package = in.string(file.Package)
	for _, node := range file.nodes {
		in.node(node)
	}
	for at := range file.Comments {
		file.Comments[at].Form = in.string(file.Comments[at].Form)
	}
}

func (in *interned) node(node *Node) {
	node.Kind = in.string(node.Kind)
	node.role = in.string(node.role)
	for at := range node.Parts {
		node.Parts[at].Role = in.string(node.Parts[at].Role)
	}
	node.Resolved = in.typed(node.Resolved)
	if node.Facts == none {
		return
	}
	facts := node.Facts
	facts.Name = in.string(facts.Name)
	facts.Symbol = in.string(facts.Symbol)
	facts.Refers = in.string(facts.Refers)
	facts.Target = in.target(facts.Target)
	facts.Modifiers = in.list(facts.Modifiers)
	facts.Form = in.string(facts.Form)
	facts.Operator = in.string(facts.Operator)
	facts.Operators = in.list(facts.Operators)
	facts.LiteralKind = in.string(facts.LiteralKind)
	facts.Resolves = in.string(facts.Resolves)
	facts.Source = in.string(facts.Source)
	facts.Mode = in.string(facts.Mode)
	facts.Passing = in.string(facts.Passing)
	facts.Tag = in.string(facts.Tag)
	node.Facts = in.shared(facts)
}

func (in *interned) shared(facts *Facts) *Facts {
	in.packs.body = in.packs.body[:0]
	factsShape().write(in.packs, reflect.ValueOf(facts).Elem())
	if held, ok := in.facts[string(in.packs.body)]; ok {
		return held
	}
	facts.shared = true
	in.facts[string(in.packs.body)] = facts

	return facts
}

func (in *interned) string(text string) string {
	if text == "" {
		return ""
	}
	if held, ok := in.strings[text]; ok {
		return held
	}
	in.strings[text] = text

	return text
}

func (in *interned) list(texts []string) []string {
	if len(texts) == 0 {
		return texts
	}
	key := strings.Join(texts, "\x00")
	if held, ok := in.lists[key]; ok {
		return held
	}
	for at, text := range texts {
		texts[at] = in.string(text)
	}
	texts = texts[:len(texts):len(texts)]
	in.lists[key] = texts

	return texts
}

func (in *interned) typed(written *Type) *Type {
	if written == nil {
		return nil
	}
	written.Text = in.string(written.Text)
	written.Kind = in.string(written.Kind)
	written.Name = in.string(written.Name)
	written.Constructs = in.string(written.Constructs)
	written.Origin = in.string(written.Origin)
	written.Args = in.typeList(written.Args)
	written.Members = in.typeList(written.Members)
	written.Parameters = in.typeList(written.Parameters)
	written.Returns = in.typed(written.Returns)
	written.Element = in.typed(written.Element)
	for at := range written.Fields {
		written.Fields[at].Name = in.string(written.Fields[at].Name)
		written.Fields[at].Type = in.typed(written.Fields[at].Type)
	}
	key := typeKey(written)
	if held, ok := in.types[key]; ok {
		return held
	}
	in.types[key] = written

	return written
}

func (in *interned) typeList(written []*Type) []*Type {
	for at, part := range written {
		written[at] = in.typed(part)
	}

	return written
}

func (in *interned) target(target *Target) *Target {
	if target == nil {
		return nil
	}
	target.Symbol = in.string(target.Symbol)
	target.Type = in.string(target.Type)
	target.Name = in.string(target.Name)
	target.Parameters = in.list(target.Parameters)
	key := target.Symbol + "\x00" + target.Type + "\x00" + target.Name + "\x00" + strings.Join(target.Parameters, "\x01")
	if held, ok := in.targets[key]; ok {
		return held
	}
	in.targets[key] = target

	return target
}

func typeKey(t *Type) string {
	var key strings.Builder
	for _, text := range []string{t.Text, t.Kind, t.Name, t.Constructs, t.Origin} {
		key.WriteString(text)
		key.WriteByte(0)
	}
	for _, stated := range []*bool{t.Nullable, t.ValueType} {
		if stated == nil {
			key.WriteString("?")
		} else {
			key.WriteString(strconv.FormatBool(*stated))
		}
	}
	if t.Value != nil {
		key.WriteString("=" + string(t.Value.raw))
	}
	for _, parts := range [][]*Type{t.Args, t.Members, t.Parameters, {t.Returns, t.Element}} {
		key.WriteByte('|')
		for _, part := range parts {
			key.WriteString(strconv.FormatUint(uint64(uintptr(unsafe.Pointer(part))), 36))
			key.WriteByte(',')
		}
	}
	for _, field := range t.Fields {
		fmt.Fprintf(&key, "|%s:%p:%t", field.Name, field.Type, field.Optional)
	}

	return key.String()
}
