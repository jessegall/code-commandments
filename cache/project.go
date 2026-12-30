package cache

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	RootVariable = "COMMANDMENTS_PROJECT_FOLDER"

	NameVariable = "COMMANDMENTS_PROJECT_NAME"
)

// Judging says which folder this run and every bridge it starts judge as one project, and the name the project is
// remembered by wherever that folder lies. Without a name it is remembered by the folder.
func Judging(root, name string) {
	os.Setenv(RootVariable, root)
	os.Setenv(NameVariable, name)
}

// Judged is the folder judged as one project that holds a path, and the name it was given; no folder when the run said
// none or the path lies outside it.
func Judged(path string) (root, name string) {
	root = os.Getenv(RootVariable)
	if root == "" || path != root && !strings.HasPrefix(path, strings.TrimSuffix(root, string(filepath.Separator))+string(filepath.Separator)) {
		return "", ""
	}

	return root, os.Getenv(NameVariable)
}
