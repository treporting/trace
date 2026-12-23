//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// clauses is the generated tree of tiny with the clauses and the release a
// test gives
type clauses struct {
	model.Memory
	normatives []*model.EdgedbNormative
	tree       []*model.EdgedbRequirement
}

func (c clauses) Normatives(model.FilterTrace) ([]*model.EdgedbNormative, error) {
	return c.normatives, nil
}

func (c clauses) Tree(model.FilterTrace) ([]*model.EdgedbRequirement, error) {
	return c.tree, nil
}

// the compliance of clauses whose requirements are partly outside the release
// or that no requirement addresses
func complianceOf(t *testing.T, normatives []*model.EdgedbNormative, tree []*model.EdgedbRequirement) map[string]*ComplianceRow {
	t.Helper()

	readOnlyData(t, "tiny")
	was := model.Data
	model.Data = clauses{normatives: normatives, tree: tree}
	t.Cleanup(func() { model.Data = was })

	rows, err := GetCompliance(tinyFilter())
	if err != nil {
		t.Fatalf("GetCompliance: %v", err)
	}
	byClause := map[string]*ComplianceRow{}
	for _, row := range rows {
		byClause[row.Clause] = row
	}
	return byClause
}

// a requirement in the release with a passed test result
func passedRequirement(key string, id int64) *model.EdgedbRequirement {
	result := &model.EdgedbTestresult{MStatus: "passed"}
	testcase := &model.EdgedbTest{ResultOf: []*model.EdgedbTestresult{result}}
	return &model.EdgedbRequirement{ObjectKey: key, ModuleID: "module-SYS.1", ObjectID: id, Level: "r1",
		MStatus: "approved", TestedBy: []*model.EdgedbTest{testcase}}
}

// a clause one of whose requirements is in the release with a passed test
// result and another is not in the release: its state is verified
//
// @implements TC_62@1.1.1
func Test_AClauseIsVerifiedByWhatTheReleaseHolds(t *testing.T) {

	inRelease := passedRequirement("KF-1", 1)
	elsewhere := &model.EdgedbRequirement{ObjectKey: "KF-2", ModuleID: "module-SYS.1", ObjectID: 2, Level: "r1"}
	clause := &model.EdgedbNormative{ModuleID: "module-n1:standard-1", ObjectKey: "N-1",
		Requirements: []*model.EdgedbRequirement{inRelease, elsewhere}}

	row := complianceOf(t, []*model.EdgedbNormative{clause}, []*model.EdgedbRequirement{inRelease})["N-1"]
	if row == nil {
		t.Fatal("no row for the clause")
	}
	if row.Status != ComplianceVerified || row.Addressed != 1 || row.Verified != 1 {
		t.Errorf("the clause is %q, %d addressed, %d verified - want verified by the one in the release",
			row.Status, row.Addressed, row.Verified)
	}
}

// a clause no requirement addresses: the answer names no requirement for it
//
// @implements TC_58@1.1.1
func Test_AClauseNothingAddressesNamesNoRequirement(t *testing.T) {

	addressed := passedRequirement("KF-1", 1)
	clauses := []*model.EdgedbNormative{
		{ModuleID: "module-n1:standard-1", ObjectKey: "N-1", Requirements: []*model.EdgedbRequirement{addressed}},
		{ModuleID: "module-n1:standard-1", ObjectKey: "N-2"},
	}

	rows := complianceOf(t, clauses, []*model.EdgedbRequirement{addressed})
	row := rows["N-2"]
	if row == nil {
		t.Fatalf("no row for the clause nothing addresses: %v", rows)
	}
	if row.Requirements != "" || row.Levels != "" || row.Addressed != 0 {
		t.Errorf("the clause nothing addresses names %q on %q, %d addressed", row.Requirements, row.Levels, row.Addressed)
	}
	if rows["N-1"] == nil || rows["N-1"].Requirements != "KF-1" {
		t.Errorf("the addressed clause names %+v - the rest would pass on nothing", rows["N-1"])
	}
}
