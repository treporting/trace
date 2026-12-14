package generator

import (
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/treporting/trace/storage"
)

// which levels name a component, and which do not
//
//	SWE.3 is written per unit of one, so every one of them names it. SWE.2 is
//	the architecture: the first N of its requirements describe the N components
//	and name them, the twenty beside them describe the architecture at large and
//	name none. No other level knows about components at all.
//
// @implements TC_81@1.1.1
func Test_OnlyTheDesignAndTheArchitectureNameAComponent(t *testing.T) {

	readOnlyData(t, "small")

	counted, described := 0, 0
	for _, m := range storage.SyntheticData.Requirements {
		switch nameOf(m.Level) {
		case "SWE.3":
			if m.Component == "" {
				t.Fatalf("SWE.3 requirement %s carries no component", m.ObjectKey)
			}
			counted++

		//	the source code is a unit's file and names the unit's component
		case "SC":
			if m.Component == "" {
				t.Fatalf("source code %s carries no component", m.ObjectKey)
			}

		case "SWE.2":
			if m.Component != "" {
				described++
			}

		default:
			if m.Component != "" {
				t.Fatalf("level %s carries component %q, which knows none",
					nameOf(m.Level), m.Component)
			}
		}
	}

	if counted == 0 {
		t.Fatal("no SWE.3 requirement in the data at all")
	}
	if described == 0 {
		t.Fatal("no SWE.2 requirement describes a component")
	}

	//	C of the SWE.2 of a subsystem and release, C its components, each
	//	describing another one
	components := map[string]map[string]bool{} //	lproject|release -> components
	for _, c := range storage.SyntheticData.Components {
		if c.Category == "component" {
			k := c.Project + "|" + c.Release
			if components[k] == nil {
				components[k] = map[string]bool{}
			}
			components[k][c.Name] = true
		}
	}
	describing := map[string]map[string]int{} //	lproject|release|library -> component -> SWE.2
	for _, m := range storage.SyntheticData.Requirements {
		if nameOf(m.Level) != "SWE.2" || m.Component == "" {
			continue
		}
		k := m.Project + "|" + m.Release + "|" + m.Library
		if describing[k] == nil {
			describing[k] = map[string]int{}
		}
		describing[k][m.Component]++
	}
	for k, byComponent := range describing {
		project, rest, _ := strings.Cut(k, "|")
		release, _, _ := strings.Cut(rest, "|")
		want := components[project+"|"+release]
		if len(byComponent) != len(want) {
			t.Errorf("%s: SWE.2 describe %d components, the subsystem has %d", k, len(byComponent), len(want))
		}
		for component, n := range byComponent {
			if n != 1 || !want[component] {
				t.Errorf("%s: %d SWE.2 describe %s, want one of a component the subsystem has", k, n, component)
			}
		}
	}
}

// the weights stand 1:2:...:N to each other
//
// Checked on the shares rather than on exact counts: the pattern repeats every
// N(N+1)/2 objects and the ids of one level are not a multiple of that, so the
// last, partial turn of the pattern leaves a remainder.
// @implements TC_77@1.1.1
func Test_TheComponentsCarryTheirShare(t *testing.T) {

	readOnlyData(t, "small")

	//	counted by the component's number, not by its name
	//
	//	A component is component-<rproject>-<subsystem>-<n> since every
	//	subsystem cuts its own, so the weight this checks lives on n. Counting
	//	by name would give the share of one component of one subsystem and
	//	measure the number of subsystems instead of the weighting.
	perComponent := map[int]int{}
	total := 0
	for _, m := range storage.SyntheticData.Requirements {
		if nameOf(m.Level) != "SWE.3" {
			continue
		}
		perComponent[numberIn(m.Component)]++
		total++
	}

	//	the components the subsystem was cut into, not the preset's cap -
	//	small has the one subsystem, see shapeOfSubsystem
	n := shapeOfSubsystem(storage.SyntheticData.Sizes, 1).Components
	slots := float64(n * (n + 1) / 2)

	for i := 1; i <= n; i++ {
		want := float64(i) / slots
		got := float64(perComponent[i]) / float64(total)

		//	one whole pattern of slack, expressed as a share
		slack := 1.5 / slots
		if got < want-slack || got > want+slack {
			t.Errorf("component %d holds %.3f of %d requirements, want %.3f (+-%.3f)",
				i, got, total, want, slack)
		}
	}
}

// a requirement keeps its component across libraries and releases
//
// This is what the running number is for - see serialOf. A running index
// would be counted afresh per snapshot, and the same requirement would move
// from one component to another between two deliveries of the same subsystem.
// Checked by the path, which is the object across the snapshots; the ObjectID
// counts per unit since 2026-10-17 and is 1 in every one of them.
// @implements TC_78@1.1.1
func Test_ARequirementKeepsItsComponent(t *testing.T) {

	readOnlyData(t, "small")

	componentOf := map[string]string{}
	for _, m := range storage.SyntheticData.Requirements {
		if nameOf(m.Level) != "SWE.3" {
			continue
		}
		object := m.Project + "|" + m.ObjectText
		if seen, ok := componentOf[object]; ok {
			if seen != m.Component {
				t.Fatalf("object %s is in %s and in %s", object, seen, m.Component)
			}
			continue
		}
		componentOf[object] = m.Component
	}

	if len(componentOf) == 0 {
		t.Fatal("no SWE.3 requirement in the data at all")
	}
}

// every component a requirement names is one the data actually holds
// @implements TC_80@1.1.1
func Test_EveryComponentNamedExists(t *testing.T) {

	readOnlyData(t, "small")

	known := map[string]bool{}
	for _, c := range storage.SyntheticData.Components {
		known[c.Name] = true
	}

	for _, m := range storage.SyntheticData.Requirements {
		if m.Component == "" {
			continue
		}
		if !known[m.Component] {
			t.Fatalf("requirement %s names %s, which no component is called",
				m.ObjectKey, m.Component)
		}
	}
}

// a component says what it is and which stream it belongs to
//
// Both were empty until the components tab asked for them, and an empty
// column in a table says nothing about whether it was never filled or never
// read.
// @implements TC_74@1.1.1
func Test_AComponentCarriesItsAttributes(t *testing.T) {

	readOnlyData(t, "small")

	if len(storage.SyntheticData.Components) == 0 {
		t.Fatal("no component in the data at all")
	}

	streams := map[string]bool{}
	for _, c := range storage.SyntheticData.Components {
		//	the list holds both levels of the design tree, told apart by
		//	category: the components and the units they are cut into
		if c.Category != "component" && c.Category != "unit" {
			t.Errorf("%s is category %q, want \"component\" or \"unit\"", c.Name, c.Category)
		}
		if nameOf(c.Level) != "SWE.3" {
			t.Errorf("%s is level %q, want \"SWE.3\"", c.Name, nameOf(c.Level))
		}
		//	no stream: a stream separates platforms and the design of a unit
		//	is not cut along that line
		if c.Stream != "" {
			t.Errorf("%s is stream %q, want none", c.Name, c.Stream)
		}
		streams[c.Stream] = true
	}

	//	a unit with the text component/unit, naming its own component
	components := map[string]bool{}
	for _, c := range storage.SyntheticData.Components {
		if c.Category == "component" {
			components[c.Project+"|"+c.Release+"|"+c.Name] = true
		}
	}
	units := 0
	for _, c := range storage.SyntheticData.Components {
		if c.Category != "unit" {
			continue
		}
		units++
		component, unit, ok := strings.Cut(c.Text, "/")
		if !ok || unit != c.Name || !components[c.Project+"|"+c.Release+"|"+component] ||
			!strings.HasPrefix(c.Name, "unit-"+strings.TrimPrefix(component, "component-")+"-") {
			t.Errorf("unit %s of %s %s has the text %q, want its component/%s", c.Name, c.Project, c.Release, c.Text, c.Name)
		}
	}
	if units == 0 {
		t.Error("no unit in the data")
	}
}

// a component is cut into units, and the design is written per unit
// @implements TC_73@1.1.1
func Test_AComponentIsCutIntoUnits(t *testing.T) {

	readOnlyData(t, "small")

	//	the units of each component, within one subsystem and release
	units := map[string]map[string]bool{}
	components := map[string]int{}
	for _, c := range storage.SyntheticData.Components {
		if c.Category == "component" {
			components[c.Name] = numberIn(c.Project)
			continue
		}
		if units[c.Project+"|"+c.Release+"|"+c.Text] == nil {
			units[c.Project+"|"+c.Release+"|"+c.Text] = map[string]bool{}
		}
		units[c.Project+"|"+c.Release+"|"+c.Text][c.Name] = true
	}

	if len(components) == 0 || len(units) == 0 {
		t.Fatal("no components or no units in the data")
	}

	//	the count is the span of the subsystem, capped by the preset
	for name, subsystem := range components {
		shape := shapeOfSubsystem(storage.SyntheticData.Sizes, subsystem)
		want := unitsOfComponent(storage.SyntheticData.Sizes, subsystem, name)
		if want < shape.MinUnits {
			t.Errorf("%s is cut into %d units, below the span %d..%d of subsystem %d",
				name, want, shape.MinUnits, shape.MaxUnits, subsystem)
		}
		if want > shape.MaxUnits {
			t.Errorf("%s is cut into %d units, above the span %d..%d of subsystem %d",
				name, want, shape.MinUnits, shape.MaxUnits, subsystem)
		}
	}
}

// the module of a SWE.3 requirement is its unit, and the artifact says the path
// @implements TC_39@1.3.1
func Test_TheDesignIsWrittenPerUnit(t *testing.T) {

	//	generate and not freshData: the running numbers are the generator's,
	//	kept beside the tree and not in it - see generated
	storage.SyntheticData = storage.SyntheticDataModel{}
	generated := generate(sizesOf(t, "small"), &storage.SyntheticData)
	t.Cleanup(func() { storage.SyntheticData = storage.SyntheticDataModel{} })

	seen := 0
	for _, m := range storage.SyntheticData.Requirements {
		if nameOf(m.Level) != "SWE.3" {
			continue
		}
		if !strings.HasPrefix(m.ModuleID, "unit-") {
			t.Fatalf("SWE.3 requirement %s sits in module %q, want a unit",
				m.ObjectKey, m.ModuleID)
		}
		//	drawn from the running number, not from the ObjectID: that one
		//	counts within the unit, so it is known only once the unit is
		subsystem := numberIn(m.Project)
		serial := generated.serials[m.Organization+"|"+m.Project+"|"+m.ObjectText]
		if m.ModuleID != unitFor(storage.SyntheticData.Sizes, subsystem, m.Component, serial) {
			t.Fatalf("%s is in %s, but unitFor says %s",
				m.ObjectKey, m.ModuleID, unitFor(storage.SyntheticData.Sizes, subsystem, m.Component, serial))
		}
		seen++
	}
	if seen == 0 {
		t.Fatal("no SWE.3 requirement in the data at all")
	}

	//	one artifact per unit, and its path names both levels
	paths := 0
	for _, a := range storage.SyntheticData.Artifacts {
		if nameOf(a.Level) != "SWE.3" {
			continue
		}
		if !strings.HasPrefix(a.ModuleID, "unit-") {
			t.Errorf("artifact %s is for module %q, want a unit", a.Name, a.ModuleID)
		}
		//	the path is the architectural decomposition and ends in the module
		if a.ModulePath == "" ||
			!strings.HasPrefix(a.ModulePath, "system/system-") ||
			!strings.Contains(a.ModulePath, "/components/") ||
			!strings.HasSuffix(a.ModulePath, "/units/"+a.ModuleID) {
			t.Errorf("artifact for %s carries path %q", a.ModuleID, a.ModulePath)
		}
		paths++
	}
	if paths == 0 {
		t.Fatal("no SWE.3 artifact in the data at all")
	}
}

// a unit belongs to one component, and its name says which
//
// "unit-9" alone was a name two components could each answer to, and nothing
// in it said which one was meant. The component's number is in the name now.
// @implements TC_49@1.1.1
func Test_AUnitNamesItsComponent(t *testing.T) {

	readOnlyData(t, "small")

	//	which components a unit name appears under, within one subsystem
	componentsOf := map[string]map[string]bool{}
	for _, c := range storage.SyntheticData.Components {
		if c.Category != "unit" {
			continue
		}

		component := c.Text[:strings.Index(c.Text, "/")]
		want := "unit" + strings.TrimPrefix(component, "component") + "-"
		if !strings.HasPrefix(c.Name, want) {
			t.Errorf("%s belongs to %s but is not named %s...", c.Name, component, want)
		}

		if componentsOf[c.Name] == nil {
			componentsOf[c.Name] = map[string]bool{}
		}
		componentsOf[c.Name][component] = true
	}

	if len(componentsOf) == 0 {
		t.Fatal("no unit in the data at all")
	}

	for unit, components := range componentsOf {
		if len(components) > 1 {
			t.Errorf("%s appears under %d components", unit, len(components))
		}
	}
}

// half the components are written in C, half in Matlab
//
// An odd number rounds down for ".c" and up for ".m", so five components are
// two and three. The suffix is on the unit, which is the file that is written.
// @implements TC_50@1.1.1
func Test_HalfTheComponentsAreWrittenInC(t *testing.T) {

	readOnlyData(t, "small")

	//	the language of each component, taken off the units in it
	languageOfComponent := map[string]map[string]bool{}
	for _, c := range storage.SyntheticData.Components {
		if c.Category != "unit" {
			continue
		}

		component := c.Text[:strings.Index(c.Text, "/")]
		suffix := c.Name[strings.LastIndex(c.Name, "."):]
		if suffix != ".c" && suffix != ".m" {
			t.Fatalf("%s ends in %q, want .c or .m", c.Name, suffix)
		}

		if languageOfComponent[component] == nil {
			languageOfComponent[component] = map[string]bool{}
		}
		languageOfComponent[component][suffix] = true
	}

	if len(languageOfComponent) == 0 {
		t.Fatal("no unit in the data at all")
	}

	inC, inM := 0, 0
	for component, suffixes := range languageOfComponent {
		if len(suffixes) != 1 {
			t.Errorf("%s holds units of %d languages, want one", component, len(suffixes))
			continue
		}
		if suffixes[".c"] {
			inC++
		} else {
			inM++
		}
	}

	//	rounded down for C, up for Matlab, of the one subsystem small has
	components := shapeOfSubsystem(storage.SyntheticData.Sizes, 1).Components
	wantC := components / 2
	wantM := components - wantC
	if inC != wantC || inM != wantM {
		t.Errorf("%d components in C and %d in Matlab, want %d and %d",
			inC, inM, wantC, wantM)
	}
}

// the tests of a unit are written beside it, in the language that tests it
//
// The configuration file says which: C++ tests a unit written in C, TPT one
// written in Matlab. So a SWE.4 testcase is the unit of its requirement
// without its extension, the stream and the extension of the tests of its
// language, and its artifact carries the same path.
// @implements TC_40@1.3.1
func Test_TheTestsSitInTheUnitTheyTest(t *testing.T) {

	readOnlyData(t, "small")

	suffixes := map[string]int{}
	seen := 0
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) != "SWE.3" {
			continue
		}
		for _, tc := range r.TestedBy {
			if nameOf(tc.Level) != "SWE.4 TC" {
				continue
			}

			if tc.Component != r.Component {
				t.Fatalf("testcase %s is in %s, its requirement in %s",
					tc.ObjectKey, tc.Component, r.Component)
			}
			//	one test file per stream, since the stream is part of the
			//	DOORS module
			ext := r.ModuleID[strings.LastIndex(r.ModuleID, "."):]
			language, _ := configured().LanguageOf(ext)
			if want := strings.TrimSuffix(r.ModuleID, ext) + "_" + tc.Stream + language.Test; tc.ModuleID != want {
				t.Fatalf("requirement in %s is tested from %s, want %s",
					r.ModuleID, tc.ModuleID, want)
			}
			//	a testcase carries a stream, the design it tests does not
			//
			//	It used to carry none, as SWE.3 does. The trace filters
			//	testcases on the stream and drops the ones that are not the
			//	platform asked for - a testcase with no stream at all is not
			//	that platform either, so SWE.4 TC was missing from the maturity
			//	table altogether, and SWE.4 TR MiL with it.
			if tc.Stream == "" {
				t.Fatalf("testcase %s carries no stream", tc.ObjectKey)
			}

			suffixes[tc.ModuleID[strings.LastIndex(tc.ModuleID, "."):]]++
			seen++
		}
	}

	if seen == 0 {
		t.Fatal("no SWE.4 testcase under a SWE.3 requirement at all")
	}
	if suffixes[".cpp"] == 0 || suffixes[".tpt"] == 0 {
		t.Errorf("suffixes seen: %v, want both .cpp and .tpt", suffixes)
	}
}

// every artifact carries the name of its level's document
//
// The name is the level table's Artifact - "Requirements SYS.1",
// "Testresults SYS.4 HiL" - and it is a column of the artifacts table.
//
//	It was empty from 2026-09-17 to 2026-10-12, when the string it held was
//	split into category and level and the field was left to the customer. The
//	parameter stayed in the signature of
//	addProjectSystemBaselineArtifactFromObjects and the value was handed in and
//	dropped. Nothing failed: the api tags Name json:"name,omitempty", so an
//	empty name is not an empty value on the wire but no key at all, and the
//	grid draws nothing for a key the row does not have. ci/check.sh dead said
//	"Name is unused" from 2026-10-10 on, one line among 229, and the user found
//	the blank column in the gui.
//
//	Against the level table and not against a list written out here: the name
//	is the level's, so a level added without one has to fail this. Since
//	2026-10-17 it is what the artifact holds and its level's key -
//	"Requirements r1" - and the reporter puts a process's name over the key.
//
// @implements TC_38@2.2.1
func Test_EveryArtifactIsNamedAfterItsLevel(t *testing.T) {

	readOnlyData(t, "small")

	wanted := map[string]string{}
	for _, lvl := range Levels {
		wanted[lvl.Name] = storage.ArtifactName(lvl.Category(), lvl.Key())
	}
	//	and the two modules builders of their own make, since 2026-10-18
	for key, category := range ownArtifacts {
		wanted[nameOf(key)] = storage.ArtifactName(category, key)
	}

	if len(storage.SyntheticData.Artifacts) == 0 {
		t.Fatal("no artifact at all; the check below would pass on nothing")
	}

	seen := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		if a.Name == "" {
			t.Errorf("artifact of %s for %s carries no name", nameOf(a.Level), a.ModuleID)
			continue
		}
		if want := wanted[nameOf(a.Level)]; a.Name != want {
			t.Errorf("artifact of %s for %s is called %q, want %q",
				nameOf(a.Level), a.ModuleID, a.Name, want)
		}
		seen[a.Name]++
	}
	t.Logf("%d names over %d artifacts", len(seen), len(storage.SyntheticData.Artifacts))
}

// the placeholders of a unit: its name without the extension, and the
// extensions of its language in the file
// @implements TC_37@1.3.1, TC_40@1.3.1
func Test_TheUnitPlaceholders(t *testing.T) {

	ctx := buildContext{rprojectNumber: 1, lproject: 1, stream: 2}
	cases := []struct {
		template, unit, want string
	}{
		{"{unit}{unit_ext}", "unit-1-1-1-1.c", "unit-1-1-1-1.c"},
		{"{unit}_stream-{s}{test_ext}", "unit-1-1-1-1.c", "unit-1-1-1-1_stream-2.cpp"},
		{"{unit}_stream-{s}{test_ext}", "unit-1-1-2-1.m", "unit-1-1-2-1_stream-2.tpt"},
		{"{unit}_stream-{s}.xml", "unit-1-1-2-1.m", "unit-1-1-2-1_stream-2.xml"},
		{"src/{unit}{source_ext}", "unit-1-1-2-1.m", "src/unit-1-1-2-1.c"},
		{".../units/{unit}{unit_ext}", "unit-1-1-2-1.m", ".../units/unit-1-1-2-1.m"},
		//	no unit: the placeholders go empty
		{"{component}_stream-{s}.xml", "", "_stream-2.xml"},
	}
	for _, c := range cases {
		if got := fillIn(c.template, ctx, "", c.unit); got != c.want {
			t.Errorf("fillIn(%q, %q) = %q, want %q", c.template, c.unit, got, c.want)
		}
	}
}

// each stream runs half of what the one before it did
//
// Written out as the ids that pass rather than as the formula again, so a
// change to the share has to be made here too.
// @implements TC_90@1.1.1
func Test_EachStreamRunsHalfOfTheOneBefore(t *testing.T) {

	//	two platforms, which is what a share between them needs
	const streams = 2

	//	the MiL results: stream-1 runs everything, stream-2 every second
	mil := Level{PerStream: true, FullStream: 1}
	for id := int64(1); id <= 8; id++ {
		if !inStream(mil, streams, 1, id) {
			t.Errorf("stream-1 skips object %d", id)
		}
		want := id%2 == 0
		if got := inStream(mil, streams, 2, id); got != want {
			t.Errorf("inStream(mil, 2, %d) = %v, want %v", id, got, want)
		}
	}

	//	the system test results the other way round: platform-2 runs everything
	//	and platform-1 half of it
	sys := Level{PerStream: true, FullStream: 2}
	for id := int64(1); id <= 8; id++ {
		if !inStream(sys, streams, 2, id) {
			t.Errorf("platform-2 skips object %d", id)
		}
		want := id%2 == 0
		if got := inStream(sys, streams, 1, id); got != want {
			t.Errorf("inStream(sys, 1, %d) = %v, want %v", id, got, want)
		}
	}
}

// and in the data: a requirement is tested on the half stream or not alike in
// every library and release, and always on the full one
//
// @implements TC_90@1.1.1
func Test_AStreamRunsTheSameInEveryLibrary(t *testing.T) {

	readOnlyData(t, "small")

	type at struct{ project, requirement, level string }
	streams := map[at]map[string]bool{} //	the streams of the first copy seen
	copies, differ := 0, 0
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		here := map[at]map[string]bool{}
		for _, tc := range r.TestedBy {
			lvl := LevelByName()[nameOf(tc.Level)]
			if !lvl.PerStream || tc.Stream == "" {
				continue
			}
			k := at{r.Project, r.ObjectText, nameOf(tc.Level)}
			if here[k] == nil {
				here[k] = map[string]bool{}
			}
			here[k][tc.Stream] = true
		}
		for k, ss := range here {
			copies++
			//	the full stream is the first where the file names none
			fullStream := max(LevelByName()[k.level].FullStream, 1)
			full := false
			for s := range ss {
				if strings.HasSuffix(s, "-"+strconv.Itoa(fullStream)) {
					full = true
				}
			}
			if !full {
				t.Errorf("%s %s: %s on %v, not on its full stream %d", r.Release, r.ObjectText, k.level, sortedKeys(ss), fullStream)
			}
			if before, seen := streams[k]; seen && !maps.Equal(before, ss) {
				differ++
				if differ <= 3 {
					t.Errorf("%s %s in %s: %s on %v, elsewhere on %v", r.Release, r.ObjectText, r.Library, k.level, sortedKeys(ss), sortedKeys(before))
				}
			}
			streams[k] = ss
		}
	})
	if copies == 0 {
		t.Fatal("no test case on a stream")
	}
	if differ > 0 {
		t.Errorf("%d of %d copies run on other streams than another copy of their requirement", differ, copies)
	}
	t.Logf("%d copies of %d requirements and levels, each on the same streams", copies, len(streams))
}

func sortedKeys(m map[string]bool) []string {
	return slices.Sorted(maps.Keys(m))
}

// the MiL results are run on both platforms, the second doing half
//
// On medium: the smaller presets carry no test results at all, because the
// revisions they run through ask for none per testcase.
// @implements TC_91@2.1.1
func Test_TheMilResultsRunOnBothStreams(t *testing.T) {

	readOnlyData(t, "small")

	//	the SWE.3 each stream runs, each once
	//
	//	The requirements and not the results: inStream decides per
	//	requirement, and a requirement delivered in more libraries brings more
	//	results along. Counted in results the second stream ran 58 per cent
	//	once every SWE.1 had a SWE.3 below it, 2026-11-11 - and 48 per cent of
	//	the requirements, which is what the rule says.
	perStream := map[string]map[string]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		for _, tc := range r.TestedBy {
			for _, tr := range tc.ResultOf {
				if nameOf(tr.Level) != "SWE.4 TR MiL" {
					continue
				}
				if tr.Stream == "" {
					t.Fatalf("result %s carries no stream", tr.ObjectKey)
				}
				if !strings.HasSuffix(tr.ModuleID, ".xml") ||
					!strings.Contains(tr.ModuleID, "_"+tr.Stream+".") {
					t.Fatalf("result of %s is reported in %q", tr.Stream, tr.ModuleID)
				}
				if perStream[tr.Stream] == nil {
					perStream[tr.Stream] = map[string]bool{}
				}
				perStream[tr.Stream][r.Project+"|"+r.ObjectText] = true
			}
		}
	}

	if len(perStream) < 2 {
		t.Fatalf("results on %d streams, want %d", len(perStream), storage.SyntheticData.Sizes.Streams)
	}

	//	half, give or take the odd one out
	first, second := len(perStream["stream-1"]), len(perStream["stream-2"])
	if second < first*45/100 || second > first*55/100 {
		t.Errorf("the second stream ran %d of the first's %d, want about half", second, first)
	}

	//	and the artifact says the path
	paths := 0
	for _, a := range storage.SyntheticData.Artifacts {
		if nameOf(a.Level) != "SWE.4 TR MiL" {
			continue
		}
		if !strings.HasPrefix(a.ModulePath, "system/system-") ||
			!strings.HasSuffix(a.ModulePath, "/units/"+a.ModuleID) ||
			!strings.Contains(a.ModulePath, "_"+a.Stream+".") {
			t.Fatalf("artifact for %s carries path %q with stream %q",
				a.ModuleID, a.ModulePath, a.Stream)
		}
		paths++
	}
	if paths == 0 {
		t.Fatal("no MiL artifact in the data at all")
	}
}

// each level sits where the architecture puts it
//
// On medium: the smaller presets carry no test results, and SWE.5 and SWE.6
// are only interesting with the results under them.
// @implements TC_37@1.3.1
func Test_EachLevelSitsWhereTheArchitecturePutsIt(t *testing.T) {

	readOnlyData(t, "small")

	//	what the path of an artifact of that level has to look like
	//
	//	SWE.2 is not among them: it is kept in s-2 and stays in the module the
	//	level table gives it, with no place in the decomposition. The name of
	//	the component it describes is only there for the integration tests
	//	below it.
	wanted := map[string]func(path, module string) bool{
		"SWE.5 TC": func(path, module string) bool {
			return strings.HasSuffix(path, "/components/"+componentOfFile(module)+"/"+module) &&
				strings.HasSuffix(module, ".cpp")
		},
		"SWE.5 TR SiL": func(path, module string) bool {
			return strings.HasSuffix(path, "/components/"+componentOfFile(module)+"/"+module) &&
				strings.HasSuffix(module, ".xml")
		},
		"SWE.6 TC": func(path, module string) bool {
			return strings.HasSuffix(path, "/"+module) &&
				!strings.Contains(path, "/components/") && strings.HasSuffix(module, ".cpp")
		},
		"SWE.6 TR PiL": func(path, module string) bool {
			return strings.HasSuffix(path, "/"+module) &&
				!strings.Contains(path, "/components/") && strings.HasSuffix(module, ".xml")
		},
	}

	seen := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		check, wants := wanted[nameOf(a.Level)]
		if !wants {
			continue
		}

		//	the twenty architecture requirements that describe no component
		//	have no place in the decomposition, and no path
		if a.ModulePath == "" {
			continue
		}
		if !strings.HasPrefix(a.ModulePath, "system/system-") ||
			!strings.Contains(a.ModulePath, "/subsystem/subsystem-") {
			t.Fatalf("%s carries path %q", nameOf(a.Level), a.ModulePath)
		}
		if !check(a.ModulePath, a.ModuleID) {
			t.Fatalf("%s for module %q carries path %q", nameOf(a.Level), a.ModuleID, a.ModulePath)
		}
		seen[nameOf(a.Level)]++
	}

	for name := range wanted {
		if seen[name] == 0 {
			t.Errorf("no artifact of %s in the data at all", name)
		}
	}
}

// only the architecture requirements that describe a component are integrated
// @implements TC_81@1.1.1, TC_82@1.1.1
func Test_TheArchitectureDescribesTheComponents(t *testing.T) {

	readOnlyData(t, "small")

	described := map[string]map[string]bool{}
	withComponent, without := 0, 0
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) != "SWE.2" {
			continue
		}
		if r.Component == "" {
			without++
			for _, tc := range r.TestedBy {
				if nameOf(tc.Level) == "SWE.5 TC" {
					t.Fatalf("SWE.2 requirement %s describes no component but is integrated", r.ObjectKey)
				}
			}
			continue
		}
		withComponent++
		if described[r.Project+"|"+r.Release] == nil {
			described[r.Project+"|"+r.Release] = map[string]bool{}
		}
		described[r.Project+"|"+r.Release][r.Component] = true
	}

	if withComponent == 0 {
		t.Fatal("no SWE.2 requirement describes a component")
	}

	//	N of them describe a component and twenty do not, N being what the
	//	one subsystem of small was cut into
	n := shapeOfSubsystem(storage.SyntheticData.Sizes, 1).Components
	if withComponent*20 != without*n {
		t.Errorf("%d requirements describe a component and %d do not, want %d to %d",
			withComponent, without, n, 20)
	}

	//	and each component is described once per subsystem and release
	for where, components := range described {
		if len(components) != n {
			t.Errorf("%s describes %d components, want %d",
				where, len(components), n)
		}
	}
}

// an artifact says which level made it: as its level the key of that level,
// e.g. r2 for SYS.2
//
//	A key, not a name: nameOf gives back what it does not know, so the key is
//	looked up in the levels themselves. The level that made the artifact is
//	the one its objects carry, read where every object of its module carries
//	the same.
//
// @implements TC_118@1.1.1
func Test_AnArtifactSaysItsLevel(t *testing.T) {

	readOnlyData(t, "small")

	keys := map[string]bool{}
	for _, lvl := range Levels {
		keys[lvl.Key()] = true
	}
	for key := range ownArtifacts {
		keys[key] = true
	}

	levelsOf := map[string]map[string]bool{} //	project|module -> the levels of its objects
	note := func(project, module, level string) {
		k := project + "|" + module
		if levelsOf[k] == nil {
			levelsOf[k] = map[string]bool{}
		}
		levelsOf[k][level] = true
	}
	for _, r := range storage.SyntheticData.Requirements {
		note(r.Project, r.ModuleID, r.Level)
		for _, tc := range r.TestedBy {
			note(tc.Project, tc.ModuleID, tc.Level)
			for _, tr := range tc.ResultOf {
				note(tr.Project, tr.ModuleID, tr.Level)
			}
		}
	}

	checked, example := 0, false
	for _, a := range storage.SyntheticData.Artifacts {
		if !keys[a.Level] {
			t.Fatalf("artifact %s for %s carries %q as its level, no key of a level", a.Name, a.ModuleID, a.Level)
		}
		if levels := levelsOf[a.Project+"|"+a.ModuleID]; len(levels) == 1 {
			if !levels[a.Level] {
				t.Errorf("artifact %s for %s carries %s, its objects %v", a.Name, a.ModuleID, a.Level, slices.Collect(maps.Keys(levels)))
			}
			checked++
		}
		if nameOf(a.Level) == "SYS.2" && a.Level == "r2" {
			example = true
		}
	}
	if checked == 0 {
		t.Fatal("no artifact was checked against its objects")
	}
	if !example {
		t.Error("no artifact of SYS.2 carries r2")
	}
	t.Logf("%d of %d artifacts checked against their objects", checked, len(storage.SyntheticData.Artifacts))
}

// an artifact says what kind of thing it is
//
// Category beside Level, so a reader who does not know the level table can
// still tell a requirement from a test.
//
//	Out of lvl.Kind, which is a typed constant the compiler checks, and not out
//	of any name. That was the point of the change on 2026-09-17: before it, the
//	one string "Requirements SYS.1" was meant to say the kind as well.
//
//	This test also asserted Name == "", "which is the customer's to give", and
//	that was a misunderstanding of the same change: that the category must not
//	come out of the name does not mean the name has to go. It had been
//	"Requirements SYS.1" and the artifacts table has a column for it, 200px
//	wide and blank in every row for the 25 days this test held it that way.
//	Test_EveryArtifactIsNamedAfterItsLevel is the other half now.
//
// @implements TC_38@2.2.1
func Test_AnArtifactSaysItsCategory(t *testing.T) {

	readOnlyData(t, "small")

	//	a testcase level specifies or implements the tests, and the
	//	category says which - one word for both read "Testcase" twice on
	//	SWE.6 until 2026-10-17
	//	the document since 2026-10-19: a test case stands in a test
	//	specification where its procedures are a document of their own, in a
	//	test procedure (a script) otherwise; results in a test report
	wanted := map[Kind]string{
		KindRequirement: "Requirement",
		KindTestcase:    "Testprocedure",
		KindTestresult:  "Testreport",
	}
	wantOf := map[string]string{}
	for _, lvl := range Levels {
		wantOf[lvl.Name] = wanted[lvl.Kind]
	}
	//	the one level whose procedures are a document of their own beside it
	wantOf["SWE.6 TC"] = "Testspecification"
	//	and the one that was built rather than written down
	wantOf["SC"] = "Sourcecode"
	for key, category := range ownArtifacts {
		wantOf[nameOf(key)] = category
	}

	seen := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		if want := wantOf[nameOf(a.Level)]; a.Category != want {
			t.Fatalf("artifact of %s is category %q, want %q", nameOf(a.Level), a.Category, want)
		}
		seen[a.Category]++
	}

	if len(seen) != 7 {
		t.Errorf("categories seen: %v, want all seven", seen)
	}
}

// a baseline exists once under its project
//
// It did not: the levels that sit inside an lproject and still carry release
// baselines - SWE.1, SWE.2 - made a second copy of every release under the
// subsystem. The two were identical in every field, so nothing went wrong and
// nothing said anything either, and the baselines table showed each release
// twice. A release belongs to the vehicle project, a library to the subsystem.
//
// Under its project, and not under its name alone. From 2026-10-11 to
// 2026-12-03 "R110" was the first release of every vehicle project of an
// organization, and "v1.24.03.01" the first library of every subsystem that
// closed one that week, because neither name carried what it belongs to. The
// test said name alone until 2026-10-11, and passed because it ran on "small",
// which has one vehicle project and one subsystem. On "medium" 25 of 105 names
// stood for two baselines each. The names carry their parents' numbers again
// since 2026-12-03, and a store is still free to name its baselines alike.
// @implements TC_21@1.1.1
func Test_ABaselineExistsOnce(t *testing.T) {

	sharedHeavyData(t)

	seen := map[string]*storage.EdgedbBaseline{}
	for _, b := range storage.SyntheticData.Baselines {
		key := b.Organization + "|" + b.Project + "|" + b.Name
		if first, known := seen[key]; known {
			t.Errorf("baseline %s of %s exists twice, both times under %s",
				b.Name, b.Project, first.Project)
			continue
		}
		seen[key] = b
	}

	if len(seen) == 0 {
		t.Fatal("no baseline in the data at all")
	}

	//	which names are subsystems, read off the tree
	//
	//	It asked strings.Contains(b.Project, ".lp-"), which was an answer as
	//	long as a subsystem was called "o-1.rp-1.lp-1". "lproject-1.1.1" says the same
	//	thing in its numbers, and reading those would be the same mistake
	//	one step smaller.
	subsystem := map[string]bool{}
	for _, o := range storage.SyntheticData.Organizations {
		for _, rp := range o.RProjects {
			for _, lp := range rp.LProjects {
				subsystem[lp.Name] = true
			}
		}
	}
	if len(subsystem) == 0 {
		t.Fatal("no subsystem in the data; the check below would pass on nothing")
	}

	//	and it belongs to the side that hands it out
	for _, b := range seen {
		switch b.Category {
		case "release":
			if subsystem[b.Project] {
				t.Errorf("release %s belongs to %s, which is a subsystem", b.Name, b.Project)
			}
		case "library":
			if !subsystem[b.Project] {
				t.Errorf("library %s belongs to %s, which is not a subsystem", b.Name, b.Project)
			}
		}
	}
}

// a library ends inside the release it was made in
//
// A subsystem delivering past the end of a release would be delivering into
// the next one, which is a different thing from what this models. Six
// libraries of two weeks are 84 days of a 90-day release.
// @implements TC_6@1.1.1, TC_21@1.1.1
func Test_ALibraryEndsInsideItsRelease(t *testing.T) {

	readOnlyData(t, "small")

	//	walked from the release, which is the end the link is written at: a
	//	release baseline names the libraries delivered into it. It was a
	//	release name on every library baseline until 2026-10-12.
	seen := 0
	for _, b := range storage.SyntheticData.Baselines {
		if b.Category != "release" {
			continue
		}

		for _, library := range b.ParentOf {
			if library.Category != "library" {
				t.Errorf("release %s delivered %s, which is category %q",
					b.Name, library.Name, library.Category)
				continue
			}
			if library.StartAt < b.StartAt || library.EndAt > b.EndAt {
				t.Errorf("library %s runs %s..%s, its release %s runs %s..%s",
					library.Name, library.StartAt, library.EndAt,
					b.Name, b.StartAt, b.EndAt)
			}
			seen++
		}
	}

	if seen == 0 {
		t.Fatal("no library in the data at all")
	}

	//	and they follow each other from the first day of the release, each
	//	starting the day after the one before ended
	day := func(d string) time.Time {
		x, err := time.Parse("2006-01-02", d)
		if err != nil {
			t.Fatalf("%q is no date", d)
		}
		return x
	}
	for _, b := range storage.SyntheticData.Baselines {
		if b.Category != "release" {
			continue
		}
		byProject := map[string][]*storage.EdgedbBaseline{}
		for _, library := range b.ParentOf {
			byProject[library.Project] = append(byProject[library.Project], library)
		}
		for project, libraries := range byProject {
			slices.SortFunc(libraries, func(x, y *storage.EdgedbBaseline) int { return strings.Compare(x.StartAt, y.StartAt) })
			if libraries[0].StartAt != b.StartAt {
				t.Errorf("%s: the first library of %s starts %s, its release %s", b.Name, project, libraries[0].StartAt, b.StartAt)
			}
			for i := 1; i < len(libraries); i++ {
				if next := day(libraries[i-1].EndAt).AddDate(0, 0, 1); !day(libraries[i].StartAt).Equal(next) {
					t.Errorf("%s: %s starts %s, the one before ended %s", b.Name, libraries[i].Name, libraries[i].StartAt, libraries[i-1].EndAt)
				}
			}
		}
	}

	//	six of 14 days in a release of 90: from its first day, the last
	//	ending inside it
	from, to := timeSpan(0, 90)
	six := librariesEvenlyPerRelease(1, "lproject-x", 6)
	if len(six) != 6 {
		t.Fatalf("%d libraries, want six", len(six))
	}
	for i, library := range six {
		if want := day(from).AddDate(0, 0, 14*i).Format("2006-01-02"); library.StartAt != want {
			t.Errorf("library %d starts %s, want %s", i+1, library.StartAt, want)
		}
		if want := day(library.StartAt).AddDate(0, 0, 13).Format("2006-01-02"); library.EndAt != want {
			t.Errorf("library %d ends %s, want 14 days after its start, %s", i+1, library.EndAt, want)
		}
	}
	if six[5].EndAt > to {
		t.Errorf("the sixth library ends %s, after its release %s", six[5].EndAt, to)
	}
}

// the levels of the vehicle side sit under the system, each in its own place
//
// Not in the decomposition below it: a stakeholder specification is not cut
// into components and units. The number in two of them is filled the way a
// module name is - the function for SYS.1, the subsystem for SYS.3.
// @implements TC_37@1.3.1
func Test_TheVehicleSideSitsUnderTheSystem(t *testing.T) {

	readOnlyData(t, "small")

	wanted := map[string]string{
		"SYS.1":        "/requirements/stakeholder-specification/KuFu-",
		"SYS.2":        "/requirements/specification/Systempflichtenheft",
		"SYS.3":        "/requirements/subsystem/Lastenheft-",
		"VAL.1 TC":     "/testcases/vehicle/KuFu",
		"SYS.5 TC":     "/testcases/system/S-HiL",
		"SYS.4 TC":     "/testcases/integration/G-HiL",
		"VAL.1 TR":     "/testresults/vehicle/KuFu_platform-",
		"SYS.5 TR":     "/testresults/system/S-HiL_platform-",
		"SYS.4 TR HiL": "/testresults/integration/G-HiL_platform-",

		//	what the subsystem keeps for itself - under whichever subsystem it
		//	belongs to, so the number is not in the expectation
		"SYS.3=SWE.1": "/requirements/Lastenheft",
		"SWE.1":       "/requirements/Pflichtenheft",
		"SWE.2":       "/architecture/Architecture",
	}

	seen := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		want, wants := wanted[nameOf(a.Level)]
		if !wants {
			continue
		}

		if !strings.HasPrefix(a.ModulePath, "system/system-") {
			t.Fatalf("%s carries path %q", nameOf(a.Level), a.ModulePath)
		}
		if !strings.Contains(a.ModulePath, want) {
			t.Fatalf("%s carries path %q, want one holding %q", nameOf(a.Level), a.ModulePath, want)
		}

		//	the vehicle side is not in the decomposition
		if strings.Contains(a.ModulePath, "/implementation/") {
			t.Fatalf("%s sits at %q, which is below the implementation", nameOf(a.Level), a.ModulePath)
		}
		//	a result names the platform it ran on, and is kept where that
		//	platform files its reports
		if strings.HasSuffix(nameOf(a.Level), "TR") && !strings.HasSuffix(a.ModulePath, a.Stream) {
			t.Fatalf("%s ran on %s and is reported at %q", nameOf(a.Level), a.Stream, a.ModulePath)
		}
		seen[nameOf(a.Level)]++
	}

	for level := range wanted {
		if seen[level] == 0 {
			t.Errorf("no artifact of %s in the data at all", level)
		}
	}

	//	the number in the name is filled, not left as a pattern
	//
	//	One per function for SYS.1 and one per subsystem for SYS.3. How many
	//	that is depends on the preset - the first vehicle project is cut into
	//	one subsystem - so what is checked is that each number is a number and
	//	that the functions give more than one.
	kufu := map[string]bool{}
	lastenheft := map[string]bool{}
	for _, a := range storage.SyntheticData.Artifacts {
		switch nameOf(a.Level) {
		case "SYS.1":
			kufu[a.ModulePath] = true
		case "SYS.3":
			lastenheft[a.ModulePath] = true
		}
	}

	for _, path := range append(keysOf(kufu), keysOf(lastenheft)...) {
		last := path[strings.LastIndex(path, "-")+1:]
		if _, err := strconv.Atoi(last); err != nil {
			t.Errorf("%q does not end in a number", path)
		}
	}
	if len(kufu) < 2 {
		t.Errorf("%d stakeholder specifications, want one per function", len(kufu))
	}
	if len(lastenheft) < 1 {
		t.Error("no partner specification at all")
	}
}

// a component belongs to a subsystem that exists
//
// It did not: the loop counted the tree out a second time instead of reading
// it, and got both halves wrong. The name was made of the release -
// "R110.lp-1" where an lproject was "LAA1" - and the count of
// subsystems came from a variable the loop that sets it had left behind, so
// the first vehicle project, which has one subsystem, got components for
// three. Every one of the 1650 entries stood under a project that does not
// exist, and nothing said so, because nothing looks a component up by its
// project.
// @implements TC_73@1.1.1
func Test_AComponentBelongsToASubsystemThatExists(t *testing.T) {

	readOnlyData(t, "small")

	subsystems := map[string]bool{}
	releases := map[string]bool{}
	for _, o := range storage.SyntheticData.Organizations {
		for _, rp := range o.RProjects {
			for _, lp := range rp.LProjects {
				subsystems[lp.Name] = true
			}
			for _, r := range rp.Releases {
				releases[r.Name] = true
			}
		}
	}

	if len(subsystems) == 0 || len(storage.SyntheticData.Components) == 0 {
		t.Fatal("no subsystem or no component in the data")
	}

	for _, c := range storage.SyntheticData.Components {
		if !subsystems[c.Project] {
			t.Fatalf("%s of %s belongs to %q, which is no subsystem",
				c.Category, c.Name, c.Project)
		}
		if !releases[c.Release] {
			t.Fatalf("%s of %s carries baseline %q, which is no release",
				c.Category, c.Name, c.Release)
		}
	}
}

// every unit of a component has requirements written for it
//
// Seven of fifty had none, in any library. The component is decided by
// id mod 15 - 15 being the sum of the weights - so the ids inside one
// component are a few residue classes mod 15, and taking those mod the number
// of units reaches every unit only where the two are coprime. component-2 has
// nine units and reached six, component-3 has ten and reached six; the ones
// with eight, eleven and twelve were whole, because those are coprime to 15.
// @implements TC_79@1.1.1
func Test_EveryUnitIsWrittenFor(t *testing.T) {

	readOnlyData(t, "small")

	units := map[string]bool{}
	for _, c := range storage.SyntheticData.Components {
		if c.Category == "unit" {
			units[c.Project+"|"+c.Name] = true
		}
	}

	written := map[string]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) == "SWE.3" {
			written[r.Project+"|"+r.ModuleID] = true
		}
	}

	if len(units) == 0 {
		t.Fatal("no unit in the data at all")
	}

	var empty []string
	for u := range units {
		if !written[u] {
			empty = append(empty, u)
		}
	}
	sort.Strings(empty)

	if len(empty) > 0 {
		t.Errorf("%d of %d units have no requirement in any library: %s",
			len(empty), len(units), strings.Join(empty[:min(6, len(empty))], ", "))
	}
}

// a component holds the units it was cut into
//
// Only from the component down. A link written from both ends is the same
// link said twice, and a json of the pair would not terminate - the same
// reason Requirement fills parentOf and leaves childOf to the reader.
// @implements TC_30@1.1.1, TC_73@1.1.1
func Test_AComponentHoldsItsUnits(t *testing.T) {

	readOnlyData(t, "small")

	components, units := 0, 0
	for _, c := range storage.SyntheticData.Components {
		switch c.Category {
		case "component":
			components++

			subsystem := numberIn(c.Project)
			if len(c.ParentOf) != unitsOfComponent(storage.SyntheticData.Sizes, subsystem, c.Name) {
				t.Errorf("%s holds %d units, it is cut into %d",
					c.Name, len(c.ParentOf), unitsOfComponent(storage.SyntheticData.Sizes, subsystem, c.Name))
			}
			for _, unit := range c.ParentOf {
				if unit.Category != "unit" {
					t.Errorf("%s holds %s, which is a %s", c.Name, unit.Name, unit.Category)
				}
				if unit.Project != c.Project || unit.Release != c.Release {
					t.Errorf("%s holds %s of %s/%s", c.Name, unit.Name, unit.Project, unit.Release)
				}
			}

		case "unit":
			units++
			if len(c.ParentOf) != 0 {
				t.Errorf("unit %s holds %d of its own", c.Name, len(c.ParentOf))
			}
		}
	}

	if components == 0 || units == 0 {
		t.Fatal("no component or no unit in the data")
	}
}

// keysOf is the keys of a set, so a test can walk it.
func keysOf(set map[string]bool) []string {

	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)

	return out
}

// the unit tests outnumber the integration tests
//
//	SWE.4 TC hangs under SWE.3 and SWE.5 TC under SWE.2: the implementation of
//	a subsystem is written per unit and its architecture is the components and
//	twenty more, so the unit tests are the many and the integration tests the
//	few. It used to come out the other way, and then equal, whenever the count
//	of SWE.3 changed.
//
//	Asked of the whole data rather than of one tree: BuildFromLevels makes a
//	builder of its own per call, so a test that walks the feature trees itself
//	gives each of them its own budget and every count comes out multiplied.
//
// @implements TC_65@1.1.1
func Test_TheUnitTestsOutnumberTheIntegrationTests(t *testing.T) {

	readOnlyData(t, "small")

	perLevel := map[string]int{}

	var walk func(r *storage.EdgedbRequirement)
	seen := map[*storage.EdgedbRequirement]bool{}
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true

		perLevel[nameOf(r.Level)]++
		for _, tc := range r.TestedBy {
			perLevel[nameOf(tc.Level)]++
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		walk(r)
	}

	if perLevel["SWE.4 TC"] == 0 || perLevel["SWE.5 TC"] == 0 {
		t.Fatalf("SWE.4 TC %d and SWE.5 TC %d, want both built",
			perLevel["SWE.4 TC"], perLevel["SWE.5 TC"])
	}

	if perLevel["SWE.4 TC"] <= perLevel["SWE.5 TC"] {
		t.Errorf("SWE.4 TC %d and SWE.5 TC %d - the unit tests are the many ones",
			perLevel["SWE.4 TC"], perLevel["SWE.5 TC"])
	}

	t.Logf("SWE.2 %d with SWE.5 TC %d, SWE.3 %d with SWE.4 TC %d",
		perLevel["SWE.2"], perLevel["SWE.5 TC"],
		perLevel["SWE.3"], perLevel["SWE.4 TC"])
}

// componentOfFile is the component a test file of it is named after:
// component-1-1-2_stream-1.cpp is a file of component-1-1-2.
func componentOfFile(file string) string {

	if i := strings.IndexAny(file, "_."); i >= 0 {
		return file[:i]
	}
	return file
}

// ownArtifacts is the artifacts no row of the level table makes, by the key
// they carry and their category: the hazard log, a standard - since
// 2026-10-18, see registerOwn.
var ownArtifacts = map[string]string{
	"h1": "Hazard",
	"n1": "Normative",
}

// a result file names its stream once
//
//	Read off the generated data: the stream came twice,
//	unit-1-1-1-1_HW70_HW70.xml, when the code built the result file from the
//	test file, which carried it already.
//
// @implements TC_41@2.2.1
func Test_AResultFileNamesItsStreamOnce(t *testing.T) {

	data := sharedDataOf(t, "small")

	//	every result file, SYS and SWE alike: a SWE one names its stream, a SYS
	//	one the platform it is written against (the artifact's Platform)
	checked := 0
	for _, a := range data.Artifacts {
		if LevelByName()[nameOf(a.Level)].Kind != KindTestresult {
			continue
		}
		checked++
		delivery := a.Stream
		if delivery == "" {
			delivery = a.Platform
		}
		if delivery == "" {
			t.Errorf("%s names no stream and no platform", a.ModuleID)
			continue
		}
		if n := strings.Count(a.ModuleID, delivery); n != 1 {
			t.Errorf("%s names its stream %s %d times", a.ModuleID, delivery, n)
		}
	}
	if checked == 0 {
		t.Fatal("no result file in small")
	}
}
