//go:build unit

package storage

import (
	"regexp"
	"sort"
	"testing"
)

// Each gel type, its insert and its batch insert, as storage/cmd/gelinserts
// generated them: the values of an insert are as many as its statement has
// placeholders, and a row of a batch carries the properties its statement
// reads out of the row, and its index, each once - so no value lands in the
// wrong property and none is left out.
//
// @implements TC_108@1.1.1
func Test_InsertsGenerated_TheValuesFitTheirStatement(t *testing.T) {

	placeholder := regexp.MustCompile(`\$[0-9]+`)
	property := regexp.MustCompile(`row\['([a-z_]+)'\]`)

	for _, each := range []struct {
		name     string
		insert   string
		args     []interface{}
		batch    string
		batchRow map[string]interface{}
	}{
		{"Artifact", insertArtifact, insertArtifactArgs(EdgedbArtifact{}), insertArtifactBatch, insertArtifactBatchRow(7, EdgedbArtifact{})},
		{"Baseline", insertBaseline, insertBaselineArgs(EdgedbBaseline{}), insertBaselineBatch, insertBaselineBatchRow(7, EdgedbBaseline{})},
		{"Code", insertCode, insertCodeArgs(EdgedbCode{}), insertCodeBatch, insertCodeBatchRow(7, EdgedbCode{})},
		{"Component", insertComponent, insertComponentArgs(EdgedbComponent{}), insertComponentBatch, insertComponentBatchRow(7, EdgedbComponent{})},
		{"Hazard", insertHazard, insertHazardArgs(EdgedbHazard{}), insertHazardBatch, insertHazardBatchRow(7, EdgedbHazard{})},
		{"Header", insertHeader, insertHeaderArgs(EdgedbHeader{}), insertHeaderBatch, insertHeaderBatchRow(7, EdgedbHeader{})},
		{"Normative", insertNormative, insertNormativeArgs(EdgedbNormative{}), insertNormativeBatch, insertNormativeBatchRow(7, EdgedbNormative{})},
		{"ReviewCriteria", insertReviewCriteria, insertReviewCriteriaArgs(EdgedbReviewCriteria{}), insertReviewCriteriaBatch, insertReviewCriteriaBatchRow(7, EdgedbReviewCriteria{})},
		{"ReviewResult", insertReviewResult, insertReviewResultArgs(EdgedbReviewResult{}), insertReviewResultBatch, insertReviewResultBatchRow(7, EdgedbReviewResult{})},
		{"Project", insertProject, insertProjectArgs(EdgedbProject{}), insertProjectBatch, insertProjectBatchRow(7, EdgedbProject{})},
		{"Requirement", insertRequirement, insertRequirementArgs(EdgedbRequirement{}), insertRequirementBatch, insertRequirementBatchRow(7, EdgedbRequirement{})},
		{"System", insertSystem, insertSystemArgs(EdgedbSystem{}), insertSystemBatch, insertSystemBatchRow(7, EdgedbSystem{})},
		{"Testcase", insertTestcase, insertTestcaseArgs(EdgedbTest{}), insertTestcaseBatch, insertTestcaseBatchRow(7, EdgedbTest{})},
		{"Testprocedure", insertTestprocedure, insertTestprocedureArgs(EdgedbTest{}), insertTestprocedureBatch, insertTestprocedureBatchRow(7, EdgedbTest{})},
		{"Testresult", insertTestresult, insertTestresultArgs(EdgedbTestresult{}), insertTestresultBatch, insertTestresultBatchRow(7, EdgedbTestresult{})},
	} {
		if got, want := len(each.args), len(placeholder.FindAllString(each.insert, -1)); got != want || want == 0 {
			t.Errorf("%s: %d values for %d placeholders", each.name, got, want)
		}

		read := map[string]bool{}
		for _, match := range property.FindAllStringSubmatch(each.batch, -1) {
			read[match[1]] = true
		}
		var missing, extra []string
		for name := range read {
			if _, there := each.batchRow[name]; !there {
				missing = append(missing, name)
			}
		}
		for name := range each.batchRow {
			if !read[name] {
				extra = append(extra, name)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("%s: a row of the batch lacks %v and carries %v beyond what the statement reads",
				each.name, missing, extra)
		}
		if at, _ := each.batchRow["n"].(int); at != 7 {
			t.Errorf("%s: a row of the batch carries the index %v, want 7", each.name, each.batchRow["n"])
		}
	}
}
