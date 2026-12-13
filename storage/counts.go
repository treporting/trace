package storage

import "fmt"

// ObjectCounts is how many objects of each type the source holds.
//
//	What /api/v1/version answers beside the name of the data since
//	2026-10-22, the user's wish: a reporter on a branch and one on a
//	generated tree answer the same routes, and the counts say how much each
//	of them holds. Counted once - the data does not change while a process
//	runs; see the route.
//
// swagger:model
//
// @implements SR_41@1.1.1
type ObjectCounts struct {
	Requirements int `json:"requirements"`
	Testcases    int `json:"testcases"`
	//	the test procedures apart from the test cases since 2026-11-17, the
	//	user's wish: they were counted among them
	Testprocedures int `json:"testprocedures"`
	Testresults    int `json:"testresults"`
	Hazards        int `json:"hazards"`
	Normatives     int `json:"normatives"`
	Codes          int `json:"codes"`
	Artifacts      int `json:"artifacts"`
}

// Counts is the objects of the generated tree, each once.
//
//	The requirements, hazards, clauses, code and artifacts are lists already; the
//	testcases and results hang on the requirements and are gathered by
//	pointer, the way ScopedReduced gathers them - a testcase hangs under
//	every requirement it tests.
//
// @implements SR_41@1.1.1
func (Memory) Counts() (ObjectCounts, error) {

	counts := ObjectCounts{
		Requirements: len(SyntheticData.Requirements),
		Hazards:      len(SyntheticData.Hazards),
		Normatives:   len(SyntheticData.Normatives),
		Codes:        len(SyntheticData.Codes),
		Artifacts:    len(SyntheticData.Artifacts),
	}
	testcases := map[*EdgedbTest]bool{}
	testresults := map[*EdgedbTestresult]bool{}
	for _, requirement := range SyntheticData.Requirements {
		for _, testcase := range requirement.TestedBy {
			if testcases[testcase] {
				continue
			}
			testcases[testcase] = true
			for _, testresult := range testcase.ResultOf {
				testresults[testresult] = true
			}
		}
	}
	for testcase := range testcases {
		if isProcedure(testcase) {
			counts.Testprocedures++
		} else {
			counts.Testcases++
		}
	}
	counts.Testresults = len(testresults)
	return counts, nil
}

// counted is one row of the count query.
type counted struct {
	Requirements   int64 `gel:"requirements"`
	Testcases      int64 `gel:"testcases"`
	Testprocedures int64 `gel:"testprocedures"`
	Testresults    int64 `gel:"testresults"`
	Hazards        int64 `gel:"hazards"`
	Normatives     int64 `gel:"normatives"`
	Codes          int64 `gel:"codes"`
	Artifacts      int64 `gel:"artifacts"`
}

// Counts is the objects of the branch, counted in one query.
//
// @implements SR_41@1.1.1
func (b Branch) Counts() (ObjectCounts, error) {

	if b.storage == nil || b.storage.client == nil {
		return ObjectCounts{}, &ReadError{Err: fmt.Errorf("no connection; call InitDatabases first")}
	}
	var row counted
	if err := b.storage.client.QuerySingle(b.storage.ctx, `select {
	requirements := count(Requirement), testcases := count(Testcase),
	testprocedures := count(Testprocedure),
	testresults := count(Testresult), hazards := count(Hazard),
	normatives := count(Normative), codes := count(Code),
	artifacts := count(Artifact) }`, &row); err != nil {
		return ObjectCounts{}, &ReadError{Err: err}
	}
	return ObjectCounts{
		Requirements: int(row.Requirements), Testcases: int(row.Testcases),
		Testprocedures: int(row.Testprocedures),
		Testresults:    int(row.Testresults), Hazards: int(row.Hazards),
		Normatives: int(row.Normatives), Codes: int(row.Codes),
		Artifacts: int(row.Artifacts),
	}, nil
}
