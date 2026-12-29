package storage

import (
	"slices"
	"strings"
)

// CodeInTrace is a function of the code tab: the requirements it implements,
// as the tree reached them, and everything that stands above those.
type CodeInTrace struct {
	Code *EdgedbCode

	//	the SWE.3 it implements, each once
	Designs []*EdgedbRequirement

	//	SWE.2 up to SYS.1, every requirement on a way down to one of them,
	//	each once
	Above []*EdgedbRequirement

	//	the same function on the other level of code: the object code built
	//	from the source code, and the other way round - see JoinLevelsOfCode
	OtherLevels []*EdgedbCode
}

// JoinLevelsOfCode gives every function of the code tab the same function on
// the other level of code.
//
//	The same function is the one its link names: object code is built from
//	source code, builtFrom, and the source code holds the object code built
//	from it, builtInto - one piece per build output (attributes.md 25.1.1).
//	Until 2026-12-22 it was the same key in the same release and library, a
//	name nothing checked. The codes given are those of the scope the tab
//	reads; a piece outside them is never joined.
//
//	A piece the link names is found among them by what tells it apart - its
//	project, release, library and CodeIdentity - and not by its pointer: a
//	function a requirement reaches comes from the read of the tree, and the
//	pieces its links name are other objects than those of the scope, though
//	the same pieces.
//
// @implements SR_20@3.1.1
func JoinLevelsOfCode(entries []*CodeInTrace, codes []*EdgedbCode) {

	inScope := make(map[string]*EdgedbCode, len(codes))
	for _, code := range codes {
		inScope[pieceOfCode(code)] = code
	}
	for _, entry := range entries {
		for _, linked := range append(append([]*EdgedbCode{}, entry.Code.BuiltFrom...), entry.Code.BuiltInto...) {
			code, found := inScope[pieceOfCode(linked)]
			if found && !slices.Contains(entry.OtherLevels, code) {
				entry.OtherLevels = append(entry.OtherLevels, code)
			}
		}
	}
}

// pieceOfCode is what tells a piece of code apart wherever it was read: its
// project, release, library and CodeIdentity - the build output of a piece
// of object code among them.
func pieceOfCode(code *EdgedbCode) string {
	return strings.Join([]string{code.Project, code.Release, code.Library, CodeIdentity(*code)}, "\x00")
}

// CodesInScope is every function of the code tab: one per piece of code of
// the scope at the column, each with the requirements it implements and the
// chain above them.
//
//	Read from the code and its links upwards, and not from the tree down: a
//	function in two build outputs is two pieces of object code, and each is
//	a row of its own whether a requirement reaches it or not. Until
//	2026-12-26 the rows were the functions the tree reached, and the others
//	were added by their key, so the second piece of a function no
//	requirement reaches was dropped (trace#506).
//
//	What a piece implements is read off the tree, where the links are -
//	implementedBy, from the requirement down - by what tells the piece
//	apart, as JoinLevelsOfCode finds it. A piece of object code the tree does
//	not reach takes what the source code it is built from implements.
//
// @implements SR_20@3.1.1
func CodesInScope(roots []*EdgedbRequirement, codes []*EdgedbCode, atColumn func(*EdgedbCode) bool) []*CodeInTrace {

	reached := map[string]*CodeInTrace{}
	for _, entry := range CodesOfTree(roots) {
		reached[pieceOfCode(entry.Code)] = entry
	}

	var entries []*CodeInTrace
	for _, code := range codes {
		if !atColumn(code) {
			continue
		}
		entry := &CodeInTrace{Code: code}
		linked := []*CodeInTrace{reached[pieceOfCode(code)]}
		if linked[0] == nil {
			linked = nil
			for _, source := range code.BuiltFrom {
				linked = append(linked, reached[pieceOfCode(source)])
			}
		}
		for _, from := range linked {
			if from == nil {
				continue
			}
			for _, design := range from.Designs {
				if !slices.Contains(entry.Designs, design) {
					entry.Designs = append(entry.Designs, design)
				}
			}
			for _, above := range from.Above {
				if !slices.Contains(entry.Above, above) {
					entry.Above = append(entry.Above, above)
				}
			}
		}
		entries = append(entries, entry)
	}
	return entries
}

// CodesOfTree is every function under a tree, in the order the walk meets
// them, each with the chain above it.
//
//	Walked downwards, because that is the direction the tree is linked in: a
//	requirement knows what is refined out of it, and the copy a Source hands
//	out carries no childOf. The way down is the chain up, so each function
//	takes the path that led to it. A requirement shared by two parents is met
//	once per parent, and both parents belong to the chain - the identity and
//	not the pointer tells them apart, because a copy of the tree can hold the
//	same requirement twice.
func CodesOfTree(roots []*EdgedbRequirement) []*CodeInTrace {

	var order []*CodeInTrace
	byCode := map[*EdgedbCode]*CodeInTrace{}
	seen := map[*CodeInTrace]map[string]bool{}

	adds := func(entry *CodeInTrace, list *[]*EdgedbRequirement, r *EdgedbRequirement) {
		identity := RequirementIdentity(r)
		if seen[entry][identity] {
			return
		}
		seen[entry][identity] = true
		*list = append(*list, r)
	}

	var path []*EdgedbRequirement
	var walk func(r *EdgedbRequirement)
	walk = func(r *EdgedbRequirement) {

		for _, code := range r.ImplementedBy {
			entry := byCode[code]
			if entry == nil {
				entry = &CodeInTrace{Code: code}
				byCode[code] = entry
				seen[entry] = map[string]bool{}
				order = append(order, entry)
			}
			adds(entry, &entry.Designs, r)
			for _, above := range path {
				adds(entry, &entry.Above, above)
			}
		}

		path = append(path, r)
		for _, below := range r.ParentOf {
			walk(below)
		}
		path = path[:len(path)-1]
	}
	for _, r := range roots {
		walk(r)
	}

	return order
}

// OpensCode is whether a function opens a row of the code tab.
//
//	The filters of the first level, asked of the function itself, as
//	testcaseSubjects asks a testcase: it carries feature, function, priority,
//	safety and launch of the requirements it implements - see
//	levelBuilder.function - and a SWE.3 carries no feature at all. The
//	component is the function's own, the unit see CodeInUnit.
//
// @implements SR_37@1.1.1
func OpensCode(code *EdgedbCode, filterTrace FilterTrace) bool {

	if !FilterWantedEntry(code.MFunction, filterTrace.Function) {
		return false
	}
	if !FilterWantedEntry(code.MFeature, filterTrace.Feature) {
		return false
	}
	if FilterChosen(filterTrace.Component) && code.Component != filterTrace.Component {
		return false
	}
	if FilterChosen(filterTrace.Unit) && !CodeInUnit(code, filterTrace.Unit) {
		return false
	}

	key := filterTrace.Header.KeyOf(code.Level)
	return processFilterOnRequirements(key, FilterOnState(false, key, code.MStatus, filterTrace.Status),
		code.MPlatformLaunch, "", code.MPriority, code.MSafety, filterTrace)
}

// CodeInUnit is whether a function stands in the unit.
//
//	A unit is a source file where the data says so - the tools repo,
//	formats.md of specs-and-deploy-process: annotation/check/check.go is the
//	function's own module. Generated data cuts units in the design, and there
//	the unit is the module of the SWE.3 the function implements, as its own
//	module is its file, src/unit-1-1-4-2.c, which names no unit. Either
//	matches: a file is never the name of a generated unit. Decided 2026-11-13.
//	The file is read from the key, file@function: the module_id of the tools
//	repo is a hash over organization, project and path since 2026-11-19.
//
// @implements SR_37@1.1.1
func CodeInUnit(code *EdgedbCode, unit string) bool {

	return FileOfCode(code) == unit || slices.ContainsFunc(code.Implements,
		func(design *EdgedbRequirement) bool { return design.ModuleID == unit })
}

// FileOfCode is the file a function stands in, read from its key,
// file@function: annotation/check/check.go@Run stands in
// annotation/check/check.go. A key without "@" is a file of its own.
func FileOfCode(code *EdgedbCode) string {

	file, _, _ := strings.Cut(code.ObjectKey, "@")
	return file
}

// outputOf is the build output of a piece of object code, its module: what
// tells the pieces of one function in two outputs apart. None for source
// code, whose module is its file and stands in its key already.
//
// @implements SR_65@1.1.1
func outputOf(code *EdgedbCode) string {
	if code.Level == "" || strings.HasPrefix(code.Level, "sc") {
		return ""
	}
	return code.ModuleID
}

// ProcessCode fills the table of the code tab: a row per function.
//
//	The row is its change against the library before, the same function on
//	the other level of code, the SWE.3 it implements, and the chain above
//	them up to SYS.1 with its hazards, every requirement with its tests and
//	results - the trace upwards, which is what a reader of the code asks:
//	what does this function stand for. The cells count as the requirements
//	table counts them, so its summary and its csv come out the same way.
//
// @implements SR_20@3.1.1, SR_55@1.1.1, SR_57@1.2.1, SR_63@1.1.1, SR_65@1.1.1, SR_66@2.1.1
func ProcessCode(verbose bool, outputTable *EdgedbTraceTable, codes []*CodeInTrace, filterTrace FilterTrace) {

	for _, entry := range codes {

		if !OpensCode(entry.Code, filterTrace) {
			continue
		}

		//	what is linked to the row, narrowed by the filter only where the
		//	request asks for it - see BelowTheRows
		linked := filterTrace.BelowTheRows()

		outputTable.Rows = append(outputTable.Rows, newTraceRow(entry.Code.ObjectKey))
		at := len(outputTable.Rows) - 1

		//	its title and its coverage, as the extractor wrote them, beside its
		//	key
		outputTable.Rows[at].ObjectTitle = entry.Code.ObjectTitle
		outputTable.Rows[at].Coverage = entry.Code.Coverage
		outputTable.Rows[at].LProject = lprojectOf(entry.Code.Project, filterTrace)
		outputTable.Rows[at].Output = outputOf(entry.Code)

		//	and below it the row of its keys, each with its state, as the
		//	requirements table has one per requirement: the user's call of
		//	2026-11-18 - the counts alone said how many and not which
		detail := newTraceRow("")

		writes := func(key, name, state string) {
			if !filterTrace.Header.Has(key) {
				return
			}
			if !hasName(detail.Names[key], name) {
				detail.Names[key] += name + ","
				detail.States[key] += FilterOnState(false, key, state, filterTrace.Status) + ","
			}
			row := &outputTable.Rows[at]
			if strings.Contains(row.Names[key], name+",") {
				return
			}
			row.Names[key] += name + ","
			row.States[key] = addStateToFeatureRow(row.States[key], state, filterTrace.Status)
		}

		writes(filterTrace.Header.KeyOf(entry.Code.Level), entry.Code.ObjectKey, entry.Code.MStatus)
		for _, other := range entry.OtherLevels {
			writes(filterTrace.Header.KeyOf(other.Level), other.ObjectKey, other.MStatus)
		}

		for _, r := range append(append([]*EdgedbRequirement{}, entry.Above...), entry.Designs...) {
			writes(filterTrace.Header.KeyOf(r.Level), r.ObjectKey, r.MStatus)

			//	the measure and the hazard above a SYS.1
			filterTrace.writeAbove(outputTable, at, &detail, r)

			//	and its tests - SWE.4 of the SWE.3, and up the chain to VAL.1
			//	of the SYS.1, as the requirements table entered at SYS.1
			//	shows them. Only SWE.4 until the user missed the rest on
			//	2026-11-11.
			_, _ = addTestsTo(verbose, "-", outputTable, &detail, at, r.TestedBy, linked)
		}
		outputTable.Rows = append(outputTable.Rows, detail)
	}
}
