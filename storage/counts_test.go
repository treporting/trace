//go:build unit

package storage_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// the counts of the generated tree are its objects, each once
//
// Held against ScopedReduced, which gathers the testcases and results the
// routes walk the same way - by pointer, once each - so the number the
// version answers is the number the charts count from.
//
// @implements TC_42@1.1.1
func Test_TheCountsAreTheObjectsEachOnce(t *testing.T) {

	freshData(t, "tiny")

	counts, err := storage.Memory{}.Counts()
	if err != nil {
		t.Fatal(err)
	}

	want := storage.ObjectCounts{Artifacts: len(storage.SyntheticData.Artifacts)}
	for _, organization := range storage.SyntheticData.Organizations {
		data, err := storage.Memory{}.ScopedReduced(storage.FilterTrace{Organization: organization.Name},
			storage.TypeRequirement|storage.TypeTestcase|storage.TypeTestresult|storage.TypeHazard|storage.TypeNormative|storage.TypeCode)
		if err != nil {
			t.Fatal(err)
		}
		want.Requirements += len(data.Requirements)
		for _, test := range data.Testcases {
			if storage.IsProcedure(test) {
				want.Testprocedures++
			} else {
				want.Testcases++
			}
		}
		want.Testresults += len(data.Testresults)
		want.Hazards += len(data.Hazards)
		want.Normatives += len(data.Normatives)
		want.Codes += len(data.Codes)
	}
	if counts != want {
		t.Errorf("counts %+v, want %+v", counts, want)
	}
	if counts.Requirements == 0 || counts.Testcases == 0 || counts.Testprocedures == 0 ||
		counts.Testresults == 0 ||
		counts.Hazards == 0 || counts.Normatives == 0 || counts.Codes == 0 || counts.Artifacts == 0 {
		t.Errorf("a type counted none: %+v", counts)
	}
}

// a data set with no hazards: the number of hazards is zero, not left out
//
// @implements TC_43@1.1.1
func Test_NoHazardsAreCountedAsZero(t *testing.T) {

	freshData(t, "tiny")
	storage.SyntheticData.Hazards = nil

	counts, err := storage.Memory{}.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.Hazards != 0 {
		t.Errorf("%d hazards counted in a data set with none", counts.Hazards)
	}
	if counts.Requirements == 0 {
		t.Fatal("no requirements either; the data set is not the one this test is about")
	}
	answer, err := json.Marshal(counts)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(answer), `"hazards":0`) {
		t.Errorf("the counts answer %s, without hazards at zero", answer)
	}
}
