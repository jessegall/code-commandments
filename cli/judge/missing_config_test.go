package judge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestARunWithoutAConfigSaysThatEveryRuleIsOn(t *testing.T) {
	project := emptyProject(t)
	if err := os.MkdirAll(filepath.Join(project, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "app", "Order.php"), []byte("<?php\n\nnamespace App;\n\nfinal class Order\n{\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	config := filepath.Join(project, ".commandments", "config.json")
	if _, _, warned := judgedIn(t, project, "--no-checklist"); !strings.Contains(warned, "There is no config at "+config) {
		t.Errorf("a run without a config does not say so: %s", warned)
	}

	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(`{"paths": ["app"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, warned := judgedIn(t, project, "--no-checklist"); strings.Contains(warned, "There is no config") {
		t.Errorf("a run with a config says it has none: %s", warned)
	}
}
