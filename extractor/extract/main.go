// Package extract is what the three programs of the extractor share -
// extractyaml, extractcode and extractmd, each started by extractor-trace as
// a package of its own and each handed the files of its kind only:
//
//	extractyaml   the yaml files of specs-and-deploy
//	  requirements     every yaml file whose type is requirements, and the
//	                   requirements of one whose type is architecture - r3
//	  hazards          a yaml file whose type is hazards: the hazards (h1)
//	                   and the measures that control them (h2), each joined
//	                   to the hazards its source_ids name and to the
//	                   requirements its controls name
//	  test cases       every yaml file whose type is testcases, each joined
//	                   to the requirements its target_ids name
//	extractcode   the files of code
//	  test procedures  every test of a test file with an @implements or an
//	                   @verifies above it: joined to the test cases it
//	                   implements, or to the requirements it verifies
//	  code             every declaration of a file of code with an
//	                   @implements above it, or the file where none follows:
//	                   joined to the requirements it implements, at the level
//	                   sc1 - since 2026-11-13
//	extractmd     the markdown files
//	  test results     the table Test execution of a test report, one result
//	                   of each test procedure that ran, with its verdict
//	  object code      the object code report and the coverage report: the
//	                   object code of the source code, and its coverage
//
// Each writes what it read into the storage the configuration names
// (SR_30@1.1.1): a branch of gel, or a sqlite file the operator then brings to
// the reporter (SR_31@1.1.1) - or it hands it to a running reporter, which
// keeps it in the storage it answers from (SR_32@1.1.1). By the same calls
// each way, storages.Import. With them it writes what the viewer reads them
// under - the project, the system, a baseline per tag, where no program before
// it wrote them, and an artifact per file and tag, at the level its path has
// in the configuration - and links each requirement to the ones its
// source_ids name, within its release. The tests follow the three ways of
// testing: automated with a test case, automated without one, and by hand.
//
// What a program links to and has not read, it finds in the storage, in the
// same baseline: extractcode the requirements and the test cases, extractmd
// the test procedures and the source code. So extractor-trace closes them in
// the order of its -plugin, and they are given in this one: extractyaml,
// extractcode, extractmd. Each only adds: what is removed first,
// extractor-trace removes, before any program is handed a file (Remove).
//
// Each speaks the protocol of connector/process on stdin and stdout.
//
// Usage, as the program of -plugin:
//
//	extractyaml|extractcode|extractmd [-fo FileForOptionsEdgedb [-branch branch]] [-v]
//
// -fo and -branch name the instance and the branch where the storage is gel;
// a configuration that says storage: sqlite:<file> or reporter:<url> needs
// neither. The storage is opened once the walk is whole, since the
// configuration comes with the greeting.
//
// One run is one repository, since 2026-11-15, and what the repository does
// not say comes with the greeting: the configuration the operator gathered
// for the project (connector/configuration). The repositories are the customer's,
// so no levels.yaml of theirs is read. The configuration names the
// rproject and its subsystems, and the head - a column per level, in its
// order, with its name, the prefix of its keys, and the level the files say
// where it is another: rules for r1. The head is written for the rproject
// and each subsystem, by the first run; a later run finds it.
//
// A repository of a subsystem is read by library, and its label is
// delivered into the release the configuration names: the files carry that
// release and the label as their library. That release was written by the
// run of the rproject's repository, before - a library of a release that is
// not there is an error. An id a file names that this run has not read is
// looked up in the branch: TOOL_03@3.3.4, which a software requirement of
// tools names, is the requirement of that key and version in the same
// release, at the level whose prefix is TOOL. Project, system, the
// components and the units are found where an earlier run wrote them; a
// release's design tree is all its libraries'.
//
// What a field is comes from definitions.md of specs-and-deploy-process: the repository is a project
// where requirements are specified, an RProject, so each of its tags is a
// release; a file is the item, so the artifact; and its revision is the
// commit that last changed it up to that tag.
package extract

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"gorm.io/driver/sqlite"

	configuration "github.com/treporting/connector/configuration"
	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
	"github.com/treporting/trace/storage/sqlstore"
)

// name is the program, as its log lines and its greeting say it: set by Main
var name = "extract"

// File is a yaml file of specs-and-deploy, as far as it is read here
type File struct {
	Type         string        `yaml:"type"`
	Level        string        `yaml:"level"`
	Requirements []Requirement `yaml:"requirements"`
	Rules        []Requirement `yaml:"rules"`
	Testcases    []Testcase    `yaml:"testcases"`
	Hazards      []Requirement `yaml:"hazards"`
	Controls     []Requirement `yaml:"controls"`
	Decisions    []Requirement `yaml:"decisions"`
}
type Requirement struct {
	ObjectKey      string   `yaml:"object_key"`
	ObjectVersion  string   `yaml:"object_version"`
	Function       string   `yaml:"function"`
	Feature        string   `yaml:"feature"`
	Component      string   `yaml:"component"`
	ObjectText     string   `yaml:"object_text"`
	ObjectTitle    string   `yaml:"object_title"`
	SourceIDs      []string `yaml:"source_ids"`
	Controls       []string `yaml:"controls"`
	Priority       string   `yaml:"priority"`
	Safety         string   `yaml:"safety"`
	Status         string   `yaml:"status"`
	PlatformLaunch string   `yaml:"platform_launch"`

	VerificationMethod []string `yaml:"verification_method"`
}

// label is a baseline as the host opens it, with the files kept in it: a
// release, or a library of a subsystem delivered into the release name
type label struct {
	name    string
	library string
	date    time.Time
	files   []*document
	// the object code reports of the label, of every folder of its
	// repository, nil where it has none
	report *objectReport
	// the coverage of the functions of the source code, by their key, out of
	// the coverage reports of the label; nil where it has none
	coverage map[string]coverage
	// whether the storage keeps the label already: its files are not
	// read, and nothing of it is written
	skipped bool
}

// document is one file in one baseline: a requirements file, a test
// specification, a file of tests or a test report - one of the four lists is
// filled, and category says which
type document struct {
	modulePath string
	// the name of the work product, derived from the file: the first
	// heading of a Markdown file, else its file name with its extension
	name string
	// the system of the repository the file is in, and its project: the
	// rproject, or a subsystem with the label as its library
	system  string
	project string
	library string
	// the level of the file, the one its path has or d1, and the level of
	// what it holds, the one its path has
	level    string
	holds    string
	category string
	revision string

	requirements []*storages.EdgedbRequirement
	sources      map[string][]string // the ids of source_ids, each with its version

	testcases []*storages.EdgedbTest
	targets   map[string][]string

	procedures []procedure

	verdicts []verdict

	codes []code

	// the hazards and the measures, each measure with the ids of the
	// hazards it controls and of the requirements it asks for
	hazards  []*storages.EdgedbHazard
	causes   map[string][]string
	controls map[string][]string

	// what the head says of the level, the keys' prefix
	prefix string
}

type extractor struct {
	organization string
	project      string
	// the system of the repository whose files come now, and every one
	// greeted, in order, with the project its files belong to
	system    string
	systems   []string
	projectOf map[string]string
	// the project of the first greeting, and the subsystems of it greeted
	// after it, in order
	rproject  string
	lprojects []string

	labels  []*label
	current *label
	// the files kept, by the path the connector names them, until their
	// revision comes
	kept map[string]*document

	// what the operator gathered for the project, from the greeting
	config *configuration.Configuration
	// the levels each system greeted holds, by the head of its repository:
	// what is read of it; and the column of each prefix that head names
	reads          map[string]map[string]bool
	columnOfPrefix map[string]map[string]string
	// the head of the repository of each system greeted, whose paths give
	// the level of a file, and the folder of its lproject they start at
	heads   map[string][]configuration.Column
	folders map[string]string
	// the requirements an earlier run wrote, as this one looked them up:
	// nil where there is none
	found map[string]*storages.EdgedbRequirement
	// the files refused, each with why: one of them and nothing is written
	refused []string
	// the kind of file the program reads
	kind Kind

	// the storage, as -fo, -branch and -v name it beside the configuration,
	// opened the first time it is asked, and what lets go of it
	options, branch string
	verbose         bool
	opened          storages.Import
	done            func()
}

// Main is the program of a kind: it answers extractor-trace over stdin and
// stdout, and writes what the walk holds once it is whole.
func Main(program string, kind Kind) {

	name = program

	//	stdout is the protocol. The storage prints its progress with fmt, so
	//	everything printed goes to stderr from here on, and the answers are
	//	written to the stdout kept aside.
	protocol := bufio.NewWriter(os.Stdout)
	os.Stdout = os.Stderr

	var options, branch string
	verbose := false
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-fo" && i+1 < len(args):
			i++
			options = args[i]
		case args[i] == "-branch" && i+1 < len(args):
			i++
			branch = args[i]
		case args[i] == "-v":
			verbose = true
		case strings.HasPrefix(args[i], "-delete"):
			//	removed is what extractor-trace removes, before any file is
			//	handed: a program that removed at its end would remove what
			//	the one before it wrote
			fail(fmt.Errorf("%s: give it to extractor-trace, which removes before any package is handed a file", args[i]))
		}
	}

	//	read the whole walk first: a file names keys of files that come later,
	//	and a revision comes after its content
	e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{},
		kind: kind, options: options, branch: branch, verbose: verbose}
	input := bufio.NewReaderSize(os.Stdin, 1<<20)
	for {
		line, err := input.ReadBytes('\n')
		if len(line) > 0 {
			var request process.Request
			var answer process.Response
			if err := json.Unmarshal(line, &request); err != nil {
				answer.Error = "request is no JSON: " + err.Error()
			} else {
				answer = e.handle(request)
			}
			reply, _ := json.Marshal(answer)
			//	extractor-trace is gone where its answer cannot be written
			if _, err := protocol.Write(append(reply, '\n')); err != nil {
				fail(err)
			}
			if err := protocol.Flush(); err != nil {
				fail(err)
			}
		}
		if err != nil {
			break // stdin closed: the walk is over
		}
	}

	if err := e.finish(); err != nil {
		fail(err)
	}
}

// finish is what follows the walk: the walk written into the storage the
// configuration names.
func (e *extractor) finish() error {

	if err := e.ready(); err != nil {
		return err
	}
	storage, err := e.storage()
	if err != nil {
		return err
	}
	defer e.done()
	return e.write(storage)
}

// open is the storage of the mode the configuration names, and what lets go
// of it (SR_30@1.1.1, SR_31@1.1.1): a branch of gel by the file of -fo, or
// the sqlite file at the place the configuration names, created where there
// is none - or a running reporter at the address it names, which keeps what
// it is handed in the storage it answers from (SR_32@1.1.1). Each is written
// by the same calls, storages.Import.
//
// @implements SR_32@1.1.1
func open(config *configuration.Configuration, options, branch string, verbose bool) (
	storages.Import, func(), error) {

	mode, file, err := config.StorageMode()
	if err != nil {
		return nil, nil, err
	}
	if mode == "reporter" {
		fmt.Printf("%s: handing to the reporter at %s\n", name, file)
		return rest.NewReporter(file), func() {}, nil
	}
	if mode == "sqlite" {
		store, err := sqlstore.Open(sqlite.Open(file), verbose)
		if err != nil {
			return nil, nil, fmt.Errorf("sqlite:%s: %w", file, err)
		}
		fmt.Printf("%s: writing sqlite:%s\n", name, file)
		return store, func() {
			if err := store.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "%s: closing sqlite:%s: %v\n", name, file, err)
			}
		}, nil
	}
	if options == "" {
		return nil, nil, fmt.Errorf("the storage is gel, and -fo names no file of its instance")
	}
	storage := storages.New(verbose)
	if err := storage.InitDatabases(options, branch); err != nil {
		return nil, nil, err
	}
	return storage, func() {}, nil
}

// storage is the storage the configuration names, opened the first time it
// is asked.
func (e *extractor) storage() (storages.Import, error) {

	if e.opened == nil {
		storage, done, err := open(e.config, e.options, e.branch, e.verbose)
		if err != nil {
			return nil, err
		}
		e.opened, e.done = storage, done
	}
	return e.opened, nil
}

// keptAlready says whether the storage keeps a baseline already - a release
// of the rproject, or a library of the lproject delivered into the same
// release - and names it then: it is not read again.
//
//	What extractor-trace removes first is gone before the first tag comes,
//	so a release or a library it removes is not kept.
//
// @implements SR_51@1.1.1, SR_52@1.1.1
func (e *extractor) keptAlready(current *label) (bool, error) {

	storage, err := e.storage()
	if err != nil {
		return false, err
	}

	if current.library == "" {
		release := &storages.EdgedbBaseline{Name: current.name, Organization: e.organization,
			Project: e.rproject, Category: "release"}
		kept, err := storage.FindBaseline(release)
		if kept {
			fmt.Printf("%s: release %s of %s is kept already, not read again\n", name, current.name, e.rproject)
		}
		return kept, err
	}

	library := &storages.EdgedbBaseline{Name: current.library, Organization: e.organization,
		Project: e.project, Category: "library"}
	found, err := storage.FindBaseline(library)
	if err != nil || !found {
		return false, err
	}
	for _, release := range library.ChildOf {
		if release.Name == current.name {
			fmt.Printf("%s: library %s of %s, delivered into release %s, is kept already, not read again\n",
				name, current.library, e.project, current.name)
			return true, nil
		}
	}
	return false, nil
}

// ready says whether the walk can be written: a greeting came, and no file
// was refused
func (e *extractor) ready() error {

	if e.config == nil {
		return fmt.Errorf("no greeting came, so there is no configuration")
	}
	if len(e.refused) > 0 {
		return fmt.Errorf("nothing written, %d files refused:\n%s", len(e.refused), strings.Join(e.refused, "\n"))
	}
	return nil
}

func fail(err error) {
	sayError(err.Error())
	os.Exit(1)
}

func (e *extractor) handle(request process.Request) (answer process.Response) {

	switch request.Op {
	case "hello":
		config, err := configuration.Parse(request.Configuration)
		if err != nil {
			answer.Error = "hello: " + err.Error()
			break
		}
		e.config = config
		e.organization, e.project, e.system = config.Organization, request.Project, request.System
		e.rproject, e.lprojects = config.RProject.Name, config.SubsystemNames()
		if e.project != e.rproject && !slices.Contains(e.lprojects, e.project) {
			answer.Error = "hello: " + e.project + " is neither the rproject nor a subsystem of the configuration"
			break
		}
		head := config.HeadOf(request.Repository, request.Project)
		if len(head) == 0 {
			answer.Error = "hello: the configuration gives the repository " + request.Repository + " no head"
			break
		}
		if e.reads == nil {
			e.reads, e.columnOfPrefix = map[string]map[string]bool{}, map[string]map[string]string{}
		}
		e.reads[request.System], e.columnOfPrefix[request.System] = map[string]bool{}, map[string]string{}
		if e.heads == nil {
			e.heads, e.folders = map[string][]configuration.Column{}, map[string]string{}
		}
		e.heads[request.System], e.folders[request.System] = head, config.PathOf(request.Project)
		//	a column of one prefix or of several: an object whose key begins
		//	with any of them stands in it
		for _, column := range head {
			e.reads[request.System][column.Key] = true
			for _, prefix := range column.Prefix {
				e.columnOfPrefix[request.System][prefix] = column.Key
			}
		}
		if !slices.Contains(e.systems, request.System) {
			e.systems = append(e.systems, request.System)
		}
		if e.projectOf == nil {
			e.projectOf = map[string]string{}
		}
		e.projectOf[request.System] = request.Project
		answer.Name = name
	case "tag":
		known := len(e.labels)
		if request.Release != "" {
			e.open(request.Release, request.Path, request.StoredAt)
		} else {
			e.open(request.Path, "", request.StoredAt)
		}
		if len(e.labels) > known {
			kept, err := e.keptAlready(e.current)
			if err != nil {
				answer.Error = "tag " + request.Path + ": " + err.Error()
				break
			}
			e.current.skipped = kept
		}
	case "check":
		//	nothing of a baseline kept already, so its content is not
		//	fetched either
		answer.Want = request.Action != "delete" && e.kind.wants(request.Path) &&
			(e.current == nil || !e.current.skipped)
	case "content":
		kept, err := e.extract(request)
		if err != nil {
			answer.Error = request.Path + ": " + err.Error()
		}
		answer.Want = kept
	case "revision":
		document, ok := e.kept[request.Path]
		if !ok && e.current != nil && e.current.skipped {
			//	a file of a baseline kept already, which was not read
			break
		}
		if !ok {
			answer.Error = "revision of a file not kept: " + request.Path
			break
		}
		document.revision = request.Revision
		delete(e.kept, request.Path)
	default:
		answer.Error = "unknown op " + request.Op
	}
	return answer
}

// open makes a baseline the one whose files follow: a release, or a library
// delivered into one - each library a label of its own, so that two of one
// release are not one
func (e *extractor) open(release, library string, date time.Time) {

	for _, each := range e.labels {
		if each.name == release && each.library == library {
			e.current = each
			return
		}
	}
	e.current = &label{name: release, library: library, date: date}
	e.labels = append(e.labels, e.current)
}

// extract keeps one file as a work product on the level its path has, on d1
// where no other level names it, and what it holds, if it holds anything read
// here at the level its path has
//
//	What it holds its content says, not its name or folder: a yaml file by
//	its type - tools/software-requirements.yaml is one as much as
//	requirements/user-needs.yaml - a file of tests by its annotations, a test
//	report by its table Test execution. Its level is the one of the paths of
//	the configuration that match its path; what a file of none holds is not
//	read, and the file is a work product on d1.
//
//	A file that holds nothing read here is a work product all the same,
//	e.g. README.md. Every file is of the category its level names for its
//	path, else of the kind of its level; on d1 its own type comes first, and
//	else it is a Document. One
//	program keeps it, the one of its kind: extractyaml a yaml, extractcode
//	code and tests, extractmd a markdown file.
//
// @implements SR_56@5.1.1
func (e *extractor) extract(request process.Request) (bool, error) {

	if e.current == nil {
		return false, fmt.Errorf("a file before any baseline")
	}
	current := e.current
	if current.skipped {
		return false, nil
	}
	//	the label the files were walked under: the release, or the tag of a
	//	library delivered into it
	walkedUnder := current.name
	if current.library != "" {
		walkedUnder = current.library
	}
	document := &document{modulePath: modulePathOf(request.Path, walkedUnder), system: e.system, project: e.project,
		library: current.library}
	document.name = nameOf(document.modulePath, request.Content)
	//	the level of the file is the one its path has in the configuration,
	//	d1 where no other level names it; what a file of d1 holds is not
	//	read, and where it holds what is read here, that is said
	inFolder := fromFolder(document.modulePath, e.folders[e.system])
	level, placed := levelOfPath(e.heads[e.system], inFolder)
	//	the type a yaml file names of itself, once it is read
	ownType := ""
	//	a file that holds nothing read here: a work product of no content,
	//	of the category its level names for its path, else of the kind of
	//	its level; on d1 of the category of its type first
	bare := func() (bool, error) {
		category := categoryOnDocuments(e.heads[e.system], inFolder, ownType)
		if placed {
			category = categoryOfLevel(level)
			if named, ok := categoryNamed(e.heads[e.system], level, inFolder); ok {
				category = named
			}
		}
		return e.keep(request.Path, current, bareOf(document, level, placed, category)), nil
	}
	//	what a file holds, at a path no level but d1 names: not read, and
	//	said; the file itself is a work product on d1
	unplaced := func() (bool, error) {
		sayWarning("%s in %s: no level of the configuration but %s names its path, what it holds is not read",
			document.modulePath, walkedUnder, levelOfDocuments)
		return bare()
	}

	isYAML := strings.HasSuffix(request.Path, ".yaml") || strings.HasSuffix(request.Path, ".yml")
	switch {
	case !e.kind.wants(request.Path):
		return false, nil

	case isTestFile(request.Path):
		document.procedures = proceduresOf(document.modulePath, request.Content)
		if len(document.procedures) == 0 {
			return bare()
		}
		if !placed {
			return unplaced()
		}
		document.category = "Testprocedure"
		fmt.Printf("%s: %s %s, %d test procedures\n",
			name, current.name, document.modulePath, len(document.procedures))

	case strings.HasSuffix(request.Path, ".md"):
		//	what the object code report and the coverage report hold is
		//	written beside the source code, once the label is whole; each is
		//	an artifact of its own, at the level of its path
		if report, ok := objectReportOf(request.Content); ok {
			if !placed {
				return unplaced()
			}
			if current.report == nil {
				current.report = &objectReport{}
			}
			current.report.functions = append(current.report.functions, report.functions...)
			fmt.Printf("%s: %s %s, an object code report of %d functions\n",
				name, current.name, document.modulePath, len(report.functions))
			document.category = "Testreport"
			break
		}
		if measured, ok := coverageReportOf(request.Content); ok {
			if !placed {
				return unplaced()
			}
			if current.coverage == nil {
				current.coverage = map[string]coverage{}
			}
			maps.Copy(current.coverage, measured)
			fmt.Printf("%s: %s %s, a coverage report of %d functions\n",
				name, current.name, document.modulePath, len(measured))
			document.category = "Testreport"
			break
		}
		verdicts, isReport := verdictsOf(request.Content)
		if !isReport {
			return bare()
		}
		if !placed {
			return unplaced()
		}
		document.verdicts = verdicts
		document.category = "Testreport"
		fmt.Printf("%s: %s %s, a test report of %d results\n",
			name, current.name, document.modulePath, len(verdicts))

	case !isYAML:
		if !e.codeOf(document, request.Content, current.name, placed) {
			return bare()
		}
		if !placed {
			return unplaced()
		}

	default:
		var file File
		if err := yaml.Unmarshal(request.Content, &file); err != nil {
			//	a yaml that is no map - a list, say - holds nothing read here
			//	either; one that is broken is said, by extractyaml alone, and
			//	passed over
			if e.kind == YAML {
				sayWarning("%s is not read: %v", request.Path, err)
				return bare()
			}
			return false, nil
		}
		ownType = file.Type
		if file.Type == "" {
			//	a yaml of no type of ours - a workflow, say - is code; one of
			//	no code is a work product extractyaml keeps
			if e.kind == YAML && len(codesOf(document.modulePath, request.Content)) == 0 {
				return bare()
			}
			if e.kind != Code || !e.codeOf(document, request.Content, current.name, placed) {
				return false, nil
			}
			if !placed {
				return unplaced()
			}
			break
		}
		if e.kind != YAML {
			return false, nil
		}
		if !slices.Contains([]string{"requirements", "architecture", "hazards", "rules", "testcases"}, file.Type) {
			return bare()
		}
		if !placed {
			return unplaced()
		}
		var err error
		switch file.Type {
		case "requirements":
			err = e.requirementsOf(document, file.Requirements, file.Level, current.name)
		case "architecture":
			err = e.architectureOf(document, file, current.name)
		case "hazards":
			err = e.hazardsOf(document, file, current.name)
		case "rules":
			err = e.requirementsOf(document, file.Rules, file.Level, current.name)
		case "testcases":
			err = e.testcasesOf(document, file, current.name)
		default:
			return false, nil
		}
		if err != nil {
			e.refused = append(e.refused, current.name+" "+document.modulePath+": "+err.Error())
			return false, err
		}
	}

	//	what the file holds is read; its category is the one its level
	//	names for its path, where it names one
	if named, ok := categoryNamed(e.heads[e.system], level, inFolder); ok {
		document.category = named
	}
	document.holds = level
	document.level = level
	return e.keep(request.Path, current, document), nil
}

// bareOf is a file as a work product of no content, of the category given,
// on the level its path has, or on d1 where no other level names its path:
// what was read of it before it was found to hold nothing is left behind
//
// @implements SR_56@5.1.1
func bareOf(read *document, level string, placed bool, category string) *document {

	bare := &document{modulePath: read.modulePath, name: read.name, system: read.system, project: read.project,
		library: read.library, level: levelOfDocuments, category: category}
	if placed {
		bare.level = level
	}
	return bare
}

// keep keeps a file as a work product of the label it was walked under
func (e *extractor) keep(path string, current *label, document *document) bool {

	current.files = append(current.files, document)
	e.kept[path] = document
	return true
}

// codeOf keeps the code of a file, and says whether it has any; the line
// that says what it holds only for a file whose path has a level
func (e *extractor) codeOf(document *document, content []byte, baseline string, placed bool) bool {

	document.codes = codesOf(document.modulePath, content)
	if len(document.codes) == 0 {
		return false
	}
	document.category = "Sourcecode"
	if !placed {
		return true
	}
	fmt.Printf("%s: %s %s, %d pieces of code\n", name, baseline, document.modulePath, len(document.codes))
	return true
}

// requirementsOf reads the requirements of a requirements file
func (e *extractor) requirementsOf(document *document, list []Requirement, level, baseline string) error {

	document.category = "Requirement"
	document.sources = map[string][]string{}
	numbers := numbers{}
	for _, r := range list {
		id, err := e.numberOf(numbers, document.system, r.ObjectKey)
		if numberTaken(err, document.modulePath) {
			continue
		}
		if err != nil {
			return err
		}
		keys := keysOf(r.SourceIDs)
		var ids []string
		for _, id := range r.SourceIDs {
			ids = append(ids, strings.TrimSpace(id))
		}
		document.requirements = append(document.requirements, &storages.EdgedbRequirement{
			Organization:   e.organization,
			Project:        e.project,
			System:         e.system,
			ModuleID:       e.moduleIDOf(document),
			Release:        baseline,
			ObjectID:       id,
			ObjectKey:      r.ObjectKey,
			Version:        r.ObjectVersion,
			Level:          level,
			Function:       r.Function,
			Feature:        r.Feature,
			MFunction:      r.Function,
			MFeature:       r.Feature,
			Component:      r.Component,
			ObjectText:     r.ObjectText,
			ObjectTitle:    titleOf(r.ObjectTitle, r.ObjectText),
			Status:         labelled("Status", r.Status),
			MStatus:        r.Status,
			Priority:       labelled("Priority", r.Priority),
			MPriority:      r.Priority,
			Safety:         r.Safety,
			MSafety:        r.Safety,
			PlatformLaunch: r.PlatformLaunch,
			//	the mapped value is the own one, written as the generator
			//	writes it; where there is none, writeBaseline carries the
			//	parents' down - this one and the five beside it
			MPlatformLaunch: storages.MergedPlatformLaunch(r.PlatformLaunch, ""),
			SourceIDs:       strings.Join(keys, ","),

			VerificationMethod: strings.Join(r.VerificationMethod, ","),
			IsRoot:             len(keys) == 0,
		})
		document.sources[r.ObjectKey] = ids
	}
	fmt.Printf("%s: %s %s, level %s, %d requirements\n",
		name, baseline, document.modulePath, level, len(list))
	return nil
}

// architectureOf reads the requirements of an architecture file, and its
// rationale and decisions as requirements of its level beside them
//
//	Its elements - the subsystems, interfaces and models - are not read: a
//	requirement names them by its component and its interface, and no uplink
//	names them (formats.md, Software requirements).
//
// @implements SR_44@2.1.1
func (e *extractor) architectureOf(document *document, file File, baseline string) error {

	list := append(slices.Clone(file.Requirements), file.Decisions...)
	return e.requirementsOf(document, list, file.Level, baseline)
}

// hazardsOf reads the hazards of a hazards file, at its level, and the
// measures that control them, at the level below: h1 and h2
//
//	Hazard and measure share one identity in the schema, of which object_id
//	is part, and HAZ_1 and HAZC_1 stand in one file. So the hazards keep the
//	number their key ends in, and a measure is numbered by its key as a test
//	procedure is.
//
// @implements SR_42@1.1.1
func (e *extractor) hazardsOf(document *document, file File, baseline string) error {

	level := file.Level
	if level == "" {
		level = "h1"
	}
	measureLevel := strings.TrimSuffix(level, "1") + "2"
	document.category = "Hazard"
	document.causes, document.controls = map[string][]string{}, map[string][]string{}
	numbers := numbers{}
	for _, list := range []struct {
		level string
		items []Requirement
	}{{level, file.Hazards}, {measureLevel, file.Controls}} {
		for _, h := range list.items {
			id := objectID(h.ObjectKey)
			if list.level == level {
				var err error
				if id, err = numbers.of(h.ObjectKey); numberTaken(err, document.modulePath) {
					continue
				} else if err != nil {
					return err
				}
			}
			document.hazards = append(document.hazards, &storages.EdgedbHazard{
				Organization: e.organization,
				Project:      e.project,
				System:       e.system,
				ModuleID:     e.moduleIDOf(document),
				Release:      baseline,
				ModulePrefix: prefix(h.ObjectKey),
				ObjectID:     id,
				ObjectKey:    h.ObjectKey,
				Version:      h.ObjectVersion,
				ObjectText:   h.ObjectText,
				ObjectTitle:  titleOf(h.ObjectTitle, h.ObjectText),
				Category:     "Hazard",
				Level:        list.level,
				Function:     h.Function,
				Feature:      h.Feature,
				MFunction:    h.Function,
				MFeature:     h.Feature,
				Status:       labelled("Status", h.Status),
				MStatus:      h.Status,
				Priority:     labelled("Priority", h.Priority),
				MPriority:    h.Priority,
				Safety:       h.Safety,
				MSafety:      h.Safety,
			})
			if list.level != level {
				document.causes[h.ObjectKey] = trimmed(h.SourceIDs)
				document.controls[h.ObjectKey] = trimmed(h.Controls)
			}
		}
	}
	fmt.Printf("%s: %s %s, level %s, %d hazards and %d measures\n",
		name, baseline, document.modulePath, level, len(file.Hazards), len(file.Controls))
	return nil
}

// trimmed is ids without the spaces around them
func trimmed(ids []string) []string {

	var kept []string
	for _, id := range ids {
		kept = append(kept, strings.TrimSpace(id))
	}
	return kept
}

// labelled is a value as the requirement side writes it beside the bare one,
// "Status = approved" beside approved: the filters compare the bare one
// (MStatus, MPriority), the trace shows this one - as the generated data has
// both, see EdgedbTest.Priority
func labelled(label, value string) string {
	if value == "" {
		return ""
	}
	return label + " = " + value
}

// keysOf is the keys of ids, each without what follows its @: SR_01 of
// SR_01@1.1.3
func keysOf(ids []string) []string {

	var keys []string
	for _, id := range ids {
		keys = append(keys, strings.SplitN(strings.TrimSpace(id), "@", 2)[0])
	}
	return keys
}

// moduleIDOf is the module_id of a file: a hash over organization, project
// and path, the first 8 hex digits of its sha256 - the user's call of
// 2026-11-19. The path itself is the artifact's module_path.
//
//	The id is part of every object's identity, whose object_id is unique per
//	file only, so it cannot be left empty.
func (e *extractor) moduleIDOf(document *document) string {

	sum := sha256.Sum256([]byte(e.organization + "\x00" + document.project + "\x00" + document.modulePath))
	return hex.EncodeToString(sum[:])[:8]
}

// modulePathOf is the path of the file in the repository, without the label the
// connector puts in front: "/tag/T045/requirements/user-needs.yaml" is
// "requirements/user-needs.yaml" in the baseline T045.
func modulePathOf(connectorPath, baseline string) string {

	for _, kind := range []string{"/tag/", "/branch/"} {
		if rest, ok := strings.CutPrefix(connectorPath, kind+baseline+"/"); ok {
			return rest
		}
	}
	return connectorPath
}

// numbers are the object_ids one file has given, each with its key
type numbers map[int64]string

// of is the object_id of a requirement or a test case: the number its key
// ends in, 57 of SR_57, so that the ids sort as the keys count - the user's
// call of 2026-11-17
//
//	A key without one is refused rather than given a number of some other
//	kind: the id is unique per file, and no rule guessed here would keep it
//	so. A number another key of the file has already is a takenNumber, and
//	the key is left unread - see numberTaken.
func (n numbers) of(key string) (int64, error) {

	underscore := strings.LastIndex(key, "_")
	number, err := strconv.ParseUint(key[underscore+1:], 10, 63)
	if underscore < 0 || err != nil {
		return 0, fmt.Errorf("the key %q ends in no number, so it has no object_id", key)
	}
	if other, taken := n[int64(number)]; taken {
		return 0, takenNumber{first: other, second: key, number: int64(number)}
	}
	n[int64(number)] = key
	return int64(number), nil
}

// takenNumber is a key whose number another key of the same file has already
type takenNumber struct {
	first, second string
	number        int64
}

func (t takenNumber) Error() string {
	return fmt.Sprintf("the keys %s and %s have the same number %d", t.first, t.second, t.number)
}

// numberTaken says whether a key is left unread rather than its file refused: a
// number another key of the file has already. The warning names both keys
// and the file, and the run goes on with the rest of it - one key of an old
// tag, numbered before a number stood once in its document, kept a whole
// release from being read again until 2026-12-24.
//
// @implements SR_22@1.3.1
func numberTaken(err error, modulePath string) bool {

	var taken takenNumber
	if !errors.As(err, &taken) {
		return false
	}
	sayWarning("%s: %s, %s not read", modulePath, err, taken.second)
	return true
}

// numberOf is the object_id of a key the head of the system's repository
// names, see numbers.of; a key of a prefix it does not name is given none
//
//	That key is dropped before anything is written, keepTheRepositorysLevels:
//	the UN that T044 of specs-and-deploy-process still holds are not read, so
//	their numbers are no one's to refuse - the user's call of 2026-11-18.
func (e *extractor) numberOf(n numbers, system, key string) (int64, error) {

	if _, held := e.columnOfPrefix[system][prefix(key)]; !held {
		return 0, nil
	}
	return n.of(key)
}

// objectID is the name of a test procedure, a test result or a piece of
// code as the number the schema asks for
//
//	A hash of the name, as these have no number of their own; it stays from
//	one tag to the next wherever the thing moves in its file. 63 bits, as the
//	id is signed.
func objectID(key string) int64 {

	hash := fnv.New64a()
	_, _ = hash.Write([]byte(key)) // a hash never fails to write
	return int64(hash.Sum64() & (1<<63 - 1))
}

// prefix is what a key begins with, as the head names it: UN for UN_TRACE_05
func prefix(key string) string {

	if key == "" {
		return ""
	}
	return storages.ObjectKeyPrefix(strings.SplitN(key, "_", 2)[0])
}

// write puts the walk into the branch: project, subsystems and system where
// no earlier run wrote them, then per label its baseline and what its files
// hold, see writeBaseline
func (e *extractor) write(storage storages.Import) error {

	if err := e.ready(); err != nil {
		return err
	}
	project := e.projectNamed(e.rproject, "rproject")
	if err := findOrWrite(storage.FindProject, storage.WriteProject, project); err != nil {
		return fmt.Errorf("project %s: %w", e.rproject, err)
	}
	projects := map[string]*storages.EdgedbProject{e.rproject: project}
	for _, name := range e.lprojects {
		subsystem := e.projectNamed(name, "lproject")
		if err := findOrWrite(storage.FindProject, storage.WriteProject, subsystem); err != nil {
			return fmt.Errorf("project %s: %w", name, err)
		}
		if err := storage.InsertLinkProjectProject(*project, *subsystem); err != nil {
			return err
		}
		projects[name] = subsystem
	}
	systems := map[string]*storages.EdgedbSystem{}
	for _, systemName := range e.systems {
		//	the category is the system the name begins with, e.g. SVN of
		//	SVN/<host>/<path>; it was GITHUB for every one
		category, _, _ := strings.Cut(systemName, "/")
		system := &storages.EdgedbSystem{Name: systemName, Organization: e.organization, Category: category}
		if err := findOrWrite(storage.FindSystem, storage.WriteSystem, system); err != nil {
			return fmt.Errorf("system %s: %w", systemName, err)
		}
		if err := storage.InsertLinkSystemProject(*system, *projects[e.projectOf[systemName]]); err != nil {
			return err
		}
		systems[systemName] = system
	}

	var total counts
	var releases []string
	for i, current := range e.labels {

		//	kept already, and named so when its tag came
		if current.skipped {
			continue
		}
		release, library, err := e.baselinesOf(storage, i, projects)
		if err != nil {
			return err
		}
		if !slices.Contains(releases, release.Name) {
			releases = append(releases, release.Name)
		}
		libraries := map[string]*storages.EdgedbBaseline{}
		if library != nil {
			libraries[library.Project] = library
		}

		written, err := e.writeBaseline(storage, current, release, libraries, systems)
		if err != nil {
			return err
		}
		total.add(written)
		fmt.Printf("%s: %s, %d files, %s\n", name, labelOf(current), len(current.files), written)
	}

	fmt.Printf("%s: %d baselines, %s\n", name, len(e.labels), total)

	if err := e.writeHead(storage); err != nil {
		return err
	}
	return e.summarize(storage, releases)
}

// projectNamed is a project to write, with the rankings of the configuration
// one per line, lowest first - written where a run writes it: one an earlier
// run wrote keeps its own, as its head does.
//
// @implements SR_29@1.2.1
func (e *extractor) projectNamed(name, category string) *storages.EdgedbProject {
	ranks := e.rankings()
	return &storages.EdgedbProject{Name: name, Organization: e.organization, Category: category,
		Priorities: strings.Join(ranks.priorities, "\n"), Safeties: strings.Join(ranks.safeties, "\n")}
}

// labelOf is a label as the log says it: T046, or T046.1 into T046
func labelOf(current *label) string {

	if current.library != "" {
		return current.library + " into " + current.name
	}
	return current.name
}

// libraryTime is the end of a library: the day, as a release, and the time
// of its tag
const libraryTime = "2006-01-02T15:04:05"

// findOrWrite finds what an earlier run wrote, and writes it where none did
func findOrWrite[T any](find func(*T) (bool, error), write func(*T) error, object *T) error {

	found, err := find(object)
	if err != nil || found {
		return err
	}
	return write(object)
}

// baselinesOf is the release of the label at i, and its library where it is
// one: a release this run reads it writes, a release a library is delivered
// into it finds - written by the run of the rproject's repository, before
//
//	A release runs from the release before it to its own tag: the label
//	before in this run, or else the release before in the configuration,
//	where an earlier run wrote it. A library runs from the library before
//	it to its own tag, to the second: two libraries tagged on one day are
//	still one after the other, and the reporter counts the newest.
func (e *extractor) baselinesOf(storage storages.Import, i int, projects map[string]*storages.EdgedbProject) (
	release, library *storages.EdgedbBaseline, err error) {

	current := e.labels[i]
	release = &storages.EdgedbBaseline{
		Name:         current.name,
		Organization: e.organization,
		Project:      e.rproject,
		Category:     "release",
	}

	if current.library == "" {
		//	written by a program before this one, in the same run: it found
		//	the release kept by none when its tag came, as this one did
		found, err := storage.FindBaseline(release)
		if err != nil || found {
			return release, nil, err
		}
		start := current.date.Format("2006-01-02")
		if i > 0 && e.labels[i-1].library == "" {
			start = e.labels[i-1].date.Format("2006-01-02")
		} else if name, ok := e.config.ReleaseBefore(current.name); ok {
			before := &storages.EdgedbBaseline{Name: name, Organization: e.organization, Project: e.rproject,
				Category: "release"}
			found, err := storage.FindBaseline(before)
			if err != nil {
				return nil, nil, err
			}
			if found {
				start = before.EndAt
			}
		}
		release.StartAt, release.EndAt = start, current.date.Format("2006-01-02")
		if err := storage.WriteBaseline(release); err != nil {
			return nil, nil, fmt.Errorf("baseline %s: %w", current.name, err)
		}
		if err := storage.InsertLinkBaselineProject(*release, *projects[e.rproject]); err != nil {
			return nil, nil, err
		}
		return release, nil, nil
	}

	found, err := storage.FindBaseline(release)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, fmt.Errorf("%s of %s is delivered into release %s, which is not in the branch: "+
			"read the repository of %s at %s first", current.library, e.project, current.name, e.rproject, current.name)
	}
	//	written by a program before this one, in the same run, and delivered
	//	into this release
	library = &storages.EdgedbBaseline{Name: current.library, Organization: e.organization, Project: e.project,
		Category: "library"}
	found, err = storage.FindBaseline(library)
	if err != nil {
		return nil, nil, err
	}
	if found && slices.ContainsFunc(library.ChildOf, func(r *storages.EdgedbBaseline) bool { return r.Name == release.Name }) {
		return release, library, nil
	}
	start := release.StartAt
	if i > 0 && e.labels[i-1].library != "" {
		start = e.labels[i-1].date.Format(libraryTime)
	} else if name, _, ok := e.config.LibraryBefore(e.project, current.library); ok {
		before := &storages.EdgedbBaseline{Name: name, Organization: e.organization, Project: e.project,
			Category: "library"}
		found, err := storage.FindBaseline(before)
		if err != nil {
			return nil, nil, err
		}
		if found {
			start = before.EndAt
		}
	}
	library = &storages.EdgedbBaseline{
		Name:         current.library,
		Organization: e.organization,
		Project:      e.project,
		Category:     "library",
		StartAt:      start,
		EndAt:        current.date.Format(libraryTime),
	}
	if err := storage.WriteBaseline(library); err != nil {
		return nil, nil, fmt.Errorf("library %s of %s: %w", current.library, e.project, err)
	}
	if err := storage.InsertLinkBaselineProject(*library, *projects[e.project]); err != nil {
		return nil, nil, err
	}
	if err := storage.InsertLinkBaselineBaseline(*release, *library); err != nil {
		return nil, nil, err
	}
	return release, library, nil
}

// counts is what a baseline wrote, and what its files name that was not read
type counts struct {
	requirements, hazards, links, testcases, procedures, results, codes int
	// ids naming nothing read here: a REG, say, or a requirement of a tag
	// that does not hold it
	missing int
	// a test procedure whose ids name nothing read, a verdict whose
	// procedure was not read
	unplaced int
}

func (c *counts) add(o counts) {
	c.requirements += o.requirements
	c.hazards += o.hazards
	c.links += o.links
	c.testcases += o.testcases
	c.procedures += o.procedures
	c.results += o.results
	c.codes += o.codes
	c.missing += o.missing
	c.unplaced += o.unplaced
}

func (c counts) String() string {
	return fmt.Sprintf("%d requirements, %d hazards and measures, %d links, %d test cases, %d test procedures, "+
		"%d test results, %d pieces of code, %d ids naming nothing read, %d tests or verdicts with nothing to hang on",
		c.requirements, c.hazards, c.links, c.testcases, c.procedures, c.results, c.codes, c.missing, c.unplaced)
}

// keepTheRepositorysLevels drops what a label holds of levels the head of
// its repository does not name, and says how many it dropped of each: by
// prefix for a requirement or a test case, by level for code
//
//	The column of a requirement or a test case is the one whose prefix its
//	key has, in the head of the repository, and not the level the file
//	gives: that changed under the same name - T044 of
//	specs-and-deploy-process calls its UN r1, its SYS r2 and its TOOL tool,
//	T046 its TOOL r2. The user's call 2026-11-16.
//
//	An old tag holds what has moved elsewhere since: T044 of
//	specs-and-deploy-process the UN, SYS and ARC of the product and the
//	SRs of tools. What is not the repository's is said, not written - the
//	user's call 2026-11-16.
func (e *extractor) keepTheRepositorysLevels(current *label) (skipped map[string]int) {

	skipped = map[string]int{}
	for _, document := range current.files {
		reads, columnOf := e.reads[document.system], e.columnOfPrefix[document.system]
		var requirements []*storages.EdgedbRequirement
		for _, requirement := range document.requirements {
			if key, ok := columnOf[prefix(requirement.ObjectKey)]; ok {
				requirement.Level = key
				requirements = append(requirements, requirement)
				continue
			}
			skipped[prefix(requirement.ObjectKey)]++
			delete(document.sources, requirement.ObjectKey)
		}
		var testcases []*storages.EdgedbTest
		for _, tc := range document.testcases {
			if key, ok := columnOf[prefix(tc.ObjectKey)]; ok {
				tc.Level = key
				testcases = append(testcases, tc)
				continue
			}
			skipped[prefix(tc.ObjectKey)]++
			delete(document.targets, tc.ObjectKey)
		}
		document.requirements, document.testcases = requirements, testcases
		if len(document.codes) > 0 && !reads[document.holds] {
			skipped[document.holds] += len(document.codes)
			document.codes = nil
		}
	}
	return skipped
}

// writeBaseline writes the objects of one baseline in the order their links
// need them: requirements, test cases, test procedures, test results, code -
// each joined to what it names within the baseline - and then the artifacts,
// whose level the tests only have once they are placed. A program writes
// those of its kind, and finds in the storage what it joins them to and
// another program wrote: extractcode the requirements and the test cases,
// extractmd the test procedures and the source code.
//
// @implements SR_42@1.1.1
func (e *extractor) writeBaseline(storage storages.Import, current *label,
	baseline *storages.EdgedbBaseline, libraries map[string]*storages.EdgedbBaseline,
	systems map[string]*storages.EdgedbSystem) (written counts, err error) {

	for _, document := range current.files {
		if document.revision == "" {
			return written, fmt.Errorf("%s in %s came without its revision", document.modulePath, current.name)
		}
		//	the level as the head has it: r1 for rules
		for _, requirement := range document.requirements {
			requirement.Level = e.columnOf(requirement.Level)
			requirement.Library = document.library
		}
		for _, tc := range document.testcases {
			tc.Level = e.columnOf(tc.Level)
			tc.Library = document.library
		}
	}

	skipped := e.keepTheRepositorysLevels(current)
	for _, level := range slices.Sorted(maps.Keys(skipped)) {
		sayWarning("%s: %d of %s not read, the head of the repository has no such column",
			current.name, skipped[level], level)
	}

	//	the requirements, and the links between them
	requirements := map[string]*storages.EdgedbRequirement{}
	sources := map[string][]string{}
	for _, document := range current.files {
		for _, requirement := range document.requirements {
			requirements[requirement.ObjectKey] = requirement
		}
		for key, ids := range document.sources {
			sources[key] = append(sources[key], ids...)
		}
	}
	if err := e.carryMapped(storage, requirements, sources, current.name); err != nil {
		return written, err
	}
	for _, document := range current.files {
		for _, requirement := range document.requirements {
			requirement.Revision = document.revision
			if err := storage.WriteRequirement(requirement); err != nil {
				return written, fmt.Errorf("%s in %s: %w", requirement.ObjectKey, current.name, err)
			}
			written.requirements++
		}
		if len(document.requirements) > 0 {
			document.prefix = prefix(document.requirements[0].ObjectKey)
		}
	}
	for _, document := range current.files {
		for key, sources := range document.sources {
			for _, source := range sources {
				parent, ok, err := e.requirementOf(storage, requirements, source, current.name)
				if err != nil {
					return written, err
				}
				if !ok {
					written.missing++
					target, err := e.readAs(storage, requirements, source, current.name)
					if err != nil {
						return written, err
					}
					sayMissing(current.name, ofRequirement(key, requirements[key]), source, target)
					continue
				}
				if err := storage.InsertLinkRequirement(*parent, *requirements[key]); err != nil {
					sayWarning("link %s -> %s in %s: %v", source, key, current.name, err)
					continue
				}
				written.links++
			}
		}
	}

	//	the hazards and their measures: each measure joined to the hazards it
	//	controls and to the requirements it asks for - SYS of this run, or
	//	looked up in the release as an id of a requirement is
	for _, document := range current.files {
		if len(document.hazards) == 0 {
			continue
		}
		var kept []*storages.EdgedbHazard
		for _, hazard := range document.hazards {
			hazard.Level = e.columnOf(hazard.Level)
			if !e.reads[document.system][hazard.Level] {
				sayWarning("%s in %s: %s of level %s not read, the head of the repository has no such level",
					document.modulePath, current.name, hazard.ObjectKey, hazard.Level)
				continue
			}
			hazard.Library, hazard.Revision = document.library, document.revision
			kept = append(kept, hazard)
		}
		if err := storage.WriteHazardBatch(kept); err != nil {
			return written, fmt.Errorf("hazards of %s in %s: %w", document.modulePath, current.name, err)
		}
		written.hazards += len(kept)
		byKey := map[string]*storages.EdgedbHazard{}
		for _, hazard := range kept {
			byKey[hazard.ObjectKey] = hazard
		}
		for _, key := range slices.Sorted(maps.Keys(document.causes)) {
			measure, ok := byKey[key]
			if !ok {
				continue
			}
			for _, id := range document.causes[key] {
				hazard, ok := byKey[strings.SplitN(id, "@", 2)[0]]
				if !ok {
					written.missing++
					sayMissing(current.name, ofObject(measure.ObjectKey, measure.Version, measure.MStatus), id, notRead)
					continue
				}
				if err := storage.InsertLinkHazardHazard(*hazard, *measure); err != nil {
					return written, err
				}
				written.links++
			}
			for _, id := range document.controls[key] {
				requirement, ok, err := e.requirementOf(storage, requirements, id, current.name)
				if err != nil {
					return written, err
				}
				if !ok {
					written.missing++
					target, err := e.readAs(storage, requirements, id, current.name)
					if err != nil {
						return written, err
					}
					sayMissing(current.name, ofObject(measure.ObjectKey, measure.Version, measure.MStatus), id, target)
					continue
				}
				if err := storage.InsertLinkHazardRequirement(*measure, *requirement); err != nil {
					return written, err
				}
				written.links++
			}
		}
		if len(kept) > 0 {
			document.prefix = prefix(kept[0].ObjectKey)
		}
	}

	//	the test cases, each joined to the requirements it verifies
	//
	//	A test case has no function, feature, priority or safety of its own:
	//	it takes those of the first requirement it verifies, as the
	//	generated data does (EdgedbTest, "the three it inherits").
	testcases := map[string]*storages.EdgedbTest{}
	for _, document := range current.files {
		for _, tc := range document.testcases {
			targets := document.targets[tc.ObjectKey]
			var verified []*storages.EdgedbRequirement
			for _, key := range targets {
				if requirement, ok := requirements[key]; ok {
					verified = append(verified, requirement)
				}
			}
			inheritFromRequirements(tc, verified, e.rankings())
			tc.Revision = document.revision
			if err := storage.WriteTestcase(tc); err != nil {
				return written, fmt.Errorf("%s in %s: %w", tc.ObjectKey, current.name, err)
			}
			testcases[tc.ObjectKey] = tc
			written.testcases++
			for _, key := range targets {
				requirement, ok := requirements[key]
				if !ok {
					written.missing++
					sayMissing(current.name, ofObject(tc.ObjectKey, tc.Version, tc.MStatus), key, notRead)
					continue
				}
				if err := storage.InsertLinkRequirementTestcase(*requirement, *tc); err != nil {
					return written, err
				}
			}
		}
		if len(document.testcases) > 0 {
			document.prefix = prefix(document.testcases[0].ObjectKey)
		}
	}

	//	the test procedures: the cases they carry out, or the requirements
	//	they verify where they carry out none - the first and the second way
	//	of testing. The level is the one of what they hang on, with tp for
	//	tc, or tp after the requirement's: SWE.6 TP, r5tp, both ways.
	//
	//	By name, as a verdict names them; a name may be the name of two, one
	//	in each package, and their key is their file and name
	procedures := map[string][]carried{}
	taken := map[string]bool{}
	testsBefore, err := e.testsBefore(storage, current)
	if err != nil {
		return written, err
	}
	if e.kind == Code && holdsAny(current, func(d *document) int { return len(d.procedures) + len(d.codes) }) {
		if requirements, err = writtenOf[storages.EdgedbRequirement](e, storage, current, "requirements",
			func(r *storages.EdgedbRequirement) string { return r.ObjectKey }); err != nil {
			return written, err
		}
		if testcases, err = writtenOf[storages.EdgedbTest](e, storage, current, "testcases",
			func(t *storages.EdgedbTest) string { return t.ObjectKey }); err != nil {
			return written, err
		}
	}
	for _, document := range current.files {
		for _, p := range document.procedures {
			var cases []*storages.EdgedbTest
			for _, key := range p.implements {
				if tc, ok := testcases[key]; ok {
					cases = append(cases, tc)
				} else {
					written.missing++
					sayMissing(current.name, document.modulePath+"@"+p.name, key, notRead)
				}
			}
			var verified []*storages.EdgedbRequirement
			for _, key := range p.verifies {
				if requirement, ok := requirements[key]; ok {
					verified = append(verified, requirement)
				} else {
					written.missing++
					sayMissing(current.name, document.modulePath+"@"+p.name, key, notRead)
				}
			}

			tp := &storages.EdgedbTest{
				Organization: e.organization,
				Project:      document.project,
				Library:      document.library,
				System:       document.system,
				ModuleID:     e.moduleIDOf(document),
				Revision:     document.revision,
				Release:      current.name,
				ObjectID:     objectID(document.modulePath + "#" + p.name),
				//	folder/file@TestID, as a piece of code is named - the
				//	user's call of 2026-11-19; the verdict still finds it by
				//	its name alone (procedures)
				ObjectKey:  document.modulePath + "@" + p.name,
				ObjectText: bodyOf(p.text),
				//	a test procedure is code, and its file holds no title
				ObjectTitle: titleOf("", bodyOf(p.text)),
				TargetIDs:   strings.Join(append(append([]string{}, p.implements...), p.verifies...), ","),
				//	the test is code, and its state is its change against
				//	the label before, as the code's is - the user's call of
				//	2026-11-16. Approved from 2026-11-13 until then, by the
				//	rule that code reaches main only through a reviewed pull
				//	request (harness.md).
				Digest: digestOf(p.text),
			}
			tp.MStatus = changeOf(testsBefore, tp.ObjectKey, tp.Digest)
			tp.Status = labelled("Status", tp.MStatus)
			switch {
			case len(cases) > 0:
				tp.Level = strings.TrimSuffix(cases[0].Level, "tc") + "tp"
				inheritFromTests(tp, cases, e.rankings())
			case len(verified) > 0:
				tp.Level = verified[0].Level + "tp"
				inheritFromRequirements(tp, verified, e.rankings())
			default:
				written.unplaced++
				continue
			}
			if !e.reads[document.system][tp.Level] {
				sayWarning("%s in %s: test procedure %s of level %s not read, the head of the repository "+
					"has no such level", document.modulePath, current.name, p.name, tp.Level)
				continue
			}
			if taken[tp.ObjectKey] {
				//	two tests of one name in one file, as Vitest allows: the
				//	key could not tell the second from the first
				sayWarning("%s in %s: a second test procedure %s, %s - not read",
					document.modulePath, current.name, p.name, tp.Level)
				written.unplaced++
				continue
			}
			if err := storage.WriteTestcase(tp); err != nil {
				return written, fmt.Errorf("%s in %s: %w", tp.ObjectKey, current.name, err)
			}
			taken[tp.ObjectKey] = true
			procedures[p.name] = append(procedures[p.name], carried{tp, p.implements, p.verifies})
			written.procedures++
			for _, tc := range cases {
				if err := storage.InsertLinkTestprocedureTestcase(*tp, *tc); err != nil {
					return written, err
				}
			}
			for _, requirement := range verified {
				if err := storage.InsertLinkRequirementTestcase(*requirement, *tp); err != nil {
					return written, err
				}
			}
		}
	}

	//	the test results, one of each procedure that ran: a procedure that
	//	carries two cases is one row of the report per case and one run
	if e.kind == Markdown && holdsAny(current, func(d *document) int { return len(d.verdicts) }) {
		if procedures, err = e.proceduresWritten(storage, current); err != nil {
			return written, err
		}
	}
	for _, document := range current.files {
		done := map[string]bool{}
		for _, v := range document.verdicts {
			tp := procedureOf(procedures, v)
			if tp == nil {
				if len(procedures[v.procedure]) > 1 {
					fmt.Printf("%s: %s in %s: a verdict of %s names none of its %d test procedures by its "+
						"test case or requirement - not read\n",
						name, document.modulePath, current.name, v.procedure, len(procedures[v.procedure]))
				}
				written.unplaced++
				continue
			}
			if done[tp.ObjectKey] {
				continue
			}
			done[tp.ObjectKey] = true
			//	its object_id by the procedure's key: two of one name are
			//	two results of one report, and the id is unique per file
			tr := &storages.EdgedbTestresult{
				Organization: e.organization,
				Project:      document.project,
				Library:      document.library,
				System:       document.system,
				ModuleID:     e.moduleIDOf(document),
				Revision:     document.revision,
				Release:      current.name,
				ObjectID:     objectID(document.modulePath + "#" + tp.ObjectKey),
				ObjectKey:    v.procedure,
				ObjectText:   v.procedure,
				ObjectTitle:  titleOf("", v.procedure),
				Level:        strings.TrimSuffix(tp.Level, "tp") + "tr",
				Status:       labelled("Status", v.verdict),
				MStatus:      v.verdict,
				//	the mapped values of its test procedure only: a result has
				//	none of its own
				MFeature:  tp.MFeature,
				MFunction: tp.MFunction,
				MPriority: tp.MPriority,
				MSafety:   tp.MSafety,
			}
			if err := storage.WriteTestresult(tr); err != nil {
				return written, fmt.Errorf("result of %s in %s: %w", v.procedure, current.name, err)
			}
			if err := storage.InsertLinkTestcaseTestresult(*tp, *tr); err != nil {
				return written, err
			}
			written.results++
		}
	}

	//	the code, each joined to the requirements it implements
	//
	//	Its status is its change against the label before, as generated code
	//	carries it: new where that label has no piece of the name, changed
	//	where its text differs, unchanged else - the user's call 2026-11-14.
	//	What it carries it takes from the first requirement it implements, as
	//	a test does.
	//
	//	Its component is that of the first requirement it implements, the
	//	field component of an SR, and its unit is its file (formats.md,
	//	Breakdown): units gathers them per subsystem, for the design tree
	//	written below.
	before, err := e.codeBefore(storage, current)
	if err != nil {
		return written, err
	}
	//
	//	A requirement's unit is derived, the files its code stands in
	//	(formats.md, Breakdown): every one of them, so a requirement counts
	//	under each unit that realizes it - the user's call 2026-11-14. Known
	//	once its code is linked, so it is set on the requirement written
	//	already.
	units := map[string]*designOfSubsystem{}
	filesOf := map[*storages.EdgedbRequirement][]string{}
	//	the source code of the label, which the reports give their coverage
	//	and their object code once it is written
	var measured []*storages.EdgedbCode
	for _, document := range current.files {
		var pieces []*storages.EdgedbCode
		var implemented [][]*storages.EdgedbRequirement
		for _, c := range document.codes {
			piece := &storages.EdgedbCode{
				Organization: e.organization,
				Project:      document.project,
				Library:      document.library,
				System:       document.system,
				ModuleID:     e.moduleIDOf(document),
				Revision:     document.revision,
				Release:      current.name,
				ObjectID:     objectID(c.name),
				ObjectKey:    c.name,
				ObjectText:   bodyOf(c.text),
				ObjectTitle:  titleOf(c.title, nameOfCode(c.name)),
				Digest:       digestOf(c.text),
				Level:        "sc1",
			}
			//	the change only, and no status: neither the code nor git nor
			//	GitHub keeps a state of a function, so there is no original
			//	to write - see attributes.md, the original as a source writes
			//	it, or empty
			piece.MStatus = changeOf(before, c.name, piece.Digest)
			var these []*storages.EdgedbRequirement
			for _, key := range c.implements {
				requirement, ok := requirements[key]
				if !ok {
					written.missing++
					sayMissing(current.name, c.name, key, notRead)
					continue
				}
				if len(these) == 0 {
					piece.Component = requirement.Component
				}
				these = append(these, requirement)
			}
			//	the mapped values only: code has no feature, function,
			//	priority or safety of its own, so the originals stay empty
			m := mapped{ranks: e.rankings()}
			for _, requirement := range these {
				m.add(requirement.MFunction, requirement.MFeature, requirement.MPriority, requirement.MSafety)
			}
			piece.MFunction, piece.MFeature, piece.MPriority, piece.MSafety = m.function, m.feature, m.priority, m.safety
			pieces = append(pieces, piece)
			implemented = append(implemented, these)
			if piece.Component != "" {
				unitsAdded(units, document.project, piece.Component, these[0].Level, document.modulePath)
			}
		}
		if len(pieces) == 0 {
			continue
		}
		//	a function that implements nothing stands under the component of
		//	its file: the one most of the file's other functions name, as the
		//	design tree places the file - so a filter on the component finds
		//	it with the rest of the file, the user's call of 2026-11-18. A file
		//	none of whose functions implements anything has no component.
		counts := map[string]int{}
		for _, piece := range pieces {
			if piece.Component != "" {
				counts[piece.Component]++
			}
		}
		if len(counts) > 0 {
			component, _ := componentOfUnit(counts)
			for i, piece := range pieces {
				if len(implemented[i]) == 0 && piece.Component == "" {
					piece.Component = component
				}
			}
		}
		if err := storage.WriteCodeBatch(pieces); err != nil {
			return written, fmt.Errorf("code of %s in %s: %w", document.modulePath, current.name, err)
		}
		measured = append(measured, pieces...)
		for i, piece := range pieces {
			for _, requirement := range implemented[i] {
				if err := storage.InsertLinkRequirementCode(*requirement, *piece); err != nil {
					return written, err
				}
				if !slices.Contains(filesOf[requirement], document.modulePath) {
					filesOf[requirement] = append(filesOf[requirement], document.modulePath)
				}
			}
		}
		written.codes += len(pieces)
	}
	if err := writeUnits(storage, filesOf); err != nil {
		return written, err
	}

	//	the coverage and the object code the reports give, on the source
	//	code of the label: written by extractcode before, and found
	if e.kind == Markdown && (current.report != nil || len(current.coverage) > 0) {
		if measured, err = e.sourceCodeWritten(storage, current); err != nil {
			return written, err
		}
	}
	if err := writeCoverage(storage, measured, current.coverage); err != nil {
		return written, err
	}
	if current.report != nil {
		objects, of := e.objectCodeOf(*current.report, measured, e.reads[e.system], before)
		if len(objects) > 0 {
			if err := storage.WriteCodeBatch(objects); err != nil {
				return written, fmt.Errorf("object code in %s: %w", current.name, err)
			}
			if err := linkObjectCode(storage, objects, of, measured); err != nil {
				return written, err
			}
			written.codes += len(objects)
		}
	}
	if err := writeDesignTree(storage, e.organization, current.name, units); err != nil {
		return written, err
	}

	//	the artifacts, one per file
	for _, document := range current.files {
		artifact := &storages.EdgedbArtifact{
			Name:         document.name,
			Organization: e.organization,
			Project:      document.project,
			System:       document.system,
			ModuleID:     e.moduleIDOf(document),
			ModulePath:   document.modulePath,
			Revision:     document.revision,
			Baseline:     baselineOf(current.name, document.library),
			Category:     document.category,
			Level:        document.level,
			ModulePrefix: document.prefix,
		}
		if err := storage.WriteArtifact(artifact); err != nil {
			return written, fmt.Errorf("artifact %s in %s: %w", document.modulePath, current.name, err)
		}
		into := baseline
		if document.library != "" {
			into = libraries[document.project]
		}
		if err := storage.InsertLinkArtifactBaseline(*artifact, *into); err != nil {
			return written, err
		}
		if err := storage.InsertLinkArtifactSystem(*artifact, *systems[document.system]); err != nil {
			return written, err
		}
	}

	return written, nil
}

// requirementOf is the requirement an id names: one this run read, by its
// key, or else one an earlier run wrote into the same release - of the key
// of the id and the first place of its version, at the level whose prefix
// the key begins with, in the rproject or a subsystem of it
//
//	TOOL_03@3.3.4, which an SR of tools names, is the tool requirement the
//	run of specs-and-deploy-process wrote into T046: the run of tools reads
//	it there, the user's call of 2026-11-15. It is 3.3.5 there, and the link
//	needs only the first place - the user's call too: 77 of the 117 ids of
//	the SR of tools T046.0 name an older version of the same first place.
//	An id without a version, or whose prefix the head has no column for,
//	names nothing outside this run.
func (e *extractor) requirementOf(storage storages.Import, read map[string]*storages.EdgedbRequirement,
	id, release string) (*storages.EdgedbRequirement, bool, error) {

	key, version, _ := strings.Cut(id, "@")
	if requirement, ok := read[key]; ok {
		return requirement, true, nil
	}
	level, ok := e.config.LevelOfPrefix(prefix(key))
	if version == "" || !ok {
		return nil, false, nil
	}
	at := release + "|" + id
	if requirement, asked := e.found[at]; asked {
		return requirement, requirement != nil, nil
	}
	all, err := storage.FindRequirements(e.organization, append([]string{e.rproject}, e.lprojects...),
		release, key, level)
	if err != nil {
		return nil, false, err
	}
	requirement, err := ofFirstPlace(all, id, version)
	if err != nil {
		return nil, false, err
	}
	e.found[at] = requirement
	return requirement, requirement != nil, nil
}

// carryMapped gives each requirement, for each of platform_launch, feature,
// function, priority and safety it has no value of its own for, the value of
// its parents: the union of their platforms and launches, features and
// functions, the higher of their priorities and safety classes
// (attributes.md, the mapped value: "where the original is empty, it is the
// mapped value of the parent"). A parent of this run is carried first, one
// of an earlier run is looked up as its link is.
//
//	It carried platform_launch alone until 2026-12-03, when the user asked
//	that every object with one of these has the mapped one beside it, taken
//	from the parents where it has none of its own. Without it the release
//	has no platforms - summarizeBaselines reads them off the mapped value of
//	its roots - and the software requirements of a subsystem, which set none
//	of the five, would pass no filter on them.
//
//	The status is not carried: every requirement has one of its own.
func (e *extractor) carryMapped(storage storages.Import,
	requirements map[string]*storages.EdgedbRequirement, sources map[string][]string, release string) error {

	ranks := e.rankings()
	done := map[string]bool{}
	var carry func(key string) error
	carry = func(key string) error {
		if done[key] {
			return nil
		}
		done[key] = true
		requirement := requirements[key]
		//	which of the five it takes from its parents: those it has no
		//	value of its own for
		launch, feature, function := requirement.MPlatformLaunch == "", requirement.MFeature == "", requirement.MFunction == ""
		priority, safety := requirement.MPriority == "", requirement.MSafety == ""
		if !launch && !feature && !function && !priority && !safety {
			return nil
		}
		for _, id := range sources[key] {
			if parentKey, _, _ := strings.Cut(id, "@"); requirements[parentKey] != nil {
				if err := carry(parentKey); err != nil {
					return err
				}
			}
			parent, ok, err := e.requirementOf(storage, requirements, id, release)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			if launch {
				requirement.MPlatformLaunch = storages.MergedPlatformLaunch(
					requirement.MPlatformLaunch, parent.MPlatformLaunch)
			}
			if feature {
				for _, entry := range storages.ListOf(parent.MFeature) {
					requirement.MFeature = storages.AddedToList(requirement.MFeature, entry)
				}
			}
			if function {
				for _, entry := range storages.ListOf(parent.MFunction) {
					requirement.MFunction = storages.AddedToList(requirement.MFunction, entry)
				}
			}
			//	the higher in the order of the configuration - see rankings
			if priority {
				requirement.MPriority = storages.HigherIn(requirement.MPriority, parent.MPriority, ranks.priorities)
			}
			if safety {
				requirement.MSafety = storages.HigherIn(requirement.MSafety, parent.MSafety, ranks.safeties)
			}
		}
		return nil
	}
	for _, key := range slices.Sorted(maps.Keys(requirements)) {
		if err := carry(key); err != nil {
			return err
		}
	}
	return nil
}

// ofFirstPlace is the one of requirements whose version has the first place
// of version: 3.3.5 for 3.3.4, none for 4.0.0; two are an error
func ofFirstPlace(requirements []storages.EdgedbRequirement, id, version string) (*storages.EdgedbRequirement, error) {

	first := func(v string) string { return strings.SplitN(v, ".", 2)[0] }
	var match *storages.EdgedbRequirement
	for i := range requirements {
		if first(requirements[i].Version) != first(version) {
			continue
		}
		if match != nil {
			return nil, fmt.Errorf("%s names %s@%s and %s@%s", id,
				match.ObjectKey, match.Version, requirements[i].ObjectKey, requirements[i].Version)
		}
		match = &requirements[i]
	}
	return match, nil
}

// testsBefore is the digest of each test procedure of the label before this
// one, as codeBefore is of the code
func (e *extractor) testsBefore(storage storages.Import, current *label) (map[string]string, error) {

	if current.library != "" {
		library, release, ok := e.config.LibraryBefore(e.project, current.library)
		if !ok {
			return map[string]string{}, nil
		}
		return storage.TestDigests(e.organization, e.project, release, library)
	}
	release, ok := e.config.ReleaseBefore(current.name)
	if !ok {
		return map[string]string{}, nil
	}
	return storage.TestDigests(e.organization, e.project, release, "")
}

// codeBefore is the digest of each piece of code of the label before this
// one, by its name: of the library before, for a library, of the release
// before, for a release - as the configuration orders them, and as an
// earlier run, or this one, wrote it. None where there is no label before.
func (e *extractor) codeBefore(storage storages.Import, current *label) (map[string]string, error) {

	if current.library != "" {
		library, release, ok := e.config.LibraryBefore(e.project, current.library)
		if !ok {
			return map[string]string{}, nil
		}
		return storage.CodeDigests(e.organization, e.project, release, library)
	}
	release, ok := e.config.ReleaseBefore(current.name)
	if !ok {
		return map[string]string{}, nil
	}
	return storage.CodeDigests(e.organization, e.project, release, "")
}

// bodyOf is the object_text of a test procedure or a piece of code: the
// function, from its declaration to the brace that closes it - the user's
// call of 2026-11-18; its name alone stood there until then
//
//	The text read for its change runs on to the next declaration or
//	annotation, so it holds the comment above the next function too: the
//	function ends at the first line that is a closing brace alone, as gofmt
//	and the shell write it. Code that is the file, a yaml say, has no such
//	line and is the file.
func bodyOf(text string) string {

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if i > 0 && strings.TrimRight(line, " \t") == "}" {
			return strings.Join(lines[:i+1], "\n")
		}
	}
	return strings.TrimRight(text, " \t\n")
}

// changeOf is the change of a piece of code against the label before: new
// where that has none of the name, changed where its digest differs
func changeOf(before map[string]string, name, digest string) string {

	was, known := before[name]
	switch {
	case !known:
		return storages.ChangeNew
	case was != digest:
		return storages.ChangeChanged
	}
	return storages.ChangeUnchanged
}

// digestOf is the hash of the text of a piece of code, which the branch keeps
// for the change in the label after it
func digestOf(text string) string {

	hash := fnv.New64a()
	_, _ = hash.Write([]byte(text)) // a hash never fails to write
	return fmt.Sprintf("%016x", hash.Sum64())
}

// baselineOf is the baseline a file of a release stands in: its library, where
// it is the work of a subsystem, and else the release.
func baselineOf(release, library string) string {

	if library != "" {
		return library
	}
	return release
}

// mapped is what an object takes from its parents: the union of their
// functions and features, the higher of their priorities and safety classes
// - as carryMapped gives it a requirement.
//
//	A test, a test procedure and a piece of code took the values of their
//	first parent alone until 2026-12-09; the user's call: every parent, and
//	the parents are the immediate ones - each has its values from above
//	already.
type mapped struct {
	function, feature, priority, safety string

	ranks rankings
}

// rankings is the order of the priorities and of the safety classes of the
// project, each lowest first: the configuration's, the defaults where it
// names none.
type rankings struct{ priorities, safeties []string }

// rankings is the extractor's - see Configuration.Priorities.
//
// @implements SR_29@1.2.1
func (e *extractor) rankings() rankings {
	return rankingsOf(e.config)
}

// rankingsOf is the rankings a configuration gives, the defaults where it
// names none or there is none.
//
// @implements SR_29@1.2.1
func rankingsOf(config *configuration.Configuration) rankings {
	r := rankings{priorities: storages.DefaultPriorities, safeties: storages.DefaultSafeties}
	if config != nil && len(config.Priorities) > 0 {
		r.priorities = config.Priorities
	}
	if config != nil && len(config.Safety) > 0 {
		r.safeties = config.Safety
	}
	return r
}

// add takes one parent's values in: the union of the functions and the
// features, the higher priority and safety class in the order of the
// rankings. A value the ranking does not name stands below every one it
// does, and is kept where it stands alone.
//
// @implements SR_26@2.1.1, SR_27@2.1.1
func (m *mapped) add(function, feature, priority, safety string) {

	for _, entry := range storages.ListOf(function) {
		m.function = storages.AddedToList(m.function, entry)
	}
	for _, entry := range storages.ListOf(feature) {
		m.feature = storages.AddedToList(m.feature, entry)
	}
	m.priority = storages.HigherIn(m.priority, priority, m.ranks.priorities)
	m.safety = storages.HigherIn(m.safety, safety, m.ranks.safeties)
}

// inheritFromRequirements gives a test the function, feature, priority and
// safety of the requirements it verifies - as mapped values: a test has none
// of its own, so the originals stay empty
//
// @implements SR_26@2.1.1, SR_27@2.1.1
func inheritFromRequirements(test *storages.EdgedbTest, requirements []*storages.EdgedbRequirement, ranks rankings) {
	m := mapped{ranks: ranks}
	for _, r := range requirements {
		m.add(r.MFunction, r.MFeature, r.MPriority, r.MSafety)
	}
	test.MFunction, test.MFeature, test.MPriority, test.MSafety = m.function, m.feature, m.priority, m.safety
}

// inheritFromTests gives a test procedure what the test cases it carries out
// took from their requirements
//
// @implements SR_26@2.1.1, SR_27@2.1.1
func inheritFromTests(test *storages.EdgedbTest, from []*storages.EdgedbTest, ranks rankings) {
	m := mapped{ranks: ranks}
	for _, t := range from {
		m.add(t.MFunction, t.MFeature, t.MPriority, t.MSafety)
	}
	test.MFunction, test.MFeature, test.MPriority, test.MSafety = m.function, m.feature, m.priority, m.safety
}

// columnOf is the column a level of the data is written at: the one the
// configuration shows it in, rules in r1, else itself
func (e *extractor) columnOf(level string) string {

	return e.config.ColumnOf(level)
}

// writeHead writes the head of the configuration for the rproject and each
// subsystem, where no earlier run wrote it
//
//	The configuration's, in its order, with its names, prefixes and views:
//	the operator says what the project calls the work product of a level and
//	which views it stands in, the repositories do not. A level of the data
//	that no column has is said - its cells would be read by nothing.
//
// @implements SR_41@1.1.1
func (e *extractor) writeHead(storage storages.Import) error {

	columns, err := columnsOfHead(e.config.Head)
	if err != nil {
		return err
	}
	shown := map[string]bool{}
	for _, column := range columns {
		shown[column.Key] = true
	}
	for _, current := range e.labels {
		for _, document := range current.files {
			if document.level != "" && !shown[document.level] {
				fmt.Printf("%s: level %s of %s has no column in the head\n", name, document.level, document.modulePath)
			}
		}
	}

	for _, project := range append([]string{e.rproject}, e.lprojects...) {
		head, err := storage.ReadHeader(e.organization, project)
		if err != nil {
			return fmt.Errorf("head of %s: %w", project, err)
		}
		if len(head) > 0 {
			continue // an earlier run of the project wrote it
		}
		own := slices.Clone(columns)
		if err := storage.WriteHeader(e.organization, project, own); err != nil {
			return fmt.Errorf("head of %s: %w", project, err)
		}
		fmt.Printf("%s: head of %s, %d columns\n", name, project, len(own))
	}
	return nil
}

// columnsOfHead is the head of the configuration as the storage keeps it:
// each column with its name, prefix and verification, and its views where
// the configuration names them - the key's otherwise, see ColumnsOfHeader.
//
// @implements SR_41@1.1.1
func columnsOfHead(head []configuration.Column) ([]storages.EdgedbHeader, error) {

	var named []storages.NamedColumn
	for _, column := range head {
		named = append(named, storages.NamedColumn{Key: column.Key, Name: column.Name})
	}
	columns, err := storages.ColumnsOfHeader(named)
	if err != nil {
		return nil, err
	}
	for i, column := range head {
		//	every prefix of the column, as the configuration writes a list:
		//	ARC,ARCR,ARCD
		columns[i].Prefix = column.Prefix.String()
		columns[i].VerificationMethod = column.Verified()
		if column.Views != "" {
			columns[i].Views = column.Views
		}
	}
	return columns, nil
}
