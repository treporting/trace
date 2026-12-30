package extract

import "strings"

// Kind is the kind of file a program of the extractor reads, and so what it
// writes: each a package of its own, handed the files of its kind only
// (SR_6).
type Kind int

const (
	// YAML is extractyaml: requirements, test cases, hazards and measures
	YAML Kind = iota
	// Code is extractcode: source code and test procedures
	Code
	// Markdown is extractmd: test reports, the object code report and the
	// coverage report
	Markdown
)

// wants says whether a file may hold what the kind reads, by its name: what
// it holds says the content
//
//	A yaml file goes to extractyaml and to extractcode both: one of a type of
//	ours holds requirements, test cases or hazards, one of no type - a
//	workflow, say - is code.
//
// @implements SR_6@1.3.1
func (k Kind) wants(name string) bool {

	yaml := strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
	switch k {
	case YAML:
		return yaml
	case Code:
		return isTestFile(name) || isCodeFile(name)
	case Markdown:
		return strings.HasSuffix(name, ".md")
	}
	return false
}
