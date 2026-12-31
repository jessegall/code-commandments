package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	_ "github.com/jessegall/code-commandments/registry"
)

const labelled = `<?php

declare(strict_types=1);

namespace MoonHarbour\Orders;

use MoonHarbour\Mail\Mailer;
use MoonHarbour\Orders\State;

final class OrderLabel
{
    private const string TOKEN = 'Tulip42';

    /** Sends it to the customer. */
    public function send(Mailer $mailer): void
    {
        $mailer->send('robin@klant.nl');
    }

    public function label(State $state): string
    {
        // ask jan@klant.nl
        if ($state->isOpen()) {
            return 'open';
        } else {
            return 'closed';
        }
    }

    public function secretPlan(): string
    {
        return 'buy the harbour';
    }
}
`

func projectWith(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, text := range files {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func aReport(places ...place) account {
	return account{
		Rule: "RedundantElse", Message: "MoonHarbour label has an else after a return", Wrong: "Both branches of MoonHarbour are answers.",
		Expected: "Leave a pair of answers alone.", Why: "Neither branch is a guard.", Places: places,
	}
}

func TestADraftShowsTheNamedCodeWholeAndNothingOfTheProject(t *testing.T) {
	t.Setenv(knownNames, `["klant/moon-harbour"]`)
	root := projectWith(t, map[string]string{
		"app/Orders/OrderLabel.php": labelled,
		"composer.json":             `{"name": "klant/moon-harbour", "require": {"php": "^8.3"}}`,
		".commandments/config.json": `{"configure": {"php/NamespaceDependencyDetector": [{"layer": ["MoonHarbour"]}]}}`,
	})

	draft, err := draftOf(aReport(place{"app/Orders/OrderLabel.php", 22, 26}), root, "v9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"v9.9.9", "^8.3", "public function label(State $state): string", "final class OrderLabel", "use Project\\Orders\\State;", "user1@example.com", "// left out", "`OrderLabel.php`"} {
		if !strings.Contains(draft.Body, wanted) {
			t.Errorf("the report lacks %q:\n%s", wanted, draft.Body)
		}
	}
	for _, hidden := range []string{"klant", "oonHarbour", "oon-harbour", "Tulip42", "jan@", "robin", "app/Orders", "buy the harbour", "Mailer", root} {
		if strings.Contains(draft.Title+draft.Body, hidden) {
			t.Errorf("the report still says %q:\n%s", hidden, draft.Body)
		}
	}
	if strings.Count(draft.Body, "left out") != 2 {
		t.Errorf("what was left out is not said once for each gap:\n%s", draft.Body)
	}
	if !draft.StillFound || !strings.Contains(draft.Body, "on exactly the code below") {
		t.Errorf("the rule was not seen to give its finding again:\n%s\n%v", draft.Body, draft.Notes)
	}
	if !slices.Contains(draft.Masked, Masked{aSecret, "app/Orders/OrderLabel.php", 12}) || !slices.Contains(draft.Masked, Masked{anEmail, "app/Orders/OrderLabel.php", 22}) {
		t.Errorf("the list does not name the lines of the file: %v", draft.Masked)
	}
}

func TestNoDraftIsMadeOfAFileThatMayNotBeRead(t *testing.T) {
	root := projectWith(t, map[string]string{
		"app/Order.php": "<?php\nfinal class Order {}\n", ".env": "APP_KEY=x\n", "config/secrets.php": "<?php return [];\n", "keys/id_rsa.php": "<?php\n",
		"app/Broken.php": "<?php\nfinal class {{{\n", "app/Large.php": "<?php\n" + strings.Repeat("// a line\n", 30000), "notes.txt": "x\n",
	})
	outside := projectWith(t, map[string]string{"Order.php": "<?php\nfinal class Order {}\n"})
	if err := os.Symlink(filepath.Join(outside, "Order.php"), filepath.Join(root, "app", "Linked.php")); err != nil {
		t.Fatal(err)
	}

	for name, asked := range map[string]place{
		"outside": {"../Order.php", 1, 1}, "absolute": {filepath.Join(outside, "Order.php"), 1, 1}, "a link that leads out": {"app/Linked.php", 1, 1},
		"an environment file": {".env", 1, 1}, "a file of secrets": {"config/secrets.php", 1, 1}, "a key": {"keys/id_rsa.php", 1, 1},
		"a file that is no code": {"notes.txt", 1, 1}, "a file that is not there": {"app/Gone.php", 1, 1}, "a file too large": {"app/Large.php", 1, 1},
		"lines that are not there": {"app/Order.php", 2, 40}, "a file that cannot be read as code": {"app/Broken.php", 1, 2},
	} {
		draft, err := draftOf(aReport(asked), root, "v9.9.9")
		if _, refused := err.(refusal); !refused || draft.Body != "" {
			t.Errorf("%s: a report was made (%v)", name, err)
		}
	}
	for _, keys := range []string{".env", ".env.local", "storage/oauth.key", "config/secrets.php"} {
		if _, err := draftOf(aReport(place{keys, 1, 1}), root, "v9.9.9"); err == nil || !strings.Contains(err.Error(), "never read") {
			t.Errorf("%s is refused with %v", keys, err)
		}
	}
	if _, err := draftOf(aReport(), root, "v9.9.9"); err == nil {
		t.Error("a report without a place was made")
	}
}

func TestAReportOnTheProjectsOwnRuleSaysWhereToChangeIt(t *testing.T) {
	root := projectWith(t, map[string]string{
		"app/Order.php": "<?php\nfinal class Order {}\n",
		".commandments/custom/RawSqlDetector.json": `{"$schema": "commandments:generic-rule/v2", "engine": ["php"], "sin": {"name": "raw-sql", "description": "x", "skill": "php/absence"}, "find": {"select": "call", "as": "c", "where": true, "emit": "$c"}}`,
	})
	asked := aReport(place{"app/Order.php", 1, 2})
	asked.Rule = "raw-sql"

	if _, err := draftOf(asked, root, "v9.9.9"); err == nil || !strings.Contains(err.Error(), "`raw-sql` is a rule of this project itself, in .commandments/custom") {
		t.Errorf("the report on a rule of the project says %v", err)
	}
}

func TestADraftSaysWhenItsCodeShowsNoFault(t *testing.T) {
	root := projectWith(t, map[string]string{"app/Order.php": "<?php\n\ndeclare(strict_types=1);\n\nfinal class Order\n{\n    public function total(): int\n    {\n        return 1;\n    }\n}\n"})

	draft, err := draftOf(aReport(place{"app/Order.php", 7, 10}), root, "v9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	saysSo := strings.Contains(draft.Body, "gives no finding on the code below") && len(draft.Notes) > 0
	if draft.StillFound || !saysSo {
		t.Errorf("got %v\n%s", draft.Notes, draft.Body)
	}
	if raw, _ := json.Marshal(draft); !strings.Contains(string(raw), `"stillFound":false`) {
		t.Errorf("got %s", raw)
	}
}

func TestAGoReportKeepsOnlyTheImportsItUses(t *testing.T) {
	root := projectWith(t, map[string]string{"go.mod": "module github.com/klant/harbour\n\ngo 1.25\n", "orders/label.go": `package orders

import (
	"fmt"
	"strings"

	mailer "github.com/klant/harbour/mail"
	"gopkg.in/yaml.v3"
)

func Send() {
	mailer.Send(yaml.Marshal)
}

func Label(open bool) string {
	if open {
		return "open"
	} else {
		return fmt.Sprint("closed")
	}
}
`})

	draft, err := draftOf(aReport(place{"orders/label.go", 15, 20}), root, "v9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(draft.Body, `"fmt"`) || !strings.Contains(draft.Body, "**Go:** 1.25") {
		t.Errorf("the report lacks what the function uses:\n%s", draft.Body)
	}
	for _, unused := range []string{`"strings"`, "mailer", "klant", "harbour"} {
		if strings.Contains(draft.Body, unused) {
			t.Errorf("the report still says %q:\n%s", unused, draft.Body)
		}
	}
}

func TestADraftFromACopyWhoseRemoteCannotBeReadSaysTheProjectsNameIsNotKnown(t *testing.T) {
	root := projectWith(t, map[string]string{"app/OrderLabel.php": labelled, ".git": "gitdir: /elsewhere/.git/worktrees/one\n"})
	draft, err := draftOf(aReport(place{"app/OrderLabel.php", 20, 28}), root, "v9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	written, err := draft.written()
	if err != nil || !strings.HasPrefix(written, `{"notes":["Look for the project's name in the text yourself`) {
		t.Errorf("the draft does not open with the name nobody could hide: %.200s, %v", written, err)
	}
}
