package backend_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAConstantOnlyItsOwnModuleUsesIsNoVocabularyOfAnother(t *testing.T) {
	found := findingsIn(t, "unnamed-vocabulary-literal", map[string]string{
		"app/Mcp/Input.php":                      "<?php\n\nnamespace App\\Mcp;\n\nfinal class Input { public function text(string $argument): string { return $argument; } }\n",
		"app/Http/Menus/Group.php":               "<?php\n\nnamespace App\\Http\\Menus;\n\nfinal class Group\n{\n    public const string DELETE = 'delete';\n\n    public static function named(string $key): self { return new self(); }\n}\n",
		"domain/Tasks/src/Results/LogResult.php": "<?php\n\nnamespace Domain\\Tasks\\Results;\n\nfinal class LogResult { public const string ENTRY = 'entry_id'; }\n",
		"domain/Tasks/src/Tools/ReadLog.php":     "<?php\n\nnamespace Domain\\Tasks\\Tools;\n\nuse App\\Http\\Menus\\Group;\nuse App\\Mcp\\Input;\nuse Domain\\Tasks\\Results\\LogResult;\n\nfinal class ReadLog\n{\n    public function handle(Input $input): array { return [$input->text(LogResult::ENTRY), Group::named(Group::DELETE)]; }\n}\n",
		"domain/Tasks/src/Tools/DeleteLog.php":   "<?php\n\nnamespace Domain\\Tasks\\Tools;\n\nuse App\\Mcp\\Input;\n\nfinal class DeleteLog { public function handle(Input $input): string { return $input->text('entry_id'); } }\n",
		"domain/Chat/src/Tools/RemoveDock.php":   "<?php\n\nnamespace Domain\\Chat\\Tools;\n\nuse App\\Mcp\\Input;\n\nfinal class RemoveDock { public function handle(Input $input): string { return $input->text('entry_id'); } }\n",
		"domain/Chat/src/Menus/MessageMenu.php":  "<?php\n\nnamespace Domain\\Chat\\Menus;\n\nuse App\\Http\\Menus\\Group;\n\nfinal class MessageMenu { public function groups(): Group { return Group::named('delete'); } }\n",
	})
	var files []string
	for _, location := range found {
		files = append(files, filepath.Base(strings.Split(location, ":")[0]))
	}
	if got := strings.Join(files, " "); got != "MessageMenu.php DeleteLog.php" {
		t.Errorf("found in %q, want the literal beside its module's constant and the one its callee declares", got)
	}
}
