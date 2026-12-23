//go:build unit && perf

// The cost of one request, measured and not guessed.
//
//	Behind the tags unit and perf, so `go test -tags unit` never compiles it:
//	these benchmarks generate the synthetic data and allocate tens of megabytes
//	a run, which is not what a test gate is for. No run of the CI sets perf;
//	they are run by hand, report only:
//
//	  go test -tags unit,perf -run Perf -bench . ./storage
package storage_test

import (
	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

import (
	"encoding/json"
	"fmt"
	"testing"
)

func benchRelease(tb testing.TB) *storage.Release {
	tb.Helper()

	if len(storage.SyntheticData.Organizations) == 0 {
		generator.CreateSyntheticData("small", &storage.SyntheticData)
	}
	return &storage.SyntheticData.Organizations[0].RProjects[0].Releases[0]
}

// what one clone of a release copies
//
//	GetRequirements deep-copies the whole release on every request, because the
//	filtering below it writes into the tree - "requirements[r1].ParentOf[r2]
//	.ParentOf = nil" and an append after it - and the tree it would write into
//	is the process-wide SyntheticData.
//
//	The copy is made by marshalling the release to json and unmarshalling it
//	back, which is why it is the whole cost of the request.
func Test_Perf_WhatACloneCopies(t *testing.T) {

	release := benchRelease(t)

	//	the whole tree, not three levels of it
	//
	//	It counted requirements, children and grandchildren and stopped there,
	//	which said 470 nodes and 471 testcases for a release that holds 2 888
	//	and 3 891. The number was quoted that way on 2026-10-10 before this
	//	walk went to the leaves.
	nodes, testcases, testresults := 0, 0, 0
	var walk func(rs []*storage.EdgedbRequirement)
	walk = func(rs []*storage.EdgedbRequirement) {
		for _, r := range rs {
			nodes++
			testcases += len(r.TestedBy)
			for _, tc := range r.TestedBy {
				testresults += len(tc.ResultOf)
			}
			walk(r.ParentOf)
		}
	}
	walk(release.Requirements)
	raw, err := json.Marshal(release)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("release %q: %d requirement nodes, %d testcases, %d testresults",
		release.Name, nodes, testcases, testresults)
	t.Logf("its json is %d bytes", len(raw))
}

// cloneRelease is the copy as the model made it until 2026-10-10
//
//	It lives here and not beside cloneTree because nothing calls it any more.
//	It is the number the walk is compared against, so it has to stay readable
//	and has to stay exactly what was replaced - a benchmark against a shape
//	nobody ever ran says nothing about what was gained.
func cloneRelease(orig *storage.Release) (*storage.Release, error) {

	origJSON, err := json.Marshal(orig)
	if err == nil {

		clone := storage.Release{}
		if err = json.Unmarshal(origJSON, &clone); err == nil {
			return &clone, nil
		}
	}

	return nil, fmt.Errorf("cannot clone release %q: %w", orig.Name, err)
}

// the copy as it was made until 2026-10-10, through json
func Benchmark_0_CloneRelease_ViaJson(b *testing.B) {
	release := benchRelease(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := cloneRelease(release); err != nil {
			b.Fatal(err)
		}
	}
}

// and as it is made now, by walking the tree
func Benchmark_0_CloneTree(b *testing.B) {
	release := benchRelease(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := storage.CloneTree(release.Requirements, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// the marshal half of it, so the two halves have a share each
func Benchmark_0_CloneRelease_MarshalOnly(b *testing.B) {
	release := benchRelease(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := json.Marshal(release); err != nil {
			b.Fatal(err)
		}
	}
}
