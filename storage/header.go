package storage

// The trace table's head of one rproject, as a flat list.
//
//	One column is one row and the head is the rows in order, the way the
//	settings database carries streams, components and variants. Nothing is nested, so a head grows by a row
//	rather than by a field.
//
//	It stood in four places until 2026-10-14 and none could see the others:
//	the HeaderASPICE constant named the columns and their order, ReactTraceRow
//	named the json keys, setValue tied each key to a position, and the
//	viewer's referenceColumns held the names again beside the views each
//	column stands in. All four are one row here.

import (
	"errors"
	"slices"
	"sort"
	"strings"
)

const readHeader = `select Header {
	organization, project, at, name, key, views, prefix, verification_method
} filter .organization = <str>$0
	and .project = <str>$1
order by .at`

// ReadHeader is the head of one rproject, in its order.
//
//	Ordered by At in the query and not afterwards. A set has no order unless
//	one is asked for, so reading first and sorting later is the same work with
//	a chance of being forgotten.
func (s *Storage) ReadHeader(organization, project string) (columns []EdgedbHeader, err error) {

	err = s.client.Query(s.ctx, readHeader, &columns, organization, project)
	if err != nil {
		return nil, err
	}

	return columns, nil
}

// HeaderOfColumns is the header string a flat head spells.
//
//	The comma-separated string is what filterTrace.Header and the viewer read,
//	so the list answers in that shape rather than asking every caller to join
//	it. The keys and the views are read off the list itself, by the callers
//	that need them.
//
//	A level with a comma in it would break the string, and a list is where
//	that first becomes possible - the constant could not hold one. Refused
//	here rather than written out and split wrongly at the far end.
func HeaderOfColumns(columns []EdgedbHeader) (string, error) {

	names := make([]string, 0, len(columns))
	for _, column := range columns {
		if strings.Contains(column.Name, ",") {
			return "", errors.New("error: a header column holds a comma and cannot be joined: name=" + column.Name)
		}
		names = append(names, column.Name)
	}

	return strings.Join(names, ","), nil
}

// ColumnsOfHeader is the flat head of a process header.
//
//	The key says which column and the header says what it calls it; Views and
//	Prefix are looked up by the key, so they are not said twice. At is the
//	place in the list, which is the order the columns run in.
//
//	A key no column has is refused. Such a column would carry cells nothing
//	reads, so the table would draw it empty for every row - which looks like
//	data nobody entered.
func ColumnsOfHeader(header []NamedColumn) ([]EdgedbHeader, error) {

	columns := make([]EdgedbHeader, 0, len(header))

	for at, named := range header {

		column, known := columnOfKey(named.Key)
		if !known {
			return nil, errors.New("error: no column has the key " + named.Key)
		}

		column.At = int64(at)
		column.Name = named.Name

		//	what the column is and what it verifies, both read off the key
		//
		//	Filled here and not stored: they are what the key says, and a
		//	stored copy of that is a second place to keep in step. The client
		//	needs both - the kind to put a column in the right select, the
		//	pairing to find a requirement's tests - and neither should be
		//	worked out by taking a key apart on that side.
		column.Kind = KindOfKey(column.Key).String()
		column.Verifies = VerifiesOfKey(column.Key)

		columns = append(columns, column)
	}

	return columns, nil
}

// ColumnsNamedIn is the columns of a header that a comma-separated list of
// names picks, in the order of the list.
//
//	A name means a column only within a header: it is what that header calls
//	the column. So the names are looked up in the header they come from and
//	nowhere else - ColumnsOfNames looked them up in one table for every
//	process until 2026-10-15, which needed a second spelling of each column
//	for each process that names it otherwise.
//
//	No names is the whole header. A name the header does not have is refused
//	rather than written as a column whose cells nothing reads.
func ColumnsNamedIn(header []NamedColumn, names string) ([]EdgedbHeader, error) {

	if names == "" {
		return ColumnsOfHeader(header)
	}

	picked := make([]NamedColumn, 0, len(header))
	for _, name := range strings.Split(names, ",") {

		found := false
		for _, column := range header {
			if column.Name == name {
				picked = append(picked, column)
				found = true
				break
			}
		}
		if !found {
			return nil, errors.New("error: the header names no column " + name)
		}
	}

	return ColumnsOfHeader(picked)
}

// Head is one project's head: its columns in order, each with the key it is
// and the name the project calls it.
//
//	The one place a name becomes a key. An object carries the name its
//	project's data gives its level, and only that project's head says which
//	column the name means - another project may call r7 "SWE.3", "SWE.3 c"
//	or "LLR". Resolving against a table shared by every project needed every
//	spelling of every process in it, and hid a name the head does not have:
//	the generator wrote "SYS.4 TR" while its head said "SYS.4 TR HiL", and
//	the shared table resolved it anyway.
type Head []EdgedbHeader

// KeyOf is the column this head calls level, by key.
//
//	A level is a name the head gives a column - what a converted project
//	carries - or the key itself, which is what the generated data carries
//	since 2026-10-17: one set for every process, the names put on by the head
//	of the process chosen. A key answers itself where the head has the
//	column.
//
//	"" for a level the head does not name. Such data has no column to go to,
//	and UnmappedLevels says which levels those are, so it is reported rather
//	than dropped without a word.
//
//	A walk over the columns and not a map: a head has twenty of them, and a
//	map built per call would cost more than it saves.
func (head Head) KeyOf(level string) string {

	for _, column := range head {
		if column.Name == level || column.Key == level {
			return column.Key
		}
	}
	return ""
}

// NamesOf is every level an object may store that this head resolves to
// the column with this key - its key and its name - each once.
//
//	Through KeyOf, so a level is named here exactly where KeyOf answers the
//	key for it.
func (head Head) NamesOf(key string) []string {

	var names []string
	for _, column := range head {
		if column.Key != key {
			continue
		}
		for _, name := range []string{column.Key, column.Name} {
			if head.KeyOf(name) == key && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// Has says whether this head has the column with this key.
//
// @implements SR_21@1.3.1
func (head Head) Has(key string) bool {

	for _, column := range head {
		if column.Key == key {
			return true
		}
	}
	return false
}

// LastRequirementLevel is the key of the last requirement level of this head,
// the rN with the greatest N: the level the code is written under, and the
// one the components are counted over. "" where the head has no requirement
// level.
//
//	r7 in every built-in head and in product's, r5 in the head of process &
//	tools.
func (head Head) LastRequirementLevel() string {

	last, deepest := "", 0
	for _, column := range head {
		if n, ok := levelNumber(column.Key); ok && n > deepest {
			last, deepest = column.Key, n
		}
	}
	return last
}

// UnmappedLevels is the levels of the data that the head does not name, with
// how many objects carry each.
//
//	The check a project's data and its head agree. Every object whose level is
//	listed here falls out of every table, chart and filter: its level resolves
//	to no column. Empty where they agree.
//
//	A key the head has no column for is not listed. The generated data
//	carries keys since 2026-10-17 and serves every process, and a process
//	that has no such column - Medical knows no r3 - is not told its data is
//	wrong: the trace walks through the level and no column shows it, the
//	user's call on the day. What is listed is a level that is neither a name
//	of the head nor a key at all.
func (head Head) UnmappedLevels(counted map[string]int) map[string]int {

	unmapped := map[string]int{}
	for level, count := range counted {
		if head.KeyOf(level) != "" {
			continue
		}
		if _, isKey := columnOfKey(level); isKey {
			continue
		}
		unmapped[level] = count
	}
	return unmapped
}

// VerifiesOfKey is the requirement column a test column verifies, by key.
//
//	The V read across. A test column's key is a requirement's key plus what it
//	is - r3tc verifies r3, r7tr verifies r7 - so the pairing is in the key
//	and does not have to be stated twice.
//
//	"" for a requirement column and for what was built: those verify nothing.
//
//	This is what lets a single select offer the requirement levels and the
//	chart still find their tests. Offering the test levels directly would mean
//	two entries per stage once TP and TC are told apart, which is a list
//	nobody can read.
func VerifiesOfKey(key string) string {

	verified, mark, _ := partsOfKey(key)
	if mark == "" {
		return ""
	}
	return verified
}

// UnderOfKey is the column the level of an implementation column is built
// under - r7 for sc1, the code under its detailed design - and "" for a key
// that hangs under none (keyColumns).
func UnderOfKey(key string) string {
	return keyColumns[key].Under
}

// columnOfKey is the column with this key, and whether there is one.
//
//	Views and Prefix, out of keyColumns. No name: a name is what a header
//	calls the column, and ColumnsOfHeader puts it on from there.
func columnOfKey(key string) (EdgedbHeader, bool) {

	column, known := keyColumns[key]
	if !known {
		return EdgedbHeader{}, false
	}
	return EdgedbHeader{Key: key, Views: column.Views, Prefix: column.Prefix,
		VerificationMethod: true}, true
}

// StandsIn says whether the column with this key stands in a view - sys or
// swe, the side of the V - as this head says it.
//
//	The head's views since 2026-12-03, which the configuration sets per
//	column; the key's (keyColumns) where the head has no such column or
//	names no views for it. It read keyColumns alone before, so a view set in
//	the configuration reached the viewer and not the reporter's table.
func (head Head) StandsIn(key, view string) bool {

	views := ""
	for _, column := range head {
		if column.Key == key {
			views = column.Views
			break
		}
	}
	if views == "" {
		views = keyColumns[key].Views
	}
	for _, each := range strings.Split(views, ",") {
		if strings.TrimSpace(each) == view {
			return true
		}
	}
	return false
}

// WriteHeadersOfHierarchy writes the head of every rproject of a tree.
//
//	What the generated tree carries into a branch. CreateSyntheticData puts a
//	head on every rproject and it was dropped on the way in until 2026-10-14:
//	the tree had one and the branch did not, so a reporter on the branch
//	answered the default and one on the tree answered the tree's.
//
//	Here and not in the command that writes generated data, so a test can
//	hold it: a main package cannot be imported, and the walk that wrote the
//	projects' heads could only ever be checked by running it.
//
//	A project with no head is left without a row and reads DefaultHeader. A
//	head naming a key no column has is refused rather than written as a column
//	whose cells nothing reads.
func (s *Storage) WriteHeadersOfHierarchy(organizations []Organization) (written int, err error) {

	for o := 0; o < len(organizations); o++ {
		for p := 0; p < len(organizations[o].RProjects); p++ {

			rproject := &organizations[o].RProjects[p]
			if len(rproject.Header) == 0 {
				continue
			}

			columns, errOfHeader := ColumnsOfHeader(rproject.Header)
			if errOfHeader != nil {
				return written, errOfHeader
			}
			if err = s.WriteHeader(organizations[o].Name, rproject.Name, columns); err != nil {
				return written, err
			}
			written += len(columns)
		}
	}

	return written, nil
}

// SortArtifacts orders artifacts the way the trace table reads them.
//
//	Organization, then project, then the place of the level in that project's
//	head, then baseline, module and revision. The level's place and not its
//	name: the generator writes SYS.1, VAL.1 TC, SYS.2, SYS.5 TC - a level
//	beside the level that verifies it - and no column holds that pairing, so a
//	branch cannot answer in it.
//
//	Per project, which is what headOf is for. The head is a project's own: it
//	says which columns that project has, in which order, and what it calls
//	them. Resolved against a vocabulary shared by every project this would sort
//	by an order nobody's table has, and would miss a project that names a
//	level its own way.
//
//	Levels are only ever compared inside one project, because project is
//	compared first. So the head of either side is the head of both.
//
//	A level the project's head does not name sorts after all of them rather
//	than before, so it shows up at the end instead of silently taking first
//	place.
//
//	headOf is Source.Header and Branch.Header without changing a thing: both
//	answer the columns of one rproject.
//
// @implements SR_39@1.1.1
func SortArtifacts(artifacts []*EdgedbArtifact,
	headOf func(organization, project string) ([]EdgedbHeader, error)) error {

	//	one head per project in this list, read once
	type place struct {
		at    map[string]int
		after int
	}
	heads := map[string]place{}

	headFor := func(organization, project string) (place, error) {

		key := organization + "|" + project
		if known, there := heads[key]; there {
			return known, nil
		}

		columns, err := headOf(organization, project)
		if err != nil {
			return place{}, err
		}

		at := make(map[string]int, len(columns))
		for _, column := range columns {
			at[column.Name] = int(column.At)
		}
		known := place{at: at, after: len(columns)}
		heads[key] = known
		return known, nil
	}

	for _, artifact := range artifacts {
		if _, err := headFor(artifact.Organization, artifact.Project); err != nil {
			return err
		}
	}

	at := func(artifact *EdgedbArtifact) int {

		head := heads[artifact.Organization+"|"+artifact.Project]
		if found, named := head.at[artifact.Level]; named {
			return found
		}
		return head.after
	}

	sort.SliceStable(artifacts, func(i, j int) bool {
		left, right := artifacts[i], artifacts[j]
		if left.Organization != right.Organization {
			return left.Organization < right.Organization
		}
		if left.Project != right.Project {
			return left.Project < right.Project
		}
		if at(left) != at(right) {
			return at(left) < at(right)
		}
		if left.Baseline != right.Baseline {
			return left.Baseline < right.Baseline
		}
		if left.ModuleID != right.ModuleID {
			return left.ModuleID < right.ModuleID
		}
		if left.Revision != right.Revision {
			return left.Revision < right.Revision
		}
		return left.Name < right.Name
	})

	return nil
}

// LevelKind is what a level is in the process.
//
//	Five, where the storage has three tables. A test level has two columns on
//	the left of the result - the test case, which the results hang on, and
//	the test procedure, which a contractor delivers where testing is let as
//	a work package - and both are Testcase objects, same table and same
//	shape, told apart by their level. TC and TP since 2026-10-19; they were
//	TI and TS, the names turned round, and nothing in what they do changed. And the levels at the bottom of the V are not requirements:
//	source code, object code, mechanics and hardware are what was built.
//
//	So ReadTypes cannot carry this and does not have to: it answers which
//	table to read. This answers what the column is.
//
//	Not the Kind of levels.go, which is the generator's and names which of the
//	three tables a level builds - the same question ReadTypes asks. Named
//	apart here rather than reused, because reusing it would have made the
//	generator build two tables where there is one.
type LevelKind int

const (
	LevelUnknown LevelKind = iota
	LevelRequirement

	//	what was built: SC-C, SC-M, OC, MECH, HW
	//
	//	The name is provisional. These are the bottom of the V and they are
	//	not requirements - which is all that is settled.
	LevelImplementation

	LevelTestprocedure
	LevelTestcase
	LevelTestresult

	//	a hazard or a measure that controls one, h1 and h2 - its own type
	//	since 2026-10-18, see Hazard in default.gel
	LevelHazard

	//	a clause of a normative document, n1 - its own type since
	//	2026-10-18, see Normative in default.gel
	LevelNormative

	//	the documents, d1: every file is a work product on it, and what a
	//	file holds is on the level its paths name. No objects of its own.
	LevelDocument
)

// String is the kind as it is written down.
func (kind LevelKind) String() string {

	switch kind {
	case LevelRequirement:
		return "requirement"
	case LevelImplementation:
		return "implementation"
	case LevelTestprocedure:
		return "testprocedure"
	case LevelTestcase:
		return "testcase"
	case LevelTestresult:
		return "testresult"
	case LevelHazard:
		return "hazard"
	case LevelNormative:
		return "normative"
	case LevelDocument:
		return "document"
	}
	return "unknown"
}

// KindOfKey is what a column is, read off its key.
//
//	The one place a key is read, and the key is the only thing read: a name
//	belongs to the project, which calls its levels what its data calls them.
//	Until 2026-10-15 this was " TR" and " TC" found in the name, which is why
//	TP and TC said nothing when they arrived.
//
//	The key is read whole, by partsOfKey:
//
//	    r<n>        a requirement, which is the V's left side
//	    r<n>tc      a test case, verifying r<n> - what the results hang on
//	    r<n>tp      a test procedure, verifying r<n> - how a contractor runs it
//	    r<n>tr      a result, verifying r<n>
//	    sc<n> oc<n> mech<n> hw<n>
//	                what was built
//	    h<n>        a hazard or a measure that controls one
//	    n<n>        a clause of a normative document
//	    d<n>        the documents, the files themselves
//
//	Anything else is unknown, the empty key too. Until 2026-10-18 a key was
//	searched for tr, ts and ti anywhere in it and taken for what was built
//	where none was found, so a key nobody had thought of was something: risk1
//	a requirement, hl1 and epic1 built, matrix1 a result. A key that is to
//	mean something new is a new line here.
//
// @implements SR_67@1.1.1
func KindOfKey(key string) LevelKind {

	if number, found := strings.CutPrefix(key, "h"); found && allDigits(number) {
		return LevelHazard
	}
	if number, found := strings.CutPrefix(key, "n"); found && allDigits(number) {
		return LevelNormative
	}
	if number, found := strings.CutPrefix(key, "d"); found && allDigits(number) {
		return LevelDocument
	}

	verified, mark, built := partsOfKey(key)
	switch {
	case built:
		return LevelImplementation
	case verified == "":
		return LevelUnknown
	case mark == "tr":
		return LevelTestresult
	case mark == "tp":
		return LevelTestprocedure
	case mark == "tc":
		return LevelTestcase
	}

	return LevelRequirement
}

// builtPrefixes are the keys of what was built, before their number.
var builtPrefixes = []string{"sc", "oc", "mech", "hw"}

// partsOfKey takes a key apart: the requirement key it is or verifies and
// its test mark, or that it is what was built. Nothing for a key that is
// none of them.
//
//	r7tc is r7 and tc, r7 is r7 and no mark, hw1 is built. The number is one
//	or more digits; whether a column has it is keyColumns' question, not this.
func partsOfKey(key string) (verified, mark string, built bool) {

	for _, prefix := range builtPrefixes {
		if number, found := strings.CutPrefix(key, prefix); found && allDigits(number) {
			return "", "", true
		}
	}

	number, found := strings.CutPrefix(key, "r")
	if !found {
		return "", "", false
	}
	for _, each := range []string{"tp", "tc", "tr"} {
		if digits, marked := strings.CutSuffix(number, each); marked {
			number, mark = digits, each
			break
		}
	}
	if !allDigits(number) {
		return "", "", false
	}
	return "r" + number, mark, false
}

// allDigits says whether s is one or more ASCII digits.
func allDigits(s string) bool {

	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// KindOfColumn is what the column with this key is.
//
//	What a filter carries since the viewer sends a key. A key no column has
//	is unknown: KindOfKey reads the mark and
//	would call "SYS.1" something that was built, so a name sent where a key
//	belongs would pass as one.
func KindOfColumn(key string) LevelKind {

	if _, known := columnOfKey(key); !known {
		return LevelUnknown
	}

	return KindOfKey(key)
}

// IsTestcase says whether a kind is a testcase, as specified or as
// implemented.
//
//	Both are Testcase objects and hang from a requirement the same way, so
//	what selects the requirements a test was written for selects them for
//	either.
func (kind LevelKind) IsTestcase() bool {
	return kind == LevelTestprocedure || kind == LevelTestcase
}

// IsTest says whether this kind is a test of any of the three kinds: a test
// case, a test procedure or a test result - what the tests tab makes rows of.
func (kind LevelKind) IsTest() bool {
	return kind.IsTestcase() || kind == LevelTestresult
}

// keyColumns is every column there is, by key, with what belongs to it.
//
//	The vocabulary, and the only list of every column there is. No order:
//	the order is a header's, and a project's head says it. No
//	names: a name is what a header calls a column, so it stands in the header
//	and in the project's head, and a name means a column only there - see
//	Head. This table was headerColumns until 2026-10-15, keyed on the name,
//	and needed eight second spellings so the names of HeaderASPICE resolved.
//
//	Two things hang on a column and neither can be read off a name:
//
//	The key is the V-model position. r3 is verified by r3tp, r3tc and r3tr,
//	r5 by r5tp, r5tc and r5tr: the requirement columns run down the left of
//	the V as r1 to r7 and the tests come back up the right, each paired with
//	what it verifies.
//
//	Views is which side of the V the column stands on. r4 is the system
//	requirement that becomes the software one and stands in both; rename a
//	key to bridge1 and a views-from-the-key would drop the column out of
//	every narrowed view with nothing to say why.
//
//	Prefix is what the project calls the work product of the column -
//	Lastenheft at r2, Pflichtenheft at r3. Empty where there is none.
type keyColumn struct {
	Views  string
	Prefix string

	//	the column it hangs under in the trace, by key - r5 under r4, r7
	//	under r5: the trace direction, which is not the order of the columns
	//	(see KeyIsBelow); "" for a root and for a column no trace runs to
	Under string
	//	whether it is delivered per library, so that an object of it with no
	//	library is in no baseline - see InNoBaseline
	PerLibrary bool
	//	whether it is code that is built, as sc1 and oc1 are and hw1 not
	Built bool
}

var keyColumns = map[string]keyColumn{

	//	above the V: the hazards and the measures that control them, which
	//	ask for SYS.1 requirements. risk is their view and theirs alone: the
	//	viewer joins views, RISK+SYS, so a hazard's row runs down to the test
	//	results of the system side without those standing in risk as well -
	//	they did for a day, and SYS+SWE drew the hazard columns.
	"h1": {Views: "risk"},
	"h2": {Views: "risk"},

	//	beside the V: the clauses of the standards a project chose to meet,
	//	addressed by columns of any side. norm is a view no trace table
	//	offers - the compliance tab reads its clauses.
	"n1": {Views: "norm"},

	//	the documents, which the extractor writes each file to: no view, so
	//	no trace table has a column of them
	"d1": {},

	//	down the left of the V: the requirements
	"r1": {Views: "sys", Prefix: "KuFu"},
	"r2": {Views: "sys", Prefix: "LH", Under: "r1"},
	"r3": {Views: "sys", Prefix: "PH", Under: "r2"},
	"r4": {Views: "sys,swe", Prefix: "CR", Under: "r3"},
	"r5": {Views: "swe", Prefix: "SR", Under: "r4"},
	"r6": {Views: "swe", Prefix: "AR", Under: "r5"},
	"r7": {Views: "swe", Under: "r5", PerLibrary: true},

	//	the bottom of the V: what is built
	"sc1":   {Views: "swe", Under: "r7", PerLibrary: true, Built: true},
	"oc1":   {Views: "swe", Under: "r7", PerLibrary: true, Built: true},
	"mech1": {Views: "swe"},
	"hw1":   {Views: "swe"},

	//	up the right of the V: the tests, each paired with what it verifies
	"r7tp": {Views: "swe"},
	"r7tc": {Views: "swe", Under: "r7", PerLibrary: true},
	"r7tr": {Views: "swe", Under: "r7tc", PerLibrary: true},
	"r6tp": {Views: "swe"},
	"r6tc": {Views: "swe", Under: "r6", PerLibrary: true},
	"r6tr": {Views: "swe", Under: "r6tc", PerLibrary: true},
	"r5tp": {Views: "swe", Under: "r5", PerLibrary: true},
	"r5tc": {Views: "swe", Under: "r5", PerLibrary: true},
	"r5tr": {Views: "swe", Under: "r5tc", PerLibrary: true},
	"r3tp": {Views: "sys"},
	"r3tc": {Views: "sys", Under: "r3"},
	"r3tr": {Views: "sys", Under: "r3tc"},
	"r2tp": {Views: "sys"},
	"r2tc": {Views: "sys", Under: "r2"},
	"r2tr": {Views: "sys", Under: "r2tc"},
	"r1tp": {Views: "sys"},
	"r1tc": {Views: "sys", Under: "r1"},
	"r1tr": {Views: "sys", Under: "r1tc"},
}

// Verified says whether the requirements of the column with this key are
// verified - see EdgedbHeader.VerificationMethod. true for a key the head
// does not have: nothing says otherwise.
func (head Head) Verified(key string) bool {

	for _, column := range head {
		if column.Key == key {
			return column.VerificationMethod
		}
	}
	return true
}
