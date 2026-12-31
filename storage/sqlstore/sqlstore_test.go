//go:build unit

package sqlstore

import (
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

func keyOf(organization, project, release, library, level, objectKey, version string) string {
	return strings.Join([]string{organization, project, release, library, level, objectKey, version}, "|")
}

func requirementKey(r *storage.EdgedbRequirement) string {
	return keyOf(r.Organization, r.Project, r.Release, r.Library, r.Level, r.ObjectKey, r.Version)
}

func testKey(t *storage.EdgedbTest) string {
	return keyOf(t.Organization, t.Project, t.Release, t.Library, t.Level, t.ObjectKey, t.Version)
}

func testresultKey(t *storage.EdgedbTestresult) string {
	return keyOf(t.Organization, t.Project, t.Release, t.Library, t.Level, t.ObjectKey, t.Version)
}

// inScope is ReadScope.where in Go, for what the test expects.
func inScope(scope storage.ReadScope, of storage.ReadTypes, organization, project, release, library, level string) bool {

	if organization != scope.Organization || !slices.Contains(scope.Projects, project) || release != scope.Release {
		return false
	}
	return library == scope.Library || library == "" && !slices.Contains(storage.PerLibraryLevels(of), level)
}

// every release and library of tiny comes back from sqlite as the generated
// data holds it: the same requirements, tests and results, and the same
// three links between them
func Test_ReadScoped_IsWhatWasWritten(t *testing.T) {

	var data storage.SyntheticDataModel
	generator.CreateSyntheticData("tiny", &data)

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	written, err := store.Write(data)
	if err != nil {
		t.Fatal(err)
	}
	if written["requirement"] == 0 || written["test"] == 0 || written["testresult"] == 0 ||
		written["requirement_parent_of"] == 0 {
		t.Fatalf("wrote %+v, want some of each", written)
	}

	scopes := 0
	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			projects := []string{rproject.Name}
			for _, lproject := range rproject.LProjects {
				projects = append(projects, lproject.Name)
			}
			for _, release := range rproject.Releases {
				for _, lproject := range rproject.LProjects {
					for _, library := range lproject.Libraries {
						scope := storage.ReadScope{Organization: organization.Name, Projects: projects,
							Release: release.Name, Library: library.Name}
						compare(t, data, store, scope)
						scopes++
					}
				}
			}
		}
	}
	if scopes == 0 {
		t.Fatal("tiny has no scope to read")
	}
	t.Logf("wrote %v, read %d scopes back", written, scopes)
}

func compare(t *testing.T, data storage.SyntheticDataModel, store *Store, scope storage.ReadScope) {
	t.Helper()

	//	what the scope holds, off the generated data
	want := map[string][]string{}
	wantTests := map[string][]string{}
	seenTest := map[*storage.EdgedbTest]bool{}
	for _, r := range data.Requirements {
		if !inScope(scope, storage.TypeRequirement, r.Organization, r.Project, r.Release, r.Library, r.Level) {
			continue
		}
		var links []string
		for _, child := range r.ParentOf {
			if inScope(scope, storage.TypeRequirement, child.Organization, child.Project, child.Release, child.Library, child.Level) {
				links = append(links, "parentOf "+requirementKey(child))
			}
		}
		for _, tc := range r.TestedBy {
			if inScope(scope, storage.TypeTestcase, tc.Organization, tc.Project, tc.Release, tc.Library, tc.Level) {
				links = append(links, "testedBy "+testKey(tc))
				if !seenTest[tc] {
					seenTest[tc] = true
					var results []string
					for _, tr := range tc.ResultOf {
						if inScope(scope, storage.TypeTestresult, tr.Organization, tr.Project, tr.Release, tr.Library, tr.Level) {
							results = append(results, testresultKey(tr))
						}
					}
					sort.Strings(results)
					wantTests[testKey(tc)] = results
				}
			}
		}
		sort.Strings(links)
		want[requirementKey(r)] = links
	}

	got, err := store.ReadScoped(scope)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string][]string{}
	for _, r := range got.Requirements {
		var links []string
		for _, child := range r.ParentOf {
			links = append(links, "parentOf "+requirementKey(child))
		}
		for _, tc := range r.TestedBy {
			links = append(links, "testedBy "+testKey(tc))
		}
		sort.Strings(links)
		have[requirementKey(r)] = links
	}
	haveTests := map[string][]string{}
	for _, r := range got.Requirements {
		for _, tc := range r.TestedBy {
			var results []string
			for _, tr := range tc.ResultOf {
				results = append(results, testresultKey(tr))
			}
			sort.Strings(results)
			haveTests[testKey(tc)] = results
		}
	}

	if len(have) != len(want) {
		t.Errorf("%s %s: %d requirements, want %d", scope.Release, scope.Library, len(have), len(want))
	}
	for key, links := range want {
		if !slices.Equal(have[key], links) {
			t.Errorf("%s %s: %s links %v, want %v", scope.Release, scope.Library, key, have[key], links)
			return
		}
	}
	for key, results := range wantTests {
		if !slices.Equal(haveTests[key], results) {
			t.Errorf("%s %s: test %s results %v, want %v", scope.Release, scope.Library, key, haveTests[key], results)
			return
		}
	}
}

// a second write into the same store is refused, not mixed into the first
func Test_Write_RefusesAStoreThatHoldsData(t *testing.T) {

	var data storage.SyntheticDataModel
	generator.CreateSyntheticData("tiny", &data)

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(data); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Write(data); err == nil {
		t.Fatal("the second write was taken")
	}
}

// a file written before a column was added reads, the column as empty
//
//	The reporter mounts its sqlite file read-only, so a column the model
//	gained after the file was written - the projects' priorities and
//	safeties, 2026-12-10 - cannot be added to it. Its projects read with
//	those fields empty, as on a gel branch that took the migration, and
//	everything else as it was written.
func Test_AnOlderFileReadsWithoutTheNewColumns(t *testing.T) {

	var data storage.SyntheticDataModel
	generator.CreateSyntheticData("tiny", &data)
	for _, project := range data.Projects {
		project.Priorities = "low\nmedium\nhigh"
	}

	path := filepath.Join(t.TempDir(), "trace.db")
	store, err := Open(sqlite.Open(path), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Write(data); err != nil {
		t.Fatal(err)
	}
	//	the file as it was before: no priorities, no safeties
	for _, column := range []string{"priorities", "safeties"} {
		if err := store.db.Exec("ALTER TABLE project DROP COLUMN " + column).Error; err != nil {
			t.Fatalf("dropping %s: %v", column, err)
		}
	}
	_ = store.Close()

	older, err := Open(sqlite.Open(path+"?mode=ro"), false)
	if err != nil {
		t.Fatalf("opening the older file: %v", err)
	}
	t.Cleanup(func() { _ = older.Close() })
	projects, err := Source{Store: older}.Projects()
	if err != nil {
		t.Fatalf("reading the projects of the older file: %v", err)
	}
	if len(projects) != len(data.Projects) {
		t.Fatalf("%d projects read, %d written", len(projects), len(data.Projects))
	}
	for _, project := range projects {
		if project.Name == "" || project.Organization == "" {
			t.Errorf("a project read without its name or organization: %+v", project)
		}
		if project.Priorities != "" || project.Safeties != "" {
			t.Errorf("%s reads priorities %q and safeties %q from a file that has neither",
				project.Name, project.Priorities, project.Safeties)
		}
	}
}

// a link written twice is kept once, as gel keeps it: each run of an import
// writes the links of the rproject to its lprojects again
//
// @implements TC_107@1.1.1
func Test_ALinkWrittenTwiceIsKeptOnce(t *testing.T) {

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	rproject := &storage.EdgedbProject{Name: "product", Organization: "treporting", Category: "rproject"}
	lproject := &storage.EdgedbProject{Name: "trace/reporter", Organization: "treporting", Category: "lproject"}
	for _, p := range []*storage.EdgedbProject{rproject, lproject} {
		if err := store.WriteProject(p); err != nil {
			t.Fatal(err)
		}
	}
	for run := 0; run < 2; run++ {
		if err := store.InsertLinkProjectProject(*rproject, *lproject); err != nil {
			t.Fatal(err)
		}
	}

	var rows int64
	if err := store.db.Table("project_parent_of").Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Errorf("project_parent_of holds %d rows, want 1", rows)
	}
}

// a project whose store holds a head of its own: the answer names the levels
// of that head, in its order - also where a column was put into the head
// after it was written, so that the ids no longer follow the order
//
// @implements TC_33@1.2.1
func Test_TheHeadIsAnsweredInItsOrder(t *testing.T) {

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	written, err := storage.ColumnsOfHeader([]storage.NamedColumn{
		{Key: "r1", Name: "SYS.1"}, {Key: "r7", Name: "SWE.3"}, {Key: "sc1", Name: "SC"},
		{Key: "r7tc", Name: "SWE.4 TC"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WriteHeader("org-a", "project-a", written); err != nil {
		t.Fatal(err)
	}

	//	oc1 after sc1, written last: its id is the highest, its place the fourth
	if err := store.db.Exec("UPDATE header SET at = at + 1 WHERE at >= 3").Error; err != nil {
		t.Fatal(err)
	}
	inserted, err := storage.ColumnsOfHeader([]storage.NamedColumn{{Key: "oc1", Name: "OC"}})
	if err != nil {
		t.Fatal(err)
	}
	inserted[0].Organization, inserted[0].Project, inserted[0].At = "org-a", "project-a", 3
	if err := store.insert(tableHeader, reflect.ValueOf(&inserted[0])); err != nil {
		t.Fatal(err)
	}

	head, err := Source{Store: store}.Header("org-a", "project-a")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, column := range head {
		names = append(names, column.Name)
	}
	if want := []string{"SYS.1", "SWE.3", "SC", "OC", "SWE.4 TC"}; !slices.Equal(names, want) {
		t.Errorf("the head reads %q, want %q", names, want)
	}
}

// a head that names d1 beside r1 and r5: it is written and read back, with d1
// as the level of the documents
//
// @implements TC_124@1.1.1
func Test_AHeadWithTheDocumentsIsReadBack(t *testing.T) {

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	written, err := storage.ColumnsOfHeader([]storage.NamedColumn{
		{Key: "d1", Name: "DOC"}, {Key: "r1", Name: "SYS.1"}, {Key: "r5", Name: "SWE.1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WriteHeader("org-a", "project-a", written); err != nil {
		t.Fatal(err)
	}

	head, err := Source{Store: store}.Header("org-a", "project-a")
	if err != nil {
		t.Fatal(err)
	}
	var read []string
	for _, column := range head {
		read = append(read, column.Key+"="+column.Name+"/"+column.Kind)
	}
	want := []string{"d1=DOC/document", "r1=SYS.1/requirement", "r5=SWE.1/requirement"}
	if !slices.Equal(read, want) {
		t.Errorf("the head reads %q, want %q", read, want)
	}
}

// the reviews have tables of their own, and the link from a criterion to its
// results a column for passed or failed
func Test_TheReviewsHaveTablesOfTheirOwn(t *testing.T) {

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	for _, name := range []string{"review_criteria", "review_result", "review_criteria_result_of",
		"review_result_review_of_requirement", "review_result_review_of_test",
		"review_result_review_of_artifact", "review_result_review_of_code"} {
		if !store.db.Migrator().HasTable(name) {
			t.Errorf("no table %s", name)
		}
	}
	columnsOf := func(table string) map[string]bool {
		types, err := store.db.Migrator().ColumnTypes(table)
		if err != nil {
			t.Fatal(err)
		}
		names := map[string]bool{}
		for _, each := range types {
			names[each.Name()] = true
		}
		return names
	}
	for table, columns := range map[string][]string{
		"review_criteria":           {"object_key", "object_text", "level", "created_by"},
		"review_result":             {"object_key", "revision", "criteria_revision", "verdict", "status", "completed_at"},
		"review_criteria_result_of": {"source", "position", "target", "result"},
	} {
		have := columnsOf(table)
		for _, column := range columns {
			if !have[column] {
				t.Errorf("%s has no column %s", table, column)
			}
		}
	}
	if columnsOf("review_result")["result"] {
		t.Error("review_result has a column result; passed or failed belongs to the link from the criterion")
	}
}

// a star reads each lproject in its own newest library: where two lprojects
// deliver libraries of the same names, S1 is the newest of viewer and an older
// one of storage, so storage is read in S2 alone
func Test_ReadScoped_AStarReadsEachLProjectInItsOwnLibrary(t *testing.T) {

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	requirement := func(project, library string) *storage.EdgedbRequirement {
		return &storage.EdgedbRequirement{Organization: "o", Project: project, Release: "P1",
			Library: library, Level: "SWE.3", ObjectKey: project + "-" + library, Version: "1.0.0"}
	}
	if _, err := store.Write(storage.SyntheticDataModel{Requirements: []*storage.EdgedbRequirement{
		requirement("storage", "S1"), requirement("storage", "S2"), requirement("viewer", "S1"),
	}}); err != nil {
		t.Fatal(err)
	}

	got, err := store.ReadScopedOf(storage.ReadScope{Organization: "o", Projects: []string{"storage", "viewer"},
		Release: "P1", Library: "*", Libraries: map[string]string{"storage": "S2", "viewer": "S1"}},
		storage.TypeRequirement)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, r := range got.Requirements {
		keys = append(keys, r.ObjectKey)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"storage-S2", "viewer-S1"}) {
		t.Errorf("a star reads %v, want [storage-S2 viewer-S1]", keys)
	}
}
