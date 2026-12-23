//go:build integration && roundtrip

package storage

import (
	"slices"
	"testing"
)

// A library delivered into two releases, and one delivered into one, found in
// gel: each is handed with the names of the releases it is delivered into,
// as sqlite and a running reporter hand them (storage/rest/releases_test.go);
// a release with none.
//
//	It empties the baselines of the branch it is given first. Point it at a
//	branch of its own:
//
//	  go test -tags integration,roundtrip ./storage -run Test_FindBaseline_Gel -v \
//	    -gel-options <instance.json> -gel-branch releases-test
//
// @implements TC_74@1.1.1, TC_75@1.1.1
func Test_FindBaseline_GelALibraryWithItsReleases(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}
	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	if _, err := storage.DeleteBaseline(); err != nil {
		t.Fatal(err)
	}

	baseline := func(project, name, category string) *EdgedbBaseline {
		b := &EdgedbBaseline{Organization: "o", Project: project, Name: name, Category: category}
		if err := storage.WriteBaseline(b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	r1, r2 := baseline("rp", "R1", "release"), baseline("rp", "R2", "release")
	l1, l2 := baseline("lp", "L1", "library"), baseline("lp", "L2", "library")
	for _, link := range [][2]*EdgedbBaseline{{r1, l1}, {r2, l1}, {r1, l2}} {
		if err := storage.InsertLinkBaselineBaseline(*link[0], *link[1]); err != nil {
			t.Fatal(err)
		}
	}

	for _, c := range []struct {
		project, name, category string
		want                    []string
	}{
		{"lp", "L1", "library", []string{"R1", "R2"}},
		{"lp", "L2", "library", []string{"R1"}},
		{"rp", "R1", "release", nil},
	} {
		found := &EdgedbBaseline{Organization: "o", Project: c.project, Name: c.name, Category: c.category}
		ok, err := storage.FindBaseline(found)
		if err != nil || !ok {
			t.Fatalf("%s: found %v, %v", c.name, ok, err)
		}
		var got []string
		for _, release := range found.ChildOf {
			got = append(got, release.Name)
		}
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s is handed with %v, want %v", c.name, got, c.want)
		}
	}
}
