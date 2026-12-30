package model

import (
	"encoding/json"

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

// FeatureTreeAnswer is the tree of a feature as the route answers it: each
// requirement with its children under parentOf, the source code that
// implements it under implementedBy, and the object code built from that
// source code under builtInto of the source code.
//
//	The read puts the object code under the requirement beside its source
//	code - see storage ThroughSourceCode - which is what the trace and the
//	states count by. The tree draws it below the source code it is built
//	from, so the answer takes it from there: an object code below each source
//	code it is built from that implements the requirement, and below the
//	requirement itself only where none of them does. builtFrom and builtInto
//	are not written by the model's json, each end naming the other, so the
//	answer is built as maps; every other field as the model writes it.
//
// @implements SR_121@1.1.1
func FeatureTreeAnswer(root *model.EdgedbRequirement) (map[string]any, error) {
	return requirementAnswer(root)
}

// requirementAnswer is one requirement of the tree with what hangs below it.
func requirementAnswer(r *model.EdgedbRequirement) (map[string]any, error) {

	own := *r
	own.ParentOf, own.ImplementedBy = nil, nil
	answer, err := asMap(own)
	if err != nil {
		return nil, err
	}

	if len(r.ParentOf) > 0 {
		children := make([]any, 0, len(r.ParentOf))
		for _, child := range r.ParentOf {
			one, err := requirementAnswer(child)
			if err != nil {
				return nil, err
			}
			children = append(children, one)
		}
		answer["parentOf"] = children
	}

	//	the source code of the requirement, each with the object code built
	//	from it that the requirement holds
	sources := map[*model.EdgedbCode]bool{}
	for _, code := range r.ImplementedBy {
		if len(code.BuiltFrom) == 0 {
			sources[code] = true
		}
	}
	builtInto := map[*model.EdgedbCode][]any{}
	var below []any
	for _, code := range r.ImplementedBy {
		if sources[code] {
			continue
		}
		object, err := asMap(code)
		if err != nil {
			return nil, err
		}
		placed := false
		for _, source := range code.BuiltFrom {
			if sources[source] {
				builtInto[source] = append(builtInto[source], object)
				placed = true
			}
		}
		if !placed {
			below = append(below, object)
		}
	}
	for _, code := range r.ImplementedBy {
		if !sources[code] {
			continue
		}
		source, err := asMap(code)
		if err != nil {
			return nil, err
		}
		if objects := builtInto[code]; len(objects) > 0 {
			source["builtInto"] = objects
		}
		below = append(below, source)
	}
	if len(below) > 0 {
		answer["implementedBy"] = below
	}
	return answer, nil
}

// asMap is a value as its json writes it, as a map to add to.
func asMap(value any) (map[string]any, error) {

	written, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var answer map[string]any
	if err := json.Unmarshal(written, &answer); err != nil {
		return nil, err
	}
	return answer, nil
}
