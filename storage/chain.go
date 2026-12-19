package storage

// Where a column stands in the trace, by its key: what it hangs under,
// whether it is delivered per library, whether it is built - read off
// keyColumns, for every project alike.

import "sync"

// SyntheticHeader is the head the generator puts on every rproject.
//
//	HeaderASPICE, and the generator's level table names its levels the way
//	that head does: every name of its levels is a name of this header. That is what
//	Test_EveryGeneratedLevelHasAColumn holds - the table wrote "SYS.4 TR"
//	where the head said "SYS.4 TR HiL" until 2026-10-15, and a table shared by
//	every project resolved it anyway.
var SyntheticHeader = HeaderASPICE

// SyntheticHead is SyntheticHeader as columns, built once.
//
//	How a name of the level table becomes a key: the table's names are the
//	generator's, and this is the head they belong to.
var SyntheticHead = sync.OnceValue(func() Head {

	columns, err := ColumnsOfHeader(SyntheticHeader)
	if err != nil {
		panic("the synthetic header names a key no column has: " + err.Error())
	}
	return columns
})

// underOfKey is the column each column hangs under in the trace, by key.
//
//	Read off Under in keyColumns, the same for every project and every
//	process reference model: a head names the columns, the keys say where
//	they stand in the trace. It was read off the generator's level table
//	until 2026-12-12, which tied the storage to the generator's file.
var underOfKey = sync.OnceValue(func() map[string]string {

	under := make(map[string]string, len(keyColumns))
	for key, column := range keyColumns {
		if column.Under != "" {
			under[key] = column.Under
		}
	}
	return under
})

// KeyIsBelow says whether a column hangs under another, at any depth.
//
//	r5 is below r1 and below r3; r1 is below nothing. Read off the trace and
//	not off the order of the columns, which is the order the process works in:
//	SWE.2 and SWE.3 both hang from SWE.1, so r7 stands after r6 and is not
//	below it.
//
//	Both sides are keys. An object's level is a name and is resolved through
//	its project's head before it is asked about - see Head.KeyOf.
func KeyIsBelow(key, above string) bool {

	under := underOfKey()
	for at, seen := under[key], 0; at != "" && seen < len(under); at, seen = under[at], seen+1 {
		if at == above {
			return true
		}
	}
	return false
}

// InNoBaseline says whether an object of this level and library is in no
// baseline at all.
//
//	An empty library means two different things, and they have to be told
//	apart. On a level that is not delivered per library - everything above
//	SWE.3, and the SYS and vehicle tests - there are no libraries, so an
//	empty one is the normal state and the object belongs to every view. On a
//	level that is delivered per library it means the object was never put in
//	a baseline.
//
//	The second case is what the earlier runs of a testcase are. A library is
//	a baseline and a baseline is taken at one revision of the artifact, so of
//	two runs only the last one is in it; the first is in the system and in no
//	delivery. Without this rule it had an empty library and a library filter
//	kept it - the one that keeps the architecture above SWE.3 - so a run that
//	was never delivered showed up in every library there is.
func InNoBaseline(level, library string) bool {
	if library != "" {
		return false
	}
	return keyColumns[keyOfLevel(level)].PerLibrary
}

// ArtifactName is what an artifact of a level is called: what it holds and
// the name of its level - "Requirements SYS.1", "Testresults SWE.4 TR MiL".
//
//	The generator writes it with the key, "Requirements r1", and the reporter
//	writes the name of the chosen process over it at the answer. The level
//	table held one per level until 2026-10-17, in ASPICE's words.
func ArtifactName(category, level string) string {
	return category + "s " + level
}

// keyOfLevel is the key of an object's level: the level itself where it is a
// key, as data written since 2026-10-17 carries, and the key SyntheticHead
// gives a name, as a branch written before carries.
func keyOfLevel(level string) string {
	if _, known := keyColumns[level]; known {
		return level
	}
	return SyntheticHead().KeyOf(level)
}

// IsBuilt says whether a column is code that is built - sc1 and oc1, and not hw1,
// which nothing makes yet.
func IsBuilt(key string) bool {
	return keyColumns[key].Built
}

// IsPerLibrary says whether a column is delivered per library.
func IsPerLibrary(key string) bool {
	return keyColumns[key].PerLibrary
}
