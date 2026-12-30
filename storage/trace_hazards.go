package storage

import "strings"

// The trace of a hazard: the hazard, its measures, and every SYS.1 a measure
// controls with everything below it, down to the test results.
//
//	A trace starts at r1 or at h1, the user's call of 2026-10-18. At h1 a row
//	opens per hazard; at h2 per measure. From a measure on it is the trace of
//	the requirement, written by printRequirement as from any other level - so
//	the rows below a SYS.1 are the same rows whether the table entered at the
//	hazard or at the requirement.

// OpensHazard says whether a hazard or a measure passes the filters the trace
// table asks of its first level.
//
//	The questions OpensRows asks of a requirement, of the fields a hazard
//	carries: function and feature as entries, then priority, safety, the
//	states that drop an object and the platform and launch.
func OpensHazard(hazard *EdgedbHazard, filterTrace FilterTrace) bool {

	if !FilterWantedEntry(hazard.MFunction, filterTrace.Function) {
		return false
	}
	if !FilterWantedEntry(hazard.MFeature, filterTrace.Feature) {
		return false
	}
	return passesBelow(hazard, filterTrace)
}

// passesBelow is the filter a hazard below the first level is held to - the
// one printRequirement holds a requirement to there, without function and
// feature.
func passesBelow(hazard *EdgedbHazard, filterTrace FilterTrace) bool {

	key := filterTrace.Header.KeyOf(hazard.Level)
	return processFilterOnRequirements(key, FilterOnState(false, key, hazard.MStatus, filterTrace.Status),
		hazard.MPlatformLaunch, "", hazard.MPriority, hazard.MSafety, filterTrace)
}

// ProcessHazards writes the trace of the hazards into the table, entering at
// the level asked for - h1, a row per hazard, or h2, a row per measure.
//
//	below is the SYS.1 of the release the way the requirements table has them,
//	copied and narrowed, by RequirementIdentity. A measure's Controls name
//	which; one that is not there was narrowed away - another function, another
//	feature - and its trace is not this table's.
//
//	above writes the hazard above each measure into its row, where the table
//	enters at h2 - the level above it, as above=true names them for a
//	requirement. A measure's row named nothing above until 2026-12-09.
//
// @implements SR_10@1.2.1, SR_20@3.1.1, SR_22@1.1.1, SR_55@1.1.1, SR_63@1.1.1, SR_66@2.1.1
func ProcessHazards(verbose bool, outputTable *EdgedbTraceTable, hazards []*EdgedbHazard,
	entry string, below map[string]*EdgedbRequirement, above bool, filterTrace FilterTrace) {

	//	the subjects of the rows: the hazards, or every measure of them, each
	//	with the hazard it belongs to
	subjects := hazards
	hazardOf := map[*EdgedbHazard]*EdgedbHazard{}
	if entry != "h1" {
		subjects = nil
		for _, hazard := range hazards {
			subjects = append(subjects, hazard.ParentOf...)
			for _, measure := range hazard.ParentOf {
				hazardOf[measure] = hazard
			}
		}
	}

	for _, subject := range subjects {
		if !OpensHazard(subject, filterTrace) {
			continue
		}

		//	what is linked below the row, narrowed by the filter only where
		//	the request asks for it - see BelowTheRows
		under := filterTrace.BelowTheRows()

		//	the subject's row, which collects everything below it, and the
		//	row of the subject itself
		summary := len(outputTable.Rows)
		outputTable.Rows = append(outputTable.Rows, newTraceRow(subject.ObjectKey))
		outputTable.Rows[summary].ObjectTitle = subject.ObjectTitle
		outputTable.Rows[summary].LProject = lprojectOf(subject.Project, filterTrace)
		own := hazardRow(outputTable, summary, subject, filterTrace)
		if hazard := hazardOf[subject]; above && hazard != nil {
			writeHazardAbove(outputTable, summary, own, hazard, filterTrace)
		}

		measures := []*EdgedbHazard{subject}
		measureRows := []int{own}
		if entry == "h1" {
			measures, measureRows = nil, nil
			for _, measure := range subject.ParentOf {
				if !passesBelow(measure, under) {
					continue
				}
				measures = append(measures, measure)
				measureRows = append(measureRows, hazardRow(outputTable, summary, measure, filterTrace))
			}
			if len(subject.ParentOf) == 0 {
				markMissing(outputTable, summary, subject, "missingLink", filterTrace)
			}
		}

		for i, measure := range measures {
			if len(measure.Controls) == 0 {
				markMissing(outputTable, summary, measure, "missingLink", filterTrace)
			}
			for _, controlled := range measure.Controls {
				requirement, there := below[RequirementIdentity(controlled)]
				if !there {
					continue
				}
				for _, shown := range filterTrace.shownBelow(requirement) {
					printRequirement(verbose, outputTable, "-", *shown, summary, measureRows[i], under)
				}
			}
		}
	}
}

// newTraceRow is an empty row, named where it opens a subject.
func newTraceRow(mode string) EdgedbTraceRow {
	return EdgedbTraceRow{
		Mode:       mode,
		Names:      make(map[string]string),
		States:     make(map[string]string),
		Coverages:  make(map[string]string),
		Components: make(map[string]string),
		Units:      make(map[string]string),
	}
}

// hazardRow writes the row of one hazard or measure and adds it to the
// summary row, and answers where it went.
func hazardRow(outputTable *EdgedbTraceTable, summary int, hazard *EdgedbHazard, filterTrace FilterTrace) int {

	key := filterTrace.Header.KeyOf(hazard.Level)
	state := FilterOnState(false, key, hazard.MStatus, filterTrace.Status)

	row := newTraceRow("")
	row.Names[key] = hazard.ObjectKey
	row.States[key] = state
	outputTable.Rows = append(outputTable.Rows, row)

	sum := &outputTable.Rows[summary]
	sum.Names[key] = sum.Names[key] + hazard.ObjectKey + ","
	sum.States[key] = addStateToFeatureRow(sum.States[key], hazard.MStatus, filterTrace.Status)

	return len(outputTable.Rows) - 1
}

// writeHazardAbove writes a hazard into the row of its measure and adds it to
// the summary row once.
func writeHazardAbove(outputTable *EdgedbTraceTable, summary int, row int, hazard *EdgedbHazard, filterTrace FilterTrace) {

	key := filterTrace.Header.KeyOf(hazard.Level)
	if key == "" {
		return
	}
	at := &outputTable.Rows[row]
	at.Names[key] = hazard.ObjectKey
	at.States[key] = FilterOnState(false, key, hazard.MStatus, filterTrace.Status)

	sum := &outputTable.Rows[summary]
	if !hasName(sum.Names[key], hazard.ObjectKey) {
		sum.Names[key] += hazard.ObjectKey + ","
		sum.States[key] = addStateToFeatureRow(sum.States[key], hazard.MStatus, filterTrace.Status)
	}
}

// markMissing counts a missing link on the summary row, at the hazard's
// column - a hazard without a measure, a measure that controls nothing.
func markMissing(outputTable *EdgedbTraceTable, summary int, hazard *EdgedbHazard, missing string, filterTrace FilterTrace) {

	key := filterTrace.Header.KeyOf(hazard.Level)
	sum := &outputTable.Rows[summary]
	sum.States[key] = addStateToFeatureRow(sum.States[key], missing, filterTrace.Status)
}

// HazardAbove is a measure that controls a requirement, and its hazard.
type HazardAbove struct {
	Hazard  *EdgedbHazard
	Measure *EdgedbHazard
}

// HazardsAbove is the measures and hazards above each SYS.1, by
// RequirementIdentity.
type HazardsAbove map[string][]HazardAbove

// HazardsAboveOf turns the hazards of a release upside down: for each SYS.1 a
// measure controls, the measure and its hazard.
//
// @implements SR_12@1.2.1, SR_22@1.1.1
func HazardsAboveOf(hazards []*EdgedbHazard) HazardsAbove {

	above := HazardsAbove{}
	for _, hazard := range hazards {
		for _, measure := range hazard.ParentOf {
			for _, requirement := range measure.Controls {
				identity := RequirementIdentity(requirement)
				above[identity] = append(above[identity], HazardAbove{Hazard: hazard, Measure: measure})
			}
		}
	}
	return above
}

// writeAbove writes the measures and hazards above a requirement into its row
// and adds them to the summary row.
//
//	Upward and not filtered: the row is the requirement's, opened by what the
//	requirement passed, and what stands above it is said as it is. A column
//	the head does not have is left alone.
//
// @implements SR_22@1.1.1
func (filterTrace FilterTrace) writeAbove(outputTable *EdgedbTraceTable, summary int, row *EdgedbTraceRow, requirement *EdgedbRequirement) {

	for _, above := range filterTrace.Above[RequirementIdentity(requirement)] {
		for _, hazard := range []*EdgedbHazard{above.Measure, above.Hazard} {
			key := filterTrace.Header.KeyOf(hazard.Level)
			if key == "" {
				continue
			}
			if row.Names[key] == "" {
				row.Names[key] = hazard.ObjectKey
				row.States[key] = FilterOnState(false, key, hazard.MStatus, filterTrace.Status)
			} else if !strings.Contains(row.Names[key]+",", hazard.ObjectKey+",") {
				row.Names[key] += "," + hazard.ObjectKey
			}

			sum := &outputTable.Rows[summary]
			if !strings.Contains(sum.Names[key], hazard.ObjectKey+",") {
				sum.Names[key] += hazard.ObjectKey + ","
				sum.States[key] = addStateToFeatureRow(sum.States[key], hazard.MStatus, filterTrace.Status)
			}
		}
	}
}
