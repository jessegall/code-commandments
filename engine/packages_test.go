package engine_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/engine"
)

// packaged is a codebase of one file of the language holding one call per target given, in a project whose manifest
// is the file named, written as given; no manifest when its name is empty. A target's "form" is the call's form, not
// part of its target.
func packaged(t *testing.T, language, manifest, written string, targets ...map[string]string) []engine.Match {
	t.Helper()

	return packagedBelow(t, "", language, manifest, written, targets...)
}

// packagedBelow is packaged with the project, its manifest and its file in a folder below the root the stream names, as
// a run judging a folder that holds the project names that folder.
func packagedBelow(t *testing.T, below, language, manifest, written string, targets ...map[string]string) []engine.Match {
	t.Helper()
	root := t.TempDir()
	project := filepath.Join(root, below)
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if manifest != "" {
		if err := os.WriteFile(filepath.Join(project, manifest), []byte(written), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var statements []string
	for at, target := range targets {
		form := target["form"]
		target = maps.Clone(target)
		delete(target, "form")
		expression := map[string]any{
			"id": 3 + 3*at, "kind": "call", "span": []int{at, at + 1, at + 1}, "target": target,
			"parts": map[string]any{"callee": map[string]any{"id": 4 + 3*at, "kind": "reference", "span": []int{at, at + 1, at + 1}, "name": target["name"]}},
		}
		if form != "" {
			expression["form"] = form
		}
		call, _ := json.Marshal(map[string]any{
			"id": 2 + 3*at, "kind": "expression-statement", "span": []int{at, at + 1, at + 1},
			"parts": map[string]any{"expression": expression},
		})
		statements = append(statements, string(call))
	}
	path := filepath.Join(project, "probe.source")
	stream := fmt.Sprintf(`{"header": {"contract": "tree", "version": 5, "language": %q, "bridge": {"name": "probe", "version": "8.0.0"}, "roots": [%q]}}
{"file": {"path": %q, "language": %q, "errors": 0, "module": "probe", "resolver": {"tool": %q, "ran": true}, "root": {"id": 0, "kind": "file", "span": [0, 99, 1], "parts": {"modules": [{"id": 1, "kind": "module", "span": [0, 99, 1], "name": "probe", "parts": {"statements": [%s]}}]}}, "comments": []}}
{"trailer": {"files": 1}}
`, language, root, path, language, map[string]string{"php": "php-parser", "csharp": "roslyn", "python": "mypy", "typescript": "tsc", "go": "go/types"}[language], strings.Join(statements, ", "))
	codebase, err := engine.FromString(stream, nil)
	if err != nil {
		t.Fatal(err)
	}

	return codebase.WhereKind("call").Get()
}

func init() {
	engine.RegisterPackageFacts(engine.PackageFacts{Package: "laravel/framework", Ecosystem: engine.Composer, Versions: ">=8", Entries: []engine.PackageEntry{
		{Type: `Illuminate\Database\Eloquent\Builder`, Name: "get", Effect: "executes-query", Execution: "call"},
	}})
	engine.RegisterPackageFacts(engine.PackageFacts{Package: "spatie/laravel-data", Ecosystem: engine.Composer, Versions: ">=3", Entries: []engine.PackageEntry{
		{Type: `Spatie\LaravelData\Data`, Name: "from", Effect: "cast-result-type", Execution: "call"},
	}})
	engine.RegisterPackageFacts(engine.PackageFacts{Package: "Microsoft.EntityFrameworkCore", Ecosystem: engine.NuGet, Versions: ">=6", Entries: []engine.PackageEntry{
		{Type: "System.Linq.Queryable", Name: "Where", Effect: "deferred-query", Execution: "iteration"},
		{Type: "Microsoft.EntityFrameworkCore.EntityFrameworkQueryableExtensions", Name: "ToListAsync", Effect: "executes-query", Execution: "call"},
	}})
}

const composerLock = `{"packages": [{"name": "laravel/framework", "version": "v10.48.2"}, {"name": "spatie/laravel-data", "version": "4.5.0"}]}`

func TestHasEffectOfALaravelQueryMethodAndNotOfALookalike(t *testing.T) {
	calls := packaged(t, "php", "composer.lock", composerLock,
		map[string]string{"symbol": `Illuminate\Database\Eloquent\Builder::get`, "type": `Illuminate\Database\Eloquent\Builder`, "name": "get"},
		map[string]string{"symbol": `App\Reports::get`, "type": `App\Reports`, "name": "get"},
	)
	if calls[0].HasEffect("executes-query") != engine.True || calls[1].HasEffect("executes-query") != engine.False {
		t.Errorf("the builder's get reads %v and a lookalike get %v", calls[0].HasEffect("executes-query"), calls[1].HasEffect("executes-query"))
	}
}

// A partial call `$query->get(?)` makes a closure and runs no query where it is written; the call it makes later does.
func TestAPartialCallHasNoneOfItsCalleesEffects(t *testing.T) {
	calls := packaged(t, "php", "composer.lock", composerLock,
		map[string]string{"symbol": `Illuminate\Database\Eloquent\Builder::get`, "type": `Illuminate\Database\Eloquent\Builder`, "name": "get", "form": "partial"},
		map[string]string{"symbol": `Illuminate\Database\Eloquent\Builder::get`, "type": `Illuminate\Database\Eloquent\Builder`, "name": "get"},
	)
	if calls[0].HasEffect("executes-query") != engine.False || calls[1].HasEffect("executes-query") != engine.True {
		t.Errorf("the partial get reads %v and the plain get %v", calls[0].HasEffect("executes-query"), calls[1].HasEffect("executes-query"))
	}
}

// A stream served from the cache names the folder the run judges as its root, while a stream the bridge writes names
// every file it read; the packages a project holds stand on its own files either way, so a project in a folder below
// the root keeps its manifest.
func TestAProjectInAFolderBelowTheRootHoldsItsOwnPackages(t *testing.T) {
	calls := packagedBelow(t, "backend", "php", "composer.lock", composerLock,
		map[string]string{"symbol": `Illuminate\Database\Eloquent\Builder::get`, "type": `Illuminate\Database\Eloquent\Builder`, "name": "get"})
	if effect := calls[0].HasEffect("executes-query"); effect != engine.True {
		t.Errorf("with composer.lock in the project below the root the builder's get reads %v", effect)
	}
}

func TestHasEffectOfASpatieCast(t *testing.T) {
	calls := packaged(t, "php", "composer.lock", composerLock,
		map[string]string{"symbol": `Spatie\LaravelData\Data::from`, "type": `Spatie\LaravelData\Data`, "name": "from"})
	if calls[0].HasEffect("cast-result-type") != engine.True {
		t.Errorf("Data::from casts: %v", calls[0].HasEffect("cast-result-type"))
	}
}

func TestHasEffectOfAnEFCoreDeferredQueryAndAnExecutingOne(t *testing.T) {
	project := `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><PackageReference Include="Microsoft.EntityFrameworkCore" Version="8.0.4" /></ItemGroup></Project>`
	calls := packaged(t, "csharp", "Shop.csproj", project,
		map[string]string{"symbol": "System.Linq.Queryable.Where", "type": "System.Linq.Queryable", "name": "Where"},
		map[string]string{"symbol": "Microsoft.EntityFrameworkCore.EntityFrameworkQueryableExtensions.ToListAsync", "type": "Microsoft.EntityFrameworkCore.EntityFrameworkQueryableExtensions", "name": "ToListAsync"},
	)
	where, list := calls[0], calls[1]
	if where.HasEffect("deferred-query") != engine.True || where.HasEffect("executes-query") != engine.False || list.HasEffect("executes-query") != engine.True {
		t.Errorf("Where defers %v and executes %v; ToListAsync executes %v", where.HasEffect("deferred-query"), where.HasEffect("executes-query"), list.HasEffect("executes-query"))
	}
}

func TestAPackageVersionPinnedCentrallyIsHeld(t *testing.T) {
	pins := `<Project><ItemGroup><PackageVersion Include="Microsoft.EntityFrameworkCore" Version="8.0.4" /></ItemGroup></Project>`
	calls := packaged(t, "csharp", "Directory.Packages.props", pins,
		map[string]string{"symbol": "Microsoft.EntityFrameworkCore.EntityFrameworkQueryableExtensions.ToListAsync", "type": "Microsoft.EntityFrameworkCore.EntityFrameworkQueryableExtensions", "name": "ToListAsync"},
	)
	if effect := calls[0].HasEffect("executes-query"); effect != engine.True {
		t.Errorf("with EF Core pinned in Directory.Packages.props, ToListAsync executes %v", effect)
	}
}

func TestPackageEffectIsUnknownWithoutALockFile(t *testing.T) {
	calls := packaged(t, "php", "", "",
		map[string]string{"symbol": `Illuminate\Database\Eloquent\Builder::get`, "type": `Illuminate\Database\Eloquent\Builder`, "name": "get"})
	if effect := calls[0].HasEffect("executes-query"); effect != engine.Unknown {
		t.Errorf("with no composer.lock the builder's get reads %v", effect)
	}
}

func TestPackageVersionOutsideTheRangeHasNoEffect(t *testing.T) {
	calls := packaged(t, "php", "composer.lock", `{"packages": [{"name": "laravel/framework", "version": "v7.30.0"}]}`,
		map[string]string{"symbol": `Illuminate\Database\Eloquent\Builder::get`, "type": `Illuminate\Database\Eloquent\Builder`, "name": "get"})
	if effect := calls[0].HasEffect("executes-query"); effect != engine.False {
		t.Errorf("Laravel 7 reads %v", effect)
	}
	if !engine.InVersionRange("10.48.2", ">=8 <11") || engine.InVersionRange("11.0", ">=8 <11") {
		t.Errorf("the version range reads wrongly")
	}
}

func init() {
	engine.RegisterPackageFacts(engine.PackageFacts{Package: "laravel/framework", Ecosystem: engine.Composer, Versions: ">=8",
		Exemptions: []engine.PackageExemption{{Tag: "validation-response", On: map[string][]string{`Illuminate\Validation\ValidationException`: {"withMessages"}}}},
		Identities: []engine.PackageIdentity{{Name: "probe-request", Type: `Illuminate\Http\Request`}},
	})
}

func TestExemptedByAResolvedLibraryMethodAndNotALookalike(t *testing.T) {
	calls := packaged(t, "php", "composer.lock", composerLock,
		map[string]string{"symbol": `Illuminate\Validation\ValidationException::withMessages`, "type": `Illuminate\Validation\ValidationException`, "name": "withMessages"},
		map[string]string{"symbol": `App\ValidationException::withMessages`, "type": `App\ValidationException`, "name": "withMessages"},
	)
	if calls[0].ExemptedBy("validation-response") != engine.True || calls[1].ExemptedBy("validation-response") != engine.False {
		t.Errorf("the library's withMessages is excused %v, a lookalike %v", calls[0].ExemptedBy("validation-response"), calls[1].ExemptedBy("validation-response"))
	}
	if calls[0].ExemptedBy("boundary") != engine.False {
		t.Errorf("another tag excuses it: %v", calls[0].ExemptedBy("boundary"))
	}
}

func TestIdentityNamesALibraryType(t *testing.T) {
	if named, found := engine.PackageIdentityNamed("probe-request"); !found || named != `Illuminate\Http\Request` {
		t.Errorf("the identity reads %q, %v", named, found)
	}
}

func TestExemptedByAnAttributeThePackageNames(t *testing.T) {
	engine.RegisterPackageFacts(engine.PackageFacts{Package: "probe/attributes", Ecosystem: engine.Composer, Versions: ">=1",
		Exemptions: []engine.PackageExemption{{Tag: "probe-attribute", Attributes: []string{`Probe\Singleton`}}}})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "composer.lock"), []byte(`{"packages": [{"name": "probe/attributes", "version": "1.0.0"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "probe.source")
	stream := fmt.Sprintf(`{"header": {"contract": "tree", "version": 5, "language": "php", "bridge": {"name": "probe", "version": "8.0.0"}, "roots": [%q]}}
{"file": {"path": %q, "language": "php", "errors": 0, "module": "probe", "resolver": {"tool": "php-parser", "ran": true}, "root": {"id": 0, "kind": "file", "span": [0, 99, 1], "parts": {"modules": [{"id": 1, "kind": "module", "span": [0, 99, 1], "name": "probe", "parts": {"statements": [ {"id": 2, "kind": "annotation", "span": [0, 1, 1], "name": "Singleton", "refers": "Probe\\Singleton", "parts": {"callee": {"id": 3, "kind": "reference", "span": [0, 1, 1], "name": "Singleton", "refers": "Probe\\Singleton"}}}, {"id": 4, "kind": "annotation", "span": [1, 2, 2], "name": "Scoped", "refers": "Probe\\Scoped", "parts": {"callee": {"id": 5, "kind": "reference", "span": [1, 2, 2], "name": "Scoped", "refers": "Probe\\Scoped"}}}]}}]}}, "comments": []}}
{"trailer": {"files": 1}}
`, root, path)
	codebase, err := engine.FromString(stream, nil)
	if err != nil {
		t.Fatal(err)
	}
	annotations := codebase.WhereKind("annotation").Get()
	if len(annotations) != 2 || annotations[0].ExemptedBy("probe-attribute") != engine.True || annotations[1].ExemptedBy("probe-attribute") != engine.False {
		t.Errorf("the named attribute and another read %d annotations: %v", len(annotations), annotations)
	}
}

func init() {
	engine.RegisterPackageFacts(engine.PackageFacts{Package: "vitest", Ecosystem: engine.NPM, Versions: ">=1", Entries: []engine.PackageEntry{
		{Type: "Assertion", Name: "toHaveLength", Effect: "probe-npm-effect", Execution: "call"},
	}})
}

var vitestCall = map[string]string{"symbol": "Assertion.toHaveLength", "type": "Assertion", "name": "toHaveLength"}

func TestAnNpmPackageInBunLockIsHeld(t *testing.T) {
	lock := "{\n  \"lockfileVersion\": 1,\n  \"packages\": {\n    \"@vitest/expect\": [\"@vitest/expect@4.1.11\", \"\", {}, \"sha512-x\"],\n    \"vitest\": [\"vitest@4.1.11\", \"\", { \"dependencies\": { \"@vitest/expect\": \"4.1.11\" } }, \"sha512-y\"],\n  }\n}\n"
	calls := packaged(t, "typescript", "bun.lock", lock, vitestCall)
	if effect := calls[0].HasEffect("probe-npm-effect"); effect != engine.True {
		t.Errorf("with vitest 4 in bun.lock, toHaveLength reads %v", effect)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "bun.lock"), []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	if held := engine.PackagesIn(root)[engine.NPM]; held["@vitest/expect"] != "4.1.11" {
		t.Errorf("a scoped package in bun.lock reads %q", held["@vitest/expect"])
	}
}

func TestAnNpmPackageLockIsHeldByItsTopLevelInstall(t *testing.T) {
	lock := `{"packages": {"": {"name": "app"}, "node_modules/vitest": {"version": "3.2.0"}, "node_modules/other/node_modules/vitest": {"version": "0.5.0"}}}`
	calls := packaged(t, "typescript", "package-lock.json", lock, vitestCall)
	if effect := calls[0].HasEffect("probe-npm-effect"); effect != engine.True {
		t.Errorf("with vitest 3 installed at the top, toHaveLength reads %v", effect)
	}
}

func TestAnNpmPackageOutsideTheRangeHasNoEffect(t *testing.T) {
	lock := `{"packages": {"node_modules/vitest": {"version": "0.34.6"}}}`
	calls := packaged(t, "typescript", "package-lock.json", lock, vitestCall)
	if effect := calls[0].HasEffect("probe-npm-effect"); effect != engine.False {
		t.Errorf("vitest 0.34 reads %v", effect)
	}
}

func TestABunLockPrefersTheTopLevelInstallAndSkipsWorkspaces(t *testing.T) {
	lock := "{\n  \"packages\": {\n    \"aaa/vitest\": [\"vitest@0.5.0\", \"\", {}, \"sha512-a\"],\n    \"app\": [\"app@workspace:packages/app\", {}],\n    \"note\": [\"note@1.0.0\", \"\", { \"description\": \"a \\\"quoted\\\", comma,\" }, \"sha512-n\"],\n    \"vitest\": [\"vitest@4.1.11\", \"\", {}, \"sha512-v\"],\n  },\n}\n"
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "bun.lock"), []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	held := engine.PackagesIn(root)[engine.NPM]
	if held["vitest"] != "4.1.11" {
		t.Errorf("vitest installed at the top and nested reads %q", held["vitest"])
	}
	if _, listed := held["app"]; listed {
		t.Errorf("a workspace package reads as installed: %q", held["app"])
	}
	if held["note"] != "1.0.0" {
		t.Errorf("an entry whose text holds a quoted comma reads %q", held["note"])
	}
}

// A lock file names the same packages in every checkout of a project and from every root a run starts at, so the digest
// that keys what a bridge read is the same in a worktree as in the main checkout, and the same when a line is kept as
// when it is read back; an absolute path, or one relative to the root, would make those reads miss.
func TestInstalledPackagesAreTheSameInEveryCheckoutAndFromEveryRoot(t *testing.T) {
	checkout := func() string {
		t.Helper()
		folder := t.TempDir()
		for name, text := range map[string]string{
			".git/HEAD":                "ref: refs/heads/main\n",
			"Directory.Packages.props": "<Project><ItemGroup><PackageVersion Include=\"Marten\" Version=\"8.0.0\" /></ItemGroup></Project>",
			"src/Shop/Shop.csproj":     "<Project Sdk=\"Microsoft.NET.Sdk\" />",
			"src/Shop/Models/Order.cs": "namespace Shop.Models;",
		} {
			path := filepath.Join(folder, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		return folder
	}

	main, worktree := checkout(), checkout()
	fromShop := engine.InstalledPackages([]string{filepath.Join(main, "src", "Shop")})
	if other := engine.InstalledPackages([]string{filepath.Join(worktree, "src", "Shop")}); other != fromShop {
		t.Errorf("the same lock files gave %s in one checkout and %s in another", fromShop, other)
	}
	if fromModels := engine.InstalledPackages([]string{filepath.Join(main, "src", "Shop", "Models")}); fromModels != fromShop {
		t.Errorf("one checkout gave %s from src/Shop and %s from src/Shop/Models, which find the same lock files: a line kept from one root misses when read from the other", fromShop, fromModels)
	}
}
