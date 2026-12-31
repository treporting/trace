package extract

import (
	"path"
	"strings"

	configuration "github.com/treporting/connector/configuration"
)

// every file is a work product on the level d1, and what it holds is of the
// level its path has: the first level of the head other than d1 whose paths
// match it, as the configuration names them
//
//	Each path is a pattern of the path from the folder of the lproject, in
//	the form configuration.schema.json gives: testcases/software.yaml,
//	*_test.go, *!(_test).go. A pattern without / matches the name of a file
//	in any folder, !(...) anything but what it holds.

// levelOfDocuments is the level every file is a work product on, whatever it
// holds
const levelOfDocuments = "d1"

// levelOfPath is the level of what a file holds: the first level of the head
// but d1 whose paths match the path of the file from the folder of its
// lproject, and whether one does
//
// @implements SR_56@2.1.1
func levelOfPath(head []configuration.Column, file string) (string, bool) {

	for _, column := range head {
		if column.Key == levelOfDocuments {
			continue
		}
		if namesPath(column, file) {
			return column.Key, true
		}
	}
	return "", false
}

// namedByDocuments says whether the paths of d1 name the path of a file from
// the folder of its lproject: a file that is a work product even where it
// holds nothing read, e.g. README.md
//
// @implements SR_56@2.1.1
func namedByDocuments(head []configuration.Column, file string) bool {

	for _, column := range head {
		if column.Key == levelOfDocuments && namesPath(column, file) {
			return true
		}
	}
	return false
}

// namesPath says whether one of the paths of a level matches the path of a
// file
func namesPath(column configuration.Column, file string) bool {

	for _, pattern := range column.Paths {
		if matches(pattern, file) {
			return true
		}
	}
	return false
}

// matches says whether a pattern of the configuration matches the path of a
// file from the folder of its lproject
//
//	!(...) is read as the pattern without it, which the path matches, and
//	the pattern with what it holds in its place, which the path does not:
//	*!(_test).go is *.go and not *_test.go. The way the shell reads it, *
//	would take _test as well, and carried_test.go would match.
func matches(pattern, file string) bool {

	if open := strings.Index(pattern, "!("); open >= 0 {
		end := strings.Index(pattern[open:], ")")
		if end < 0 {
			return false
		}
		held := pattern[open+2 : open+end]
		without := pattern[:open] + pattern[open+end+1:]
		with := pattern[:open] + held + pattern[open+end+1:]
		return matches(without, file) && !matches(with, file)
	}
	name := file
	if !strings.Contains(pattern, "/") {
		name = path.Base(file)
	}
	ok, _ := path.Match(pattern, name)
	return ok
}

// fromFolder is the path of a file from the folder of its lproject: the
// path in the repository without the folder, and the whole path where the
// lproject is the whole repository or the file lies outside its folder
func fromFolder(modulePath, folder string) string {

	if folder == "" {
		return modulePath
	}
	if rest, ok := strings.CutPrefix(modulePath, strings.TrimSuffix(folder, "/")+"/"); ok {
		return rest
	}
	return modulePath
}
