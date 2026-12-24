//go:build unit

package main

// The command run in this process, on the schema and the model of the
// storage: what it writes is the file committed beside them.
//
//	Test_InsertsGenerated_IsUpToDate of the storage asks the same with
//	go run, in a process of its own, so nothing it runs of the command counts
//	in the coverage; this one does.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test_Main_WritesTheCommittedFile(t *testing.T) {

	out := filepath.Join(t.TempDir(), "inserts_generated.go")
	args, stderr := os.Args, os.Stderr
	t.Cleanup(func() { os.Args, os.Stderr = args, stderr })
	discard, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = discard.Close() })
	os.Args = []string{"gelinserts", "../../default.gel", "../../model.go", out}
	os.Stderr = discard

	main()

	written, err := os.ReadFile(out) //nolint:gosec // the file of this test's own folder
	if err != nil {
		t.Fatal(err)
	}
	committed, err := os.ReadFile("../../inserts_generated.go")
	if err != nil {
		t.Fatal(err)
	}
	//	the line endings are levelled, as in Test_InsertsGenerated_IsUpToDate
	if strings.ReplaceAll(string(written), "\r\n", "\n") != strings.ReplaceAll(string(committed), "\r\n", "\n") {
		t.Errorf("the command writes %d bytes, the committed file holds %d", len(written), len(committed))
	}
}
