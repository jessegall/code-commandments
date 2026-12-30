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

func TestARepeatedFactoryIsFoundWhenAThousandPlacesCallOneLargeClass(t *testing.T) {
	var methods, callers strings.Builder
	for at := range 40 {
		fmt.Fprintf(&methods, "    public function plus%d(): int\n    {\n        return $this->cents + %d;\n    }\n\n", at, at)
	}
	for at := range 1000 {
		fmt.Fprintf(&callers, "    public function price%d(): int\n    {\n        return Price::of(%d)->plus1();\n    }\n\n", at, at)
	}
	files := map[string]string{
		"app/Price.php":  "<?php\n\nnamespace App;\n\nfinal class Price\n{\n    private function __construct(private readonly int $cents) {}\n\n    public static function of(int $cents): self\n    {\n        return new self($cents);\n    }\n\n" + methods.String() + "}\n",
		"app/Prices.php": "<?php\n\nnamespace App;\n\nfinal class Prices\n{\n" + callers.String() + "    public function twice(): int\n    {\n        return Price::of(7)->plus1() + Price::of(7)->plus2();\n    }\n}\n",
	}

	if found := findingsIn(t, "repeated-static-factory", files); len(found) != 1 {
		t.Errorf("the one price asked for twice is found %d times: %v", len(found), found)
	}
}
