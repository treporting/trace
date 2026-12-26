//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package storage_test

import (
	"github.com/treporting/trace/storage"
	"slices"
	"strings"
	"testing"
)

// writeReleases writes the releases into an empty store
func writeReleases(t *testing.T, store storage.Import) {

	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	o := releasesOrganization

	projects := map[string]*storage.EdgedbProject{}
	for _, name := range []string{"p", "s", "q"} {
		category := "rproject"
		if name == "s" {
			category = "lproject"
		}
		projects[name] = &storage.EdgedbProject{Organization: o, Name: name, Category: category}
		must(store.WriteProject(projects[name]))
	}
	must(store.InsertLinkProjectProject(*projects["p"], *projects["s"]))

	baselines := map[string]*storage.EdgedbBaseline{}
	for _, each := range []struct{ project, name, category string }{
		{"p", "R1", "release"}, {"p", "R2", "release"}, {"q", "R1", "release"},
		{"s", "L1", "library"}, {"s", "L2", "library"}, {"s", "L3", "library"},
	} {
		b := &storage.EdgedbBaseline{Organization: o, Project: each.project, Name: each.name,
			Category: each.category}
		must(store.WriteBaseline(b))
		must(store.InsertLinkBaselineProject(*b, *projects[each.project]))
		baselines[each.project+"/"+each.name] = b
	}
	for _, each := range [][2]string{{"p/R1", "s/L1"}, {"p/R1", "s/L2"}, {"p/R2", "s/L2"}, {"p/R2", "s/L3"}} {
		must(store.InsertLinkBaselineBaseline(*baselines[each[0]], *baselines[each[1]]))
	}

	requirements := map[string]*storage.EdgedbRequirement{}
	for _, each := range []struct{ project, release, library string }{
		{"p", "R1", ""}, {"p", "R2", ""}, {"q", "R1", ""},
		{"s", "R1", "L1"}, {"s", "R1", "L2"}, {"s", "R2", "L3"},
	} {
		r := &storage.EdgedbRequirement{Organization: o, Project: each.project, Release: each.release,
			Library: each.library, ObjectKey: "REQ_" + each.project + each.release + each.library,
			Version: "1.1.1", Level: "r1"}
		must(store.WriteRequirement(r))
		requirements[r.ObjectKey] = r

		in := each.release
		if each.library != "" {
			in = each.library
		}
		a := &storage.EdgedbArtifact{Organization: o, Project: each.project, Baseline: in,
			Name: "file of " + r.ObjectKey, Category: "requirements"}
		must(store.WriteArtifact(a))
		must(store.InsertLinkArtifactBaseline(*a, *baselines[each.project+"/"+in]))
	}
	must(store.InsertLinkRequirement(*requirements["REQ_pR1"], *requirements["REQ_sR1L1"]))
	must(store.InsertLinkRequirement(*requirements["REQ_pR1"], *requirements["REQ_sR1L2"]))
	must(store.WriteComponent(&storage.EdgedbComponent{Organization: o, Project: "p", Release: "R1",
		Name: "c", Category: "component"}))
}

// releaseChecks are the three test cases, each on a store fresh opens with
// the releases written
func releaseChecks(t *testing.T, fresh func(t *testing.T) storage.Import) {

	t.Run("TheReleaseItsLibrariesAndWhatTheyHold", func(t *testing.T) {
		wantHeld(t, removed(t, fresh(t), "R1"),
			[]string{"project p", "project s", "project q", "baseline p/R2", "baseline s/L3", "baseline q/R1",
				"requirement REQ_pR2", "requirement REQ_sR2L3", "requirement REQ_qR1",
				"artifact p/R2", "artifact s/L3", "artifact q/R1"},
			[]string{"baseline p/R1", "baseline s/L1", "requirement REQ_pR1", "requirement REQ_sR1L1",
				"artifact p/R1", "artifact s/L1", "component p/R1/c"})
	})

	t.Run("ALibraryAnotherReleaseDeliversIsKept", func(t *testing.T) {
		store := fresh(t)
		wantHeld(t, removed(t, store, "R1"),
			[]string{"baseline s/L2", "requirement REQ_sR1L2", "artifact s/L2"}, nil)
		//	still delivered by R2: removed with it
		wantHeld(t, removed(t, store, "R2"),
			[]string{"project p", "project s", "baseline q/R1", "requirement REQ_qR1"},
			[]string{"baseline s/L2", "artifact s/L2", "baseline p/R2", "baseline s/L3"})
	})

	t.Run("AReleaseNotHeldRemovesNothing", func(t *testing.T) {
		store := fresh(t)
		before := heldIn(t, store)
		count, err := store.DeleteRelease(releasesOrganization, "p", "R9")
		if err != nil {
			t.Fatal(err)
		}
		if after := heldIn(t, store); count != 0 || !slices.Equal(after, before) {
			t.Errorf("%d removed, the store holds\n%s\nwant\n%s", count, strings.Join(after, "\n"),
				strings.Join(before, "\n"))
		}
	})
}

const releasesOrganization = "o"

// heldIn is what the store holds, a line each, sorted
func heldIn(t *testing.T, store storage.Import) []string {

	t.Helper()
	narrowing := storage.Narrowing{Organization: releasesOrganization}
	var lines []string
	var projects []storage.EdgedbProject
	var baselines []storage.EdgedbBaseline
	var requirements []storage.EdgedbRequirement
	var artifacts []storage.EdgedbArtifact
	var components []storage.EdgedbComponent
	for kind, all := range map[string]any{"projects": &projects, "baselines": &baselines,
		"requirements": &requirements, "artifacts": &artifacts, "components": &components} {
		if err := store.Find(kind, narrowing, all); err != nil {
			t.Fatal(err)
		}
	}
	for _, each := range projects {
		lines = append(lines, "project "+each.Name)
	}
	for _, each := range baselines {
		lines = append(lines, "baseline "+each.Project+"/"+each.Name)
	}
	for _, each := range requirements {
		lines = append(lines, "requirement "+each.ObjectKey)
	}
	for _, each := range artifacts {
		lines = append(lines, "artifact "+each.Project+"/"+each.Baseline)
	}
	for _, each := range components {
		lines = append(lines, "component "+each.Project+"/"+each.Release+"/"+each.Name)
	}
	slices.Sort(lines)
	return lines
}

func removed(t *testing.T, store storage.Import, release string) []string {

	t.Helper()
	if _, err := store.DeleteRelease(releasesOrganization, "p", release); err != nil {
		t.Fatal(err)
	}
	return heldIn(t, store)
}

func wantHeld(t *testing.T, held, kept, gone []string) {

	t.Helper()
	for _, each := range gone {
		if slices.Contains(held, each) {
			t.Errorf("%s is still held", each)
		}
	}
	for _, each := range kept {
		if !slices.Contains(held, each) {
			t.Errorf("%s is gone", each)
		}
	}
	if t.Failed() {
		t.Log("\n" + strings.Join(held, "\n"))
	}
}

// writeLibraries writes the fixture of the removal of one library: an
// rproject p with two subsystems s and u and two releases, R1 delivering
// s/L1 and u/L1 - two libraries of one name - and R2 delivering s/L1 too and
// s/L2; beside them an rproject q with a release R1 of its own. Each release
// and library holds a requirement and an artifact, R1 of p a component too,
// and the requirement of p/R1 is the parent of the one of s/L1.
func writeLibraries(t *testing.T, store storage.Import) {

	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	o := releasesOrganization

	projects := map[string]*storage.EdgedbProject{}
	for _, each := range []struct{ name, category string }{
		{"p", "rproject"}, {"s", "lproject"}, {"u", "lproject"}, {"q", "rproject"},
	} {
		projects[each.name] = &storage.EdgedbProject{Organization: o, Name: each.name, Category: each.category}
		must(store.WriteProject(projects[each.name]))
	}
	must(store.InsertLinkProjectProject(*projects["p"], *projects["s"]))
	must(store.InsertLinkProjectProject(*projects["p"], *projects["u"]))

	baselines := map[string]*storage.EdgedbBaseline{}
	for _, each := range []struct{ project, name, category string }{
		{"p", "R1", "release"}, {"p", "R2", "release"}, {"q", "R1", "release"},
		{"s", "L1", "library"}, {"s", "L2", "library"}, {"u", "L1", "library"},
	} {
		b := &storage.EdgedbBaseline{Organization: o, Project: each.project, Name: each.name,
			Category: each.category}
		must(store.WriteBaseline(b))
		must(store.InsertLinkBaselineProject(*b, *projects[each.project]))
		baselines[each.project+"/"+each.name] = b
	}
	for _, each := range [][2]string{{"p/R1", "s/L1"}, {"p/R1", "u/L1"}, {"p/R2", "s/L1"}, {"p/R2", "s/L2"}} {
		must(store.InsertLinkBaselineBaseline(*baselines[each[0]], *baselines[each[1]]))
	}

	requirements := map[string]*storage.EdgedbRequirement{}
	for _, each := range []struct{ project, release, library string }{
		{"p", "R1", ""}, {"p", "R2", ""}, {"q", "R1", ""},
		{"s", "R1", "L1"}, {"s", "R2", "L2"}, {"u", "R1", "L1"},
	} {
		r := &storage.EdgedbRequirement{Organization: o, Project: each.project, Release: each.release,
			Library: each.library, ObjectKey: "REQ_" + each.project + each.release + each.library,
			Version: "1.1.1", Level: "r1"}
		must(store.WriteRequirement(r))
		requirements[r.ObjectKey] = r

		in := each.release
		if each.library != "" {
			in = each.library
		}
		a := &storage.EdgedbArtifact{Organization: o, Project: each.project, Baseline: in,
			Name: "file of " + r.ObjectKey, Category: "requirements"}
		must(store.WriteArtifact(a))
		must(store.InsertLinkArtifactBaseline(*a, *baselines[each.project+"/"+in]))
	}
	must(store.InsertLinkRequirement(*requirements["REQ_pR1"], *requirements["REQ_sR1L1"]))
	must(store.WriteComponent(&storage.EdgedbComponent{Organization: o, Project: "p", Release: "R1",
		Name: "c", Category: "component"}))
}

// libraryChecks runs the test cases of the removal of one library on a store
// fresh holds writeLibraries in.
func libraryChecks(t *testing.T, fresh func(t *testing.T) storage.Import) {

	removedLibrary := func(t *testing.T, store storage.Import, lproject, library string) []string {
		t.Helper()
		if _, err := store.DeleteLibrary(releasesOrganization, lproject, library); err != nil {
			t.Fatal(err)
		}
		return heldIn(t, store)
	}

	t.Run("TheLibraryAndWhatItHolds", func(t *testing.T) {
		wantHeld(t, removedLibrary(t, fresh(t), "s", "L1"),
			[]string{"project p", "project s", "project u", "project q",
				"baseline p/R1", "baseline p/R2", "baseline s/L2", "baseline q/R1",
				"requirement REQ_pR1", "requirement REQ_pR2", "requirement REQ_sR2L2", "requirement REQ_qR1",
				"artifact p/R1", "artifact p/R2", "artifact s/L2", "artifact q/R1", "component p/R1/c"},
			[]string{"baseline s/L1", "requirement REQ_sR1L1", "artifact s/L1"})
	})

	t.Run("ALibraryOfTheSameNameInAnotherSubsystemIsKept", func(t *testing.T) {
		wantHeld(t, removedLibrary(t, fresh(t), "s", "L1"),
			[]string{"baseline u/L1", "requirement REQ_uR1L1", "artifact u/L1"}, nil)
	})

	t.Run("ALibraryNotHeldRemovesNothing", func(t *testing.T) {
		store := fresh(t)
		before := heldIn(t, store)
		count, err := store.DeleteLibrary(releasesOrganization, "s", "L9")
		if err != nil {
			t.Fatal(err)
		}
		if after := heldIn(t, store); count != 0 || !slices.Equal(after, before) {
			t.Errorf("%d removed, the store holds\n%s\nwant\n%s", count, strings.Join(after, "\n"),
				strings.Join(before, "\n"))
		}
	})
}
