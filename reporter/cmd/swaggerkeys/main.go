// Command swaggerkeys checks a service's swagger blocks against its handlers:
// the path each block names has to be a route the service registers, every
// query key a handler reads has to be named in its block, and the block may
// name no key the handler ignores.
//
// Nothing else checks this. A swagger block is a comment, so the compiler
// never reads it, and the two sides drift in both directions:
//
//	a key read and not documented is a filter a client cannot know about. The
//	maturity routes read fourteen and named seven when this was written -
//	level, launch, platform, stream, function, feature and priority were all
//	missing, which is every filter the sidebar sets.
//
//	a key documented and not read is worse: a client sends it, the answer
//	comes back unnarrowed and nothing says the key was ignored.
//	GetConfiguration named a "filter" it never reads.
//
// The path is the half that was most wrong when this was written: five of the
// seven blocks of configuration.go said "Get /configuration" where the routes
// are /configuration/baselines, /configuration/artefacts and three more. Five
// operations on one path is one path in the generated spec.
//
// The handler side is read from the syntax tree, so a c.Query in a comment
// does not count. The swagger side is the doc comment of the same function,
// which go/ast hands over already separated from the code - reading it as
// text got the neighbouring handler's block more than once. A block sitting
// above the wrong function is a real case and not a reading mistake:
// getComponents stood above GetSystems, so its seven parameters were read as
// GetSystems documenting keys it does not take.
//
// Run from the root of the repository:
//
//	go run ./reporter/cmd/swaggerkeys reporter
//	go run ./reporter/cmd/swaggerkeys            # the reporter
//	go run ./reporter/cmd/swaggerkeys -api ../specs-and-deploy-product/architecture/rest-api-trace.json reporter
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// a parameter of a swagger operation, as the blocks write it
//
//	The blocks are yaml inside a comment and are not parsed as yaml: only the
//	name and the place of each parameter are wanted, and a yaml parser would
//	turn a block with one wrong indent into an error where the point is to
//	read what is there.
var (
	parameterName  = regexp.MustCompile(`^\s*-\s*name:\s*(\S+)\s*$`)
	parameterPlace = regexp.MustCompile(`^\s*in:\s*(\S+)\s*$`)

	//	required: true, which is the only value worth reading - a parameter
	//	without the line is optional, and "required: false" says the same
	parameterRequired = regexp.MustCompile(`^\s*required:\s*true\s*$`)

	//	swagger:operation <method> <path> <tag> <id>
	operation = regexp.MustCompile(`swagger:operation\s+(\S+)\s+(\S+)`)

	//	the message a handler answers 422 with, which names the key
	rejection = regexp.MustCompile(`^unknown on parameter=(\w+)$`)

	//	"description: format = json|csv", the values a parameter may take
	//
	//	Only where the handler enumerates as well. Some descriptions carry an
	//	example rather than a list - "organization = organization-1", "stream = stream-1" -
	//	and the two cannot be told apart from the text, so the handler decides
	//	which of them is a list: a key it compares against string literals has
	//	a list, a key it only reads has an example.
	parameterValues = regexp.MustCompile(`^\s*description:\s*(\w+)\s*=\s*(\S+)\s*$`)

	//	a reference in a response, which has to be a definition of this module
	reference = regexp.MustCompile(`"\$ref":?\s*"([^"]+)"`)

	//	the declaration under a swagger:model annotation
	modelDeclaration = regexp.MustCompile(`^type (\w+) `)
)

// the prefix the routes carry and the blocks leave off
const apiPrefix = "/api/v1"

// a handler is a function of one *fiber.Ctx
//
//	Named by its receiver-less signature rather than by a prefix: GetHealth,
//	GetConfiguration and GetMaturity share nothing but that, and a handler
//	added with another name would otherwise be skipped in silence.
type handler struct {
	name      string
	file      string
	line      int
	swagger   bool
	method    string
	path      string
	documents []string
	reads     []string

	//	the keys the block marks "required: true", and the keys the handler
	//	actually refuses to answer without
	//
	//	The same drift one layer in. Fifty-nine parameters said required when
	//	this was added and two of them were checked - format and source - so a
	//	request without an organization got a silent null instead of a 422, on
	//	five of six configuration routes.
	requires []string
	refuses  []string

	//	the values the block names per key, and the values the handler accepts
	//
	//	The third drift of the same kind, found on 2026-10-12: GetBaselines and
	//	GetArtefacts of the reporter had said "format = json|csv" since the
	//	day they were written and answered json alone, and a route test had
	//	written the behaviour down as "this endpoint is documented as json
	//	only". Nothing compared the two, because this tool asked whether a key
	//	is documented and not whether the values it names are the values that
	//	are taken.
	values  map[string][]string
	accepts map[string][]string

	//	the definitions the block's responses point at
	//
	//	Four of the reporter's blocks said "#/trace/EdgedbRequirement" and
	//	"#/tracetable/ReactTraceTable" - not a definitions path at all, so the
	//	reference resolved to nothing in any generated spec. One more named
	//	ConfigurationModel for a route that answers artifacts.
	refs []string
}

// sortedKeys is the keys of a map, sorted, so that a report reads the same
// twice over.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortedCopy is the list sorted, without touching the one it was given.
func sortedCopy(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

func main() {

	//	-all lists what every handler documents and reads, for writing a block
	listAll := false
	services := os.Args[1:]
	if len(services) > 0 && services[0] == "-all" {
		listAll = true
		services = services[1:]
	}

	//	-api <rest-api-trace.json> holds the handlers against the operations it names as
	//	well: each served, and each reading exactly the keys named for it
	var operations []apiOperation
	if len(services) > 1 && services[0] == "-api" {
		var err error
		operations, err = operationsOf(services[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		services = services[2:]
	}
	if len(services) == 0 {
		var err error
		services, err = reporters()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}

	//	every type declared swagger:model, over the whole working directory
	//
	//	Once and not per service: the definitions a reporter's responses point
	//	at live in the storage as often as in its own model package.
	models, err := modelsOf(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	//	the name has to be a directory of the working directory
	//
	//	A name from the command line is not a path to walk: a typo would walk
	//	nothing and report "no handler found", and anything with a .. in it
	//	would walk somewhere else entirely. Resolved against what is here, so
	//	the walk starts at a name this directory gave.
	//	a slice of its own, filled from os.ReadDir and not from the arguments
	//
	//	Writing the resolved names back into the argument slice reads the same
	//	and is not: gosec follows the variable, so a walk over a slice that
	//	came from os.Args stays a path traversal however the entries were
	//	replaced.
	var checked []string
	for _, service := range services {
		resolved, err := directoryHere(service)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		checked = append(checked, resolved)
	}

	offServices := 0
	for _, service := range checked {

		handlers, err := handlersOf(service)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if len(handlers) == 0 {
			fmt.Printf("%s: no handler found\n", service)
			continue
		}

		if listAll {
			for _, h := range handlers {
				fmt.Printf("%-28s swagger=%-5v\n", h.name, h.swagger)
				fmt.Printf("    reads     %s\n", strings.Join(h.reads, ", "))
				fmt.Printf("    documents %s\n", strings.Join(h.documents, ", "))
				fmt.Printf("    requires  %s\n", strings.Join(h.requires, ", "))
				fmt.Printf("    refuses   %s\n", strings.Join(h.refuses, ", "))
			}
			continue
		}

		routes, apiHandlers, err := routesOf(service)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}

		faults := 0
		for _, h := range handlers {

			//	a handler no api route registers is not an operation of the
			//	spec; see routesOf
			if !apiHandlers[h.name] {
				continue
			}

			//	the path the block names has to be one the service registers
			//
			//	Five of the seven blocks of configuration.go said "Get
			//	/configuration" where the routes are /configuration/baselines
			//	and four more, which is five operations on one path in the
			//	generated spec.
			//	the method case-insensitively, because go-swagger takes any
			//	and this file writes both Get and GET
			if h.swagger && !routes[strings.ToLower(h.method)+" "+h.path] {
				fmt.Printf("%s:%d: %s documents %s %s, which is not a route this service registers\n",
					h.file, h.line, h.name, h.method, h.path)
				faults++
			}

			missing := missingFrom(h.reads, h.documents)
			extra := missingFrom(h.documents, h.reads)

			if !h.swagger {
				fmt.Printf("%s:%d: %s has no swagger block, and reads %d keys: %s\n",
					h.file, h.line, h.name, len(h.reads), strings.Join(h.reads, ", "))
				faults++
				continue
			}
			if len(missing) > 0 {
				fmt.Printf("%s:%d: %s reads but does not document: %s\n",
					h.file, h.line, h.name, strings.Join(missing, ", "))
				faults++
			}
			if len(extra) > 0 {
				fmt.Printf("%s:%d: %s documents but does not read: %s\n",
					h.file, h.line, h.name, strings.Join(extra, ", "))
				faults++
			}

			//	the values a description names, where the handler names them too
			//
			//	Only where it does: a description carries an example as often
			//	as a list - "organization = organization-1" -
			//	and the text does not say which it is. The handler decides.
			//
			//	And only for a key it answers 422 for. A comparison against a
			//	literal is not always a check at the door: "baseline != \"*\""
			//	is a filter inside the answer, the star meaning every baseline.
			//	Such filters took three handlers red when this check was first
			//	written.
			//	A key that is enumerated is a key a wrong value is refused for.
			refuses := map[string]bool{}
			for _, key := range h.refuses {
				refuses[key] = true
			}

			for _, key := range sortedKeys(h.accepts) {
				if !refuses[key] {
					continue
				}
				taken := h.accepts[key]
				named, documented := h.values[key]
				if !documented {
					fmt.Printf("%s:%d: %s takes %s = %s and documents no values for it\n",
						h.file, h.line, h.name, key, strings.Join(taken, "|"))
					faults++
					continue
				}
				if strings.Join(sortedCopy(named), "|") != strings.Join(taken, "|") {
					fmt.Printf("%s:%d: %s documents %s = %s and takes %s\n",
						h.file, h.line, h.name, key,
						strings.Join(named, "|"), strings.Join(taken, "|"))
					faults++
				}
			}

			//	every reference in a response is a definition of this module
			//
			//	Four blocks of the reporter said "#/trace/EdgedbRequirement"
			//	and "#/tracetable/ReactTraceTable", which is not a definitions
			//	path, so the reference resolved to nothing at all.
			for _, ref := range h.refs {
				name := strings.TrimPrefix(ref, "#/definitions/")
				if name == ref {
					fmt.Printf("%s:%d: %s points at %q, which is not a #/definitions/ path\n",
						h.file, h.line, h.name, ref)
					faults++
					continue
				}
				if !models[name] {
					fmt.Printf("%s:%d: %s points at %q and no type is declared swagger:model for it\n",
						h.file, h.line, h.name, ref)
					faults++
				}
			}

			//	and the same question about required
			//
			//	A key the block calls required and the handler answers without is
			//	a promise nobody keeps: the client leaves it out and gets a silent
			//	empty answer rather than a 422. The other way round is a 422 a
			//	client cannot see coming.
			unchecked := missingFrom(h.requires, h.refuses)
			unannounced := missingFrom(h.refuses, h.requires)

			if len(unchecked) > 0 {
				fmt.Printf("%s:%d: %s documents as required but answers without: %s\n",
					h.file, h.line, h.name, strings.Join(unchecked, ", "))
				faults++
			}
			if len(unannounced) > 0 {
				fmt.Printf("%s:%d: %s refuses without, but does not document as required: %s\n",
					h.file, h.line, h.name, strings.Join(unannounced, ", "))
				faults++
			}
		}

		if operations != nil {
			for _, fault := range againstAPI(handlers, apiHandlers, operations) {
				fmt.Println(fault)
				faults++
			}
		}

		if faults == 0 {
			if operations != nil {
				fmt.Printf("%s: %d handlers, every key documented and as rest-api-trace.json names it\n", service, len(handlers))
				continue
			}
			fmt.Printf("%s: %d handlers, every key documented\n", service, len(handlers))
			continue
		}
		fmt.Printf("%s: %d of %d handlers off\n", service, faults, len(handlers))
		offServices++
	}

	if offServices > 0 {
		os.Exit(1)
	}
}

// the directory of this name in the working directory, or an error
//
//	The name is not used as a path: it is looked for among the entries of the
//	working directory and the entry's own name is returned. A name that is not
//	one of them cannot be walked, which is what a mistyped service should be -
//	an error, not an empty run that reports no handlers.
func directoryHere(name string) (string, error) {

	entries, err := os.ReadDir(".")
	if err != nil {
		return "", err
	}

	for _, e := range entries {
		if e.IsDir() && e.Name() == name {
			return e.Name(), nil
		}
	}

	return "", fmt.Errorf("%s: not a directory here - run this from the root of the repository", name)
}

// the entries of a that are not in b
func missingFrom(a, b []string) []string {
	inside := map[string]bool{}
	for _, x := range b {
		inside[x] = true
	}

	var found []string
	for _, x := range a {
		if !inside[x] {
			found = append(found, x)
		}
	}

	return found
}

// the reporter: the directory reporter, where it is one
func reporters() ([]string, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}

	var found []string
	for _, e := range entries {
		if e.IsDir() && e.Name() == "reporter" {
			found = append(found, e.Name())
		}
	}
	sort.Strings(found)

	return found, nil
}

// the routes this service registers, without the api prefix, and the names of
// the handlers it registers under that prefix
//
//	Read from the syntax tree: a route in a
//	comment is not a route. The prefix is cut off because the blocks write the
//	path without it.
//
//	The second map is what says whether a handler belongs to the api at all.
//	A service may serve pages from fiber handlers - an index, a 500, a
//	catch-all 404 - and a page is not an operation of the api spec. Asking it for a swagger block would also ask it
//	to name a path, and the path it names is not under the prefix, so there is
//	no block it could carry that passes.
func routesOf(service string) (routes, apiHandlers map[string]bool, err error) {

	routes = map[string]bool{}
	apiHandlers = map[string]bool{}
	methods := map[string]bool{"Get": true, "Put": true, "Post": true, "Delete": true, "Patch": true}

	err = filepath.Walk(service, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !methods[sel.Sel.Name] {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			path, err := strconv.Unquote(lit.Value)
			if err != nil || !strings.HasPrefix(path, apiPrefix) {
				return true
			}
			routes[strings.ToLower(sel.Sel.Name)+" "+strings.TrimPrefix(path, apiPrefix)] = true

			//	the handler this path was registered with, as it is written -
			//	routers.GetHealth or GetHealth
			if len(call.Args) > 1 {
				switch handler := call.Args[1].(type) {
				case *ast.SelectorExpr:
					apiHandlers[handler.Sel.Name] = true
				case *ast.Ident:
					apiHandlers[handler.Name] = true
				}
			}

			return true
		})

		return nil
	})

	return routes, apiHandlers, err
}

// every fiber handler of this service, with what it documents and what it reads
func handlersOf(service string) ([]handler, error) {

	var found []handler

	err := filepath.Walk(service, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || !isHandler(fn) {
				continue
			}

			h := handler{
				name:    fn.Name.Name,
				file:    path,
				line:    fset.Position(fn.Pos()).Line,
				reads:   keysOf(fn),
				refuses: refusedBy(fn),
			}
			h.swagger, h.method, h.path, h.documents, h.requires = documentedBy(fn.Doc)
			h.values, h.refs = describedBy(fn.Doc)
			h.accepts = acceptedBy(fn)
			found = append(found, h)
		}

		return nil
	})

	sort.Slice(found, func(i, j int) bool { return found[i].name < found[j].name })

	return found, err
}

// a function of exactly one *fiber.Ctx, whatever it is called
func isHandler(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}

	pointer, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := pointer.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	packageName, ok := sel.X.(*ast.Ident)

	return ok && packageName.Name == "fiber" && sel.Sel.Name == "Ctx"
}

// the query keys the block names, and whether it is a swagger block at all
//
//	Only the ones it puts `in: query`. GetConfiguration declares a "filter"
//	`in: body` and reads it with c.BodyParser, which is right, and comparing
//	every parameter against c.Query asked for that declaration to be deleted.
//	A parameter with no place at all is counted as a query one: that is what
//	the blocks here mean when they leave it out, and leaving it uncounted
//	would hide a key.
func documentedBy(doc *ast.CommentGroup) (bool, string, string, []string, []string) {
	if doc == nil {
		return false, "", "", nil, nil
	}

	//	one entry per parameter of the block, in the order it is written
	//
	//	Collected first and read afterwards, because the three lines that
	//	describe a parameter arrive one at a time and in any order: name, then
	//	in and required somewhere under it. Appending on the "in" line and
	//	closing the parameter there was enough while only the place mattered;
	//	required sits below it, so the parameter has to stay open - and then
	//	closing it is what gets forgotten, which appended every name twice.
	type parameter struct {
		name     string
		place    string
		required bool
	}

	var swagger bool
	var method, path string
	var params []parameter

	for _, c := range doc.List {
		line := strings.TrimPrefix(c.Text, "//")

		if m := operation.FindStringSubmatch(line); m != nil {
			//	the last one wins, because a run of comments can hold the
			//	block of the function above as well - and the block nearest
			//	the function is the one that is about it
			swagger, method, path = true, m[1], m[2]
			params = nil
			continue
		}
		if m := parameterName.FindStringSubmatch(line); m != nil {
			params = append(params, parameter{name: m[1]})
			continue
		}
		if len(params) == 0 {
			continue
		}
		if m := parameterPlace.FindStringSubmatch(line); m != nil {
			params[len(params)-1].place = m[1]
			continue
		}
		if parameterRequired.MatchString(line) {
			params[len(params)-1].required = true
		}
	}

	//	a parameter with no place is taken as a query one, which is what the
	//	blocks mean when they leave the line out
	var names, required []string
	for _, p := range params {
		if p.place != "" && p.place != "query" {
			continue
		}
		names = append(names, p.name)
		if p.required {
			required = append(required, p.name)
		}
	}
	sort.Strings(names)
	sort.Strings(required)

	return swagger, method, path, names, required
}

// the query keys this function refuses to answer without
//
//	Two spellings, because the handlers have two. The older one writes the
//	check out and names the key in the message - "unknown on parameter=format"
//	- and the newer passes the keys to requireQuery, which writes the same
//	message. Both are read from the syntax tree, so a key named in a comment
//	does not count.
func refusedBy(fn *ast.FuncDecl) []string {

	seen := map[string]bool{}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch k := n.(type) {

		case *ast.BasicLit:
			if k.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(k.Value)
			if err != nil {
				return true
			}
			if m := rejection.FindStringSubmatch(text); m != nil {
				seen[m[1]] = true
			}

		case *ast.CallExpr:
			name, ok := k.Fun.(*ast.Ident)
			if !ok || name.Name != "missingQuery" {
				return true
			}
			//	the first argument is the context, the rest are keys
			for _, arg := range k.Args[1:] {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if text, err := strconv.Unquote(lit.Value); err == nil {
					seen[text] = true
				}
			}
		}
		return true
	})

	var keys []string
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	return keys
}

// the query keys this function reads
//
//	Two ways: c.Query("x") for a value, and vars["x"] on the map c.Queries()
//	returns, for a key that is read by being there at all. A handler may test a
//	key for presence only - the value is never looked at - and against
//	c.Query alone it came out as not reading it, so the one block that documented it truthfully would have
//	failed the gate for documenting a key nobody reads.
//
//	A handler that read its parameters some third way would come out as reading
//	none, which the comparison then reports as a block full of keys nobody
//	reads - loud, not silent.
func keysOf(fn *ast.FuncDecl) []string {

	seen := map[string]bool{}

	//	the names c.Queries() was assigned to, so that an index on any other
	//	map is not read as a query key
	queryMaps := map[string]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		name, ok := assign.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Queries" {
			return true
		}
		if base, ok := sel.X.(*ast.Ident); ok && base.Name == "c" {
			queryMaps[name.Name] = true
		}

		return true
	})

	ast.Inspect(fn.Body, func(n ast.Node) bool {

		//	vars["x"] on the map c.Queries() returned
		if index, ok := n.(*ast.IndexExpr); ok {
			base, isName := index.X.(*ast.Ident)
			lit, isText := index.Index.(*ast.BasicLit)
			if isName && isText && queryMaps[base.Name] && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					seen[s] = true
				}
			}

			return true
		}

		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Query" {
			return true
		}
		if ident, ok := sel.X.(*ast.Ident); !ok || ident.Name != "c" {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		if s, err := strconv.Unquote(lit.Value); err == nil {
			seen[s] = true
		}

		return true
	})

	var found []string
	for k := range seen {
		found = append(found, k)
	}
	sort.Strings(found)

	return found
}

// describedBy is the values each parameter's description names, and the
// definitions the responses point at.
//
//	The values are split on "|", which is how every block that enumerates
//	writes them. A description with one value - "format = json" - is a list of
//	one, and a description with no "=" names no values at all.
//
//	Read from the same doc comment documentedBy reads, and a run of comments
//	can hold the block of the function above as well: the operation line
//	starts a new block, so everything before the last one is dropped the way
//	documentedBy drops it.
func describedBy(doc *ast.CommentGroup) (map[string][]string, []string) {

	if doc == nil {
		return nil, nil
	}

	values := map[string][]string{}
	var refs []string

	for _, c := range doc.List {
		line := strings.TrimPrefix(c.Text, "//")

		if operation.MatchString(line) {
			values = map[string][]string{}
			refs = nil
			continue
		}
		if m := parameterValues.FindStringSubmatch(line); m != nil {
			values[m[1]] = strings.Split(m[2], "|")
			continue
		}
		if m := reference.FindStringSubmatch(line); m != nil {
			refs = append(refs, m[1])
		}
	}

	return values, refs
}

// acceptedBy is the values a handler accepts per query key.
//
//	The handlers all write the same shape: the key is read into a variable and
//	the variable is compared against string literals, every other value
//	answering 422.
//
//	  format := c.Query("format")
//	  if format != "json" && format != "csv" { ... }
//
//	So the variable is followed from the read to the comparisons. A key that is
//	read and never compared has no list, which is what tells an enumeration
//	apart from an example in the description beside it.
//
//	Only != against a literal, not ==: a handler that accepts one value writes
//	the refusal, and an == would be a branch inside the answer rather than a
//	check at its door.
func acceptedBy(fn *ast.FuncDecl) map[string][]string {

	//	which variable holds which key
	keyOf := map[string]string{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		name, ok := assign.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Query" {
			return true
		}
		if base, ok := sel.X.(*ast.Ident); !ok || base.Name != "c" {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		if key, err := strconv.Unquote(lit.Value); err == nil {
			keyOf[name.Name] = key
		}

		return true
	})

	if len(keyOf) == 0 {
		return nil
	}

	accepts := map[string]map[string]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		cmp, ok := n.(*ast.BinaryExpr)
		if !ok || cmp.Op != token.NEQ {
			return true
		}
		name, ok := cmp.X.(*ast.Ident)
		if !ok {
			return true
		}
		key, held := keyOf[name.Name]
		if !held {
			return true
		}
		lit, ok := cmp.Y.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		value, err := strconv.Unquote(lit.Value)
		if err != nil || value == "" {
			return true
		}
		if accepts[key] == nil {
			accepts[key] = map[string]bool{}
		}
		accepts[key][value] = true

		return true
	})

	if len(accepts) == 0 {
		return nil
	}

	out := map[string][]string{}
	for key, values := range accepts {
		for value := range values {
			out[key] = append(out[key], value)
		}
		sort.Strings(out[key])
	}

	return out
}

// modelsOf is every type declared "// swagger:model" under this directory.
//
//	Read as lines and not through the parser: the annotation is a line of
//	the comment above the declaration, both halves are one line each, and the
//	whole module has to be walked - the definitions a reporter points at live
//	in the storage as often as in its own model.
func modelsOf(root string) (map[string]bool, error) {

	models := map[string]bool{}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		content, err := os.ReadFile(path) //nolint:gosec // a path this walk produced
		if err != nil {
			return err
		}

		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			//	"// swagger:model" and "//\tswagger:model" both, because the
			//	comments of this repository are written with either and
			//	go-swagger reads the directive and not the whitespace
			directive := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "//"))
			if directive != "swagger:model" {
				continue
			}
			//	the declaration under the rest of the comment, not only on
			//	the next line: an @implements stands last above it since
			//	2026-12-08 (formats.md), and go-swagger reads the directive
			//	anywhere in the comment of the type
			next := i + 1
			for next < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[next]), "//") {
				next++
			}
			if next >= len(lines) {
				continue
			}
			if m := modelDeclaration.FindStringSubmatch(lines[next]); m != nil {
				models[m[1]] = true
			}
		}

		return nil
	})

	return models, err
}
