package walk

import (
	"path"
	"slices"
	"strings"
)

func IsPattern(given string) bool {
	return strings.ContainsAny(given, "*?")
}

func Names(given, relative string) bool {
	given = strings.Trim(given, "/")

	switch {
	case given == "" || given == ".":
		return true
	case !IsPattern(given):
		return Within(given, relative)
	}

	for candidate := relative; candidate != "." && candidate != "/"; candidate = path.Dir(candidate) {
		if fits(given, candidate) {
			return true
		}
	}

	return false
}

func Named(root string, given []string, excluded Excluded, wanted func(string) bool) []string {
	root = strings.TrimRight(root, "/")
	named, patterns := []string{}, []string{}

	for _, each := range given {
		switch each = strings.Trim(each, "/"); {
		case each == "" || each == ".":
			named = append(named, root)
		case IsPattern(each):
			patterns = append(patterns, each)
		default:
			named = append(named, root+"/"+each)
		}
	}

	if len(patterns) == 0 {
		return named
	}

	isNamed := func(found string) bool {
		if slices.ContainsFunc(named, func(held string) bool { return Within(held, found) }) {
			return false
		}
		relative, under := strings.CutPrefix(found, root+"/")

		return under && slices.ContainsFunc(patterns, func(pattern string) bool { return Names(pattern, relative) })
	}

	Folders(root, excluded, func(folder string) {
		if isNamed(folder) {
			named = append(named, folder)
		}
	})

	return append(named, Files(root, excluded, func(file string) bool { return wanted(file) && isNamed(file) })...)
}
