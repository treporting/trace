//go:build unit

package generator

import (
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// every DOORS module counts its objects from 1, and PREFIX:ID names one of them
//
// What DOORS does and the generator does since 2026-10-17: the three SYS.1
// modules of the three functions each start at 1, and so does every unit. The
// numbers of a module are 1 to n without a gap, the key is unique within a
// project, and an object keeps it in every library and release.
// @implements TC_43@1.1.1
func Test_EveryModuleCountsFromOne(t *testing.T) {

	readOnlyData(t, "small")

	type object struct{ project, prefix, path string }
	idsOf := map[string]map[int64]bool{} //	project|prefix -> the ids
	keyOf := map[object]string{}
	objectOf := map[string]object{} //	project|key -> the object

	add := func(project, key, path string, id int64) {

		prefix, number, ok := strings.Cut(key, ":")
		if !ok || number == "" {
			t.Fatalf("%s is not PREFIX:ID", key)
		}
		module := project + "|" + prefix
		if idsOf[module] == nil {
			idsOf[module] = map[int64]bool{}
		}
		idsOf[module][id] = true

		o := object{project, prefix, path}
		if seen, ok := keyOf[o]; ok && seen != key {
			t.Fatalf("%s in %s is %s and %s", path, prefix, seen, key)
		}
		keyOf[o] = key
		if seen, ok := objectOf[project+"|"+key]; ok && seen != o {
			t.Fatalf("%s names %v and %v", key, seen, o)
		}
		objectOf[project+"|"+key] = o
	}

	//	the testcases and results hang on the requirements, the lists of
	//	their own are not filled by the generator
	//	the key given twice under the key its module would give it:
	//	its id is its own and counts in its module, the key is
	//	Test_AKeyGivenTwice's
	for _, r := range storage.SyntheticData.Requirements {
		key := r.ObjectKey
		if keyGivenTwice(r) {
			prefix, _, _ := strings.Cut(key, ":")
			key = strings.TrimRight(prefix, "0123456789") + strconv.Itoa(numberIn(r.ModuleID)) +
				":" + strconv.FormatInt(r.ObjectID, 10)
		}
		add(r.Project, key, r.ObjectText, r.ObjectID)
		for _, tc := range r.TestedBy {
			add(tc.Project, tc.ObjectKey, tc.ObjectText, tc.ObjectID)
			for _, tr := range tc.ResultOf {
				add(tr.Project, tr.ObjectKey, tr.ObjectText, tr.ObjectID)
			}
		}
	}

	for module, ids := range idsOf {
		for n := int64(1); n <= int64(len(ids)); n++ {
			if !ids[n] {
				t.Fatalf("%s holds %d objects but no %d", module, len(ids), n)
			}
		}
	}

	//	the three functions are three modules
	//	R1, the key of SYS.1 - the prefix is built off the key since the
	//	data carries keys, so every process reads the same one
	for _, prefix := range []string{"R1F1", "R1F2", "R1F3"} {
		if !idsOf["rproject-1.1|"+prefix][1] {
			t.Errorf("no %s:1 - is each function a module of its own?", prefix)
		}
	}

	t.Logf("%d modules, %d objects", len(idsOf), len(keyOf))
}

// an artifact carries the prefix of the objects in its module
// @implements TC_44@1.1.1
func Test_TheArtifactCarriesThePrefix(t *testing.T) {

	readOnlyData(t, "small")

	prefixesOf := map[string]map[string]bool{} //	project|module -> prefixes
	note := func(project, module, key string) {
		prefix, _, _ := strings.Cut(key, ":")
		if prefixesOf[project+"|"+module] == nil {
			prefixesOf[project+"|"+module] = map[string]bool{}
		}
		prefixesOf[project+"|"+module][prefix] = true
	}
	//	the testcases and results hang on the requirements, the lists of
	//	their own are not filled by the generator
	//	but the key given twice, which is Test_AKeyGivenTwice's
	for _, r := range storage.SyntheticData.Requirements {
		if !keyGivenTwice(r) {
			note(r.Project, r.ModuleID, r.ObjectKey)
		}
		for _, tc := range r.TestedBy {
			note(tc.Project, tc.ModuleID, tc.ObjectKey)
			for _, tr := range tc.ResultOf {
				note(tr.Project, tr.ModuleID, tr.ObjectKey)
			}
		}
	}

	checked := 0
	for _, a := range storage.SyntheticData.Artifacts {
		if a.ModulePrefix == "" {
			t.Fatalf("artifact %s of %s carries no prefix", a.ModuleID, a.Project)
		}
		prefixes := prefixesOf[a.Project+"|"+a.ModuleID]
		if prefixes == nil {
			continue //	a module whose objects hang under another project
		}
		if len(prefixes) != 1 || !prefixes[a.ModulePrefix] {
			t.Fatalf("artifact %s of %s carries %s, its objects begin with %v",
				a.ModuleID, a.Project, a.ModulePrefix, prefixes)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no artifact was checked against its objects")
	}
	t.Logf("%d of %d artifacts checked against their objects", checked, len(storage.SyntheticData.Artifacts))
}

// an artifact says the platform or the stream it was delivered on, apart
//
// A SYS or vehicle test on a platform, a SWE test in a stream, and neither
// where the level is written once for all of them - a requirement, a
// specification. Both shared Stream until 2026-10-17, and the artifacts table
// read "platform-1" under stream.
//
// @implements TC_119@1.1.1
func Test_AnArtifactSaysItsPlatformOrItsStream(t *testing.T) {

	readOnlyData(t, "small")

	levelOf := map[string]Level{}
	for _, lvl := range Levels {
		levelOf[lvl.Name] = lvl
	}

	seen := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		lvl := levelOf[nameOf(a.Level)]
		switch {
		case !lvl.PerStream:
			if a.Platform != "" || a.Stream != "" {
				t.Fatalf("%s %s is delivered on %q in %q, want neither", nameOf(a.Level), a.ModuleID, a.Platform, a.Stream)
			}
			seen["neither"]++
		case onPlatform(lvl):
			if !strings.HasPrefix(a.Platform, "platform-") || a.Stream != "" {
				t.Fatalf("%s %s is delivered on %q in %q, want a platform alone", nameOf(a.Level), a.ModuleID, a.Platform, a.Stream)
			}
			seen["platform"]++
		default:
			if a.Platform != "" || !strings.HasPrefix(a.Stream, "stream-") {
				t.Fatalf("%s %s is delivered on %q in %q, want a stream alone", nameOf(a.Level), a.ModuleID, a.Platform, a.Stream)
			}
			seen["stream"]++
		}
	}
	if len(seen) != 3 {
		t.Errorf("artifacts seen: %v, want all three kinds", seen)
	}
	t.Logf("%v", seen)
}
