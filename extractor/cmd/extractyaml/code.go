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
	// its title: the beginning of the comment above it, empty where it has
	// none
	title string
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
	// the marks a line of comment begins with
	commentMarks = regexp.MustCompile(`^\s*(//+|#+|/\*+|\*+)`)
	// a declaration: a function or a method of Go, with its receiver, a
	// type of Go, a function of the shell
	codeDeclaration = regexp.MustCompile(`^(?:func\s+(?:\(([^)]*)\)\s*)?(\w+)|type\s+(\w+)|(?:function\s+)?([A-Za-z_][\w-]*)\s*\(\)\s*\{?\s*$)`)
	// a declaration of JavaScript or TypeScript at the top of its file,
	// exported or not: a function, a class - read as a type - or a constant
	// that holds a function
	scriptDeclaration = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:` +
		`(?:async\s+)?function\s*\*?\s*([\w$]+)\s*[(<]` +
		`|(?:abstract\s+)?class\s+([\w$]+)` +
		`|(?:const|let|var)\s+([\w$]+)\s*(?::[^=]+)?=\s*(?:async\s+)?(?:function\b|\([^)]*\)\s*(?::[^=]+)?=>|[\w$]+\s*=>))`)
	// a class of JavaScript or TypeScript without a name, at the top of its
	// file
	unnamedClass = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:abstract\s+)?class(?:\s*\{|\s+(?:extends|implements)\b)`)
	// a method in the body of a class: its name, after the words that may
	// stand before it, and its parameters
	scriptMethod = regexp.MustCompile(`^\s+(?:(?:static|async|get|set|public|private|protected|readonly|override|abstract)\s+)*\*?\s*([A-Za-z_$][\w$]*)\s*(?:<[^<>()]*>)?\s*\(`)
	// the words a line in a class body may begin with that are no method
	notMethods = []string{"if", "for", "while", "switch", "catch", "return", "function", "new", "typeof", "await",
		"super", "else", "do", "try", "with", "yield", "throw", "delete", "void"}
	// the files of JavaScript and TypeScript
	scriptFiles = []string{".js", ".jsx", ".ts", ".tsx"}
)

// declarationsOf reads the lines of a file one after the other and answers
// the declaration each starts: three groups after the line, a function or a
// method, a type and a function of the shell or a constant.
//
//	A function of Go is keyed by its name, a method by the type of its
//	receiver and its name, Type.method; a method of JavaScript or
//	TypeScript by its class and its name, or its name alone in a class
//	without one. The object code report of tools keys them the same way, so
//	that the two meet.
//
// @implements SR_46@1.1.1
func declarationsOf(file string) func(line string) []string {

	if !slices.Contains(scriptFiles, path.Ext(file)) {
		return func(line string) []string {
			m := codeDeclaration.FindStringSubmatch(line)
			if m == nil {
				return nil
			}
			function := m[2]
			if m[1] != "" && function != "" {
				function = receiverType(m[1]) + "." + function
			}
			return []string{m[0], function, m[3], m[4]}
		}
	}
	var classes scriptClasses
	return classes.declaration
}

// receiverType is the type of a receiver of Go, b *Bundle[T]: Bundle,
// without its pointer and its type parameters.
//
// @implements SR_46@1.1.1
func receiverType(receiver string) string {

	if at := strings.IndexByte(receiver, '['); at >= 0 {
		receiver = receiver[:at]
	}
	fields := strings.Fields(receiver)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimLeft(fields[len(fields)-1], "*")
}

// scriptClasses follows the classes of a file of JavaScript or TypeScript
// line by line, by the braces open before each line, so that a method is
// read with the class it stands in.
//
//	A method is a declaration one brace deep in a class at the top of the
//	file. Braces in a string or after // are not counted; a string over
//	several lines can lead the count astray, which reads a method as part of
//	what stands before it.
type scriptClasses struct {
	depth   int
	inClass bool
	class   string
}

// declaration is the declaration this line starts, as declarationsOf
// answers it.
//
// @implements SR_46@1.1.1
func (s *scriptClasses) declaration(line string) []string {

	before := s.depth
	s.depth = max(s.depth+bracesOf(line), 0)
	if before == 0 {
		s.inClass, s.class = false, ""
		if m := scriptDeclaration.FindStringSubmatch(line); m != nil {
			s.inClass, s.class = m[2] != "", m[2]
			return m
		}
		if unnamedClass.MatchString(line) {
			s.inClass = true
		}
		return nil
	}
	if !s.inClass || before != 1 || strings.HasSuffix(strings.TrimSpace(line), ";") {
		return nil
	}
	m := scriptMethod.FindStringSubmatch(line)
	if m == nil || slices.Contains(notMethods, m[1]) {
		return nil
	}
	name := m[1]
	if s.class != "" {
		name = s.class + "." + name
	}
	return []string{m[0], name, "", ""}
}

// bracesOf is how many braces a line opens, less those it closes, outside
// its strings and a comment at its end.
func bracesOf(line string) int {

	n := 0
	var quote rune
	escaped := false
	runes := []rune(line)
	for i, r := range runes {
		switch {
		case escaped:
			escaped = false
		case quote != 0:
			switch r {
			case '\\':
				escaped = true
			case quote:
				quote = 0
			}
		case r == '"' || r == '\'' || r == '`':
			quote = r
		case r == '/' && i+1 < len(runes) && runes[i+1] == '/':
			return n
		case r == '{':
			n++
		case r == '}':
			n--
		}
	}
	return n
}

// codesOf is the code of a file: every @implements, with the declaration
// that follows its comment, or the file itself where none does - the comment
// of a package, the head of a yaml - and every other function, implementing
// nothing
//
//	Its name is the file, as the repo names it, and the declaration after an
//	@ - folder/file@function, annotation/check/check.go@Check, a method
//	folder/file@Type.method - or the file alone where no declaration
//	follows. The file is the unit of the code
//	(formats.md, Breakdown). An @verifies is a test's (proceduresOf) and is
//	not read here.
func codesOf(file string, content []byte) []code {

	var codes []code
	var open []string
	// the piece whose text is being read, -1 for none
	reading := -1
	var text []string
	// the lines of comment just above the line being read
	var comment []string
	done := func() {
		if reading >= 0 {
			codes[reading].text += strings.Join(text, "\n")
		}
		reading, text = -1, nil
	}
	declarationOf := declarationsOf(file)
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
		declaration := declarationOf(line)
		if declaration != nil {
			done()
		}
		above := titleOfComment(comment)
		if commentLine.MatchString(line) {
			comment = append(comment, line)
		} else {
			comment = nil
		}
		//	a function no @implements names is read too, with no
		//	requirement: what implements nothing is what the code tab has to
		//	show - the user's call of 2026-11-18. A function and not a type,
		//	of Go or of the shell; a type stays unread unless it is named.
		if len(open) == 0 && declaration != nil && declaration[2] == "" && !commentLine.MatchString(line) {
			name := file + "@" + declaration[1] + declaration[3]
			codes = added(codes, name, nil)
			reading = slices.IndexFunc(codes, func(c code) bool { return c.name == name })
			codes[reading].titled(above)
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
		codes[slices.IndexFunc(codes, func(c code) bool { return c.name == name })].titled(above)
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

// titled gives the code the title of the comment above it, where it has
// none yet: a name the file has twice keeps the title of its first.
func (c *code) titled(title string) {

	if c.title == "" {
		c.title = title
	}
}

// titleOfComment is the title the lines of a comment hold for the code below
// them: their text without the comment marks, without a line of an
// annotation, a directive or a shebang, in one line and at most its first
// 100 characters.
//
// @implements SR_50@2.1.1
func titleOfComment(lines []string) string {

	var words []string
	for _, line := range lines {
		text := strings.TrimSpace(commentMarks.ReplaceAllString(line, ""))
		text = strings.TrimSpace(strings.TrimSuffix(text, "*/"))
		if text == "" || strings.HasPrefix(text, "@") || strings.HasPrefix(text, "!") || strings.HasPrefix(text, "go:") {
			continue
		}
		words = append(words, strings.Fields(text)...)
	}
	return titleOf("", strings.Join(words, " "))
}

// nameOfCode is the name of a piece of code in its file: the declaration
// after the @, or the file where none follows.
func nameOfCode(key string) string {

	if _, name, ok := strings.Cut(key, "@"); ok {
		return name
	}
	return key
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
