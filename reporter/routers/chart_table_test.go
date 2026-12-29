//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	generator "github.com/treporting/trace/generator"
	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"
)

// The chart and the table beside it count the same objects.
//
//	The requirements tab and the tests tab draw /maturity/states as a chart
//	and /maturity/requirements as a table, and a bar of the chart is one
//	release - or one library, where a level is delivered per library. With the
//	same choices in the band, the bar of the release the table is of has to
//	hold as many objects as the table has rows. On 2026-10-15 it did not: the
//	tests tab at SYS.1 showed 194 rows for R150 and a bar of 614, because the
//	chart read neither the platform nor the stream - 194 on platform-1 and 420
//	on platform-2.
//
//	Every bar is held, not only the one the table happens to be of: a bar is
//	the table of its own release.
//
// @implements TC_39@1.1.1
func Test_TheChartCountsWhatTheTableShows(t *testing.T) {

	//	small and not the tiny of newSyntheticData: tiny has too few of some
	//	levels for a filter to show.
	//
	//	Two rprojects, because release names repeated across them until
	//	2026-12-03 - each had an R110 - and a bar that took the release by its
	//	name alone counted both, which one project cannot show. small's sizes with one changed,
	//	handed to the generator; nothing is left behind for the next test.
	sizes, _ := generator.PresetSizes("small")
	sizes.RProjects = 2
	model.SyntheticData = model.SyntheticDataModel{}
	generator.CreateSyntheticDataWith(sizes, &model.SyntheticData)
	t.Cleanup(func() { model.SyntheticData = model.SyntheticDataModel{} })

	firstLibrary := firstLibraries(t)

	//	the choices of the band, the same for both: everything, and a narrow
	//	choice on the other platform, so each filter is held as well
	scope := "&organization=" + testOrganization + "&rproject=" + testRProject +
		"&lproject=" + testLProject + "&stream=" + testStream
	bands := map[string]string{
		"platform-1, every function": scope + "&launch=" + testLaunch + "&platform=" + testPlatform +
			"&function=*&feature=*&priority=*",
		"platform-2, function-1, high": scope + "&launch=1_branch-2&platform=platform-2" +
			"&function=function-1&feature=*&priority=high",
	}

	//	requirement columns for the requirements tab, testcase columns for the
	//	tests tab, the functions for the code tab - SYS and SWE, held against
	//	the platform and the stream
	for name, band := range bands {
		for _, level := range []string{"r1", "r2", "r3", "r5", "r6", "r7", "r1tc", "r2tc", "r3tc", "r5tp", "r5tc", "r7tc", "sc1",
			//	test results, a row each since 2026-12-09
			"r1tr", "r3tr", "r5tr", "r7tr"} {
			t.Run(name+"/"+level, func(t *testing.T) {
				//	the subtests only read the data installed above
				t.Parallel()
				holdBarsAgainstTables(t, level, band, firstLibrary)
			})
		}
	}
}

// The chart of one subsystem counts what its table shows, where another
// subsystem delivers libraries of the same names.
//
//	The generator names a library after its subsystem, library-1.1.1.3, so no
//	two subsystems share one. A tag does not: every subsystem tagged P051.0
//	delivers a library called P051.0, and the bar of one subsystem counted
//	all of them - 504 beside a table of 42 on 2026-12-18. Here a second
//	subsystem copies the first, libraries and their names included.
//
// @implements TC_222@1.1.1
func Test_TheChartOfOneSubsystemCountsWhatItsTableShows(t *testing.T) {

	sizes, _ := generator.PresetSizes("small")
	model.SyntheticData = model.SyntheticDataModel{}
	generator.CreateSyntheticDataWith(sizes, &model.SyntheticData)
	t.Cleanup(func() { model.SyntheticData = model.SyntheticDataModel{} })

	//	a second subsystem of the rproject, with the libraries of the first
	//	by name, and a copy of each requirement the first delivers in one:
	//	another module, so each copy is an object of its own
	other := "lproject-1.1.2"
	shared := 0
	for _, r := range model.SyntheticData.Requirements {
		if r.Project != testLProject || r.Library == "" {
			continue
		}
		copied := *r
		copied.Project = other
		copied.ModuleID = other + "_" + r.ModuleID
		model.SyntheticData.Requirements = append(model.SyntheticData.Requirements, &copied)
		shared++
	}
	if shared == 0 {
		t.Fatalf("no requirement of %s in a library - the rest would pass on nothing", testLProject)
	}
	for o := range model.SyntheticData.Organizations {
		for r := range model.SyntheticData.Organizations[o].RProjects {
			rproject := &model.SyntheticData.Organizations[o].RProjects[r]
			if rproject.Name != testRProject {
				continue
			}
			for _, lproject := range rproject.LProjects {
				if lproject.Name == testLProject {
					rproject.LProjects = append(rproject.LProjects, model.LProject{
						Name: other, Libraries: slices.Clone(lproject.Libraries)})
					break
				}
			}
		}
	}

	firstLibrary := firstLibraries(t)
	band := "&organization=" + testOrganization + "&rproject=" + testRProject +
		"&lproject=" + testLProject + "&stream=" + testStream +
		"&launch=" + testLaunch + "&platform=" + testPlatform + "&function=*&feature=*&priority=*"

	//	the level delivered per library, where the two subsystems meet
	for _, level := range []string{"r7"} {
		t.Run(level, func(t *testing.T) {
			holdBarsAgainstTables(t, level, band, firstLibrary)
		})
	}
}

// firstLibraries is the first library of each release, for a bar that is a
// release: the table needs one, and above SWE.3 it narrows nothing
func firstLibraries(t *testing.T) map[string]string {

	t.Helper()
	firstLibrary := map[string]string{}
	config, err := localmodel.GetConfiguration(model.FilterTrace{
		Organization: testOrganization, RProject: testRProject, Release: "*",
		LProject: testLProject, Library: "*"})
	if err != nil {
		t.Fatalf("GetConfiguration: %v", err)
	}
	for _, release := range config.Releases {
		of, err := localmodel.GetConfiguration(model.FilterTrace{
			Organization: testOrganization, RProject: testRProject, Release: release,
			LProject: testLProject, Library: "*"})
		if err != nil {
			t.Fatalf("GetConfiguration(%s): %v", release, err)
		}
		firstLibrary[release] = of.Library
	}
	return firstLibrary
}

// holdBarsAgainstTables asks the chart of one level under the band, and holds
// every bar against the table of its release and library
func holdBarsAgainstTables(t *testing.T, level, band string, firstLibrary map[string]string) {

	t.Helper()
	status, body := get(t, "/api/v1/maturity/states", GetStates,
		"format=json&level="+level+band)
	if status != http.StatusOK {
		t.Fatalf("states: status %d: %s", status, body)
	}
	var bars []localmodel.StatesPerLibrary
	if err := json.Unmarshal([]byte(body), &bars); err != nil {
		t.Fatalf("states: %v", err)
	}
	if len(bars) == 0 {
		t.Fatal("no bar at all - the rest would pass on nothing")
	}
	counted := 0
	for _, bar := range bars {
		counted += bar.Total
	}
	if counted == 0 {
		t.Fatal("every bar is empty - the rest would pass on nothing")
	}
	t.Logf("%d bars, %d objects", len(bars), counted)

	for _, bar := range bars {

		library := bar.Library
		if library == "" {
			library = firstLibrary[bar.Release]
		}
		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements,
			"format=json&level="+level+band+
				"&release="+url.QueryEscape(bar.Release)+"&library="+url.QueryEscape(library))
		if status != http.StatusOK {
			t.Fatalf("table %s/%s: status %d: %s", bar.Release, library, status, body)
		}
		var table struct {
			Rows []json.RawMessage `json:"rows"`
		}
		if err := json.Unmarshal([]byte(body), &table); err != nil {
			t.Fatalf("table: %v", err)
		}

		if bar.Total != len(table.Rows) {
			t.Errorf("%s %s: the bar holds %d, the table has %d rows",
				bar.Kind, bar.Name, bar.Total, len(table.Rows))
		}
	}
}

// A row of the tests tab carries its own tests and not its siblings'.
//
//	At SWE.3 a requirement has two test cases, and the row of each named the
//	procedures and the results of both until 2026-12-09: the table at r5tc
//	counted twice the results the table at r5tr has rows for. A test case's
//	row takes the procedures that carry it out, a procedure's the cases it
//	carries out.
func Test_ATestRowCarriesItsOwnTests(t *testing.T) {

	release, scope := lastReleaseOfSmall(t)

	table := func(level string) (rows int, summary map[string]string) {
		t.Helper()
		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements,
			//	the objects below a row narrowed as the rows are, so that the
			//	results below the case rows are the result rows
			"format=json&below=true&level="+level+scope)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d: %s", level, status, body)
		}
		var answer struct {
			Rows    []json.RawMessage `json:"rows"`
			Summary map[string]any    `json:"summary"`
		}
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatal(err)
		}
		//	the cells of the summary, without its row, which is a number
		summary = map[string]string{}
		for key, value := range answer.Summary {
			if text, ok := value.(string); ok {
				summary[key] = text
			}
		}
		return len(answer.Rows), summary
	}
	counted := func(cell string) int {
		n := 0
		for _, part := range strings.Split(cell, ",") {
			if _, count, ok := strings.Cut(part, "="); ok && !strings.HasPrefix(strings.TrimSpace(part), "missing") {
				v, _ := strconv.Atoi(strings.TrimSpace(count))
				n += v
			}
		}
		return n
	}

	cases, byCase := table("r5tc")
	procedures, byProcedure := table("r5tp")
	results, _ := table("r5tr")
	if cases == 0 || results == 0 {
		t.Fatalf("%s: %d case rows, %d result rows - the rest would pass on nothing", release, cases, results)
	}
	if got := counted(byCase["r5tr"]); got != results {
		t.Errorf("the case rows name %d results, the result rows are %d", got, results)
	}
	if got := counted(byProcedure["r5tc"]); procedures > 0 && got != cases {
		t.Errorf("the procedure rows name %d cases, the case rows are %d", got, cases)
	}
}

// lastReleaseOfSmall installs the small preset and gives its last release and
// the scope of it as a query: small, as tiny has no results in its first
// release.
func lastReleaseOfSmall(t *testing.T) (string, string) {
	t.Helper()

	sizes, _ := generator.PresetSizes("small")
	model.SyntheticData = model.SyntheticDataModel{}
	generator.CreateSyntheticDataWith(sizes, &model.SyntheticData)
	t.Cleanup(func() { model.SyntheticData = model.SyntheticDataModel{} })

	config, err := localmodel.GetConfiguration(model.FilterTrace{
		Organization: testOrganization, RProject: testRProject, Release: "*",
		LProject: testLProject, Library: "*"})
	if err != nil {
		t.Fatalf("GetConfiguration: %v", err)
	}
	release := config.Releases[len(config.Releases)-1]
	of, err := localmodel.GetConfiguration(model.FilterTrace{
		Organization: testOrganization, RProject: testRProject, Release: release,
		LProject: testLProject, Library: "*"})
	if err != nil {
		t.Fatalf("GetConfiguration(%s): %v", release, err)
	}
	scope := "&organization=" + testOrganization + "&rproject=" + testRProject +
		"&release=" + url.QueryEscape(release) + "&lproject=" + testLProject +
		"&library=" + url.QueryEscape(of.Library) +
		"&launch=" + testLaunch + "&platform=" + testPlatform + "&stream=" + testStream

	return release, scope
}
