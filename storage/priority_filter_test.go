//go:build unit

package storage

import "testing"

// the trace filters on the priority
//
//	processFilterOnRequirements is the place, because a requirement is
//	filtered on it as much as a test is: it runs per object at every level,
//	not only at the one the trace is entered on.
func Test_Filter_Requirements_Priority(t *testing.T) {

	for _, tt := range []struct {
		name     string
		priority string
		wanted   string
		want     bool
	}{
		{name: "the same", priority: "high", wanted: "high", want: true},
		{name: "another one", priority: "low", wanted: "high", want: false},
		{name: "no filter keeps everything", priority: "low", wanted: "", want: true},
		//	the object has none, which the real data allows
		{name: "no priority on the object", priority: "", wanted: "high", want: true},
		{name: "neither", priority: "", wanted: "", want: true},
		//	the gui sends a star for "all", the way it does for the library
		{name: "a star is every priority", priority: "low", wanted: "*", want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {

			var filterTrace FilterTrace
			filterTrace.Priority = tt.wanted

			got := processFilterOnRequirements("r1", "some", "", "", tt.priority, "", filterTrace)
			if got != tt.want {
				t.Errorf("object %q against filter %q = %v, want %v",
					tt.priority, tt.wanted, got, tt.want)
			}
		})
	}
}
