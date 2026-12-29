package bridge_test

import (
	"bytes"
	"fmt"
	"github.com/jessegall/code-commandments/bridge"
	"github.com/jessegall/code-commandments/bridge/bridgetest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jessegall/code-commandments/contract"
)

func TestTheRoslynBridgeWritesAValidTreeOfTheCSharpFixture(t *testing.T) {
	root, err := filepath.Abs("../tests/Fixtures/csharp")
	if err != nil {
		t.Fatal(err)
	}
	stream, err := bridge.Once(bridgetest.Roslyn(t, root), bridge.CSharpProjects.Under(root).Arguments()...)
	if err != nil {
		t.Fatal(err)
	}
	if stream.Header.Language != contract.CSharp {
		t.Errorf("the stream is %s, not csharp", stream.Header.Language)
	}
	if len(stream.Files) == 0 {
		t.Error("the stream holds no file")
	}
	refs, forgiven := 0, 0
	for _, file := range stream.Files {
		inSourceOrder(t, file)
		for _, comment := range file.Comments {
			refs += len(comment.Refs)
		}
		for node := range file.Nodes() {
			if node.Kind == "unary" && node.Operator == "assert-present" {
				forgiven++
			}
		}
	}
	if refs == 0 || forgiven == 0 {
		t.Errorf("the fixture's doc references (%d) and forgiven nulls (%d) are not all written", refs, forgiven)
	}
}

func TestTheRoslynBridgeWritesTheSameHoweverManyFilesItReadsAtOnce(t *testing.T) {
	root, err := filepath.Abs("../tests/Fixtures/csharp")
	if err != nil {
		t.Fatal(err)
	}
	command := bridgetest.Roslyn(t, root)
	written := func(atOnce string) []byte {
		started := slices.Concat(command, []string{atOnce}, bridge.CSharpProjects.Under(root).Arguments())
		stream, err := exec.Command(started[0], started[1:]...).Output()
		if err != nil {
			t.Fatal(err)
		}

		return stream
	}
	alone := written("--at-once=1")
	if len(alone) == 0 {
		t.Fatal("the bridge wrote nothing")
	}
	if !bytes.Equal(alone, written("--at-once=4")) {
		t.Error("the bridge reading four files at once writes another stream than reading one at a time")
	}
}

func TestAServedRoslynBridgeWritesOnlyTheFilesItWasAskedToWrite(t *testing.T) {
	root, err := filepath.Abs("../tests/Fixtures/csharp")
	if err != nil {
		t.Fatal(err)
	}
	server, err := bridge.Serve(bridgetest.Roslyn(t, root))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	written := filepath.Join(root, "Shop/Orders/GiftWrapping.cs")
	stream, err := server.Ask(bridge.AskedOf(bridge.CSharpProjects, bridge.ListedAs(".cs", root), []string{written}).Request())
	if err != nil {
		t.Fatal(err)
	}
	if len(stream.Files) != 1 || stream.Files[0].Context || stream.Files[0].Path != written {
		t.Errorf("the bridge wrote %d files where it was asked for %s alone", len(stream.Files), written)
	}
}

func TestTheRoslynBridgeWritesALocalWhoseInitializerForgivesItself(t *testing.T) {
	root := t.TempDir()
	source := "namespace Shop;\n\npublic static class Till\n{\n    public static void Open()\n    {\n        var drawer = drawer!;\n    }\n}\n"
	if err := os.WriteFile(filepath.Join(root, "Till.cs"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stream, err := bridge.Once(bridgetest.Roslyn(t, root), bridge.CSharpProjects.Under(root).Arguments()...)
	if err != nil {
		t.Fatal(err)
	}
	if len(stream.Files) != 1 {
		t.Errorf("the stream holds %d files, not the till", len(stream.Files))
	}
}

func TestTheRoslynBridgeWritesAnExpressionNestedDeeperThanTheSerializersDefault(t *testing.T) {
	root := t.TempDir()
	source := "namespace Shop;\n\npublic static class Banner\n{\n    public static string Text() => \"a\"" + strings.Repeat(" + \"a\"", 200) + ";\n}\n"
	if err := os.WriteFile(filepath.Join(root, "Banner.cs"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stream, err := bridge.Once(bridgetest.Roslyn(t, root), bridge.CSharpProjects.Under(root).Arguments()...)
	if err != nil {
		t.Fatal(err)
	}
	if len(stream.Files) != 1 {
		t.Errorf("the stream holds %d files, not the banner", len(stream.Files))
	}
}

func TestTheRoslynBridgeWritesATypeItCouldNotResolveInsideAnotherAsOpaque(t *testing.T) {
	root := t.TempDir()
	source := "namespace Shop;\n\npublic sealed class Shelf\n{\n    public (int Count, Missing Item) Top() => default;\n\n    public System.Collections.Generic.List<Missing> All() => new();\n\n    public void Report() => Print((\"shelves\", missing.Count.ToString()));\n\n    private void Print((string, string) row) { }\n}\n"
	if err := os.WriteFile(filepath.Join(root, "Shelf.cs"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := bridge.Once(bridgetest.Roslyn(t, root), bridge.CSharpProjects.Under(root).Arguments()...); err != nil {
		t.Fatal(err)
	}
}

func TestTheImageNameIsTheOneTheBridgesSourcesAreBuiltAs(t *testing.T) {
	want, err := bridge.RoslynSourcesImage("..")
	if err != nil {
		t.Fatal(err)
	}

	if bridge.RoslynImage() != want {
		t.Errorf("bridge/roslyn/IMAGE names %s, but the sources are built as %s: run scripts/roslyn-image, which writes it", bridge.RoslynImage(), want)
	}
}

func TestTheRoslynBridgeGivenAPathItCannotSeeSaysSoAndExitsWithinSeconds(t *testing.T) {
	root := t.TempDir()
	command := bridgetest.Roslyn(t, root)
	gone := filepath.Join(root, "gone")
	start := time.Now()
	errs, ran, _ := bounded(t, time.Minute, func() (string, bool) {
		_, errs, ran, _ := bridge.Run(command, gone)

		return errs, ran
	})
	if ran {
		t.Fatal("the bridge exited cleanly over a path that is not there")
	}
	if want := "roslyn-bridge: there is no file or folder at " + gone + " to read"; strings.TrimSpace(errs) != want {
		t.Errorf("the bridge said %q, not the one line %q", errs, want)
	}
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("the bridge took %s to fail", took)
	}
}

func TestAServedRoslynBridgeAskedForAPathItCannotSeeSaysSoAndExitsWithinSeconds(t *testing.T) {
	root := t.TempDir()
	server, err := bridge.Serve(bridgetest.Roslyn(t, root))
	if err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(root, "gone")
	start := time.Now()
	asked, closed, _ := bounded(t, time.Minute, func() (string, bool) {
		_, asked := server.Ask(bridge.Request{Paths: []string{gone + ".cs"}})
		closed := server.Close()

		return fmt.Sprint(asked), closed == nil
	})
	if !strings.Contains(asked, "roslyn-bridge: there is no file or folder at "+gone+".cs to read") {
		t.Errorf("the served bridge answered %q, not why it failed", asked)
	}
	if closed {
		t.Error("the served bridge exited cleanly after a request it could not read")
	}
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("the served bridge took %s to fail", took)
	}
}

func bounded(t *testing.T, limit time.Duration, call func() (string, bool)) (string, bool, bool) {
	t.Helper()
	type answer struct {
		text string
		ok   bool
	}
	answered := make(chan answer, 1)
	go func() {
		text, ok := call()
		answered <- answer{text, ok}
	}()
	select {
	case got := <-answered:
		return got.text, got.ok, true
	case <-time.After(limit):
		t.Fatalf("the bridge was still running after %s", limit)
	}

	return "", false, false
}
