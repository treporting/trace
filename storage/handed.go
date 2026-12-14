package storage

import "reflect"

// The form of the answers of Source that carry links: which links each
// carries, one step deep, and none other.
//
//	Every mode hands these through the functions below, so an answer has the
//	same form whichever mode it comes from. Until 2026-12-13 each mode handed
//	what it held: memory the objects of its tree with every link they have,
//	sqlite some links and not others, each as deep as its objects pointed. No
//	reader read more than one step, and none compared the objects by pointer,
//	so the answers of the reporter were the same all the same.
//
//	A linked object comes with its own fields and without links of its own.
//	The answers are copies: a reader may write into them - SummarizeSource
//	does - without writing into the data set.

// withoutLinks is a copy of an object with every link left empty: every
// field that holds other objects.
func withoutLinks[T any](object T) T {

	copied := reflect.ValueOf(&object).Elem()
	for i := 0; i < copied.NumField(); i++ {
		field := copied.Field(i)
		switch {
		case field.Kind() == reflect.Slice && field.Type().Elem().Kind() == reflect.Pointer,
			field.Kind() == reflect.Pointer:
			field.Set(reflect.Zero(field.Type()))
		}
	}
	return object
}

// oneStep is the linked objects, each a copy without links of its own.
func oneStep[T any](linked []*T) []*T {

	if linked == nil {
		return nil
	}
	out := make([]*T, len(linked))
	for i, object := range linked {
		one := withoutLinks(*object)
		out[i] = &one
	}
	return out
}

// HandedHierarchy is the hierarchy as Source.Hierarchy hands it: the names
// and the spans of the rprojects, their releases, their subsystems and
// the libraries of those, and nothing that hangs on a release or a library.
//
//	No head either: Source.Header answers it.
//
// @implements SR_45@1.1.1
func HandedHierarchy(organizations []Organization) []Organization {

	out := make([]Organization, len(organizations))
	for o, organization := range organizations {
		out[o] = Organization{Name: organization.Name, RProjects: make([]RProject, len(organization.RProjects))}
		for r, rproject := range organization.RProjects {
			handed := RProject{Name: rproject.Name,
				Releases:  make([]Release, len(rproject.Releases)),
				LProjects: make([]LProject, len(rproject.LProjects))}
			for i, release := range rproject.Releases {
				handed.Releases[i] = withoutLinks(release)
			}
			for i, lproject := range rproject.LProjects {
				handed.LProjects[i] = LProject{Name: lproject.Name, Libraries: make([]Library, len(lproject.Libraries))}
				for j, library := range lproject.Libraries {
					handed.LProjects[i].Libraries[j] = withoutLinks(library)
				}
			}
			out[o].RProjects[r] = handed
		}
	}
	return out
}

// HandedProjects is the projects as Source.Projects hands them: each with its
// subsystems, its baselines and the systems it is stored at.
//
// @implements SR_45@1.1.1
func HandedProjects(projects []*EdgedbProject) []*EdgedbProject {

	out := make([]*EdgedbProject, len(projects))
	for i, project := range projects {
		handed := withoutLinks(*project)
		handed.ParentOf = oneStep(project.ParentOf)
		handed.ConsistOf = oneStep(project.ConsistOf)
		handed.StoredAt = oneStep(project.StoredAt)
		out[i] = &handed
	}
	return out
}

// HandedBaselines is the baselines as Source.Baselines hands them: each with
// the libraries it delivered and the projects it is assigned to.
//
//	The projects went missing on 2026-12-13 with the first version of this
//	file, and the baselines tab showed none: the link is not in the json, so
//	the comparison of the modes did not see it.
//
// @implements SR_45@1.1.1
func HandedBaselines(baselines []*EdgedbBaseline) []*EdgedbBaseline {

	out := make([]*EdgedbBaseline, len(baselines))
	for i, baseline := range baselines {
		handed := withoutLinks(*baseline)
		handed.ParentOf = oneStep(baseline.ParentOf)
		handed.AssignedTo = oneStep(baseline.AssignedTo)
		out[i] = &handed
	}
	return out
}

// HandedSystems is the systems as Source.Systems hands them, without links.
//
// @implements SR_45@1.1.1
func HandedSystems(systems []*EdgedbSystem) []*EdgedbSystem {
	return oneStep(systems)
}

// HandedRoots is the roots as Source.Roots hands them: each with the tests
// written for it.
//
// @implements SR_45@1.1.1
func HandedRoots(roots []*EdgedbRequirement) []*EdgedbRequirement {

	out := make([]*EdgedbRequirement, len(roots))
	for i, root := range roots {
		handed := withoutLinks(*root)
		handed.TestedBy = oneStep(root.TestedBy)
		out[i] = &handed
	}
	return out
}
