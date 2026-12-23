//go:build unit

package routers

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// the columns of every process header, which is what the gui can offer
//
//	Every process header: the viewer offers the columns of the head it was
//	given, and a header is a subset of the vocabulary with names of its own.
//	Read from Processes since 2026-10-18 - the list written out here had no
//	industrial, which came in that day.
func columnsTheGuiCanOffer(t *testing.T) []model.EdgedbHeader {

	var columns []model.EdgedbHeader
	for _, process := range model.Processes {
		of, err := model.ColumnsOfHeader(process.Header)
		if err != nil {
			t.Fatalf("ColumnsOfHeader: %v", err)
		}
		columns = append(columns, of...)
	}
	return columns
}

// Every level the gui can offer answers one table.
//
//	The selects are derived from the head since 2026-10-15, and what they send
//	is the column's key since the same day. So the question is asked of the
//	key: every column of every process header answers exactly one table, and
//	a requirement column the tests tab offers has a testcase column and a
//	result column to resolve to.
//
//	The fault it is for: /maturity/states validates no level. It hands the key
//	to TypesOfKey and counts whatever comes back, so a key that resolves to no
//	type answers an empty chart rather than an error - the quiet kind.
func Test_EveryLevelTheGuiCanOfferAnswersOneTable(t *testing.T) {

	columns := columnsTheGuiCanOffer(t)

	one := func(types model.ReadTypes) bool {
		return types == model.TypeRequirement ||
			types == model.TypeTestcase ||
			types == model.TypeTestresult ||
			types == model.TypeHazard ||
			types == model.TypeNormative ||
			types == model.TypeCode
	}

	for _, column := range columns {
		if got := model.TypesOfKey(column.Key); !one(got) {
			t.Errorf("the gui can offer %q (%s) and TypesOfKey calls it %v, not one table",
				column.Key, column.Name, got)
		}
	}

	//	and a requirement column with tests resolves to both of them
	//
	//	Which is what the tests tab needs: it offers the requirement column and
	//	the TP/TC/TR switch picks one of its paired columns, so a column offered
	//	there without one of the two is a switch position that asks for
	//	nothing.
	verified := map[string]bool{}
	for _, column := range columns {
		if column.Verifies != "" {
			verified[column.Verifies] = true
		}
	}

	for _, column := range columns {
		if column.Kind != model.LevelRequirement.String() || !verified[column.Key] {
			continue
		}

		var cases, results int
		for _, test := range columns {
			if test.Verifies != column.Key {
				continue
			}
			switch model.TypesOfKey(test.Key) {
			case model.TypeTestcase:
				cases++
			case model.TypeTestresult:
				results++
			}
		}
		if cases == 0 {
			t.Errorf("%q (%s) is offered on the tests tab and has no testcase column",
				column.Key, column.Name)
		}
		if results == 0 {
			t.Errorf("%q (%s) is offered on the tests tab and has no result column",
				column.Key, column.Name)
		}
	}
}

// and what it refuses
//
//	A testresult column was refused here until 2026-12-09; the tests tab
//	makes a row of each result since. hw1 is an implementation nothing makes yet,
//	where sc1 has its functions and the code tab since 2026-11-11, oc1 since
//	2026-12-19. The rest
//	are the shapes a mistake takes: a name where a key belongs - SYS.1, and the three groups the route translated
//	until 2026-10-15 - the wrong case, and the star that means "every one" for
//	the other filters and names no column.
func Test_TheGuardRefusesWhatHasNoRows(t *testing.T) {

	//	HeaderASPICE and what was built, so what is refused is refused for
	//	what it is and not for being missing from the head
	head, err := model.ColumnsOfHeader(append(append([]model.NamedColumn{}, model.HeaderASPICE...),
		model.NamedColumn{Key: "sc1", Name: "SC"}, model.NamedColumn{Key: "hw1", Name: "HW"}))
	if err != nil {
		t.Fatalf("ColumnsOfHeader: %v", err)
	}

	for _, level := range []string{
		"", "hw1",
		"SYS.1", "SWE.4 TC", "SYS", "SWE", "SYS+SWE", "R1", "r8", "*",
	} {
		if answersLevel(head, level) {
			t.Errorf("%q passes the guard and has no rows", level)
		}
	}
}

// and a column the project's head does not have
//
//	Nothing of the project resolves to it, so it would answer an empty table.
//	HeaderASPICE takes the C branch of SWE.3 and not the modelled one.
//
// @implements TC_120@3.1.1
func Test_TheGuardRefusesAColumnTheHeadDoesNotHave(t *testing.T) {

	head, err := model.ColumnsOfHeader(model.HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader: %v", err)
	}

	for _, key := range []string{"r7", "sc1", "oc1"} {
		if !answersLevel(head, key) {
			t.Errorf("%q is in HeaderASPICE and was refused", key)
		}
	}
	for _, key := range []string{"hw1", "mech1"} {
		if answersLevel(head, key) {
			t.Errorf("%q is not in HeaderASPICE and passes the guard", key)
		}
	}
}
