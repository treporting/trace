//go:build unit

package generator

import (
	"slices"
	"testing"

	"github.com/treporting/trace/storage"
)

// the head of the generated data is the columns of what it generates
//
//	Every rproject carries the one head, and it has a column for each
//	level of the configuration and for nothing else: a column of ASPICE the
//	configuration makes no objects of - SWE.4 TP, the object code - would
//	show empty in every table.
func Test_TheHeadIsTheLevelsGenerated(t *testing.T) {

	var generated []string
	for _, entry := range configured().Levels {
		generated = append(generated, entry.Key)
	}

	readOnlyData(t, "small")
	projects := 0
	for _, organization := range storage.SyntheticData.Organizations {
		for _, rproject := range organization.RProjects {
			projects++
			var keys []string
			for _, column := range rproject.Header {
				keys = append(keys, column.Key)
			}
			for _, key := range keys {
				if !slices.Contains(generated, key) {
					t.Errorf("%s has a column %s, which the configuration generates nothing of", rproject.Name, key)
				}
			}
			for _, key := range generated {
				if !slices.Contains(keys, key) {
					t.Errorf("%s has no column for %s, which the configuration generates", rproject.Name, key)
				}
			}
		}
	}
	if projects == 0 {
		t.Fatal("no rproject generated")
	}
}
