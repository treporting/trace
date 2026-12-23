//go:build unit

package model

import (
	"strconv"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

//
// usage:
// execute all tests: go test -v
// execute all tests (including packages):
//	go test -v ./...
// execute selected test:
//	go test -v -run Test_Trace_RequirementsLevel6_State_approved
//	go test -v -run Test_TraceTable_Output_ModeRequirementsSYS1_Format2
//	go test -v -run Test_TraceTable_Output_ModeRequirementsSWE3_Format5
//	go test -v -run Test_TraceTable_Output_ModeRequirementsSWE2_Format2
//	go test -v -run Test_TraceTable_Output_ModeRequirementsSWE1_Format2
//	go test -v -run Test_TraceTable_Output_ModeRequirementsSWE1_withoutSWE2_Format2
//	go test -v -run Test_TraceTable_Output_ModeRequirementsSYS25_Format2
// execute all tests with coverage result:
//	go test -v ./... -cover
//

// load trace
// report using
//
//	level=SYS.1, mode=requirements, format=2
//	with full header
func Test_TraceTable_Output_ModeRequirementsSYS1_Format2(t *testing.T) {

	var err error
	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "small")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = "lproject-1.1.1"
	filterTrace.Library = "library-1.1.1.1"
	filterTrace.Level = "r1"
	filterTrace.Launch = "1_branch-1"
	filterTrace.Platform = "platform-1"
	filterTrace.Function = ""
	filterTrace.Feature = ""
	filterTrace.Status = "Status"
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"
	filterTrace.Coverage = ""
	columnsOfASPICE, errOfHeader := model.ColumnsOfHeader(model.HeaderASPICE)
	if errOfHeader != nil {
		t.Fatalf("ColumnsOfHeader(HeaderASPICE): %v", errOfHeader)
	}
	filterTrace.Header = columnsOfASPICE
	outputTable.Header = columnsOfASPICE

	// get requirements
	requirements, err = GetRequirements(filterTrace)
	if err != nil {
		t.Error("Assert: " + err.Error())
	}

	// process requirements
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")

	//model.WriteTraceToCsv(&outputTable, "./../data/test_liveTrace_trace.csv", 2)
}

// load trace
// report using
//
//	level=SYS.2+5, mode=requirements, format=2
//	with full header
func Test_TraceTable_Output_ModeRequirementsSYS25_Format2(t *testing.T) {

	var err error
	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "small")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = ""
	filterTrace.Library = ""
	filterTrace.Level = "r2"
	filterTrace.Launch = "1_branch-1"
	filterTrace.Platform = "platform-1"
	filterTrace.Function = "function-1"
	filterTrace.Feature = "feature-1.1"
	filterTrace.Status = "Status"
	filterTrace.Platform = "platform-2"
	filterTrace.Stream = "stream-2"
	filterTrace.Coverage = ""
	columnsOfThree, errOfThree := model.ColumnsNamedIn(model.SyntheticHeader, "SYS.2,SYS.5 TC,SYS.5 TR")
	if errOfThree != nil {
		t.Fatalf("ColumnsNamedIn: %v", errOfThree)
	}
	filterTrace.Header = columnsOfThree
	outputTable.Header = columnsOfThree

	// get requirements
	requirements, err = GetRequirements(filterTrace)
	if err != nil {
		t.Error("Assert: " + err.Error())
	}

	// process requirements
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")
	//model.WriteTraceToCsv(&outputTable, "./../data/test_liveTrace.csv", 2)
}

// load trace
// report using
//
//	level=SWE.1, mode=requirements, format=2
//	with reduced header
func Test_TraceTable_Output_ModeRequirementsSWE1_Format2(t *testing.T) {

	var err error
	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "small")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = ""
	filterTrace.Library = ""
	filterTrace.Level = ""
	filterTrace.Launch = "1_branch-1"
	filterTrace.Platform = "platform-1"
	filterTrace.Function = "function-1"
	filterTrace.Feature = ""
	filterTrace.Status = ""
	filterTrace.Platform = "platform-2"
	filterTrace.Stream = "stream-2"
	filterTrace.Coverage = ""
	filterTrace.Header = ownColumns("SWE.1,SWE.2,SWE.3,SWE.4")
	outputTable.Header = filterTrace.Header

	// get requirements
	requirements, err = GetRequirements(filterTrace)
	if err != nil {
		t.Error("Assert: " + err.Error())
	}

	// process requirements
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")
	//model.WriteTraceToCsv(&outputTable, "./../data/test_liveTrace.csv", 2)
}

// load trace
// report using
//
//	level=SWE.1, mode=requirements, format=2
//	with reduced header
func Test_TraceTable_Output_ModeRequirementsSWE1_withoutSWE2_Format2(t *testing.T) {

	var err error
	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "small")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = ""
	filterTrace.Library = ""
	filterTrace.Level = ""
	filterTrace.Launch = ""
	filterTrace.Platform = ""
	filterTrace.Function = ""
	filterTrace.Feature = ""
	filterTrace.Status = ""
	filterTrace.Platform = "platform-2"
	filterTrace.Stream = "stream-2"
	filterTrace.Coverage = ""
	filterTrace.Header = ownColumns("SWE.1,SWE.3,SWE.4")
	outputTable.Header = filterTrace.Header

	// get requirements
	requirements, err = GetRequirements(filterTrace)
	if err != nil {
		t.Error("Assert: " + err.Error())
	}

	// process requirements
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")
	//model.WriteTraceToCsv(&outputTable, "./../data/test_liveTrace.csv", 2)
}

// load trace
// report using
//
//	level=SWE.3, mode=requirements, format=2
//	with reduced header
func Test_TraceTable_Output_ModeRequirementsSWE2_Format2(t *testing.T) {

	var err error
	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "small")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = ""
	filterTrace.Library = ""
	filterTrace.Level = ""
	filterTrace.Launch = ""
	filterTrace.Platform = ""
	filterTrace.Function = ""
	filterTrace.Feature = ""
	filterTrace.Status = ""
	filterTrace.Platform = "platform-2"
	filterTrace.Stream = "stream-2"
	filterTrace.Coverage = ""
	filterTrace.Header = ownColumns("SWE.2,SWE.3,SWE.4")
	outputTable.Header = filterTrace.Header

	// get requirements
	requirements, err = GetRequirements(filterTrace)
	if err != nil {
		t.Error("Assert: " + err.Error())
	}

	// process requirements
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")
	//model.WriteTraceToCsv(&outputTable, "./../data/test_liveTrace.csv", 2)
}

// load trace
// report using
//
//	level=SWE.3, mode=requirements, format=3
//	with reduced header
func Test_TraceTable_Output_ModeRequirementsSWE3_Format5(t *testing.T) {

	var err error
	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "small")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = ""
	filterTrace.Library = ""
	filterTrace.Level = "r7"
	filterTrace.Launch = ""
	filterTrace.Platform = ""
	filterTrace.Function = ""
	filterTrace.Feature = ""
	filterTrace.Status = ""
	filterTrace.Platform = "platform-2"
	filterTrace.Stream = "stream-2"
	filterTrace.Coverage = ""
	filterTrace.Header = model.SyntheticHead()[6:9] // SWE.3, SWE.4 TC, SWE.4 TR MiL
	outputTable.Header = filterTrace.Header

	// get requirements
	requirements, err = GetRequirements(filterTrace)
	if err != nil {
		t.Error("Assert: " + err.Error())
	}

	// process requirements
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")
	//model.WriteTraceToCsv(&outputTable, "./../data/test_liveTrace.csv", 5)
}

// test simple trace with
//
//	requirements over 6 levels all state = Freigegeben
func Test_Trace_RequirementsLevel6_State_approved(t *testing.T) {

	//
	// create requirements

	level := 6
	maxNumberFeatures := 5
	maxNumberRequirements := 3

	var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	for f := 0; f < maxNumberFeatures; f++ {
		for r := 0; r < maxNumberFeatures; r++ {

			childRequirement := createTrace(level, r+1, maxNumberRequirements)
			childRequirement.Feature = "feature " + strconv.Itoa(f+1)
			requirements = append(requirements, &childRequirement)
		}
	}

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Header = ownColumns("level 6,level 5,level 4,level 3,level 2,level 1")
	outputTable.Header = filterTrace.Header

	// process requirements and create outputTable
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "requirements")
	//model.WriteTraceToCsv(&outputTable, "./../data/test_output.csv", 2)

	// @todo: add some check
}

// create requirements for trace
//
//	recursively till level == 0
func createTrace(level int, numberRequirement, maxNumberRequirements int) (thisRequirement model.EdgedbRequirement) {

	if level == 0 {
		return
	}

	thisRequirement.Level = "level " + strconv.Itoa(level)
	thisRequirement.ObjectKey = thisRequirement.Level + "." + strconv.Itoa(numberRequirement)
	thisRequirement.Status = "approved"

	// create child and add to parent
	for r := 0; r < maxNumberRequirements; r++ {

		childRequirement := createTrace(level-1, r+1, maxNumberRequirements)
		thisRequirement.ParentOf = append(thisRequirement.ParentOf, &childRequirement)
	}

	return thisRequirement
}

// ownColumns is a head of levels this test invented, each its own column.
//
//	FilterTrace.Header carries columns since 2026-10-15, and a column is a
//	key. These fixtures name levels the vocabulary does not have - SWE.4 bare,
//	SwModTest_SiL, level 6 - so the name is its own key here, which is what
//	KeyOfLevel answers for a level no column declares.
func ownColumns(names string) []model.EdgedbHeader {

	columns := make([]model.EdgedbHeader, 0, 8)
	for at, name := range strings.Split(names, ",") {
		columns = append(columns, model.EdgedbHeader{At: int64(at), Key: name, Name: name})
	}
	return columns
}
