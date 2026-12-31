package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var workDone = regexp.MustCompile(`read (\d+) files .*, (\d+) by the bridges\), .* memory, (\d+) asked\)`)

func TestACopyOfAProjectInAnotherFolderIsCheckedFromMemory(t *testing.T) {
	files := map[string]string{
		".commandments/config.json": `{"paths": ["app", "domain", "js"]}`,
		"composer.json":             `{"autoload": {"psr-4": {"App\\": "app/", "Domain\\": "domain/"}}}`,
		"package.json":              `{"name": "shop"}`,
		"app/Cart.php":              "<?php\n\nnamespace App;\n\nuse Domain\\Order;\n\nfinal class Cart\n{\n    public function total(Order $order): int\n    {\n        if ($order->total() > 3) {\n            return 3;\n        } else {\n            return $order->total();\n        }\n    }\n}\n",
		"app/Clock.php":             "<?php\n\nnamespace App;\n\nfinal class Clock\n{\n    public function hour(): int\n    {\n        return 3;\n    }\n}\n",
		"domain/Order.php":          "<?php\n\nnamespace Domain;\n\nfinal class Order\n{\n    public function total(): int\n    {\n        return 4;\n    }\n}\n",
		"js/price.ts":               "export function price(): number {\n    return 3\n}\n",
		"js/cart.ts":                "import { price } from './price'\n\nexport function total(): number {\n    return price() * 2\n}\n",
	}
	check := checkingAnywhere(t, files)

	now := time.Now()
	first, read, bridged, askedFirst := check(now.Add(-time.Hour))
	if read != 5 || bridged != 5 || askedFirst == 0 || !bytes.Contains([]byte(first), []byte("redundant-else")) {
		t.Fatalf("the first check read %d files, %d by the bridges, and asked %d: %s", read, bridged, askedFirst, first)
	}
	again, _, bridged, asked := check(now)
	if bridged != 0 || asked != 0 {
		t.Errorf("the same contents in another folder: %d files read anew and %d answers asked anew", bridged, asked)
	}
	if again != first {
		t.Errorf("the same contents give\n%s\nand in another folder\n%s", first, again)
	}

	files["domain/Order.php"] = regexp.MustCompile("return 4").ReplaceAllString(files["domain/Order.php"], "return 5")
	if _, _, bridged, asked = check(now); bridged != 1 || asked == 0 || asked >= askedFirst {
		t.Errorf("one changed file: %d files read anew, and %d of %d answers asked anew", bridged, asked, askedFirst)
	}
}

// checkingAnywhere checks the files as one project, in a new folder each time, and gives what it reports and did.
func checkingAnywhere(t *testing.T, files map[string]string) func(at time.Time) (report string, read, bridged, asked int) {
	t.Helper()
	c := newConsumer(t)
	c.env = append(c.env, "PATH="+os.Getenv("PATH"))

	return func(at time.Time) (report string, read, bridged, asked int) {
		t.Helper()
		root := t.TempDir()
		for path, contents := range files {
			full := filepath.Join(root, path)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(full, at, at); err != nil {
				t.Fatal(err)
			}
		}
		var out, said bytes.Buffer
		command := exec.Command(c.binary, "check", root, "--project=shop")
		command.Dir, command.Env, command.Stdout, command.Stderr = root, c.env, &out, &said
		if err := command.Run(); err != nil {
			t.Fatalf("%v\n%s", err, said.String())
		}
		work := workDone.FindStringSubmatch(said.String())
		if work == nil {
			t.Fatalf("the run does not say what it did:\n%s", said.String())
		}
		read, _ = strconv.Atoi(work[1])
		bridged, _ = strconv.Atoi(work[2])
		asked, _ = strconv.Atoi(work[3])

		return out.String(), read, bridged, asked
	}
}

// A name imported under another is printed with the module it comes from, and a TypeScript module is named by its path:
// a copy remembered in one folder is still found beside a file that changed in another.
func TestACopiedFunctionIsFoundBesideAFileThatChangedInAnotherFolder(t *testing.T) {
	copied := "import { price as cost } from './price'\n\nexport function total(count: number, rate: number): number {\n    const net = cost() * count\n    const tax = net * rate\n    if (tax > 100) {\n        return net + 100\n    }\n\n    return net + tax + cost()\n}\n"
	files := map[string]string{
		".commandments/config.json": `{"paths": ["js"]}`,
		"package.json":              `{"name": "shop"}`,
		"js/price.ts":               "export function price(): number {\n    return 3\n}\n",
		"js/cart.ts":                copied,
		"js/till.ts":                copied + "\nexport const till = 1\n",
	}
	check := checkingAnywhere(t, files)
	found := func() int {
		report, _, _, _ := check(time.Now())

		return strings.Count(report, "duplicate-function")
	}
	first := found()
	if first == 0 {
		t.Fatal("the copied function is not found at all")
	}
	files["js/till.ts"] += "export const drawer = 2\n"
	if again := found(); again != first {
		t.Errorf("the copied function is named %d times, and %d times once the file beside it changed in another folder", first, again)
	}
}
