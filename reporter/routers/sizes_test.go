//go:build unit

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

// a data set of size medium: the reporter answers every request
//
//	45 seconds of generating on 2026-12-13, against 2.4 for the answers.
//
// @implements TC_164@1.1.1
func Test_EveryRouteAnswersOnMedium(t *testing.T) {
	everyRouteOn(t, "medium")
}
