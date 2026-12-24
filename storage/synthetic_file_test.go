//go:build unit

package storage_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/treporting/trace/storage"
)

// a generated set written and read back is the set it was
//
// The file of 2026-10-23: every object once, every link where it was. Held
// three ways - written again it is the same file to the byte; what the
// generator shares stays one object; and the links the json of the tree
// lost - a testcase's TestFor, a measure's Controls, a clause's
// Requirements, IsRoot - point at the objects of the lists the routes read.
func Test_TheFileReadsBackTheSet(t *testing.T) {

	readOnlyData(t, "small")

	dir := t.TempDir()
	first := filepath.Join(dir, "first.json")
	second := filepath.Join(dir, "second.json")

	if err := storage.SyntheticData.Write(first); err != nil {
		t.Fatalf("Write: %v", err)
	}
	var read storage.SyntheticDataModel
	if err := read.Read(first); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if err := read.Write(second); err != nil {
		t.Fatalf("Write of what was read: %v", err)
	}
	a, _ := os.ReadFile(filepath.Clean(first))
	b, _ := os.ReadFile(filepath.Clean(second))
	if !bytes.Equal(a, b) {
		t.Fatalf("written again, the file differs: %d bytes against %d", len(a), len(b))
	}

	//	the counts the version answers, for the read set as for the generated
	was := storage.SyntheticData
	want, _ := storage.Memory{}.Counts()
	storage.SyntheticData = read
	got, _ := storage.Memory{}.Counts()
	storage.SyntheticData = was
	if got != want {
		t.Errorf("counts read back %+v, generated %+v", got, want)
	}

	//	a requirement with several parents is one object, reached from each
	inList := map[*storage.EdgedbRequirement]bool{}
	for _, r := range read.Requirements {
		inList[r] = true
	}
	parents := map[*storage.EdgedbRequirement]int{}
	for _, r := range read.Requirements {
		for _, child := range r.ParentOf {
			if !inList[child] {
				t.Fatalf("%s hangs a child that is not in the list - a copy", r.ObjectKey)
			}
			parents[child]++
		}
	}
	shared := 0
	for _, n := range parents {
		if n > 1 {
			shared++
		}
	}
	if shared == 0 {
		t.Error("no requirement has two parents - the shared SYS.2 came back as copies")
	}

	//	the links the tree's json lost
	testFor, roots := 0, 0
	for _, r := range read.Requirements {
		if r.IsRoot {
			roots++
		}
		for _, tc := range r.TestedBy {
			for _, back := range tc.TestFor {
				if !inList[back] {
					t.Fatalf("testcase %s is for a requirement not in the list", tc.ObjectKey)
				}
				testFor++
			}
		}
	}
	controls, addressed := 0, 0
	for _, h := range read.Hazards {
		for _, r := range h.Controls {
			if !inList[r] {
				t.Fatalf("measure %s controls a requirement not in the list", h.ObjectKey)
			}
			controls++
		}
	}
	for _, n := range read.Normatives {
		for _, r := range n.Requirements {
			if !inList[r] {
				t.Fatalf("clause %s names a requirement not in the list", n.ObjectKey)
			}
			addressed++
		}
	}
	if testFor == 0 || roots == 0 || controls == 0 || addressed == 0 ||
		len(read.Artifacts) == 0 || len(read.Systems) == 0 {
		t.Errorf("lost on the way: %d TestFor, %d roots, %d controls, %d addressed, %d artifacts, %d systems",
			testFor, roots, controls, addressed, len(read.Artifacts), len(read.Systems))
	}
	t.Logf("%d bytes, %d requirements shared by several parents", len(a), shared)
}

// a file of another format is refused with a reason, and so is the tree's
// json written before 2026-10-23
func Test_TheFileRefusesAnotherFormat(t *testing.T) {

	path := filepath.Join(t.TempDir(), "old.json")
	if err := os.WriteFile(path, []byte(`{"Organizations":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var read storage.SyntheticDataModel
	if err := read.Read(path); err == nil {
		t.Error("the tree's json was read as if it were the file")
	}
}
