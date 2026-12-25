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
