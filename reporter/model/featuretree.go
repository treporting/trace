package model

import (
	model "github.com/treporting/trace/storage"
)

// GetFeatureTree is the trace of a feature as a tree: the feature at the
// root, and below it the requirements the filter selects, each with what
// hangs from it.
//
//	It was built in the handler of /requirements/features until 2026-10-18,
//	where no model test could reach it. The requirements are GetRequirements'
//	- the error comes back beside whatever was read, as the handler's
//	readFailed expects it.
//
// @implements SR_30@4.1.1
func GetFeatureTree(filterTrace model.FilterTrace) (*model.EdgedbRequirement, error) {

	root := &model.EdgedbRequirement{
		ObjectKey: filterTrace.Feature,
		Feature:   filterTrace.Feature,
		Level:     "feature",
	}

	//	function and feature of the requirements at the level, as the table
	//	asks them of the object a row starts at - see model.OpensRows
	//
	//	The field holds one entry per line, so membership rather than equality;
	//	one that carries none is under EntryEmpty.
	requirements, err := GetRequirements(filterTrace)
	requirements = keptBy(requirements, filterTrace.Function,
		func(r *model.EdgedbRequirement) string { return r.MFunction })
	requirements = keptBy(requirements, filterTrace.Feature,
		func(r *model.EdgedbRequirement) string { return r.MFeature })

	//	and priority and safety class, as the table narrows its rows - see
	//	processFilterOnRequirements: a requirement with no priority is kept, a
	//	safety class means that class and EMPTY the unclassified. The route
	//	read both keys and the tree did not apply them until 2026-12-09, so it
	//	stood unchanged where the table beside it narrowed.
	requirements = keptByPriority(requirements, filterTrace.Priority)
	requirements = keptBy(requirements, filterTrace.Safety,
		func(r *model.EdgedbRequirement) string { return r.MSafety })
	root.ParentOf = append(root.ParentOf, requirements...)

	return root, err
}

// keptByPriority is keptBy for the priority, which keeps an object that
// carries none - see model.FilterWanted.
func keptByPriority(requirements []*model.EdgedbRequirement, wanted string) []*model.EdgedbRequirement {

	if !model.FilterChosen(wanted) {
		return requirements
	}
	var kept []*model.EdgedbRequirement
	for _, r := range requirements {
		if model.FilterWantedAlike(r.MPriority, wanted) {
			kept = append(kept, r)
		}
	}
	return kept
}
