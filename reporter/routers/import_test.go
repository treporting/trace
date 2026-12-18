package routers

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/geldata/gel-go/geltypes"
	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
	"github.com/treporting/trace/storage/sqlstore"
)

// importOn is the address of the routes of an import, writing into store,
// for the length of the test; store nil is a reporter answering from memory.
func importOn(t *testing.T, store model.Import) string {
	t.Helper()

	SetImportStore(store)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(RefuseAnUnknownKey)
	RouteImport(app)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() {
		_ = app.Shutdown()
		SetImportStore(nil)
	})
	return "http://" + listener.Addr().String()
}

// handed is a small import, handed by the calls an extractor makes: a
// release of a project, a requirement of the project and one of a level
// below it, a test case with its result and a test procedure, a hazard and
// a measure that asks for the requirement, a piece of code, and the head.
func handed(t *testing.T, to model.Import) {
	t.Helper()

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	project := &model.EdgedbProject{Organization: "o", Name: "p", Category: "rproject"}
	must(to.WriteProject(project))
	system := &model.EdgedbSystem{Organization: "o", Name: "specs", Category: "GITHUB"}
	must(to.WriteSystem(system))
	must(to.InsertLinkSystemProject(*system, *project))
	release := &model.EdgedbBaseline{Organization: "o", Project: "p", Name: "R1", Category: "release",
		StartAt: "2026-12-01T00:00:00Z", EndAt: "2026-12-02T00:00:00Z"}
	must(to.WriteBaseline(release))
	must(to.InsertLinkBaselineProject(*release, *project))
	artifact := &model.EdgedbArtifact{Organization: "o", Project: "p", Baseline: "R1", ModuleID: "req.yaml"}
	must(to.WriteArtifact(artifact))
	must(to.InsertLinkArtifactBaseline(*artifact, *release))
	must(to.InsertLinkArtifactSystem(*artifact, *system))

	parent := &model.EdgedbRequirement{Organization: "o", Project: "p", Release: "R1", ObjectKey: "UN_1",
		ModuleID: "un.yaml", ObjectID: 1, Version: "1.1.1", Level: "r1", Priority: "high", MPlatformLaunch: "pl=1_a", IsRoot: true}
	must(to.WriteRequirement(parent))
	child := &model.EdgedbRequirement{Organization: "o", Project: "p", Release: "R1", ObjectKey: "SYS_1",
		ModuleID: "sys.yaml", ObjectID: 1, Version: "1.1.1", Level: "r2"}
	must(to.WriteRequirement(child))
	must(to.InsertLinkRequirement(*parent, *child))

	test := &model.EdgedbTest{Organization: "o", Project: "p", Release: "R1", ObjectKey: "TC_1", Version: "1.1.1",
		Level: "r2tc", Digest: "d1"}
	must(to.WriteTestcase(test))
	must(to.InsertLinkRequirementTestcase(*child, *test))
	result := &model.EdgedbTestresult{Organization: "o", Project: "p", Release: "R1", ObjectKey: "TC_1",
		Level: "r2tr", Status: "passed"}
	must(to.WriteTestresult(result))
	must(to.InsertLinkTestcaseTestresult(*test, *result))
	procedure := &model.EdgedbTest{Organization: "o", Project: "p", Release: "R1",
		ObjectKey: "check_test.go@TestCheck", ModuleID: "check_test.go", Version: "1.1.1", Level: "r2tp", Digest: "d3"}
	must(to.WriteTestcase(procedure))
	must(to.InsertLinkTestprocedureTestcase(*procedure, *test))

	hazard := &model.EdgedbHazard{Organization: "o", Project: "p", Release: "R1", ObjectKey: "HAZ_1",
		ModuleID: "hazards.yaml", ObjectID: 1, Version: "1.1.1", Level: "h1", MSafety: "B"}
	measure := &model.EdgedbHazard{Organization: "o", Project: "p", Release: "R1", ObjectKey: "MEAS_1",
		ModuleID: "hazards.yaml", ObjectID: 2, Version: "1.1.1", Level: "h2"}
	must(to.WriteHazardBatch([]*model.EdgedbHazard{hazard, measure}))
	must(to.InsertLinkHazardHazard(*hazard, *measure))
	must(to.InsertLinkHazardRequirement(*measure, *child))

	code := &model.EdgedbCode{Organization: "o", Project: "p", Release: "R1", ModuleID: "check.go",
		ObjectKey: "check.go@Check", Level: "sc1", Digest: "d2"}
	must(to.WriteCodeBatch([]*model.EdgedbCode{code}))
	must(to.InsertLinkRequirementCode(*child, *code))

	must(to.WriteHeader("o", "p", []model.EdgedbHeader{
		{Organization: "o", Project: "p", At: 0, Key: "r1", Name: "UN", Prefix: "UN"},
		{Organization: "o", Project: "p", At: 1, Key: "r2", Name: "SYS", Prefix: "SYS"},
	}))
}

// kept is what a storage holds of handed, read back by the calls of an
// import, as lines to compare.
func kept(t *testing.T, from model.Import) []string {
	t.Helper()

	var lines []string
	for _, key := range []struct{ key, level string }{{"UN_1", "r1"}, {"SYS_1", "r2"}} {
		found, err := from.FindRequirements("o", []string{"p", "q"}, "R1", key.key, key.level)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range found {
			lines = append(lines, fmt.Sprintf("requirement %s@%s %s %s priority=%s", r.ObjectKey, r.Version,
				r.Level, r.Project, r.Priority))
		}
	}
	for what, read := range map[string]func(o, p, r, l string) (map[string]string, error){
		"code": from.CodeDigests, "test": from.TestDigests} {
		digests, err := read("o", "p", "R1", "")
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprintf("%s digests %v", what, digests))
	}
	head, err := from.ReadHeader("o", "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, column := range head {
		lines = append(lines, fmt.Sprintf("head %d %s %s %s", column.At, column.Key, column.Name, column.Prefix))
	}
	//	every kind, by the narrowing of rest-api-trace.json
	none := ""
	for _, kind := range model.ImportKinds {
		narrowing := model.Narrowing{Organization: "o"}
		if slices.Contains(kind.Narrows(), "library") {
			narrowing.Library = &none
		}
		all := reflect.New(reflect.SliceOf(kind.Type))
		if err := from.Find(kind.Name, narrowing, all.Interface()); err != nil {
			t.Fatal(err)
		}
		var names []string
		for i := 0; i < all.Elem().Len(); i++ {
			object := all.Elem().Index(i)
			name := ""
			for _, field := range []string{"ObjectKey", "Name", "ModuleID", "Key"} {
				if f := object.FieldByName(field); f.IsValid() && f.String() != "" {
					name = f.String()
					break
				}
			}
			if object.FieldByName("ID").Interface() == (geltypes.UUID{}) {
				name += " without an id"
			}
			names = append(names, name)
		}
		slices.Sort(names)
		lines = append(lines, fmt.Sprintf("find %s %v", kind.Name, names))
	}
	release := model.EdgedbBaseline{Organization: "o", Project: "p", Name: "R1", Category: "release"}
	if found, err := from.FindBaseline(&release); err != nil || !found {
		t.Fatalf("FindBaseline = %v, %v", found, err)
	}
	lines = append(lines, "release "+release.StartAt+" "+release.EndAt)
	slices.Sort(lines)
	return lines
}

// What an extractor hands a reporter over the REST API is kept in the
// storage the reporter answers from, the way it is kept when the extractor
// writes the storage itself: the same calls read back the same.
//
// @verifies SR_112@1.1.1
func Test_Import_ThroughTheRoutesAsIntoTheStorage(t *testing.T) {

	open := func(name string) *sqlstore.Store {
		store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), name)), false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store
	}
	behind := open("reporter.db")
	reporter := rest.NewReporter(importOn(t, behind))
	handed(t, reporter)
	direct := open("direct.db")
	handed(t, direct)

	through, written := kept(t, reporter), kept(t, direct)
	if !slices.Equal(through, written) {
		t.Errorf("through the routes\n%s\n\nwritten directly\n%s", strings.Join(through, "\n"), strings.Join(written, "\n"))
	}
	if len(written) < 19 || !slices.Contains(written, "find testprocedures [check_test.go@TestCheck]") ||
		!slices.Contains(written, "find testcases [TC_1]") ||
		!slices.Contains(written, "find hazards [HAZ_1 MEAS_1]") || !slices.Contains(written, "code digests map[check.go@Check:d2]") ||
		!slices.Contains(written, "test digests map[check_test.go@TestCheck:d3]") {
		t.Errorf("next to nothing kept:\n%s", strings.Join(written, "\n"))
	}

	//	the tree a viewer reads, out of the storage behind the routes
	counts, err := sqlstore.Source{Store: behind}.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.Hazards != 2 || counts.Requirements != 2 || counts.Testcases != 1 || counts.Testprocedures != 1 || counts.Testresults != 1 ||
		counts.Codes != 1 || counts.Artifacts != 1 {
		t.Errorf("counts %+v", counts)
	}

	project := model.EdgedbProject{Organization: "o", Name: "p"}
	if found, err := reporter.FindProject(&project); err != nil || !found {
		t.Errorf("FindProject = %v, %v", found, err)
	}
	if n, err := reporter.DeleteTestprocedure(""); err != nil || n != 1 {
		t.Errorf("DeleteTestprocedure = %d, %v; want 1, the test case left", n, err)
	}
	var tests []model.EdgedbTest
	if err := reporter.Find("testcases", model.Narrowing{}, &tests); err != nil || len(tests) != 1 {
		t.Errorf("test cases after the procedures went: %v, %v", tests, err)
	}
	if n, err := reporter.DeleteHazard("h2"); err != nil || n != 1 {
		t.Errorf("DeleteHazard(h2) = %d, %v; want 1", n, err)
	}
	if n, err := reporter.DeleteRequirement("r2"); err != nil || n != 1 {
		t.Errorf("DeleteRequirement(r2) = %d, %v; want 1", n, err)
	}
	if n, err := reporter.DeleteCode(); err != nil || n != 1 {
		t.Errorf("DeleteCode = %d, %v; want 1", n, err)
	}
}

// What the routes cannot take is refused with the reason, and a reporter
// with no storage behind it - data in memory or a file - writes nothing.
//
// @implements TC_213@2.1.1
func Test_Import_RefusedWithTheReason(t *testing.T) {

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	base := importOn(t, store) + "/api/v1/import"

	for _, c := range []struct {
		method, path, body string
		status             int
		says               string
	}{
		{"PUT", "/requirements", `{"object_key": "SR_1"}`, 422, "no list of objects"},
		{"PUT", "/requirements", `[{"object_kee": "SR_1"}]`, 422, "not known"},
		{"PUT", "/testcases", `[{"object_key": "check_test.go@TestCheck", "level": "r5tp"}]`, 422, "not of this kind"},
		{"PUT", "/testprocedures", `[{"object_key": "TC_1", "level": "r5tc"}]`, 422, "not of this kind"},
		{"PUT", "/head", `[{"organization": "o", "project": "p"}, {"organization": "o", "project": "q"}]`, 422,
			"one organization and one project"},
		{"PUT", "/links/requirement-code", `[{"from": {"id": "00000000-0000-0000-0000-000000000000"},` +
			`"to": {"id": "00000000-0000-0000-0000-000000000000"}}]`, 422, "no id"},
		{"PUT", "/links/requirement-unit", `[]`, 404, ""},
		{"GET", "/projects?organization=o&name=p&nam=q", "", 422, "parameter=nam"},
		{"GET", "/projects?organization=o&key=UN_1", "", 422, "parameter=key"},
		{"GET", "/projects?organization=o", "", 200, "[]"},
		{"GET", "/code?organization=o&project=p&release=R1&library=", "", 200, "[]"},
	} {
		request, _ := http.NewRequest(c.method, base+c.path, strings.NewReader(c.body))
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if response.StatusCode != c.status || !strings.Contains(string(body), c.says) {
			t.Errorf("%s %s: %d %q, want %d and %q", c.method, c.path, response.StatusCode, body, c.status, c.says)
		}
	}

	SetImportStore(nil)
	err = rest.NewReporter(strings.TrimSuffix(base, "/api/v1/import")).WriteProject(&model.EdgedbProject{Name: "p"})
	if err == nil || !strings.Contains(err.Error(), "503 "+unwritable) {
		t.Errorf("a reporter on memory took the write: %v", err)
	}
}

// sqliteIn is a sqlite file of the test's, open for its length.
func sqliteIn(t *testing.T, name string) *sqlstore.Store {
	t.Helper()

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), name)), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

// filtersIn is the platforms, the safety classes and the streams of each
// baseline of store, by its project and name.
func filtersIn(t *testing.T, store *sqlstore.Store) map[string][3]string {
	t.Helper()

	baselines, err := sqlstore.Source{Store: store}.Baselines()
	if err != nil {
		t.Fatal(err)
	}
	values := map[string][3]string{}
	for _, b := range baselines {
		values[b.Project+" "+b.Name] = [3]string{b.Platforms, b.Safeties, b.Streams}
	}
	return values
}

// A release handed over the routes, then its filter values asked for: its
// baseline carries the values of its objects, as one written directly into
// sqlite carries them after a run.
//
// @implements TC_223@1.1.1
func Test_Import_TheFilterValuesOfARelease(t *testing.T) {

	behind := sqliteIn(t, "reporter.db")
	reporter := rest.NewReporter(importOn(t, behind))
	handed(t, reporter)
	n, err := reporter.WriteReleaseFilters("o", "p", "R1")
	if err != nil || n != 1 {
		t.Fatalf("WriteReleaseFilters = %d, %v; want 1, the release", n, err)
	}

	direct := sqliteIn(t, "direct.db")
	handed(t, direct)
	if _, _, err := model.WriteReleaseFilters(sqlstore.Source{Store: direct}, direct, "o", "p", "R1"); err != nil {
		t.Fatal(err)
	}

	through, written := filtersIn(t, behind)["p R1"], filtersIn(t, direct)["p R1"]
	if through != written {
		t.Errorf("through the route R1 carries %q, written directly %q", through, written)
	}
	if !strings.Contains(through[0], "pl=1_a") || !strings.Contains(through[1], "B") {
		t.Errorf("R1 carries %q, want the platform pl=1_a and the safety class B", through)
	}
}

// A release the storage does not hold is refused with the reason, and no
// baseline changes; so is a request that leaves out a key.
//
// @implements TC_224@1.1.1
func Test_Import_TheFilterValuesOfNoRelease(t *testing.T) {

	store := sqliteIn(t, "trace.db")
	base := importOn(t, store)
	handed(t, rest.NewReporter(base))
	before := filtersIn(t, store)

	for _, c := range []struct {
		query string
		says  string
	}{
		{"organization=o&project=p&release=R9", "holds no release R9"},
		{"organization=o&project=p", "parameter=release"},
	} {
		request, _ := http.NewRequest("PUT", base+"/api/v1/import/baselines/filters?"+c.query, nil)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if response.StatusCode != 422 || !strings.Contains(string(body), c.says) {
			t.Errorf("%s: %d %q, want 422 and %q", c.query, response.StatusCode, body, c.says)
		}
	}
	if after := filtersIn(t, store); !reflect.DeepEqual(after, before) {
		t.Errorf("the baselines carry %q after the refusals, %q before", after, before)
	}
}
