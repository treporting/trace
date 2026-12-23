//go:build unit

package generator

import (
	"github.com/treporting/trace/storage"
)

import (
	"strings"
	"testing"
)

// Test_EveryLevelHasAPlace is the table read on its own.
func Test_EveryLevelHasAPlace(t *testing.T) {

	byName := LevelByName()
	if len(byName) != len(Levels) {
		t.Errorf("Levels holds %d rows under %d names - a name is used twice",
			len(Levels), len(byName))
	}

	roots := 0
	for _, l := range Levels {
		if l.Under == "" {
			roots++
			continue
		}
		if _, ok := byName[l.Under]; !ok {
			t.Errorf("%q sits under %q, which is not a level", l.Name, l.Under)
		}
	}
	if roots != 1 {
		t.Errorf("%d roots - the trace starts once", roots)
	}

	for _, l := range Levels {
		if l.System == "" || l.Label == "" {
			t.Errorf("%q has no System or no Label", l.Name)
		}
		if len(l.Modules) == 0 {
			t.Errorf("%q has no module", l.Name)
		}
	}
}

// Test_EachLevelSitsInTheStoreItBelongsTo holds the store each level's
// objects live in. Seven stores: the system side and the software side keep
// their requirements apart, and test cases and test results are separate
// stores again on each side. It had been one store per kind, which put SWE.3
// and SYS.1 together and left no report able to tell them apart.
func Test_EachLevelSitsInTheStoreItBelongsTo(t *testing.T) {
	expected := map[string]string{
		"SYS.1": "s-1", "SYS.2": "s-1", "SYS.3": "s-1",
		"SYS.3=SWE.1": "s-2", "SWE.1": "s-2", "SWE.2": "s-2",
		"SWE.3": "s-3", "SC": "s-3",
		"VAL.1 TC": "s-4", "SYS.5 TC": "s-4", "SYS.4 TC": "s-4",
		"VAL.1 TR": "s-5", "SYS.5 TR": "s-5", "SYS.4 TR HiL": "s-5",
		"SWE.6 TP": "s-4",
		"SWE.6 TC": "s-3", "SWE.4 TC": "s-3", "SWE.5 TC": "s-3",
		"SWE.6 TR PiL": "s-7", "SWE.4 TR MiL": "s-7", "SWE.5 TR SiL": "s-7",
	}

	for _, lvl := range Levels {
		soll, benannt := expected[lvl.Name]
		if !benannt {
			t.Errorf("level %q is in the table but not in this list - "+
				"a new level needs a store", lvl.Name)
			continue
		}
		if lvl.System != soll {
			t.Errorf("level %q sits in %q, expected %q", lvl.Name, lvl.System, soll)
		}
		delete(expected, lvl.Name)
	}
	for name := range expected {
		t.Errorf("level %q is listed here but not in the table", name)
	}
}

// the stores read off the level table say what is in them
//
// Not the expected contents written out a second time - that is the list this
// replaces. What is checked is that every level is in exactly one store, that
// every store names the levels it holds, and that the categories follow the
// kinds.
func Test_TheStoresSayWhatTheyHold(t *testing.T) {

	stores := Stores()
	if len(stores) == 0 {
		t.Fatal("no store at all")
	}

	named := map[string]bool{}
	for _, store := range stores {
		if store.Name == "" || store.Category == "" {
			t.Errorf("store %+v is missing a field", store)
		}

		//	a level may be named by two stores, but only where it files its
		//	results per platform - the system test results go to SVN on one
		//	and to a document management system on the other
		for _, level := range strings.Split(store.Text, ", ") {
			if level == "" {
				continue
			}
			if named[level] && !perStream(level) {
				t.Errorf("level %s is named by two stores and is not run per stream", level)
			}
			named[level] = true
		}
	}

	for _, lvl := range Levels {
		if lvl.System == "" {
			continue
		}
		if !named[lvl.Name] {
			t.Errorf("level %s sits in %s, which does not name it", lvl.Name, lvl.System)
		}
	}

	//	every store is listed, with the tool it is kept in
	for _, store := range stores {
		if storeCategories[store.Name] == "" {
			t.Errorf("store %s is listed and no tool is named for it", store.Name)
		}
	}
	for name := range storeCategories {
		found := false
		for _, store := range stores {
			found = found || store.Name == name
		}
		if !found {
			t.Errorf("store %s is not listed", name)
		}
	}
}

// whether a level files its results per platform
func perStream(name string) bool {

	for _, lvl := range Levels {
		if lvl.Name == name {
			return len(lvl.SystemPerStream) > 1
		}
	}

	return false
}

// Every level the generator writes has a column in the head it gives.
//
//	The check the shared name table hid: the level table wrote "SYS.4 TR"
//	while SyntheticHeader called r3tr "SYS.4 TR HiL", and the table resolved
//	"SYS.4 TR" anyway through an alias of its own. Through the head - which
//	is the only place a name may be resolved - those results had no column.
func Test_EveryGeneratedLevelHasAColumn(t *testing.T) {

	head := storage.SyntheticHead()
	for _, level := range Levels {
		if head.KeyOf(level.Name) == "" {
			t.Errorf("the generator writes %q, which its head %v does not name",
				level.Name, head)
		}
	}
}
