package backend_test

import "testing"

func TestAMigrationIsNoTwinOfAnother(t *testing.T) {
	stubs := `<?php
namespace Illuminate\Database\Migrations { abstract class Migration {} }
namespace Shop {
    final class Ledger { public function open(): void {} public function sum(): void {} public function mark(): void {} public function seal(): void {} public function post(): void {} }
}
`
	body := func(steps string) string {
		return "    public function up(\\Shop\\Ledger $ledger): void\n    {\n" + steps + "    }\n"
	}
	poorer := body("        $ledger->open();\n        $ledger->sum();\n        $ledger->mark();\n        $ledger->seal();\n")
	richer := body("        $ledger->open();\n        $ledger->sum();\n        $ledger->mark();\n        $ledger->seal();\n        $ledger->post();\n")
	migration := func(of string) string {
		return "<?php\n\nuse Illuminate\\Database\\Migrations\\Migration;\n\nreturn new class extends Migration\n{\n" + of + "};\n"
	}

	t.Run("two migrations", func(t *testing.T) {
		found := findingsIn(t, "divergent-twin", map[string]string{"stubs.php": stubs, "2026_01_01_000000_close_books.php": migration(poorer), "2026_02_01_000000_close_more_books.php": migration(richer)})
		if len(found) != 0 {
			t.Errorf("a migration, which runs once and is never edited, is told to share a step: %v", found)
		}
	})

	t.Run("two classes of the project", func(t *testing.T) {
		found := findingsIn(t, "divergent-twin", map[string]string{"stubs.php": stubs, "Close.php": "<?php\n\nfinal class Close\n{\n" + poorer + "}\n", "CloseMore.php": "<?php\n\nfinal class CloseMore\n{\n" + richer + "}\n"})
		if len(found) == 0 {
			t.Error("the class that misses the step the other takes is not found")
		}
	})
}
