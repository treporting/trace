//go:build unit

package extract

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// printed is what f prints, the way a run names what it skips.
func printed(t *testing.T, f func()) string {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = stdout }()
	f()
	_ = writer.Close()
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// the configuration of the runs with a second release, and a second library
// of tools in the first
func withTwoOfEach(file string) string {
	return strings.Replace(withTests, `releases:
  T046:
    tools: [T046.0]
`, `releases:
  T046:
    tools: [T046.0, T046.1]
  T047:
`, 1) + "storage: sqlite:" + file + "\n"
}

// the run of the rproject at a tag, with one rule, and that of tools at a
// library, with one requirement
func processAt(tag string) run {
	return run{project: "process & tools", repository: "specs-and-deploy-process",
		system: "GITHUB/treporting/specs-and-deploy-process",
		requests: slices.Concat([]process.Request{{Op: "tag", Path: tag, StoredAt: at}},
			file("/tag/"+tag+"/rules/process.yaml", `type: rules
level: rules
rules:
- object_key: PROC_1
  object_version: '1.1.1'
  object_text: a rule
  status: approved
`))}
}

func toolsAt(libraries ...string) run {
	each := run{project: "tools", repository: "tools", system: "GITHUB/treporting/tools"}
	for _, library := range libraries {
		each.requests = slices.Concat(each.requests,
			[]process.Request{{Op: "tag", Release: "T046", Path: library, StoredAt: at}},
			file("/tag/"+library+"/requirements/software-requirements.yaml", `type: requirements
level: r5
requirements:
- object_key: SR_1
  object_version: '1.1.1'
  object_text: check
  source_ids: [PROC_1@1.1.1]
  status: approved
`))
	}
	return each
}

// requirementsIn are the requirements a sqlite file holds, each as
// project/release/library/key.
func requirementsIn(t *testing.T, file string) []string {
	t.Helper()

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	var all []storages.EdgedbRequirement
	if err := store.Find("requirements", storages.Narrowing{Organization: "treporting"}, &all); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, r := range all {
		keys = append(keys, r.Project+"/"+r.Release+"/"+r.Library+"/"+r.ObjectKey)
	}
	slices.Sort(keys)
	return keys
}

// Two libraries of one lproject delivered into one release, the first kept
// in the storage already: the first is not read and is named as skipped with
// its lproject and its release, the second is read and named as skipped
// nowhere.
//
// @implements TC_75@1.1.1
func Test_KeptAlready_ALibraryIsNotReadAgain(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	config := withTwoOfEach(file)
	extractRunsInto(t, []run{processAt("T046"), toolsAt("T046.0")}, config, "", "", false)

	out := printed(t, func() {
		extractRunsInto(t, []run{toolsAt("T046.0", "T046.1")}, config, "", "", false)
	})
	if !strings.Contains(out, "library T046.0 of tools, delivered into release T046, is kept already, not read again") {
		t.Errorf("T046.0 is not named as skipped:\n%s", out)
	}
	if strings.Contains(out, "T046.1 of tools, delivered") {
		t.Errorf("T046.1 is named as skipped:\n%s", out)
	}
	want := []string{"process & tools/T046//PROC_1", "tools/T046/T046.0/SR_1", "tools/T046/T046.1/SR_1"}
	if got := requirementsIn(t, file); !slices.Equal(got, want) {
		t.Errorf("the file holds %v, want %v", got, want)
	}
}

// The files of a library kept already are not wanted, so their content is
// not fetched.
//
// @implements TC_75@1.1.1
func Test_KeptAlready_NoFileOfItIsWanted(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	config := withTwoOfEach(file)
	extractRunsInto(t, []run{processAt("T046"), toolsAt("T046.0")}, config, "", "", false)

	e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{}}
	defer func() {
		if e.done != nil {
			e.done()
		}
	}()
	for _, request := range []process.Request{
		{Op: "hello", Project: "tools", System: "GITHUB/treporting/tools", Repository: "tools", Configuration: []byte(config)},
		{Op: "tag", Release: "T046", Path: "T046.0", StoredAt: at},
	} {
		if answer := e.handle(request); answer.Error != "" {
			t.Fatal(answer.Error)
		}
	}
	path := "/tag/T046.0/requirements/software-requirements.yaml"
	if e.handle(process.Request{Op: "check", Path: path}).Want {
		t.Errorf("a file of T046.0, kept already, is wanted")
	}
	if answer := e.handle(process.Request{Op: "tag", Release: "T046", Path: "T046.1", StoredAt: at}); answer.Error != "" {
		t.Fatal(answer.Error)
	}
	if !e.handle(process.Request{Op: "check", Path: "/tag/T046.1/requirements/software-requirements.yaml"}).Want {
		t.Errorf("a file of T046.1, not kept, is not wanted")
	}
}

// a storage keeping release T046 of the rproject rp, and the library L of
// tools delivered into it, and the extractor of a run asking it
func keepingT046(t *testing.T) (*extractor, func(*label) bool) {
	t.Helper()

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	release := &storages.EdgedbBaseline{Organization: "treporting", Project: "rp", Name: "T046", Category: "release"}
	library := &storages.EdgedbBaseline{Organization: "treporting", Project: "tools", Name: "L", Category: "library"}
	for _, b := range []*storages.EdgedbBaseline{release, library} {
		if err := store.WriteBaseline(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.InsertLinkBaselineBaseline(*release, *library); err != nil {
		t.Fatal(err)
	}
	e := &extractor{organization: "treporting", rproject: "rp", project: "tools", opened: store, done: func() {}}
	return e, func(l *label) bool {
		t.Helper()
		var kept bool
		printed(t, func() {
			kept, err = e.keptAlready(l)
		})
		if err != nil {
			t.Fatal(err)
		}
		return kept
	}
}

// A library the storage keeps of the same name, but of another lproject, or
// delivered into another release: it is read.
//
// @implements TC_76@1.1.1
func Test_KeptAlready_ALibraryOfAnotherLprojectOrRelease(t *testing.T) {

	e, kept := keepingT046(t)
	if !kept(&label{name: "T046", library: "L"}) {
		t.Errorf("L of tools in T046 is kept and read again")
	}
	if kept(&label{name: "T047", library: "L"}) {
		t.Errorf("L of tools delivered into T047 is taken for the one in T046")
	}
	e.project = "connector"
	if kept(&label{name: "T046", library: "L"}) {
		t.Errorf("L of connector is taken for L of tools")
	}
}

// Two releases of one rproject, the first kept in the storage already: the
// first is not read and is named as skipped with its rproject, the second is
// read and named as skipped nowhere.
//
// @implements TC_77@1.1.1
func Test_KeptAlready_AReleaseIsNotReadAgain(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	config := withTwoOfEach(file)
	extractRunsInto(t, []run{processAt("T046")}, config, "", "", false)

	both := processAt("T046")
	both.requests = append(both.requests, processAt("T047").requests...)
	out := printed(t, func() {
		extractRunsInto(t, []run{both}, config, "", "", false)
	})
	if !strings.Contains(out, "release T046 of process & tools is kept already, not read again") {
		t.Errorf("T046 is not named as skipped:\n%s", out)
	}
	if strings.Contains(out, "release T047 of process & tools is kept") {
		t.Errorf("T047 is named as skipped:\n%s", out)
	}
	want := []string{"process & tools/T046//PROC_1", "process & tools/T047//PROC_1"}
	if got := requirementsIn(t, file); !slices.Equal(got, want) {
		t.Errorf("the file holds %v, want %v", got, want)
	}
}

// A release the storage keeps of the same name, but of another rproject: it
// is read.
//
// @implements TC_78@1.1.1
func Test_KeptAlready_AReleaseOfAnotherRproject(t *testing.T) {

	e, kept := keepingT046(t)
	if !kept(&label{name: "T046"}) {
		t.Errorf("T046 of rp is kept and read again")
	}
	e.rproject = "other"
	if kept(&label{name: "T046"}) {
		t.Errorf("T046 of another rproject is taken for T046 of rp")
	}
}
