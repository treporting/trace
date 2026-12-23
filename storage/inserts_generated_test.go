//go:build unit

package storage

// A generated statement is only worth anything if it matches the schema it was
// generated from. A forgotten `go generate` would leave an insert behind that
// the compiler still accepts and the database rejects - which is the failure the
// generator exists to prevent, so it is checked rather than remembered.
//
// The generator runs again here, writing to stdout, and the result is compared
// with what is committed. It runs in the test gate.

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func Test_InsertsGenerated_IsUpToDate(t *testing.T) {

	want, err := os.ReadFile("inserts_generated.go")
	if err != nil {
		t.Fatalf("the generated file is missing, run: go generate ./storage (%v)", err)
	}

	//	the same command as the go:generate line in generate.go, with "-" for the
	//	output so that every argument here is a literal and no file is written
	cmd := exec.Command("go", "run", "./cmd/gelinserts", "default.gel", "model.go", "-")
	fresh, err := cmd.Output()
	if err != nil {
		t.Fatalf("running the generator failed: %v", err)
	}

	//	the line endings are levelled before comparing
	//
	//	.gitattributes says "* text=auto": git stores LF and checks the file
	//	out in the platform's own ending, CRLF on the windows machines. The
	//	generator writes LF whatever the platform, so there the committed file
	//	carries one byte more per line than the fresh one - 366 lines and 366
	//	bytes apart - and the first difference reads as two identical lines,
	//	because a CR shows as nothing in the message. This test is about the
	//	content; the ending is the checkout's business. Same in
	//	a test of generated columns.
	committed := strings.ReplaceAll(string(want), "\r\n", "\n")
	generated := strings.ReplaceAll(string(fresh), "\r\n", "\n")

	if generated == committed {
		return
	}

	t.Errorf("inserts_generated.go is out of date, run: go generate ./storage")
	t.Errorf("committed: %d bytes, freshly generated: %d bytes", len(committed), len(generated))

	//	name the first line that differs, which is usually enough to see what
	//	moved in the schema or in a tag
	wl := strings.Split(committed, "\n")
	fl := strings.Split(generated, "\n")
	for i := 0; i < len(wl) || i < len(fl); i++ {
		var a, b string
		if i < len(wl) {
			a = wl[i]
		}
		if i < len(fl) {
			b = fl[i]
		}
		if a != b {
			t.Errorf("first difference at line %d:\n  committed: %q\n  generated: %q", i+1, a, b)
			return
		}
	}
}
