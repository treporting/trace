package extract

import (
	"path"
	"strings"

	configuration "github.com/treporting/connector/configuration"
	storages "github.com/treporting/trace/storage"
)

// every file is a work product on the level its path has, and what it holds
// is of that level: the first level of the head other than d1 whose paths
// match it, as the configuration names them; a file of none is on d1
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
// @implements SR_56@5.1.1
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

// categoryOfLevel is the kind of the work products of a level, as the
// extractor names it where a file tells nothing by what it holds: a file of
// tests whose tests name no requirement is a test procedure all the same
//
// @implements SR_56@5.1.1
func categoryOfLevel(level string) string {

	switch storages.KindOfKey(level) {
	case storages.LevelRequirement:
		return "Requirement"
	case storages.LevelTestcase:
		return "Testspecification"
	case storages.LevelTestprocedure:
		return "Testprocedure"
	case storages.LevelTestresult:
		return "Testreport"
	case storages.LevelImplementation:
		return "Sourcecode"
	case storages.LevelHazard:
		return "Hazard"
	}
	return "Document"
}

// categoriesOfTypes are the categories of the files on d1 whose own type
// names one: the type at the start of a yaml of ours, e.g. a review result.
var categoriesOfTypes = map[string]string{
	"review":       "Reviewresult",
	"criteria":     "Reviewcriteria",
	"verification": "Verificationresult",
	"normative":    "Normative",
}

// categoryOnDocuments is the category of a file on d1: the one its own type
// names, else the first d1 of the head names for its path, else Document
//
// @implements SR_56@5.1.1
func categoryOnDocuments(head []configuration.Column, file, ownType string) string {

	if category, named := categoriesOfTypes[ownType]; named {
		return category
	}
	if category, named := categoryNamed(head, levelOfDocuments, file); named {
		return category
	}
	return "Document"
}

// categoryNamed is the first category a level of the head names for the
// path of a file, and whether it names one
//
// @implements SR_56@5.1.1
func categoryNamed(head []configuration.Column, level, file string) (string, bool) {

	for _, column := range head {
		if column.Key != level {
			continue
		}
		for _, category := range column.Categories {
			if namesPath(configuration.Column{Paths: category.Paths}, file) {
				return category.Category, true
			}
		}
	}
	return "", false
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

// nameOf is the name of a work product, derived from its file: the first
// heading of a Markdown file, else the file name with its extension. The
// path stays as read beside it.
//
//	A heading is a line of one to six # and a space before its text, as
//	Markdown has it; a line in a fenced block of code is none.
//
// @implements SR_57@1.1.1
func nameOf(modulePath string, content []byte) string {

	if strings.HasSuffix(modulePath, ".md") {
		fenced := false
		for _, line := range strings.Split(string(content), "\n") {
			line = strings.TrimRight(line, "\r")
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				fenced = !fenced
				continue
			}
			if fenced {
				continue
			}
			marks := len(line) - len(strings.TrimLeft(line, "#"))
			if marks < 1 || marks > 6 || !strings.HasPrefix(line[marks:], " ") {
				continue
			}
			if title := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(line[marks:]), "#")); title != "" {
				return title
			}
		}
	}
	return path.Base(modulePath)
}
