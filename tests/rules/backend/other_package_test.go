package backend_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/engine/php"
)

func TestTheTypesOfAnotherPackageAreToldApartWhereTheAnswerIsTheReadersOwn(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{
		"composer.json": `{"autoload": {"psr-4": {"App\\": "app/", "Domain\\Orders\\": "orders/", "Domain\\Billing\\": "billing/"}}}`,
		"orders/Events/Placed.php": `<?php

namespace Domain\Orders\Events;

abstract class OrderEvent { public string $order = ''; }
final class Placed extends OrderEvent {}
final class Cancelled extends OrderEvent {}
`,
		"app/Format.php": `<?php

namespace App;

interface Format { public function read(string $id): string; }
`,
		"orders/Formats.php": `<?php

namespace Domain\Orders;

use App\Format;

final class ShortFormat implements Format { public function __construct(private string $sign) {} public function read(string $id): string { return $this->sign.$id; } }
final class LongFormat implements Format { public function __construct(private string $sign) {} public function read(string $id): string { return $this->sign.'order '.$id; } }
final class OpenFormat implements Format { public function __construct(private string $sign) {} public function read(string $id): string { return $this->sign.$id; } public function reset(): void {} }
`,
		"orders/Dto/PlacedLine.php": `<?php

namespace Domain\Orders\Dto;

final class PlacedLine { public function __construct(public readonly string $order, public readonly int $cents) {} }
final class LineReader { public function __construct(public readonly string $order, private readonly \PDO $rows) {} }
`,
		"billing/BillLine.php": `<?php

namespace Domain\Billing;

use Domain\Orders\Dto\LineReader;
use Domain\Orders\Dto\PlacedLine;

final class BillLine
{
    public function __construct(
        public readonly PlacedLine $line,
        public readonly LineReader $reader,
    ) {}
}
`,
		"billing/BillWriter.php": `<?php

namespace Domain\Billing;

use Domain\Orders\Events\Cancelled;
use Domain\Orders\LongFormat;
use Domain\Orders\OpenFormat;
use Domain\Orders\Events\OrderEvent;
use Domain\Orders\Events\Placed;

final class BillWriter
{
    public function __construct(
        private LongFormat $format,
        private OpenFormat $open,
    ) {}

    public function handle(OrderEvent $event): string
    {
        return match (true) {
            $event instanceof Placed => $this->bill($event->order),
            $event instanceof Cancelled => $this->refund($event->order),
        };
    }

    public function orderOf(OrderEvent $event): string
    {
        return match (true) {
            $event instanceof Placed => 'placed '.$event->order,
            $event instanceof Cancelled => 'cancelled '.$event->order,
        };
    }

    private function bill(string $order): string { return $this->format->read($order); }

    private function refund(string $order): string { return $this->open->read($order); }
}
`,
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	codebase, err := php.Here().Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		sin   string
		lines []int
	}{
		{"type-switch", []int{28}},
		{"concrete-cross-module-dependency", []int{12, 15}},
	} {
		var lines []int
		for _, match := range shipped(t, c.sin).Find(codebase) {
			lines = append(lines, match.Line())
		}
		if !slices.Equal(lines, c.lines) {
			t.Errorf("%s: flagged at lines %v, want %v", c.sin, lines, c.lines)
		}
	}
}
