//go:build unit

package storage_test

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// an error and a warning are recorded each with its time and its cause
//
//	The logger writes to the console as it is when a line is written, so the
//	console taken over here sees both lines.
//
// @implements TC_116@1.1.1
func Test_AnErrorAndAWarningAreRecordedWithTimeAndCause(t *testing.T) {

	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stdout
	os.Stdout = write
	storage.GetLogger().Error("read failed", "error", errors.New("the file is gone"))
	storage.GetLogger().Warn("no release named", "release", "R9")
	os.Stdout = was
	if err := write.Close(); err != nil {
		t.Fatal(err)
	}
	written, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(string(written)), "\n")
	if len(lines) != 2 {
		t.Fatalf("%d lines recorded, want 2: %q", len(lines), written)
	}
	for i, want := range []struct{ level, cause string }{
		{"level=ERROR", `error="the file is gone"`},
		{"level=WARN", "release=R9"},
	} {
		if !strings.HasPrefix(lines[i], "time=") || !strings.Contains(lines[i], want.level) ||
			!strings.Contains(lines[i], want.cause) {
			t.Errorf("line %d is %q, want its time, %s and %s", i+1, lines[i], want.level, want.cause)
		}
	}
}
