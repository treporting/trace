package storage

// RequirementsAbove is every requirement above each requirement, by
// RequirementIdentity: the chain up to the roots, each once.
type RequirementsAbove map[string][]*EdgedbRequirement

// RequirementsAboveOf turns a tree upside down: for each requirement in it,
// every requirement on a way down to it.
//
//	Walked downwards, as CodesOfTree walks, because that is the direction the
//	tree is linked in; the way down is the chain up. A requirement shared by
//	two parents takes both.
//
// @implements SR_22@1.1.1
func RequirementsAboveOf(roots []*EdgedbRequirement) RequirementsAbove {

	above := RequirementsAbove{}
	seen := map[string]map[string]bool{}

	var path []*EdgedbRequirement
	var walk func(r *EdgedbRequirement)
	walk = func(r *EdgedbRequirement) {

		identity := RequirementIdentity(r)
		if seen[identity] == nil {
			seen[identity] = map[string]bool{}
		}
		for _, parent := range path {
			if parentIdentity := RequirementIdentity(parent); !seen[identity][parentIdentity] {
				seen[identity][parentIdentity] = true
				above[identity] = append(above[identity], parent)
			}
		}

		path = append(path, r)
		for _, below := range r.ParentOf {
			walk(below)
		}
		path = path[:len(path)-1]
	}
	for _, r := range roots {
		walk(r)
	}
	return above
}

// writeChain writes the requirements above a requirement into its row, each
// with its tests and results and the hazards above a SYS.1, and adds them to
// the row of its subject - the code tab's chain, on the requirements and the
// tests tab: the user's call of 2026-11-18.
//
//	Upward and not filtered, as writeAbove: what stands above is said as it
//	is. A column the head does not have is left alone, and so is the column
//	of the requirement itself - a parent on its own level is a row of that
//	level, not a level above.
//
// @implements SR_22@1.1.1
func (filterTrace FilterTrace) writeChain(outputTable *EdgedbTraceTable, subject int, row *EdgedbTraceRow, requirement *EdgedbRequirement) {

	own := filterTrace.Header.KeyOf(requirement.Level)
	for _, above := range filterTrace.Chain[RequirementIdentity(requirement)] {
		key := filterTrace.Header.KeyOf(above.Level)
		if key == "" || key == own || !filterTrace.Header.Has(key) {
			continue
		}
		if !hasName(row.Names[key], above.ObjectKey) {
			row.Names[key] += above.ObjectKey + ","
			row.States[key] += FilterOnState(false, key, above.MStatus, filterTrace.Status) + ","
		}
		sum := &outputTable.Rows[subject]
		if !hasName(sum.Names[key], above.ObjectKey) {
			sum.Names[key] += above.ObjectKey + ","
			sum.States[key] = addStateToFeatureRow(sum.States[key], above.MStatus, filterTrace.Status)
		}

		filterTrace.writeAbove(outputTable, subject, row, above)
		_, _ = addTestsTo(false, "-", outputTable, row, subject, above.TestedBy, filterTrace)
	}
}
