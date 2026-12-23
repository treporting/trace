//go:build unit

package generator

// What the test of the levels the generator builds expects of them: the
// count of each level per root, out of the level table. No requirement asks
// the generator for it; Test_BuildFromLevelsFollowsTheTable holds the data
// against it.

import "github.com/treporting/trace/storage"

// MultipliersFor is the same for one revision, where the test levels follow it.
//
//	A requirement level has the PerItem the table gives it whatever the
//	revision. A testcase or testresult level does not: how many a revision
//	carries is what changes as work goes on, so the multiplier has to ask.
func MultipliersFor(rev storage.Revision) map[string]float64 {
	mult := make(map[string]float64, len(Levels))
	below := LevelsBelow()

	//	a level with a count of its own has no multiplier
	//
	//	It does not scale with the roots - SWE.2 is the components and twenty
	//	more whatever the tree does - and neither does what hangs under it. A
	//	multiplier of 0 says "not in this arithmetic", which is what the size
	//	target and the record count need to hear.
	byTotal := GovernedByTotal()

	var walk func(l Level, above float64)
	walk = func(l Level, above float64) {
		if byTotal[l.Name] {
			mult[l.Name] = 0
			for _, k := range below[l.Name] {
				walk(k, 0)
			}
			return
		}

		perItem := l.PerItem
		switch l.Kind {
		case KindTestcase:
			perItem *= rev.TestcasesPerRequirement
		case KindTestresult:
			perItem *= storage.RunsPerTestcase(rev)
		}
		m := above * perItem
		mult[l.Name] = m
		for _, b := range below[l.Name] {
			walk(b, m)
		}
	}
	for _, root := range below[""] {
		walk(root, 1)
	}
	return mult
}

// GovernedByTotal is the levels whose count a Total decides, and everything
// below them.
//
//	A level with a Total does not follow the one above it, so the multipliers
//	do not describe it - nor the levels under it, which follow a count that
//	the ratios cannot see. The arithmetic tests skip them by this.
func GovernedByTotal() map[string]bool {
	per := map[string]bool{}
	unter := LevelsBelow()

	var walk func(name string)
	walk = func(name string) {
		per[name] = true
		for _, k := range unter[name] {
			walk(k.Name)
		}
	}
	for _, lvl := range Levels {
		if lvl.Total > 0 || lvl.GovernedByUnits() {
			walk(lvl.Name)
		}
	}
	return per
}
