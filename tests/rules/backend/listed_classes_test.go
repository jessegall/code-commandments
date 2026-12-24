package backend_test

import "testing"

func TestAListOfOneClassPerFolderIsAChoiceWhereOthersAreLeftOut(t *testing.T) {
	domain := func(name string) string {
		return "<?php\n\nnamespace Domain\\" + name + ";\n\nfinal class " + name + "Domain extends \\App\\Domain {}\n"
	}
	needs := "<?php\n\nnamespace App;\n\nfinal class Needs\n{\n    public function all(): array\n    {\n        return [\n"
	files := map[string]string{"app/Domain.php": "<?php\n\nnamespace App;\n\nabstract class Domain {}\n"}
	for _, name := range []string{"Tasks", "Notes", "Chats", "Rules", "Plans"} {
		files["domain/"+name+"/"+name+"Domain.php"] = domain(name)
		needs += "            \\Domain\\" + name + "\\" + name + "Domain::class,\n"
	}
	files["app/Needs.php"] = needs + "        ];\n    }\n}\n"

	if found := findingsIn(t, "list-mirrors-folder", files); len(found) != 1 {
		t.Errorf("a list of every class of one type is found %d times, want once: %v", len(found), found)
	}
	files["domain/Secrets/SecretsDomain.php"] = domain("Secrets")
	if found := findingsIn(t, "list-mirrors-folder", files); len(found) != 0 {
		t.Errorf("a choice of one class from each of its folders mirrors none of them: %v", found)
	}
	files["domain/Tasks/ArchiveDomain.php"] = "<?php\n\nnamespace Domain\\Tasks;\n\nfinal class ArchiveDomain extends \\App\\Domain {}\n"
	if found := findingsIn(t, "list-mirrors-folder", files); len(found) != 0 {
		t.Errorf("a list that leaves a class of its folder out does not mirror it: %v", found)
	}
}
