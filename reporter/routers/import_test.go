//go:build unit

package routers

import (
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
	"github.com/treporting/trace/storage/sqlstore"
)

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
		!slices.Contains(written, "requirement SYS_1@1.1.1 r2 p priority= unit=check.go") ||
		!slices.Contains(written, `code check.go@Check coverage="called; 7/15" called=true statements=15 run=7`) ||
		!slices.Contains(written, "find testcases [TC_1]") ||
		!slices.Contains(written, "find hazards [HAZ_1 MEAS_1]") || !slices.Contains(written, "find normatives [6.4.1]") ||
		!slices.Contains(written, "find components [component-1]") || !slices.Contains(written, "code digests map[check.go@Check:d2]") ||
		!slices.Contains(written, "test digests map[check_test.go@TestCheck:d3]") {
		t.Errorf("next to nothing kept:\n%s", strings.Join(written, "\n"))
	}

	//	the tree a viewer reads, out of the storage behind the routes
	counts, err := sqlstore.Source{Store: behind}.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.Hazards != 2 || counts.Requirements != 2 || counts.Testcases != 1 || counts.Testprocedures != 1 || counts.Testresults != 1 ||
		counts.Codes != 1 || counts.Artifacts != 1 || counts.Normatives != 1 {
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
	if n, err := reporter.DeleteNormative(); err != nil || n != 1 {
		t.Errorf("DeleteNormative = %d, %v; want 1", n, err)
	}
}

// What the routes cannot take is refused with the reason, a request that
// fails part way keeps none of what it wrote, and a reporter with no storage
// behind it - data in memory or a file - writes nothing.
//
// @implements TC_213@2.1.1
func Test_Import_RefusedWithTheReason(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	store, err := sqlstore.Open(sqlite.Open(file), false)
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
		{"PUT", "/requirements/unit", `[{"unit": "check.go"}]`, 422, "no id"},
		{"PUT", "/requirements/unit", `[{"id": "01000000-0000-0000-0000-000000000009", "unit": "check.go"}]`, 422,
			"no requirement of the id"},
		{"PUT", "/requirements/unit", `[{"id": "01000000-0000-0000-0000-000000000009", "unt": "check.go"}]`, 422,
			"not known"},
		{"PUT", "/code/coverage", `[{"coverage": "called; 7/15"}]`, 422, "no id"},
		{"PUT", "/code/coverage", `[{"id": "01000000-0000-0000-0000-000000000009", "coverage": "called; 7/15"}]`, 422,
			"no piece of code of the id"},
		{"PUT", "/code/coverage", `[{"id": "01000000-0000-0000-0000-000000000009", "coverag": "called"}]`, 422,
			"not known"},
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

	//	the second link names a test case where a requirement belongs: the
	//	request fails after the first link was written, and keeps it not
	reporter := rest.NewReporter(strings.TrimSuffix(base, "/api/v1/import"))
	parent := &model.EdgedbRequirement{Organization: "o", Project: "p", Release: "R1", ObjectKey: "UN_1", Level: "r1"}
	child := &model.EdgedbRequirement{Organization: "o", Project: "p", Release: "R1", ObjectKey: "SYS_1", Level: "r2"}
	test := &model.EdgedbTest{Organization: "o", Project: "p", Release: "R1", ObjectKey: "TC_1", Level: "r5tc"}
	for _, err := range []error{reporter.WriteRequirement(parent), reporter.WriteRequirement(child), reporter.WriteTestcase(test)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	err = reporter.Links("requirement-requirement", []model.Link{
		{From: model.End{ID: parent.ID}, To: model.End{ID: child.ID}},
		{From: model.End{ID: parent.ID}, To: model.End{ID: test.ID}},
	})
	if err == nil || !strings.Contains(err.Error(), "503 "+unwritable) {
		t.Errorf("links to a test case as a requirement: %v", err)
	}
	if n := linksIn(t, file, "requirement_parent_of"); n != 0 {
		t.Errorf("a request that failed kept %d links of it", n)
	}

	SetImportStore(nil)
	err = reporter.WriteProject(&model.EdgedbProject{Name: "p"})
	if err == nil || !strings.Contains(err.Error(), "503 "+unwritable) {
		t.Errorf("a reporter on memory took the write: %v", err)
	}
}

// linksIn is how many rows a link table of the sqlite file holds, read
// beside the storage.
func linksIn(t *testing.T, file, table string) int64 {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(file), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = raw.Close() }()
	var rows int64
	if err := db.Table(table).Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return rows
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
