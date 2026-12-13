//go:build roundtrip

package storage

import "testing"

// a testresult carries the feature, function and priority of its testcase
//
//	Propagated by the generator since 2026-10-13, so that a TR level is
//	answered from the testresults alone. What has to hold is that the values
//	are there and that they are the testcase's - a field written empty would
//	pass every filter, which is the fault this whole rule exists against.
func Test_TestresultsCarryTheTestcasesFields(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	count := func(what, query string) int64 {
		var n int64
		if err := storage.client.QuerySingle(storage.ctx, query, &n); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		t.Logf("%-52s %8d", what, n)
		return n
	}

	//	from the testcase downwards, because resultFor is not written
	//
	//	The first two forms of this test asked a testresult about .resultFor and
	//	both answered 0 - not because nothing differs, but because that link is
	//	empty: -back-reference is off, so only resultOf is written. A filter on
	//	an empty link matches nothing, so "0 mismatches" meant "nothing was
	//	compared". That is the shape of failure this whole session keeps finding,
	//	and it nearly went into a report as a success.
	//
	//	resultOf hangs on the testcase and is written, so the walk goes that way.
	count("Testcase", "select count(Testcase)")
	count("Testresult", "select count(Testresult)")

	for _, field := range []string{"feature", "function", "mpriority"} {

		compared := count("  testresults reached through a testcase",
			"select count((for tc in Testcase union (select tc.resultOf)))")
		if compared == 0 {
			t.Fatalf("no testresult is reachable from a testcase, so nothing is compared")
		}

		mismatched := count("  a "+field+" that is not its testcase's",
			"select count((for tc in Testcase union ("+
				"select tc.resultOf filter ."+field+" != tc."+field+")))")
		if mismatched != 0 {
			t.Errorf("%d of %d testresults carry a %s their testcase does not",
				mismatched, compared, field)
		}
	}
}
