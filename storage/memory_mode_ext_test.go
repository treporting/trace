//go:build unit

package storage_test

import (
	"testing"

	"github.com/treporting/trace/storage"
)

// the answers of the mode memory to every read, generated anew with a preset
func answersOfMemory(t *testing.T, format string) map[string]string {
	t.Helper()

	freshData(t, format)
	scope := storage.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1", Release: "release-1.1.1"}
	return answersOf(t, storage.Memory{}, scope)
}

// a storage in the mode memory generated twice with the same size: both hand
// the same data set
//
//	Every read of the source, compared as its json, links and all.
//
// @implements TC_48@1.1.1
func Test_MemoryGeneratedTwiceWithOneSizeHandsTheSameData(t *testing.T) {

	first := answersOfMemory(t, "tiny")
	second := answersOfMemory(t, "tiny")

	if len(first["Tree"]) < 1000 {
		t.Fatalf("the tree is %d bytes; the rest would pass on nothing", len(first["Tree"]))
	}
	for name, answer := range first {
		if second[name] != answer {
			t.Errorf("%s differs the second time: %d bytes against %d", name, len(second[name]), len(answer))
		}
	}
}

// a storage in the mode memory generated with two different sizes: the counts
// of the two data sets differ
//
// @implements TC_49@1.1.1
func Test_MemoryGeneratedWithTwoSizesCountsDiffer(t *testing.T) {

	countsOf := func(format string) storage.ObjectCounts {
		freshData(t, format)
		counts, err := storage.Memory{}.Counts()
		if err != nil {
			t.Fatal(err)
		}
		return counts
	}
	tiny := countsOf("tiny")
	small := countsOf("small")

	if tiny.Requirements == 0 {
		t.Fatalf("tiny counts no requirements: %+v", tiny)
	}
	if tiny == small {
		t.Errorf("tiny and small count the same: %+v", tiny)
	}
	if small.Requirements <= tiny.Requirements {
		t.Errorf("small counts %d requirements, tiny %d", small.Requirements, tiny.Requirements)
	}
}
