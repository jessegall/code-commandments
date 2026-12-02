package gotree_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/bridge/gotree"
	"github.com/jessegall/code-commandments/contract"
)

var typedModule = map[string]string{
	"go.mod":          "module example.com/shop\n",
	"money/money.go":  "package money\n\ntype Money struct {\n\tcents int\n}\n\nfunc Of(cents int) Money { return Money{cents: cents} }\n\nfunc (m Money) Cents() int { return m.cents }\n",
	"cart/cart.go":    "package cart\n\nimport \"example.com/shop/money\"\n\ntype Cart struct {\n\tlines []money.Money\n\tnote  *string\n}\n\nfunc (c *Cart) Total() money.Money {\n\ttotal := 0\n\tfor _, line := range c.lines {\n\t\ttotal += line.Cents()\n\t}\n\n\treturn money.Of(total)\n}\n\nfunc (c *Cart) Lines() []money.Money { return c.lines }\n",
	"cart/outside.go": "package cart\n\nimport \"net/http\"\n\nfunc Serve(w http.ResponseWriter) { w.WriteHeader(200) }\n",
}

func typedStream(t *testing.T) *contract.Stream {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, source := range typedModule {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var written bytes.Buffer
	if err := gotree.Write(&written, []string{root}, nil); err != nil {
		t.Fatalf("the bridge wrote nothing: %v", err)
	}
	stream, err := contract.ReadAll(bytes.NewReader(written.Bytes()))
	if err != nil {
		t.Fatalf("the stream breaks the contract: %v", err)
	}

	return stream
}

func TestAnExpressionCarriesTheTypeTheCheckerGave(t *testing.T) {
	file := fileNamed(t, typedStream(t), "cart.go")

	if file.Resolver == nil || file.Resolver.Tool != "go/types" || !file.Resolver.Ran {
		t.Fatalf("the file says its resolver is %+v", file.Resolver)
	}

	texts := map[string]bool{}
	for node := range file.Nodes() {
		if node.Resolved != nil {
			texts[node.Resolved.Text] = true
		}
	}
	for _, want := range []string{"example.com/shop/money.Money", "int", "[]example.com/shop/money.Money"} {
		if !texts[want] {
			t.Errorf("no expression resolves to %q", want)
		}
	}

	slice := typeNamed(t, file, "[]example.com/shop/money.Money")
	if slice.Kind != "array" {
		t.Errorf("a slice is written as kind %q", slice.Kind)
	}
	if slice.Element == nil || slice.Element.Text != "example.com/shop/money.Money" {
		t.Errorf("a slice carries the element %+v", slice.Element)
	}
	if slice.Nullable == nil || *slice.Nullable {
		t.Error("a slice is written as admitting absence, where a nil slice ranges cleanly")
	}

	money := typeNamed(t, file, "example.com/shop/money.Money")
	if money.Kind != "named" || money.Name != "example.com/shop/money.Money" {
		t.Errorf("a named type is written as %q named %q", money.Kind, money.Name)
	}
	if money.ValueType == nil || !*money.ValueType {
		t.Error("a struct is not written as a value type, though Go copies one")
	}
}

func TestAPointerAdmitsAbsenceAndASliceDoesNot(t *testing.T) {
	file := fileNamed(t, typedStream(t), "cart.go")

	pointer := typeNamed(t, file, "*example.com/shop/cart.Cart")
	if pointer.Nullable == nil || !*pointer.Nullable {
		t.Error("a pointer is not written as admitting absence")
	}
	if pointer.Kind != "pointer" {
		t.Errorf("a pointer is written as kind %q", pointer.Kind)
	}
	if pointer.Element == nil || pointer.Element.Text != "example.com/shop/cart.Cart" {
		t.Errorf("a pointer carries %+v as what it points at", pointer.Element)
	}
}

func TestAMapCarriesItsKeyAndItsValue(t *testing.T) {
	source := "package shop" + "\n" + "\n" + "func read(row map[string]any) any { return row[" + "\"" + "total" + "\"" + "] }" + "\n"
	root := module(t, map[string]string{
		"go.mod": "module example.com/shop" + "\n",
		"bag.go": source,
	})

	var written bytes.Buffer
	if err := gotree.Write(&written, []string{root}, nil); err != nil {
		t.Fatal(err)
	}
	stream, err := contract.ReadAll(bytes.NewReader(written.Bytes()))
	if err != nil {
		t.Fatalf("the stream breaks the contract: %v", err)
	}

	held := typeNamed(t, fileNamed(t, stream, "bag.go"), "map[string]any")
	if held.Kind != "map" {
		t.Errorf("a map is written as kind %q", held.Kind)
	}
	if held.Element == nil || held.Element.Text != "any" {
		t.Errorf("a map carries %+v as its element", held.Element)
	}
	if len(held.Args) != 2 || held.Args[0].Text != "string" {
		t.Errorf("a map carries %d args, where its key comes first", len(held.Args))
	}
	if held.Nullable == nil || *held.Nullable {
		t.Error("a map is written as admitting absence, where a nil map reads")
	}
}

func TestADeclarationCarriesItsOwnId(t *testing.T) {
	file := fileNamed(t, typedStream(t), "cart.go")

	ids := map[string]bool{}
	for node := range file.Nodes() {
		if node.Symbol != "" {
			ids[node.Symbol] = true
		}
	}
	for _, want := range []string{
		"example.com/shop/cart.Cart",
		"example.com/shop/cart.Cart.Total",
		"example.com/shop/cart.Cart.lines",
	} {
		if !ids[want] {
			t.Errorf("no declaration carries the id %q, of %v", want, keys(ids))
		}
	}
}

func TestACallReachesTheDeclarationItCalls(t *testing.T) {
	file := fileNamed(t, typedStream(t), "cart.go")

	reached := map[string]string{}
	for node := range file.Nodes() {
		if node.Target != nil {
			reached[node.Target.Symbol] = node.Target.Type
		}
	}
	if _, found := reached["example.com/shop/money.Money.Cents"]; !found {
		t.Errorf("no call reaches Cents, of %v", keys(reached))
	}
	if reached["example.com/shop/money.Money.Cents"] != "example.com/shop/money.Money" {
		t.Errorf("the call names %q as the type that declares Cents", reached["example.com/shop/money.Money.Cents"])
	}
	if _, found := reached["example.com/shop/money.Of"]; !found {
		t.Errorf("no call reaches the package function Of, of %v", keys(reached))
	}
}

func TestANameSaysWhatItRefersTo(t *testing.T) {
	file := fileNamed(t, typedStream(t), "cart.go")

	refers := map[string]bool{}
	for node := range file.Nodes() {
		if node.Refers != "" {
			refers[node.Refers] = true
		}
	}
	for _, want := range []string{"example.com/shop/money.Money", "example.com/shop/cart.Cart.lines"} {
		if !refers[want] {
			t.Errorf("no name refers to %q, of %v", want, keys(refers))
		}
	}
}

func TestAStandardLibraryTypeIsKnown(t *testing.T) {
	file := fileNamed(t, typedStream(t), "outside.go")

	typeNamed(t, file, "net/http.ResponseWriter")
	if file.Resolver == nil || !file.Resolver.Ran {
		t.Error("the file says no resolver ran on it, though its own package was checked")
	}
}

func TestATypeOutsideTheModuleAndTheStandardLibraryIsUnknownRatherThanWrong(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod":         "module example.com/shop\n",
		"cart/ledger.go": "package cart\n\nimport \"github.com/acme/ledger\"\n\nfunc Book(entry ledger.Entry) { entry.Post() }\n",
	})
	var written bytes.Buffer
	if err := gotree.Write(&written, []string{root}, nil); err != nil {
		t.Fatalf("the bridge wrote nothing: %v", err)
	}
	stream, err := contract.ReadAll(bytes.NewReader(written.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	for node := range fileNamed(t, stream, "ledger.go").Nodes() {
		if node.Resolved != nil && node.Resolved.Text == "github.com/acme/ledger.Entry" {
			t.Errorf("a type of a package nobody read was resolved as %q", node.Resolved.Text)
		}
	}
}

func typeNamed(t *testing.T, file *contract.File, text string) *contract.Type {
	t.Helper()
	for node := range file.Nodes() {
		for _, held := range []*contract.Type{node.Resolved} {
			if held != nil && held.Text == text {
				return held
			}
		}
	}
	t.Fatalf("no node of %s carries the type %q, of %v", file.Path, text, textsIn(file))

	return nil
}

func textsIn(file *contract.File) []string {
	var texts []string
	seen := map[string]bool{}
	for node := range file.Nodes() {
		for _, held := range []*contract.Type{node.Resolved} {
			if held == nil || seen[held.Text] {
				continue
			}
			seen[held.Text] = true
			texts = append(texts, held.Text)
		}
	}

	return texts
}

func keys[V any](held map[string]V) []string {
	var names []string
	for name := range held {
		names = append(names, name)
	}

	return names
}

func TestAFileThatDoesNotTypeCheckKeepsTheFactsAroundIt(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod":  "module example.com/shop\n",
		"bad.go":  "package shop\n\nfunc total() int { return \"not a number\" }\n",
		"good.go": "package shop\n\nfunc rate() int { return 2 }\n",
	})

	var written bytes.Buffer
	if err := gotree.Write(&written, []string{root}, nil); err != nil {
		t.Fatalf("a type error stopped the whole stream: %v", err)
	}
	stream, err := contract.ReadAll(bytes.NewReader(written.Bytes()))
	if err != nil {
		t.Fatalf("the stream breaks the contract: %v", err)
	}

	good := fileNamed(t, stream, "good.go")
	if good.Resolver == nil || !good.Resolver.Ran {
		t.Error("the file beside the bad one says no resolver ran on it")
	}
	typeNamed(t, good, "int")
	typeNamed(t, fileNamed(t, stream, "bad.go"), "untyped string")
}

func TestTheWholeModuleAlwaysWritesTheSameStream(t *testing.T) {
	root := module(t, typedModule)

	var once, again bytes.Buffer
	if err := gotree.Write(&once, []string{root}, nil); err != nil {
		t.Fatal(err)
	}
	if err := gotree.Write(&again, []string{root}, nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(once.Bytes(), again.Bytes()) {
		t.Error("two runs over the same module wrote two different streams")
	}
}

func TestTheStandardLibraryIsReadOnceAProcess(t *testing.T) {
	typedStream(t)
	read := gotree.StandardPackagesRead()
	if read == 0 {
		t.Fatal("net/http was imported, yet no package of the standard library was read")
	}
	typedStream(t)
	if again := gotree.StandardPackagesRead(); again != read {
		t.Errorf("a second run read the standard library again: %d packages, then %d", read, again)
	}
}

func TestAMethodCalledOnWhatAGenericTypeHandsBackIsResolved(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod": "module example.com/shop\n",
		"run/run.go":  "package run\n\nimport \"sync/atomic\"\n\ntype Run struct{ steps int }\n\nvar current atomic.Pointer[Run]\n\nfunc (r *Run) step() { r.steps++ }\n",
		"run/step.go": "package run\n\nfunc Step() {\n\tif held := current.Load(); held != nil {\n\t\theld.step()\n\t}\n}\n",
	})
	var written bytes.Buffer
	if err := gotree.Write(&written, []string{root}, nil); err != nil {
		t.Fatalf("the bridge wrote nothing: %v", err)
	}
	stream, err := contract.ReadAll(bytes.NewReader(written.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	refers := map[string]bool{}
	for node := range fileNamed(t, stream, "step.go").Nodes() {
		if node.Refers != "" {
			refers[node.Refers] = true
		}
	}
	for _, want := range []string{"sync/atomic.Pointer.Load", "example.com/shop/run.Run.step"} {
		if !refers[want] {
			t.Errorf("no name refers to %q, of %v", want, keys(refers))
		}
	}
}

func TestABinaryBuiltWithoutItsGoRootFindsTheStandardLibraryThroughTheInstalledGo(t *testing.T) {
	installed, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skip("no go on this machine to find the standard library through")
	}
	if found := gotree.GoRootFrom(""); found != strings.TrimSpace(string(installed)) {
		t.Errorf("a binary that knows no GOROOT finds %q, the installed go says %q", found, strings.TrimSpace(string(installed)))
	}
	if kept := gotree.GoRootFrom("/opt/known"); kept != "/opt/known" {
		t.Errorf("a GOROOT the binary knows is replaced by %q", kept)
	}
}
