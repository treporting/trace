//go:build unit

package extract

import (
	"reflect"
	"testing"
)

// The design tree of a release: a component per subsystem and name, its
// files as units below it, each once and sorted; a file whose functions name
// two components under the one most of them name.
func Test_DesignTreeOf_ComponentsWithTheirFiles(t *testing.T) {

	units := map[string]*designOfSubsystem{}
	unitsAdded(units, "tools", "link", "r5", "link/check/check.go")
	unitsAdded(units, "tools", "annotation", "r5", "annotation/check/check.go")
	unitsAdded(units, "tools", "annotation", "r5", "annotation/cmd/annotationcheck/main.go")
	unitsAdded(units, "tools", "annotation", "r5", "annotation/check/check.go")
	unitsAdded(units, "tools", "ci", "r5", ".github/build/steps.sh")
	unitsAdded(units, "tools", "baseline", "r5", ".github/build/steps.sh")
	unitsAdded(units, "tools", "ci", "r5", ".github/build/steps.sh")

	tree, notes := designTreeOf("treporting", "main", units)
	var got []string
	for _, c := range tree {
		line := c.Project + " " + c.Release + " " + c.Category + " " + c.Name + ":"
		for _, u := range c.ParentOf {
			line += " " + u.Category + " " + u.Name
		}
		got = append(got, line)
	}
	want := []string{
		"tools main component annotation: unit annotation/check/check.go unit annotation/cmd/annotationcheck/main.go",
		"tools main component baseline:",
		"tools main component ci: unit .github/build/steps.sh",
		"tools main component link: unit link/check/check.go",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("designTreeOf =\n%q\nwant\n%q", got, want)
	}
	if want := []string{"unit .github/build/steps.sh of tools under ci, not under baseline"}; !reflect.DeepEqual(notes, want) {
		t.Errorf("notes = %q, want %q", notes, want)
	}
}
