//go:build unit

package generator

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// the code of a unit: two SWE.3 to a function, by their ids in the unit

// codeText is SC.file.n.
var codeText = regexp.MustCompile(`^SC\.(.+)\.([0-9]+)$`)

// sourceFileOf is the file of source code the configuration file gives a
// unit: the module of SC, its placeholders filled.
func sourceFileOf(t *testing.T, unitModule string) string {
	t.Helper()
	ext := path.Ext(unitModule)
	unit := strings.TrimSuffix(unitModule, ext)
	for _, l := range configured().Languages {
		if l.Unit == ext {
			return strings.NewReplacer("{unit}", unit, "{source_ext}", l.Source).Replace(configuredLevel("sc1").Module)
		}
	}
	t.Fatalf("no language writes its units as %s", ext)
	return ""
}

// unitsOfLibraries is the SWE.3 of every library and unit, by their id.
func unitsOfLibraries() map[string]map[int64]*storage.EdgedbRequirement {
	swe3 := LevelByName()["SWE.3"].Key()
	units := map[string]map[int64]*storage.EdgedbRequirement{} //	library|unit module -> id -> SWE.3
	for _, r := range storage.SyntheticData.Requirements {
		if r.Level != swe3 {
			continue
		}
		k := r.Library + "|" + r.ModuleID
		if units[k] == nil {
			units[k] = map[int64]*storage.EdgedbRequirement{}
		}
		units[k][r.ObjectID] = r
	}
	return units
}

// a unit with the SWE.3 of ids 1 to 4: function 1 implements 1 and 2,
// function 2 implements 3 and 4, in the file of source code the file gives
//
// @implements TC_116@1.1.1
func Test_AFunctionImplementsTwoSwe3OfItsUnit(t *testing.T) {
	readOnlyData(t, "small")

	example := 0
	for k, unit := range unitsOfLibraries() {
		library, module, _ := strings.Cut(k, "|")
		file := sourceFileOf(t, module)
		functions := map[int][]int64{} //	n -> the ids it implements
		for id, r := range unit {
			for _, c := range r.ImplementedBy {
				m := codeText.FindStringSubmatch(c.ObjectText)
				if m == nil {
					t.Errorf("%s: %s implements %s", library, c.ObjectText, r.ObjectKey)
					continue
				}
				n, _ := strconv.Atoi(m[2])
				if c.ModuleID != file || c.Library != library {
					t.Errorf("%s: %s of %s stands in %s of %s, want %s", library, c.ObjectText, module, c.ModuleID, c.Library, file)
				}
				if int64(2*n-1) != id && int64(2*n) != id {
					t.Errorf("%s %s: function %d implements id %d, want 2n-1 or 2n", library, module, n, id)
				}
				functions[n] = append(functions[n], id)
			}
		}
		//	the example: ids 1 to 4, function 1 with 1 and 2, function 2 with 3 and 4
		if unit[1] != nil && unit[2] != nil && unit[3] != nil && unit[4] != nil &&
			len(unit[1].ImplementedBy)*len(unit[2].ImplementedBy)*len(unit[3].ImplementedBy)*len(unit[4].ImplementedBy) > 0 {
			example++
			for n, want := range map[int][]int64{1: {1, 2}, 2: {3, 4}} {
				if got := slices.Sorted(slices.Values(functions[n])); !slices.Equal(got, want) {
					t.Errorf("%s %s: function %d implements %v, want %v", library, module, n, got, want)
				}
			}
		}
	}
	if example == 0 {
		t.Fatal("no unit holds the SWE.3 of ids 1 to 4, each implemented")
	}
}

// a SWE.3 that does not stand in a library: the function it shares
// implements the other one alone there
//
//	A function implements the same SWE.3 in every library, so where one of
//	its two is not there yet, it implements the other alone.
//
// @implements TC_117@1.1.1
func Test_AFunctionImplementsOneAloneWhereTheOtherIsMissing(t *testing.T) {
	readOnlyData(t, "small")

	units := unitsOfLibraries()
	somewhere := map[string]bool{} //	unit module|id -> stands in some library
	for k, unit := range units {
		_, module, _ := strings.Cut(k, "|")
		for id := range unit {
			somewhere[module+"|"+strconv.FormatInt(id, 10)] = true
		}
	}

	alone := 0
	for k, unit := range units {
		library, module, _ := strings.Cut(k, "|")
		for id, r := range unit {
			partner := id + 1
			if id%2 == 0 {
				partner = id - 1
			}
			//	the other one stands in another library, not in this one
			if unit[partner] != nil || !somewhere[module+"|"+strconv.FormatInt(partner, 10)] {
				continue
			}
			//	the other one does not stand in this library
			for _, c := range r.ImplementedBy {
				if len(c.Implements) != 1 || c.Implements[0] != r {
					t.Errorf("%s %s: %s implements %d SWE.3, want %s alone, id %d not standing here", library, module, c.ObjectText, len(c.Implements), r.ObjectKey, partner)
				}
			}
			if len(r.ImplementedBy) > 0 {
				alone++
			}
		}
	}
	if alone == 0 {
		t.Fatal("no SWE.3 stands in a library without the other of its function")
	}
	t.Logf("%d SWE.3 implemented alone, the other of their function in another library and not in theirs", alone)
}
