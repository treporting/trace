//go:build unit

package generator

import "github.com/treporting/trace/storage"

import "testing"

// On generated data every SWE.6 procedure carries its cases and holds their
// results, and each case reads back the results of its own platform.
// @implements TC_72@1.1.1, TC_101@1.1.1
func Test_ImplementCases_EveryProcedureCarriesItsCases(t *testing.T) {

	freshDataWith(t, "tiny", nil)

	procedure := storage.SyntheticHead().KeyOf("SWE.6 TP")
	testcase := storage.SyntheticHead().KeyOf("SWE.6 TC")

	procedures, cases, results := 0, 0, 0
	for _, test := range testsOf(&generated{SyntheticDataModel: &storage.SyntheticData}) {
		switch test.Level {
		case procedure:
			procedures++
			if len(test.Implements) == 0 {
				t.Errorf("%s carries no case", test.ObjectKey)
			}
			results += len(test.ResultOf)
		case testcase:
			cases++
			if len(test.ImplementedBy) != 1 {
				t.Errorf("%s has %d procedures, want one", test.ObjectKey, len(test.ImplementedBy))
			}
			for _, result := range test.ResultOf {
				if result.Stream != test.Stream {
					t.Errorf("%s of %s has %s of %s", test.ObjectKey, test.Stream, result.ObjectKey, result.Stream)
				}
				if !storage.ThroughProcedure(test, result) {
					t.Errorf("%s holds %s of its own - a SWE.6 result is its procedure's", test.ObjectKey, result.ObjectKey)
				}
			}
		}
	}
	if procedures == 0 || cases == 0 || results == 0 {
		t.Fatalf("%d procedures, %d cases, %d results - nothing was compared", procedures, cases, results)
	}
	t.Logf("%d procedures, %d cases, %d results", procedures, cases, results)
}
