package backend_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestARepeatedFactoryIsFoundInAFunctionOfManyFactoryCalls(t *testing.T) {
	var calls strings.Builder
	for cents := range 400 {
		fmt.Fprintf(&calls, "        $all[] = Price::of(%d)->cents();\n", cents)
	}
	files := map[string]string{
		"app/Price.php":  "<?php\n\nnamespace App;\n\nfinal readonly class Price\n{\n    private function __construct(private int $cents) {}\n\n    public static function of(int $cents): self\n    {\n        return new self($cents);\n    }\n\n    public function cents(): int\n    {\n        return $this->cents;\n    }\n}\n",
		"app/Prices.php": "<?php\n\nnamespace App;\n\nfinal class Prices\n{\n    public function all(): array\n    {\n        $all = [];\n" + calls.String() + "        $all[] = Price::of(7)->cents();\n\n        return $all;\n    }\n}\n",
	}

	if found := findingsIn(t, "repeated-static-factory", files); len(found) != 1 {
		t.Errorf("the one price asked for twice is found %d times: %v", len(found), found)
	}
}
