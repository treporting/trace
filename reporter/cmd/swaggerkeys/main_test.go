//go:build unit

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// one file, parsed the way the tool parses it
func parsed(t *testing.T, source string) *ast.File {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "x.go", source, parser.ParseComments)
	if err != nil {
		t.Fatalf("cannot parse the fixture: %v", err)
	}

	return file
}

func handlerOf(t *testing.T, file *ast.File, name string) *ast.FuncDecl {
	t.Helper()

	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == name {
			return fn
		}
	}
	t.Fatalf("no function %s in the fixture", name)

	return nil
}

// a parameter in the body is not a query key
//
//	GetConfiguration declares a "filter" in: body and reads it with
//	c.BodyParser, which is right. Comparing every parameter against c.Query
//	asked for that declaration to be deleted.
func Test_DocumentedBy_LeavesTheBodyAlone(t *testing.T) {

	source := `package x

// swagger:operation Put /configuration configuration getConfiguration
// ---
// parameters:
//   - name: format
//     in: query
//     description: format = json
//   - name: filter
//     in: body
//     description: the filter
//
// responses:
func GetConfiguration(c *fiber.Ctx) error { return nil }
`
	file := parsed(t, source)
	swagger, method, path, names, _ := documentedBy(handlerOf(t, file, "GetConfiguration").Doc)

	if !swagger {
		t.Error("the block was not recognised as a swagger block")
	}
	if method != "Put" || path != "/configuration" {
		t.Errorf("read %s %s, want Put /configuration", method, path)
	}
	if strings.Join(names, ",") != "format" {
		t.Errorf("read the query keys %v, want only format", names)
	}
}

// a parameter without a place counts as a query one
//
//	That is what the blocks here mean when they leave it out, and leaving it
//	uncounted would hide a key rather than report it.
func Test_DocumentedBy_NoPlaceIsAQuery(t *testing.T) {

	source := `package x

// swagger:operation Get /a b c
// ---
// parameters:
//   - name: one
//     description: no place given
//   - name: two
//     in: query
//
// responses:
func GetA(c *fiber.Ctx) error { return nil }
`
	_, _, _, names, _ := documentedBy(handlerOf(t, parsed(t, source), "GetA").Doc)

	if strings.Join(names, ",") != "one,two" {
		t.Errorf("read %v, want both", names)
	}
}

// where a comment run holds two blocks, the nearer one is the function's
//
//	A block sitting above the wrong function is a real case: getComponents
//	stood above GetSystems with no code between, so go/ast handed both blocks
//	to GetSystems and its seven parameters were read as GetSystems
//	documenting keys it does not take.
func Test_DocumentedBy_TheNearerBlockWins(t *testing.T) {

	source := `package x

// swagger:operation Get /other x getOther
// ---
// parameters:
//   - name: other
//     in: query
//
// responses:
//
// swagger:operation Get /own x getOwn
// ---
// parameters:
//   - name: own
//     in: query
//
// responses:
func GetOwn(c *fiber.Ctx) error { return nil }
`
	_, _, path, names, _ := documentedBy(handlerOf(t, parsed(t, source), "GetOwn").Doc)

	if path != "/own" {
		t.Errorf("read the path %s, want /own - the block nearest the function", path)
	}
	if strings.Join(names, ",") != "own" {
		t.Errorf("read %v, want only the nearer block's key", names)
	}
}

// a handler is a function of one *fiber.Ctx, whatever it is called
func Test_IsHandler(t *testing.T) {

	source := `package x

func GetA(c *fiber.Ctx) error { return nil }
func Reporter(c *fiber.Ctx) error { return nil }
func Two(c *fiber.Ctx, n int) error { return nil }
func None() error { return nil }
func Other(c *gin.Context) error { return nil }
type T struct{}
func (t T) Methode(c *fiber.Ctx) error { return nil }
`
	file := parsed(t, source)

	for name, want := range map[string]bool{
		"GetA": true, "Reporter": true,
		"Two": false, "None": false, "Other": false, "Methode": false,
	} {
		if got := isHandler(handlerOf(t, file, name)); got != want {
			t.Errorf("isHandler(%s) = %v, want %v", name, got, want)
		}
	}
}

// a c.Query in a comment is not a key the handler reads
//
//	requirements.go has a commented-out c.Query("function") beside a todo,
//	and reading the body as text counted it - the block was then asked to
//	document a key nobody reads.
func Test_KeysOf_SkipsTheComments(t *testing.T) {

	source := `package x

func GetA(c *fiber.Ctx) error {
	a := c.Query("one")
	//	b := c.Query("commented-out")
	b := c.Query("two")
	c.Query("one")
	_ = c.Params("notAQuery")
	_ = a
	_ = b
	return nil
}
`
	keys := keysOf(handlerOf(t, parsed(t, source), "GetA"))

	if strings.Join(keys, ",") != "one,two" {
		t.Errorf("read %v, want one,two once each", keys)
	}
}

// the entries of a that are not in b
func Test_MissingFrom(t *testing.T) {

	for _, tt := range []struct {
		a, b, want []string
	}{
		{a: []string{"x", "y"}, b: []string{"y"}, want: []string{"x"}},
		{a: []string{"x"}, b: []string{"x"}, want: nil},
		{a: nil, b: []string{"x"}, want: nil},
		{a: []string{"x"}, b: nil, want: []string{"x"}},
	} {
		got := missingFrom(tt.a, tt.b)
		if strings.Join(got, ",") != strings.Join(tt.want, ",") {
			t.Errorf("missingFrom(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

// the routes are read from the tree, so a route in a comment is not one
func Test_RoutesOf(t *testing.T) {

	directory := t.TempDir()
	source := `package x

func S() {
	router.Get("/api/v1/health", routers.GetHealth)
	router.Put("/api/v1/configuration", routers.GetConfiguration)
	//	router.Get("/api/v1/commented-out", routers.X)
	router.Get("/without/prefix", routers.Y)
}
`
	if err := os.WriteFile(filepath.Join(directory, "server.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	//	a test file is not read, the way the tool skips them
	if err := os.WriteFile(filepath.Join(directory, "server_test.go"),
		[]byte("package x\nfunc T() { router.Get(\"/api/v1/from-the-test\", nil) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	routes, apiHandlers, err := routesOf(directory)
	if err != nil {
		t.Fatal(err)
	}

	//	the handler names, so that a page handler can be left out of the spec
	for _, name := range []string{"GetHealth", "GetConfiguration"} {
		if !apiHandlers[name] {
			t.Errorf("%q is registered under the prefix and was not read; found %v", name, apiHandlers)
		}
	}
	if apiHandlers["Y"] {
		t.Errorf("Y is registered without the prefix and should not count: %v", apiHandlers)
	}

	for _, found := range []string{"get /health", "put /configuration"} {
		if !routes[found] {
			t.Errorf("%q was not read; found %v", found, routes)
		}
	}
	for _, name := range []string{"get /commented-out", "get /without/prefix", "get /from-the-test"} {
		if routes[name] {
			t.Errorf("%q was read and should not be", name)
		}
	}
}

// the method is compared whatever its case
//
//	health.go writes GET where the rest of the file writes Get, and
//	go-swagger takes either.
func Test_RoutesOf_TheMethodIsLowerCase(t *testing.T) {

	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "s.go"),
		[]byte("package x\nfunc S() { router.Get(\"/api/v1/health\", nil) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	routes, _, err := routesOf(directory)
	if err != nil {
		t.Fatal(err)
	}
	if !routes["get /health"] {
		t.Errorf("the method is not lower case: %v", routes)
	}
}

// the name is looked for among the directories, not used as a path
//
//	A name from the command line is not a path to walk: a typo would walk
//	nothing and report "no handler found", and anything with a .. in it would
//	walk somewhere else entirely.
func Test_DirectoryHere(t *testing.T) {

	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "reporter"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a-file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	vorher, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(vorher) })

	got, err := directoryHere("reporter")
	if err != nil || got != "reporter" {
		t.Errorf("reporter = %q, %v - want the directory back", got, err)
	}

	for _, name := range []string{"does-not-exist", "..", "../etc", "a-file", ""} {
		if _, err := directoryHere(name); err == nil {
			t.Errorf("%q was accepted and is not a directory here", name)
		}
	}
}

// a name is read once, however many lines describe the parameter
//
//	The parameter has to stay open after its "in" line, because "required"
//	sits below it - and then appending on "in" and again at the next name
//	gives every key twice. It showed as GetConfiguration documenting a key it
//	does not read, which is a real fault this tool reports, found here by a
//	parser mistake rather than in the blocks.
func Test_DocumentedBy_ReadsEachNameOnce(t *testing.T) {

	source := `package x

// swagger:operation Get /a b c
// ---
// parameters:
//   - name: one
//     in: query
//     description: with a place and a description
//     type: string
//     required: true
//   - name: two
//     in: query
//     type: string
//
// responses:
func GetA(c *fiber.Ctx) error { return nil }
`
	_, _, _, names, required := documentedBy(handlerOf(t, parsed(t, source), "GetA").Doc)

	if strings.Join(names, ",") != "one,two" {
		t.Errorf("read %v, want one,two once each", names)
	}
	if strings.Join(required, ",") != "one" {
		t.Errorf("required = %v, want only one", required)
	}
}

// a parameter that is not in the query is not a required query key
//
//	A path parameter is required by being in the path, and this tool compares
//	query keys - counting it would ask the handler to refuse without a key it
//	never reads from the query at all.
func Test_DocumentedBy_RequiredOutsideTheQueryDoesNotCount(t *testing.T) {

	source := `package x

// swagger:operation Get /a/{id} b c
// ---
// parameters:
//   - name: id
//     in: path
//     required: true
//   - name: frei
//     in: query
//
// responses:
func GetA(c *fiber.Ctx) error { return nil }
`
	_, _, _, names, required := documentedBy(handlerOf(t, parsed(t, source), "GetA").Doc)

	if strings.Join(names, ",") != "frei" {
		t.Errorf("read %v, want only the query parameter", names)
	}
	if len(required) != 0 {
		t.Errorf("required = %v, want none", required)
	}
}

// the keys a handler refuses to answer without, in both spellings
//
//	The older check writes itself out and names the key in the message; the
//	newer passes its keys to missingQuery. Both have to be read, or turning a
//	handler from one to the other would look like it stopped checking.
func Test_RejectionsOf_ReadsBothSpellings(t *testing.T) {

	source := `package x

func GetA(c *fiber.Ctx) error {
	format := c.Query("format")
	if format != "json" {
		return c.Status(422).SendString("unknown on parameter=format")
	}
	if key := missingQuery(c, "organization", "level"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}
	//	a key named in a comment does not count: unknown on parameter=erfunden
	_ = c.Query("feature")
	return nil
}
`
	keys := refusedBy(handlerOf(t, parsed(t, source), "GetA"))

	if strings.Join(keys, ",") != "format,level,organization" {
		t.Errorf("refuses %v, want format,level,organization", keys)
	}
}

// a key read by being there at all counts as read
//
//	A handler that tests "flag" for presence never looks at
//	the value, so against c.Query alone it came out as not read - and the block
//	that documented it truthfully would have failed for documenting a key
//	nobody reads.
func Test_KeysOf_ReadsThePresenceTests(t *testing.T) {

	source := `package x

func GetA(c *fiber.Ctx) error {
	vars := c.Queries()
	if _, ok := vars["flag"]; ok {
		_ = 1
	}
	_ = c.Query("prefix")
	return nil
}
`
	keys := keysOf(handlerOf(t, parsed(t, source), "GetA"))

	if strings.Join(keys, ",") != "flag,prefix" {
		t.Errorf("read %v, want flag,prefix", keys)
	}
}

// an index on any other map is not a query key
//
//	The presence test above is read as vars["x"], and vars is whatever name
//	c.Queries() was assigned to. Reading every string index would turn a
//	lookup in an unrelated map into a parameter the block then has to document.
func Test_KeysOf_OnlyTheQueriesMap(t *testing.T) {

	source := `package x

func GetA(c *fiber.Ctx) error {
	vars := c.Queries()
	other := map[string]string{}
	if _, ok := vars["prefix"]; ok {
		_ = other["notAParameter"]
	}
	return nil
}
`
	keys := keysOf(handlerOf(t, parsed(t, source), "GetA"))

	if strings.Join(keys, ",") != "prefix" {
		t.Errorf("read %v, want prefix only", keys)
	}
}

// the values a description names, and the values a handler takes
//
//	The third drift of the same kind, found on 2026-10-12: GetBaselines and
//	GetArtefacts of the reporter had said "format = json|csv" since the day
//	they were written and answered json alone. A route test had written the
//	behaviour down as "this endpoint is documented as json only", which was
//	wrong about the documentation and read as a decision.
func Test_DescribedBy_ReadsTheValues(t *testing.T) {

	const source = `package x

// swagger:operation Get /thing thing getThing
// ---
// parameters:
//   - name: format
//     in: query
//     description: format = json|csv
//   - name: source
//     in: query
//     description: source = file|edgedb|db
//   - name: organization
//     in: query
//     description: organization = organization-1
//
// responses:
//
//	'200':
//	  description: ok
//	  schema:
//	    "$ref": "#/definitions/Thing"
func GetThing(c *fiber.Ctx) error { return nil }
`

	file := parsed(t, source)
	values, refs := describedBy(handlerOf(t, file, "GetThing").Doc)

	for key, want := range map[string]string{
		"format": "json,csv",
		"source": "file,edgedb,db",
		//	an example reads as a list of one here; it is the handler that
		//	decides whether the key is enumerated at all
		"organization": "organization-1",
	} {
		if got := strings.Join(values[key], ","); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	if len(refs) != 1 || refs[0] != "#/definitions/Thing" {
		t.Errorf("the references are %v, want the one #/definitions/Thing", refs)
	}
}

// a comparison at the door is a list of values, one inside the answer is not
//
//	"baseline != \"*\"" is a filter - the star means every baseline. It is
//	compared against a literal and enumerates nothing, which took three
//	handlers red when this check was first written. What tells them apart is the 422: a key
//	whose value is refused is a key with a list, and main pairs this with
//	refusedBy for exactly that.
func Test_AcceptedBy_ReadsTheComparisons(t *testing.T) {

	const source = `package x

func GetThing(c *fiber.Ctx) error {
	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}
	baseline := c.Query("baseline")
	if baseline != "*" {
		narrow(baseline)
	}
	untouched := c.Query("untouched")
	_ = untouched

	return nil
}
`

	file := parsed(t, source)
	fn := handlerOf(t, file, "GetThing")
	accepts := acceptedBy(fn)

	if got := strings.Join(accepts["format"], "|"); got != "csv|json" {
		t.Errorf("format takes %q, want %q", got, "csv|json")
	}

	//	read and never compared, so no list at all - which is what lets a
	//	description beside it carry an example
	if values, listed := accepts["untouched"]; listed {
		t.Errorf("untouched has the list %v, want none", values)
	}

	//	compared, so it has a list - and main skips it because the handler
	//	refuses no value for it
	if got := strings.Join(accepts["baseline"], "|"); got != "*" {
		t.Errorf("baseline takes %q, want %q", got, "*")
	}
	for _, key := range refusedBy(fn) {
		if key == "baseline" {
			t.Error("baseline is refused, so the filter would be read as a list")
		}
	}
}

// every type declared swagger:model, over a directory
func Test_ModelsOf(t *testing.T) {

	root := t.TempDir()

	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatalf("cannot write the fixture: %v", err)
		}
	}

	write("a.go", `package x

// swagger:model
type Wanted struct{}

type Unmarked struct{}
`)
	write("b.go", `package x

//	swagger:model
type Indented struct{}
`)

	models, err := modelsOf(root)
	if err != nil {
		t.Fatalf("modelsOf: %v", err)
	}

	if !models["Wanted"] {
		t.Error("the annotated type is not in the set")
	}
	if models["Unmarked"] {
		t.Error("a type without the annotation is in the set")
	}

	//	the annotation is read as a line of its own, trimmed - a tab after the
	//	slashes is how half the comments in this repository are written
	if !models["Indented"] {
		t.Error("an annotation written with a tab is not read")
	}
}

// a swagger:model is read where more comment follows it before the type, an
// @implements last, as formats.md has it since 2026-12-08 - and not where
// code stands between them
func Test_ModelsOf_ReadsTheWholeComment(t *testing.T) {

	dir := t.TempDir()
	source := "package p\n\n" +
		"// swagger:model\ntype Next struct{}\n\n" +
		"// swagger:model\n//\n// @implements SR_1@1.1.1\ntype Annotated struct{}\n\n" +
		"// swagger:model\nvar x = 1\n\ntype Apart struct{}\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}

	models, err := modelsOf(dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"Next": true, "Annotated": true, "Apart": false} {
		if models[name] != want {
			t.Errorf("%s read as a model: %v, want %v", name, models[name], want)
		}
	}
}
