//go:build unit

package storage

import "sync"

// allColumns is every column there is, each under one name, for the tests.
//
//	It was MaxHeader in the package until 2026-10-15: the vocabulary as an
//	ordered list, which nothing outside the tests read once LevelOrder had no
//	caller left. keyColumns is the vocabulary; this gives each of its keys a
//	name the tests can write, the specifications among them - "SWE.4 TP",
//	which HeaderASPICE has no column for. HeaderASPICE said "SWE.4 TC" for
//	r7tc until 2026-10-17 and says "SWE.4 TC" now, as this list does. Test_
//	AllColumnsAreTheVocabulary holds the two together.
var allColumns = []NamedColumn{
	{Key: "h1", Name: "Hazard"},
	{Key: "h2", Name: "Measure"},
	{Key: "n1", Name: "Normative"},
	{Key: "d1", Name: "DOC"},
	{Key: "r1", Name: "SYS.1"},
	{Key: "r2", Name: "SYS.2"},
	{Key: "r3", Name: "SYS.3"},
	{Key: "r4", Name: "SYS.3=SWE.1"},
	{Key: "r5", Name: "SWE.1"},
	{Key: "r6", Name: "SWE.2"},
	{Key: "r7", Name: "SWE.3"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "mech1", Name: "MECH"},
	{Key: "hw1", Name: "HW"},
	{Key: "r7tp", Name: "SWE.4 TP"},
	{Key: "r7tc", Name: "SWE.4 TC"},
	{Key: "r7tr", Name: "SWE.4 TR MiL"},
	{Key: "r6tp", Name: "SWE.5 TP"},
	{Key: "r6tc", Name: "SWE.5 TC"},
	{Key: "r6tr", Name: "SWE.5 TR SiL"},
	{Key: "r5tp", Name: "SWE.6 TP"},
	{Key: "r5tc", Name: "SWE.6 TC"},
	{Key: "r5tr", Name: "SWE.6 TR PiL"},
	{Key: "r3tp", Name: "SYS.4 TP"},
	{Key: "r3tc", Name: "SYS.4 TC"},
	{Key: "r3tr", Name: "SYS.4 TR HiL"},
	{Key: "r2tp", Name: "SYS.5 TP"},
	{Key: "r2tc", Name: "SYS.5 TC"},
	{Key: "r2tr", Name: "SYS.5 TR"},
	{Key: "r1tp", Name: "Vehicle TP"},
	{Key: "r1tc", Name: "VAL.1 TC"},
	{Key: "r1tr", Name: "VAL.1 TR"},
}

// testVocabulary is every name the tests spell a column with.
//
//	The generator's head and allColumns, so a test may write "SWE.4 TP" for
//	r7tp as well as every name of the head. Production has no such list: a name means a column
//	only in the head of its own project. The tests build their heads out of
//	this one - see headerOf - and resolve their names through it.
func testVocabulary() []NamedColumn {
	return append(append([]NamedColumn{}, SyntheticHeader...), allColumns...)
}

var testHead = sync.OnceValue(func() Head {

	columns, err := ColumnsOfHeader(testVocabulary())
	if err != nil {
		panic(err)
	}
	return columns
})

// columnKey is the column a name of the tests' vocabulary means.
func columnKey(name string) string {
	return testHead().KeyOf(name)
}
