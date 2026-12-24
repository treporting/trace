//go:build unit && perf

// The answers of every route on a data set of size large.
//
//	Behind the tags unit and perf, so `go test -tags unit` never compiles it:
//	a test of a performance requirement runs neither in a pull request nor in
//	a baseline. No run of the CI sets perf; it is run by hand:
//
//	  go test -tags unit,perf -run Test_EveryRouteAnswersOnLarge ./reporter/routers
package routers

import (
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"
)

// every route of answers, on the generated data of one preset
func everyRouteOn(t *testing.T, format string) {
	t.Helper()

	sizes, known := generator.PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	model.SyntheticData = model.SyntheticDataModel{}
	generator.CreateSyntheticDataWith(sizes, &model.SyntheticData)
	was := model.Data
	t.Cleanup(func() {
		model.SyntheticData = model.SyntheticDataModel{}
		model.Data = was
	})

	//	answers fails on the first route that does not answer 200
	if out := answers(t, func() { model.Data = model.Memory{} }); len(out) == 0 {
		t.Fatal("no route asked")
	}
}

// a data set of size large: the reporter answers every request
//
// @implements TC_163@1.1.1
func Test_EveryRouteAnswersOnLarge(t *testing.T) {
	everyRouteOn(t, "large")
}
