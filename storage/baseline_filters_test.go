//go:build unit

package storage_test

import (
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// one line of MPlatformLaunch, in the shapes the field really carries
func Test_PlatformAndLaunches(t *testing.T) {

	cases := []struct {
		line     string
		platform string
		launches string
	}{
		//	what the generator writes
		{"platform-1=1_branch-1,2_branch-1,3_branch-1", "platform-1", "1_branch-1,2_branch-1,3_branch-1"},
		//	a platform with no launch, which the filter's one-part branch reads
		{"platform-2", "platform-2", ""},
		//	the converted data writes spaces around the = in places, and a
		//	launch named " 1_branch-1" is not one the gui can send
		{"platform-1 = 1_branch-1 , 2_branch-1", "platform-1", "1_branch-1,2_branch-1"},
		//	an empty right half is no launch, not one called ""
		{"platform-1=", "platform-1", ""},
		{"platform-1=,", "platform-1", ""},
		//	nothing at all
		{"", "", ""},
	}

	for _, c := range cases {
		platform, launches := storage.PlatformAndLaunches(c.line)
		if platform != c.platform {
			t.Errorf("%q: platform = %q, want %q", c.line, platform, c.platform)
		}
		if got := strings.Join(launches, ","); got != c.launches {
			t.Errorf("%q: launches = %q, want %q", c.line, got, c.launches)
		}
	}
}

// a source read release by release gives every baseline the values the
// generated tree gave it - the way a converted branch gets them
func Test_SummarizeSource_AgreesWithSummarizeBaselines(t *testing.T) {

	freshDataWith(t, "tiny", nil)

	type values struct{ platforms, safeties, streams string }
	want := map[string]values{}
	for _, b := range storage.SyntheticData.Baselines {
		want[b.Organization+"|"+b.Project+"|"+b.Name] = values{b.Platforms, b.Safeties, b.Streams}
	}

	baselines, err := storage.SummarizeSource(storage.Memory{})
	if err != nil {
		t.Fatal(err)
	}

	filled := 0
	for _, b := range baselines {
		key := b.Organization + "|" + b.Project + "|" + b.Name
		if got := (values{b.Platforms, b.Safeties, b.Streams}); got != want[key] {
			t.Errorf("%s: %+v, want %+v", key, got, want[key])
		}
		if b.Streams != "" {
			filled++
		}
	}
	if filled == 0 {
		t.Error("no baseline has streams - the comparison compared nothing")
	}
	t.Logf("%d baselines, %d with streams", len(baselines), filled)
}
