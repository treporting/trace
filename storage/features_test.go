//go:build unit

package storage

import (
	"strings"
	"testing"
)

// a requirement carries its features one per line
//
//	Measured in the real data on 2026-10-06: of 5300 requirements in SR at
//	revision "0.107,", 1823 carry more than one and the widest carries 27.
//	Separated by a newline, never by a comma - the names hold spaces, umlauts
//	and apostrophes.
func Test_FeaturesOfSplitsOnTheNewline(t *testing.T) {

	for _, f := range []struct {
		name  string
		field string
		want  []string
	}{
		{"einer", "EA Fahren", []string{"EA Fahren"}},
		{"zwei", "EA Fahren\nEA Bremsen", []string{"EA Fahren", "EA Bremsen"}},
		{"with Leerzeichen um die Zeile", " EA Fahren \n\tEA Bremsen\t", []string{"EA Fahren", "EA Bremsen"}},
		{"leere Zeile dazwischen", "EA Fahren\n\nEA Bremsen", []string{"EA Fahren", "EA Bremsen"}},
		{"keiner", "", []string{EntryEmpty}},
		{"nur Leerraum", "  \n\t", []string{EntryEmpty}},
		//	a comma is part of the name, not a separator - the real data has
		//	none, and the names are prose
		{"Komma im Namen", "EA Fahren, schnell", []string{"EA Fahren, schnell"}},
	} {
		got := EntriesOf(f.field)
		if strings.Join(got, "|") != strings.Join(f.want, "|") {
			t.Errorf("%s: %q gives %v, want %v", f.name, f.field, got, f.want)
		}
	}
}

// the one that name asked for, not a prefix of another
//
//	The generated data already holds feature-1.1 beside feature-1.10 to
//	feature-1.15, so Contains and HasPrefix both answer the wrong question.
//	The function filter compared with HasPrefix until 2026-10-08 and name
//	switched off, so nobody saw it.
//
// @implements TC_19@1.1.1
func Test_FilterWantedIsNotAPrefixTest(t *testing.T) {

	field := "feature-1.10\nfeature-2.3"

	for _, f := range []struct {
		wanted string
		want   bool
	}{
		{"feature-1.10", true},
		{"feature-2.3", true},
		//	the one the whole-field comparisons used to get wrong: a prefix of
		//	an entry is not an entry
		{"feature-1.1", false},
		{"feature-2", false},
		{"feature", false},
		//	and the field itself is not one of its entries
		{"feature-1.10\nfeature-2.3", false},
	} {
		if got := FilterWanted(field, f.wanted); got != f.want {
			t.Errorf("FilterWanted(%q, %q) = %v, want %v", field, f.wanted, got, f.want)
		}
	}
}

// a requirement without a feature answers to EntryEmpty
//
//	The gui offers that entry so the requirements written without a link to the
//	level above them can be picked at all. It needs no case of its own in
//	FilterWanted: an object with an empty field is kept whatever name asked for,
//	and one that has entries answers to no "EMPTY" - so the entry selects
//	exactly the objects that carry none.
func Test_AFeaturelessRequirementIsEmpty(t *testing.T) {

	if !FilterWanted("", EntryEmpty) {
		t.Error("a requirement with no feature does not answer to " + EntryEmpty)
	}
	if FilterWanted("EA Fahren", EntryEmpty) {
		t.Error("a requirement with a feature answers to " + EntryEmpty)
	}
}

// the three cases of FilterWanted, and nothing else
//
//	One rule for priority and stream since 2026-10-10, and for function and
//	feature before that - those two moved to FilterWantedEntry, which is the
//	test below. It replaced three rules: priority had both exceptions written
//	out, feature had neither, and function compared with strings.HasPrefix.
//
//	The second case is why priority and stream stayed: their lists hold no
//	EMPTY, so an object carrying none is reachable through no filter value at
//	all and dropping it loses the row rather than narrowing it.
func Test_FilterWantedHasThreeCases(t *testing.T) {

	for _, f := range []struct {
		name   string
		field  string
		wanted string
		want   bool
	}{
		//	no filter is every one of them
		{"nothing asked", "feature-1.1", "", true},
		{"star asked", "feature-1.1", "*", true},
		{"nothing asked of nothing", "", "", true},

		//	an object that carries none is kept, whatever name asked
		{"no value, a feature asked", "", "feature-1.1", true},
		{"no value, a priority asked", "", "high", true},

		//	and otherwise equality per entry
		{"the entry itself", "high", "high", true},
		{"another entry", "high", "low", false},
		{"one of several", "function-1\nfunction-2", "function-2", true},
		{"none of several", "function-1\nfunction-2", "function-3", false},
	} {
		if got := FilterWanted(f.field, f.wanted); got != f.want {
			t.Errorf("%s: FilterWanted(%q, %q) = %v, want %v",
				f.name, f.field, f.wanted, got, f.want)
		}
	}
}

// FilterWantedEntry, for the two whose list offers EntryEmpty
//
//	feature and function are offered with EMPTY at the head of the list, so
//	"carries none" is a choice there and a name has to mean that name. Under
//	FilterWanted an object carrying none was kept whatever was asked, so the
//	EMPTY row stood in among the rows of every feature ever picked: measured
//	on the tiny data, asking the features tab for feature-1.1 answered 140
//	rows of which 33 carry no feature at all.
//
// @implements TC_18@1.1.1, TC_20@1.1.1
func Test_FilterWantedEntry_AChosenNameMeansThatName(t *testing.T) {

	for _, f := range []struct {
		name   string
		field  string
		wanted string
		want   bool
	}{
		//	no filter is every one of them, as before
		{"nothing asked", "feature-1.1", "", true},
		{"star asked", "feature-1.1", "*", true},
		{"nothing asked of nothing", "", "", true},

		//	this is the case that changed
		{"no value, a feature asked", "", "feature-1.1", false},
		{"no value, a function asked", "", "function-1", false},

		//	EMPTY is the entry that asks for them, and only for them
		{"no value, EMPTY asked", "", EntryEmpty, true},
		{"a feature, EMPTY asked", "feature-1.1", EntryEmpty, false},
		{"one of several, EMPTY asked", "feature-1.1\nfeature-2.1", EntryEmpty, false},
		{"a blank line only, EMPTY asked", "\n", EntryEmpty, true},

		//	and otherwise equality per entry, as before
		{"the entry itself", "feature-1.1", "feature-1.1", true},
		{"another entry", "feature-1.1", "feature-1.2", false},
		{"not a prefix test", "feature-1.1", "feature-1.10", false},
		{"one of several", "function-1\nfunction-2", "function-2", true},
		{"none of several", "function-1\nfunction-2", "function-3", false},
	} {
		if got := FilterWantedEntry(f.field, f.wanted); got != f.want {
			t.Errorf("%s: FilterWantedEntry(%q, %q) = %v, want %v",
				f.name, f.field, f.wanted, got, f.want)
		}
	}
}

// the two rules differ only over an object that carries no entry
//
//	Where they agree, the one that is called does not matter and a call site
//	can be read without knowing which it is. They differ in two shapes, and
//	both are an object whose field holds no entry:
//
//	  a name asked for   FilterWanted keeps it, which is what put the EMPTY
//	                     row in among the rows of every feature. The new rule
//	                     drops it, because EMPTY is the entry that asks for it.
//	  EMPTY asked for    a field holding nothing but a newline is not "" and
//	                     carries no entry either. FilterWanted compares the
//	                     whole field, so such an object answered to no filter
//	                     value at all - not to a name and not to EMPTY. This
//	                     test found that, and the new rule reads ListOf, which
//	                     leaves blank entries out.
func Test_FilterWantedEntry_DiffersOnlyOverACarrierOfNone(t *testing.T) {

	fields := []string{"", "\n", "feature-1.1", "feature-1.1\nfeature-2.1", "high"}
	wanteds := []string{"", "*", EntryEmpty, "feature-1.1", "feature-2.1", "high", "low"}

	for _, field := range fields {
		for _, wanted := range wanteds {
			plain := FilterWanted(field, wanted)
			entry := FilterWantedEntry(field, wanted)
			if plain == entry {
				continue
			}

			if len(ListOf(field)) != 0 || !FilterChosen(wanted) {
				t.Errorf("FilterWanted(%q, %q) = %v and FilterWantedEntry = %v, "+
					"which is a difference over an object that carries an entry",
					field, wanted, plain, entry)
			}
		}
	}
}

// a feature with no object on a level has no cell there, and not a count of
// none
//
//	A cell counts its objects per state - "draft=1, missingLink=1" - and has
//	no total that could be zero. feature-b has no SYS.2, so its row says
//	nothing under SYS.2, in the table and in its json.
//
// @implements TC_15@2.1.1
func Test_AFeatureWithNothingOnALevelHasNoCellThere(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SYS.1,SYS.2")

	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2",
		MStatus: "approved", MFeature: "feature-a"}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
		MStatus: "approved", MFeature: "feature-a", ParentOf: []*EdgedbRequirement{lh1}}
	kf2 := &EdgedbRequirement{ObjectKey: "KF-2", ModuleID: "module-SYS.1", ObjectID: 2, Level: "SYS.1",
		MStatus: "draft", MFeature: "feature-b"}

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessRequirements(false, &out, []*EdgedbRequirement{kf1, kf2}, filterTrace, "feature")

	rows := map[string]ReactTraceRow{}
	for _, row := range WriteMaturityToObjectJson(&out, out.Header, ShapeTotals).Rows {
		rows[row.Feature] = row
	}
	if len(rows) != 2 {
		t.Fatalf("rows %v, want one per feature", rows)
	}

	sys2 := columnKey("SYS.2")
	if rows["feature-a"].Cells[sys2] == "" {
		t.Errorf("feature-a has nothing under SYS.2, want LH-1 counted")
	}
	if cell := rows["feature-b"].Cells[sys2]; cell != "" {
		t.Errorf("feature-b has %q under SYS.2, where it has no object", cell)
	}
	answer, err := rows["feature-b"].MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(answer), `"`+sys2+`"`) {
		t.Errorf("feature-b answers %s, with a cell under SYS.2", answer)
	}
}
