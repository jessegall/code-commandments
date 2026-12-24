package backend_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/engine/php"
	"github.com/jessegall/code-commandments/rule"
)

func TestAServiceOfALayerTheProjectBuildsOnNeedsNoContract(t *testing.T) {
	root := t.TempDir()
	for name, source := range map[string]string{
		"composer.json":                `{"autoload": {"psr-4": {"App\\": "app/", "Domain\\Orders\\": "domain/Orders/src/", "Domain\\Billing\\": "domain/Billing/src/"}}}`,
		"app/CommandBus.php":           "<?php\n\nnamespace App;\n\nfinal class CommandBus\n{\n    public function dispatch(object $command): void {}\n}\n",
		"domain/Billing/src/Bills.php": "<?php\n\nnamespace Domain\\Billing;\n\nfinal class Bills\n{\n    public function send(string $order): void {}\n}\n",
		"domain/Orders/src/PlaceOrder.php": "<?php\n\nnamespace Domain\\Orders;\n\nuse App\\CommandBus;\nuse Domain\\Billing\\Bills;\n\nfinal class PlaceOrder\n{\n    public function __construct(\n" +
			"        private CommandBus $bus,\n        private Bills $bills,\n    ) {}\n\n    public function place(string $order): void\n    {\n        $this->bus->dispatch($this);\n        $this->bills->send($order);\n    }\n}\n",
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
		says     string
		declared map[string][]string
		lines    []int
	}{
		{"nothing declared", nil, []int{11, 12}},
		{"the domains build on the app", map[string][]string{"App": nil, "Domain": {"App"}}, []int{12}},
		{"the app builds on the domains", map[string][]string{"App": {"Domain"}, "Domain": nil}, []int{11, 12}},
	} {
		t.Run(c.says, func(t *testing.T) {
			var lines []int
			for _, match := range shipped(t, "concrete-cross-module-dependency").(rule.Rule).WithLayers(c.declared).Find(codebase) {
				lines = append(lines, match.Line())
			}
			if !slices.Equal(lines, c.lines) {
				t.Errorf("flagged at lines %v, want %v", lines, c.lines)
			}
		})
	}
}
