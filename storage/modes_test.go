//go:build unit

package storage

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// an options file for a gel server on a port nothing listens on
func optionsOfAnUnreachableServer(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	options, err := json.Marshal(map[string]any{
		"Host": "127.0.0.1", "Port": port, "Branch": "main",
		//	not the half minute a client waits for a server by default
		"WaitUntilAvailable": 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "options.json")
	if err := os.WriteFile(path, options, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// a storage in the mode database whose server cannot be reached: the read
// fails with the error
//
//	Both times it is asked: on the way in, where a reporter that cannot reach
//	its branch does not start, and on a read, which is made anew for each
//	request and says which read it was and why it failed.
//
// @implements TC_45@1.1.1
func Test_AnUnreachableServerFailsTheReadWithTheError(t *testing.T) {

	storage := New(false)
	if err := storage.InitDatabases(optionsOfAnUnreachableServer(t)); err == nil {
		t.Fatal("connected to a server nothing listens for")
	}

	_, err := NewBranch(storage).Projects()
	if err == nil {
		t.Fatal("the read answered from a server that cannot be reached")
	}
	var readError *ReadError
	if !errors.As(err, &readError) {
		t.Errorf("the read failed with %T, want a ReadError", err)
	}
	if !strings.Contains(err.Error(), "reading the projects") {
		t.Errorf("the read failed with %q, want it to say which read", err)
	}
}

// a storage in the mode file hands the data set of the data file
//
// @implements TC_46@1.1.1
func Test_TheFileModeHandsTheDataSetOfTheFile(t *testing.T) {

	written := SyntheticDataModel{Requirements: requirementsOfTwoReleases()}
	path := filepath.Join(t.TempDir(), "data.json")
	if err := written.Write(path); err != nil {
		t.Fatal(err)
	}

	saved := SyntheticData
	t.Cleanup(func() { SyntheticData = saved })
	if err := SyntheticData.Read(path); err != nil {
		t.Fatal(err)
	}

	counts, err := Memory{From: "file=" + path}.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.Requirements != len(written.Requirements) {
		t.Errorf("%d requirements handed, the file holds %d", counts.Requirements, len(written.Requirements))
	}
	var keys []string
	for _, r := range SyntheticData.Requirements {
		keys = append(keys, r.ObjectKey+" "+r.Release+" "+r.MFunction)
	}
	if want := "KF-1 R1 function-1,KF-2 R1 function-1,KF-3 R1 function-2,KF-4 R2 function-1"; strings.Join(keys, ",") != want {
		t.Errorf("the requirements handed are %v, want %s", keys, want)
	}
}

// a storage in the mode file whose file cannot be read: the read fails with
// the error
//
// @implements TC_47@1.1.1
func Test_AFileThatCannotBeReadFailsWithTheError(t *testing.T) {

	directory := t.TempDir()
	broken := filepath.Join(directory, "broken.json")
	if err := os.WriteFile(broken, []byte("{ not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	for name, path := range map[string]string{
		"missing": filepath.Join(directory, "missing.json"),
		"broken":  broken,
	} {
		var data SyntheticDataModel
		err := data.Read(path)
		if err == nil {
			t.Errorf("%s: the file is read", name)
			continue
		}
		if !strings.Contains(err.Error(), filepath.Base(path)) {
			t.Errorf("%s: failed with %q, want it to name the file", name, err)
		}
	}
}
