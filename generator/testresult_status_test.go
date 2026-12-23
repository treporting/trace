//go:build unit

package generator

import "github.com/treporting/trace/storage"

import "testing"

// A test result carries its verdict as a source writes it - pass or fail -
// and mstatus mapped from it, since 2026-12-03. The generator wrote mstatus
// alone before and left the original empty.
// @implements TC_97@1.1.1, TC_105@1.1.1
func Test_ATestresultHasItsOwnVerdict(t *testing.T) {

	freshData(t, "tiny")

	data, err := storage.Memory{}.ScopedReduced(storage.FilterTrace{Organization: storage.SyntheticData.Organizations[0].Name},
		storage.TypeTestresult)
	if err != nil {
		t.Fatal(err)
	}
	verdicts := map[string]int{}
	for _, tr := range data.Testresults {
		if tr.MStatus != MappedVerdict(tr.Status) {
			t.Fatalf("%s: status %q, mstatus %q", tr.ObjectKey, tr.Status, tr.MStatus)
		}
		//	the unknown verdict is Test_AnUnknownVerdict's
		if tr.Status == "unknown" {
			continue
		}
		verdicts[tr.Status]++
	}
	if len(verdicts) != 2 || verdicts["pass"] == 0 || verdicts["fail"] == 0 {
		t.Errorf("verdicts %v, want pass and fail", verdicts)
	}
}

// @implements TC_97@1.1.1
func Test_MappedVerdict(t *testing.T) {
	for verdict, want := range map[string]string{"pass": "passed", "fail": "failed", "skip": "skipped", "": ""} {
		if got := MappedVerdict(verdict); got != want {
			t.Errorf("MappedVerdict(%q) = %q, want %q", verdict, got, want)
		}
	}
}
