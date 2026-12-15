package main

import (
	"bufio"
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"
)

// code is one piece of code that names the requirements it implements: the
// declaration below an @implements, or the file where none follows
type code struct {
	name       string
	implements []string
	// what its change is read off: the lines from its declaration to the
	// next declaration or annotation, or the whole file for code that is
	// the file
	text string
}

// the files of code, as kinds.yaml of specs-and-deploy-process lists them:
// the ones annotationcheck reads for @implements
var codeFiles = []string{"*.go", "*.js", "*.jsx", "*.ts", "*.tsx", "*.sh", "Dockerfile", "*.yml", "*.yaml"}

func isCodeFile(name string) bool {
	if isTestFile(name) {
		return false
	}
	for _, pattern := range codeFiles {
		if ok, _ := path.Match(pattern, path.Base(name)); ok {
			return true
		}
	}
	return false
}

var (
	// a line of comment, of Go, JavaScript, shell or yaml
	commentLine = regexp.MustCompile(`^\s*(//|#|/\*|\*)`)
	// a declaration: a function, a method or a type of Go, a function of
	// the shell
	codeDeclaration = regexp.MustCompile(`^(?:func\s+(?:\([^)]*\)\s*)?(\w+)|type\s+(\w+)|(?:function\s+)?([A-Za-z_][\w-]*)\s*\(\)\s*\{?\s*$)`)
	// a declaration of JavaScript or TypeScript at the top of its file,
	// exported or not: a function, a class - read as a type - or a constant
	// that holds a function. A method stays part of its class.
	scriptDeclaration = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:` +
		`(?:async\s+)?function\s*\*?\s*([\w$]+)\s*[(<]` +
		`|(?:abstract\s+)?class\s+([\w$]+)` +
		`|(?:const|let|var)\s+([\w$]+)\s*(?::[^=]+)?=\s*(?:async\s+)?(?:function\b|\([^)]*\)\s*(?::[^=]+)?=>|[\w$]+\s*=>))`)
	// the files of JavaScript and TypeScript
	scriptFiles = []string{".js", ".jsx", ".ts", ".tsx"}
)

// declarationOf is the declaration a line of this file starts: three groups,
// a function, a type and a function of the shell or a constant
func declarationOf(file, line string) []string {

	if slices.Contains(scriptFiles, path.Ext(file)) {
		return scriptDeclaration.FindStringSubmatch(line)
	}
	return codeDeclaration.FindStringSubmatch(line)
}

// codesOf is the code of a file: every @implements, with the declaration
// that follows its comment, or the file itself where none does - the comment
// of a package, the head of a yaml - and every other function, implementing
// nothing
//
//	Its name is the file, as the repo names it, and the declaration after an
//	@ - folder/file@function, annotation/check/check.go@Check - or the file
//	alone where no declaration follows. The file is the unit of the code
//	(formats.md, Breakdown). An @verifies is a test's (proceduresOf) and is
//	not read here.
func codesOf(file string, content []byte) []code {

	var codes []code
	var open []string
	// the piece whose text is being read, -1 for none
	reading := -1
	var text []string
	done := func() {
		if reading >= 0 {
			codes[reading].text += strings.Join(text, "\n")
		}
		reading, text = -1, nil
	}
	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		line := lines.Text()
		if m := annotation.FindStringSubmatch(line); m != nil {
			done()
			if m[1] == "implements" {
				open = append(open, keysOf(strings.Split(m[2], ","))...)
			}
			continue
		}
		declaration := declarationOf(file, line)
		if declaration != nil {
			done()
		}
		//	a function no @implements names is read too, with no
		//	requirement: what implements nothing is what the code tab has to
		//	show - the user's call of 2026-11-18. A function and not a type,
		//	of Go or of the shell; a type stays unread unless it is named.
		if len(open) == 0 && declaration != nil && declaration[2] == "" && !commentLine.MatchString(line) {
			name := file + "@" + declaration[1] + declaration[3]
			codes = added(codes, name, nil)
			reading = slices.IndexFunc(codes, func(c code) bool { return c.name == name })
			text = []string{line}
			continue
		}
		if len(open) == 0 || commentLine.MatchString(line) {
			if reading >= 0 {
				text = append(text, line)
			}
			continue
		}
		name := file
		if declaration != nil {
			name = file + "@" + declaration[1] + declaration[2] + declaration[3]
		}
		codes = added(codes, name, open)
		open = nil
		if declaration != nil {
			reading = slices.IndexFunc(codes, func(c code) bool { return c.name == name })
			text = []string{line}
		}
	}
	done()
	if len(open) > 0 {
		codes = added(codes, file, open)
	}
	//	code that is the file changes with it
	for i := range codes {
		if codes[i].name == file {
			codes[i].text = string(content)
		}
	}
	return codes
}

// added is codes with this one: a name the file has already gets the ids
// on top, as a key is one piece of code in its baseline
func added(codes []code, name string, implements []string) []code {

	for i := range codes {
		if codes[i].name == name {
			for _, key := range implements {
				if !slices.Contains(codes[i].implements, key) {
					codes[i].implements = append(codes[i].implements, key)
				}
			}
			return codes
		}
	}
	return append(codes, code{name: name, implements: implements})
}

// unitsOfRequirements is the files the code of each requirement stands in,
// by its key, each once and sorted
func unitsOfRequirements(files []*document) map[string][]string {

	units := map[string][]string{}
	for _, document := range files {
		for _, c := range document.codes {
			for _, key := range c.implements {
				if !slices.Contains(units[key], document.modulePath) {
					units[key] = append(units[key], document.modulePath)
				}
			}
		}
	}
	for key := range units {
		slices.Sort(units[key])
	}
	return units
}
