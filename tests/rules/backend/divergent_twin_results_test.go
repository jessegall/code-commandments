package backend_test

import (
	"strings"
	"testing"
)

const twinSupport = `<?php

final class Text
{
    public function lower(): Text { return $this; }
    public function value(): string { return ''; }
}

final class Input
{
    public function filled(string $key): bool { return true; }
    public function text(string $key): Text { return new Text(); }
    public function seal(): void {}
    public function check(): void {}
}

final class IdListPage
{
    public function __construct(public ?string $after) {}
}

final class ProjectWorkspace {}

final class NoProject {}

final class Directory
{
    public function workspaceFor(string $id): ProjectWorkspace { return new ProjectWorkspace(); }
}
`

const listRequest = `<?php

final class ListRequest
{
    public function page(Input $input): IdListPage
    {
        $input->seal();
        $input->check();

        return new IdListPage($input->filled('after') ? $input->text('after')->lower()->value() : null);
    }
}
`

func startRequest(result string) string {
	return `<?php

final class StartRequest
{
    public function workspace(Input $input, Directory $projects): ` + result + `
    {
        $input->seal();
        $input->check();

        if (! $input->filled('source')) {
            return new NoProject();
        }

        return $projects->workspaceFor($input->text('source')->lower()->value());
    }
}
`
}

func TestTwoFunctionsThatHandBackUnrelatedTypesAreTwoJobs(t *testing.T) {
	t.Run("a union of unrelated types", func(t *testing.T) {
		found := findingsIn(t, "divergent-twin", map[string]string{
			"Support.php": twinSupport, "ListRequest.php": listRequest, "StartRequest.php": startRequest("ProjectWorkspace|NoProject"),
		})
		if len(found) != 0 {
			t.Errorf("two functions that build unrelated values are read as twins: %v", found)
		}
	})

	t.Run("the same result", func(t *testing.T) {
		found := findingsIn(t, "divergent-twin", map[string]string{
			"Support.php": twinSupport, "ListRequest.php": strings.ReplaceAll(listRequest, "): IdListPage", "): ProjectWorkspace|IdListPage"),
			"StartRequest.php": startRequest("ProjectWorkspace|NoProject"),
		})
		if len(found) != 2 {
			t.Errorf("twins that can hand back the same type read as %d findings, want 2: %v", len(found), found)
		}
	})
}
