//go:build unit

package generator

import (
	"strconv"
	"testing"

	"github.com/treporting/trace/storage"
)

// the coverage of a function at sc1, by its number n in the unit

// coverageOfClass checks the coverage of every function of the source code
// whose number n is in the class, against the statements, the call and the
// statements run it wants of n, and that the data holds each n of examples.
func coverageOfClass(t *testing.T, in func(n int64) bool, want func(n int64) (called bool, run int64), examples ...int64) {
	t.Helper()
	readOnlyData(t, "small")

	sc1 := LevelByName()[sourceCodeLevel].Key()
	seen := map[int64]bool{}
	for _, c := range storage.SyntheticData.Codes {
		if c.Level != sc1 {
			continue
		}
		m := codeText.FindStringSubmatch(c.ObjectText)
		if m == nil {
			t.Errorf("%s: no function of a unit", c.ObjectText)
			continue
		}
		n, _ := strconv.ParseInt(m[2], 10, 64)
		if !in(n) {
			continue
		}
		seen[n] = true
		called, run := want(n)
		statements := 4 + n
		text := "not called; "
		if called {
			text = "called; "
		}
		text += strconv.FormatInt(run, 10) + "/" + strconv.FormatInt(statements, 10)
		if c.Coverage != text || c.CoverageCalled != called || c.CoverageStatements != statements || c.CoverageStatementsRun != run {
			t.Errorf("%s of %s: coverage %q, called %v, %d/%d, want %q, %v, %d/%d",
				c.ObjectText, c.Library, c.Coverage, c.CoverageCalled, c.CoverageStatementsRun, c.CoverageStatements, text, called, run, statements)
		}
	}
	for _, n := range examples {
		if !seen[n] {
			t.Errorf("no function %d in the data", n)
		}
	}
}

// a function n with n divisible by 3, e.g. 3 and 6: not called, none of its
// 4 + n statements run - 6 being even as well
//
// @implements TC_120@1.1.1
func Test_AFunctionDivisibleByThreeIsNotCalled(t *testing.T) {
	coverageOfClass(t,
		func(n int64) bool { return n%3 == 0 },
		func(n int64) (bool, int64) { return false, 0 },
		3, 6)
}

// a function n with n odd and not divisible by 3, e.g. 1: called, all of its
// 4 + n statements run but one
//
// @implements TC_121@1.1.1
func Test_AnOddFunctionRunsAllButOne(t *testing.T) {
	coverageOfClass(t,
		func(n int64) bool { return n%3 != 0 && n%2 == 1 },
		func(n int64) (bool, int64) { return true, 3 + n },
		1)
}

// a function n with n even and not divisible by 3, e.g. 2: called, all of its
// 4 + n statements run
//
// @implements TC_122@1.1.1
func Test_AnEvenFunctionRunsInFull(t *testing.T) {
	coverageOfClass(t,
		func(n int64) bool { return n%3 != 0 && n%2 == 0 },
		func(n int64) (bool, int64) { return true, 4 + n },
		2)
}
