package engine_test

import (
	"testing"

	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
)

func TestATwinIsJudgedFromTheFolderItsOriginalIs(t *testing.T) {
	original := "/shop/tests/Feature/CheckoutTest.php"
	stream := &contract.Stream{
		Header: contract.Header{Language: contract.PHP, Roots: []string{original}},
		Files:  []*contract.File{{Path: original}},
	}

	files := map[string]*engine.File{}
	for _, file := range engine.Load(stream.TwiceOver()).Files() {
		files[file.Path] = file
	}

	file, twin := files[original], files[original+".twin.php"]
	if file == nil || twin == nil {
		t.Fatalf("the doubled codebase holds %v", files)
	}
	if twin.Judged() != file.Judged()+".twin.php" {
		t.Errorf("the original is judged as %s and its twin as %s", file.Judged(), twin.Judged())
	}
	if twin.Purpose() != file.Purpose() {
		t.Errorf("the original's purpose is %s and its twin's %s", file.Purpose(), twin.Purpose())
	}
}
