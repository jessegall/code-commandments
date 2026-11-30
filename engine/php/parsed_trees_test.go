package php

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/jessegall/code-commandments/contract"
)

func TestTheBridgeParsesEachContentOnceAndKeepsItsTree(t *testing.T) {
	order := "<?php\nnamespace App;\nfinal class Order { public function total(): int { return 1; } }\n"
	project := written(t, map[string]string{
		"src/Order.php":    order,
		"copy/Order.php":   order,
		"src/Customer.php": "<?php\nnamespace App;\nfinal class Customer { public function __construct(public Order $order) {} }\n",
	})
	trees := t.TempDir()

	first := bridged(t, "--trees="+trees, project)
	kept := keptTrees(t, trees)
	if len(kept) != 2 {
		t.Fatalf("two distinct contents should keep two trees, kept %d: %v", len(kept), kept)
	}
	second := bridged(t, "--trees="+trees, project)

	for _, stream := range [][]string{unreadIn(first.Files), unreadIn(second.Files)} {
		if len(stream) > 0 {
			t.Fatalf("every file should be read from its one tree, these were not: %v", stream)
		}
	}
	if len(first.Files) != 3 || len(second.Files) != 3 {
		t.Fatalf("both runs should write all three files, wrote %d and %d", len(first.Files), len(second.Files))
	}
	for path, made := range kept {
		if again := keptTrees(t, trees)[path]; again != made {
			t.Errorf("%s was parsed again on the second run: a kept tree is read, never made twice", path)
		}
	}
}

func keptTrees(t *testing.T, folder string) map[string]uint64 {
	t.Helper()
	kept := map[string]uint64{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".tree") {
			return err
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		kept[path] = info.Sys().(*syscall.Stat_t).Ino

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return kept
}

func unreadIn(files []*contract.File) []string {
	var unread []string
	for _, file := range files {
		if file.Unread != "" {
			unread = append(unread, file.Path+": "+file.Unread)
		}
	}

	return unread
}
