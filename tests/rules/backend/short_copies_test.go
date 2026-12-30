package backend_test

import "testing"

func TestShortFunctionsAreCopiesOnlyWhenThereIsWorkToShare(t *testing.T) {
	contract := "interface Seals { public function sealed(Order $order): Seal; }\n"
	seal := func(name, implements string) string {
		return "final class " + name + implements + " {\n    public function __construct(private Sealer $sealer) {}\n    public function sealed(Order $order): Seal\n    {\n        return $this->sealer->of($this->keyFor($order, 'counter'), $order->customer()->name());\n    }\n}\n"
	}
	events := func(body string) string {
		return "final class Shelf {\n    private array $notes = [];\n    public function onOpened(Opened $event): array\n    {\n        " + body + "\n        return [];\n    }\n    public function onClosed(Closed $event): array\n    {\n        " + body + "\n        return [];\n    }\n}\n"
	}
	menu := func(name, screen, icon string) string {
		return "    public function " + name + "(Order $order): Action\n    {\n        $screen = Screen::forRecord(" + screen + "::class, $order->reference());\n        return Action::opening(translate('orders." + name + "'), $screen)->withIcon(Icon::" + icon + ");\n    }\n"
	}
	for _, each := range []struct {
		sin, reads, code string
		want             int
	}{
		{"duplicate-function", "one line that fills in a contract, in two classes", contract + seal("Till", " implements Seals") + seal("Desk", " implements Seals"), 0},
		{"duplicate-function", "the same line without a contract", seal("Till", "") + seal("Desk", ""), 2},
		{"duplicate-function", "two events that each ask one thing", events("unset($this->notes[$event->number]);"), 0},
		{"duplicate-function", "two events that work the same out", events("if ($event->number === $this->number) {\n            $this->isDone = $this->hasNothingLeft($event->number);\n        }"), 2},
		{"near-duplicate-function", "two actions that only name their own screen", "final class Menu {\n" + menu("share", "ShareScreen", "Invite") + menu("hand", "HandScreen", "Arrow") + "}\n", 0},
	} {
		if found := findingsIn(t, each.sin, map[string]string{"app/Code.php": "<?php\n\nnamespace App;\n\n" + each.code}); len(found) != each.want {
			t.Errorf("%s: %s is found %d times, want %d: %v", each.sin, each.reads, len(found), each.want, found)
		}
	}
}

func TestARecordIsRepeatedOnceAThirdOfItIsTheSame(t *testing.T) {
	reply := "final class Reply {\n    public static function from(array $values): self { return new self(); }\n}\n"
	site := func(name, status, kind string) string {
		return "final class " + name + " {\n    public function reply(Call $call): Reply\n    {\n        return Reply::from(['token' => $call->token(), 'status' => '" + status + "', 'kind' => '" + kind + "', 'value' => null]);\n    }\n}\n"
	}
	for _, each := range []struct {
		reads, code string
		want        int
	}{
		{"one shared value of four", site("Till", "open", "sale") + site("Desk", "closed", "refund"), 0},
		{"two shared values of four", site("Till", "open", "sale") + site("Desk", "open", "refund"), 2},
	} {
		if found := findingsIn(t, "repeated-record-shape", map[string]string{"app/Code.php": "<?php\n\nnamespace App;\n\n" + reply + each.code}); len(found) != each.want {
			t.Errorf("%s: found %d times, want %d: %v", each.reads, len(found), each.want, found)
		}
	}
}
