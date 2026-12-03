package scan

import (
	"os"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine/php"
)

// A kept line stands on the program line its run wrote: the outside symbols its tree reaches. When that program is
// gone, the lines that stood on it are read again, so a library class they call is never lost to every later run.
func TestAKeptLineIsReadAgainOnceTheProgramItStoodOnIsGone(t *testing.T) {
	if _, err := php.Here().Command(); err != nil {
		t.Skipf("no PHP bridge here: %v", err)
	}
	project := repository(t)
	journalDriven(t, project)
	written(t, project, "composer.json", `{"require": {"acme/sheets": "^1.0"}}`)
	written(t, project, "vendor/autoload.php", "<?php\n\nspl_autoload_register(static function (string $class): void {\n    $path = __DIR__.'/acme/'.basename(str_replace('\\\\', '/', $class)).'.php';\n    if (is_file($path)) {\n        require $path;\n    }\n});\n")
	written(t, project, "vendor/acme/Sheet.php", "<?php\n\nnamespace Acme;\n\nclass Sheet { public function cell(string $at): string { return $at; } }\n")
	written(t, project, "src/Report.php", "<?php\n\nnamespace Shop;\n\nuse Acme\\Sheet;\n\nfinal class Report { public function first(Sheet $sheet): string { return $sheet->cell('A1'); } }\n")

	held := cache.KeptIn()
	cache.KeepIn(t.TempDir())
	t.Cleanup(func() { cache.KeepIn(held) })

	knowsSheet := func(stream *contract.Stream) bool {
		return stream.Program != nil && slices.ContainsFunc(stream.Program.Symbols, func(symbol contract.OutsideSymbol) bool { return symbol.Symbol == `Acme\Sheet` })
	}
	if _, stream := askedOf(t, PHPBridge, project, "src/Report.php"); !knowsSheet(stream) {
		t.Fatalf("the first read does not know Acme\\Sheet: %+v", stream.Program)
	}
	if err := os.Remove(linesKeptFor(PHPBridge, []string{project}).programPath()); err != nil {
		t.Fatal(err)
	}

	asked, stream := askedOf(t, PHPBridge, project, "src/Report.php")
	if !knowsSheet(stream) {
		t.Errorf("with the program its line stood on gone, Report.php was served from its kept line (asked %v) and Acme\\Sheet is unknown: %+v", asked, stream.Program)
	}
}
