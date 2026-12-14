package model

import (
	"sort"
	"strconv"
	"strings"

	model "github.com/treporting/trace/storage"
)

// The compliance of a release: each clause of the norm, what addresses it and
// whether that has been shown to work.
//
//	A clause names the requirements of any level that address it, since
//	2026-10-18. It is addressed where one of them is in the release asked
//	for, and verified where every one there has a testcase with a passed
//	result - the evidence of a requirement is the run of its test. Open
//	where none of them is there.

// the three states of a clause, in the order the chart stacks them
const (
	ComplianceOpen      = "open"
	ComplianceAddressed = "addressed"
	ComplianceVerified  = "verified"
)

// what the compliance tab shows of one clause
//
// swagger:model
type ComplianceRow struct {
	//	the standard the clause belongs to, as its module names it -
	//	"standard 1", "ISO 26262-6": which standards a project meets is its
	//	own choice and stands in the data
	Standard string `json:"standard"`
	//	the module itself, which the standard is read off
	Spec string `json:"spec"`
	//	the clause, as the standard numbers it - its key
	Clause string `json:"clause"`
	Text   string `json:"text"`

	//	the levels of the requirements addressing it, under the head's names,
	//	with how many at each: "SYS.1: 1, SWE.3: 1"
	Levels string `json:"levels"`
	//	the requirements addressing it, by key
	Requirements string `json:"requirements"`

	//	how many of them the release holds, and how many of those passed
	Addressed int `json:"addressed"`
	Verified  int `json:"verified"`

	//	open, addressed or verified
	Status string `json:"status"`
}

// how many clauses of one release are open, addressed and verified
//
// swagger:model
type ComplianceState struct {
	Name      string `json:"name"`
	Open      int    `json:"open"`
	Addressed int    `json:"addressed"`
	Verified  int    `json:"verified"`
	Total     int    `json:"total"`
}

// GetCompliance is the clauses of the release asked for, each with what
// addresses it and its state.
//
//	The clauses come from Normatives and the requirements from Tree - the
//	release narrowed to the library - joined by RequirementIdentity, the way
//	the hazards are joined to their SYS.1.
//
// @implements SR_35@1.3.1, SR_36@1.3.1
func GetCompliance(filterTrace model.FilterTrace) ([]*ComplianceRow, error) {

	//	a star on either is a star on both, resolved here and not in the
	//	route: GetComplianceStates asks this once per release, and the
	//	newest library of each lproject is a different one in each
	filterTrace, err := ResolveLibraryStar(filterTrace)
	if err != nil {
		return nil, err
	}

	clauses, err := model.Data.Normatives(filterTrace)
	if err != nil {
		return nil, err
	}
	tree, err := model.Data.Tree(filterTrace)
	if err != nil {
		return nil, err
	}
	head, err := HeadOf(filterTrace)
	if err != nil {
		return nil, err
	}

	//	every requirement of the release, by what names it
	inRelease := map[string]*model.EdgedbRequirement{}
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if r == nil {
			return
		}
		identity := model.RequirementIdentity(r)
		if _, seen := inRelease[identity]; seen {
			return
		}
		inRelease[identity] = r
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, r := range tree {
		walk(r)
	}

	rows := make([]*ComplianceRow, 0, len(clauses))
	for _, clause := range clauses {
		row := &ComplianceRow{Standard: standardOf(clause.ModuleID),
			Spec: clause.ModuleID, Clause: clause.ObjectKey, Text: clause.ObjectText}

		perLevel := map[string]int{}
		var levels, keys []string
		for _, named := range clause.Requirements {
			requirement, there := inRelease[model.RequirementIdentity(named)]
			if !there {
				continue
			}
			row.Addressed++
			if passed(requirement) {
				row.Verified++
			}
			keys = append(keys, requirement.ObjectKey)

			level, shown := levelAs(head, requirement.Level)
			if !shown {
				level = requirement.Level
			}
			if perLevel[level] == 0 {
				levels = append(levels, level)
			}
			perLevel[level]++
		}
		for i, level := range levels {
			levels[i] = level + ": " + strconv.Itoa(perLevel[level])
		}
		row.Levels = strings.Join(levels, ", ")
		row.Requirements = strings.Join(keys, ", ")

		switch {
		case row.Addressed == 0:
			row.Status = ComplianceOpen
		case row.Verified == row.Addressed:
			row.Status = ComplianceVerified
		default:
			row.Status = ComplianceAddressed
		}
		rows = append(rows, row)
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Spec != rows[j].Spec {
			return rows[i].Spec < rows[j].Spec
		}
		return rows[i].Clause < rows[j].Clause
	})
	return rows, nil
}

// standardOf is what the table calls the standard a clause belongs to, read
// off its module: "module-n1:standard-1" is "standard 1", and a module named
// otherwise - a real one, "ISO 26262-6" - is said as it is.
//
//	Not the head's: the head named n1 after one norm per process for an
//	hour on 2026-10-18, and a process is not a standard - a project meets a
//	list of them, of its own choosing. The user's correction.
func standardOf(module string) string {

	if _, after, found := strings.Cut(module, "module-n1:"); found {
		return strings.ReplaceAll(after, "-", " ")
	}
	return module
}

// passed says whether a requirement has a testcase with a passed result.
//
// @implements SR_36@1.3.1
func passed(requirement *model.EdgedbRequirement) bool {
	for _, testcase := range requirement.TestedBy {
		for _, result := range testcase.ResultOf {
			if result.MStatus == "passed" {
				return true
			}
		}
	}
	return false
}

// GetComplianceStates is how many clauses are open, addressed and verified in
// each release of the rproject, in the order of the releases.
//
//	GetCompliance once per release, so a bar holds what the table of its
//	release shows.
//
// @implements SR_37@1.3.1
func GetComplianceStates(filterTrace model.FilterTrace) ([]*ComplianceState, error) {

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return nil, err
	}

	var states []*ComplianceState
	for _, organization := range organizations {
		if organization.Name != filterTrace.Organization {
			continue
		}
		for _, rproject := range organization.RProjects {
			if rproject.Name != filterTrace.RProject {
				continue
			}
			for _, release := range rproject.Releases {
				scope := filterTrace
				scope.Release = release.Name
				rows, err := GetCompliance(scope)
				if err != nil {
					return nil, err
				}
				state := &ComplianceState{Name: release.Name, Total: len(rows)}
				for _, row := range rows {
					switch row.Status {
					case ComplianceOpen:
						state.Open++
					case ComplianceAddressed:
						state.Addressed++
					case ComplianceVerified:
						state.Verified++
					}
				}
				states = append(states, state)
			}
		}
	}
	return states, nil
}
