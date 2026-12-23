//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the chart beside the table counts what the table opens rows for
//
// A bar of the release holds as many hazards as the table of that release
// has rows - OpensHazard decides both.
func Test_TheChartCountsTheHazards(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/maturity/states", GetStates,
		"format=json&"+testFilterQuery+"&level=h1")
	if status != http.StatusOK {
		t.Fatalf("status %d - %s", status, body)
	}
	var bars []struct {
		Name  string `json:"name"`
		Total int    `json:"total"`
	}
	if err := json.Unmarshal([]byte(body), &bars); err != nil {
		t.Fatal(err)
	}

	want := map[string]int{}
	for _, release := range model.SyntheticData.Organizations[0].RProjects[0].Releases {
		want[release.Name] = len(release.Hazards)
	}
	if len(bars) != len(want) {
		t.Fatalf("%d bars, want one per release: %+v", len(bars), bars)
	}
	for _, bar := range bars {
		if bar.Total != want[bar.Name] {
			t.Errorf("bar %s holds %d hazards, the release has %d", bar.Name, bar.Total, want[bar.Name])
		}
	}
}
