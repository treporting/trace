//go:build unit

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// the revision a build is stamped with: the library of trace where it is
// built from one, the commit where it is built from none
//
//	revision.sh in a repository of its own: a commit, the same commit
//	labelled as a library, a change on top of it, and a commit after it.
//
// @implements TC_177@2.1.1, TC_205@1.1.1
func Test_TheRevisionIsTheLibraryOrTheCommit(t *testing.T) {

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	script, err := filepath.Abs("revision.sh")
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()

	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...) //nolint:gosec // git with the arguments of this test
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v - %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	revision := func() string {
		t.Helper()
		out, err := exec.Command("sh", script, repo).CombinedOutput() //nolint:gosec // the script of this package on a repository of the test
		if err != nil {
			t.Fatalf("revision.sh: %v - %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, "f"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	git("init", "-q")
	write("one")
	git("add", "f")
	git("commit", "-q", "-m", "one")
	first := git("rev-parse", "--short=7", "HEAD")

	//	a commit no library holds: the commit
	if got := revision(); got != first {
		t.Errorf("an unlabelled commit answers %q, want %q", got, first)
	}

	//	the same commit as a library: the library
	git("tag", "P048.0")
	if got := revision(); got != "P048.0" {
		t.Errorf("a library answers %q, want P048.0", got)
	}

	//	the library changed in the tree: no library, the commit and dirty
	write("changed")
	if got := revision(); got != first+"-dirty" {
		t.Errorf("a changed library answers %q, want %q", got, first+"-dirty")
	}

	//	a commit after the library: the commit, not P048.0-1-g...
	git("commit", "-q", "-am", "two")
	second := git("rev-parse", "--short=7", "HEAD")
	if got := revision(); got != second {
		t.Errorf("a commit after the library answers %q, want %q", got, second)
	}
}
