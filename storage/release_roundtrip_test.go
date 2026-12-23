//go:build integration && roundtrip

package storage_test

import (
	"testing"

	"github.com/treporting/trace/storage"
)

// The removal of one release in gel, on a branch it empties first:
//
//	go test -tags integration,roundtrip ./storage/ -run Test_DeleteRelease_Gel \
//	    -gel-options "<the options file>" -gel-branch <branch>
//
// @implements TC_67@1.1.1, TC_68@1.1.1, TC_69@1.1.1
func Test_DeleteRelease_Gel(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}
	releaseChecks(t, func(t *testing.T) storage.Import {
		store := storage.New(false)
		if err := store.InitDatabases(*gelOptions, *gelBranch); err != nil {
			t.Fatal(err)
		}
		for _, remove := range []func() (int, error){
			func() (int, error) { return store.DeleteRequirement("") }, store.DeleteComponent,
			store.DeleteArtifact, store.DeleteBaseline, store.DeleteProject,
		} {
			if _, err := remove(); err != nil {
				t.Fatal(err)
			}
		}
		writeReleases(t, store)
		return store
	})
}
