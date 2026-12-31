//go:build unit

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// the tag a build is stamped with: the library of trace where it is built
// from one, empty where it is built from none
//
//	tag.sh in a repository of its own: a commit, the same commit labelled as
//	a library, a change on top of it, and a commit after it.
//
// @implements TC_239@1.1.1, TC_240@1.1.1
func Test_TheTagIsTheLibraryOrEmpty(t *testing.T) {

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	script, err := filepath.Abs("tag.sh")
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()

	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...) //nolint:gosec // git with the arguments of this test
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v - %s", args, err, out)
		}
	}
	tag := func() string {
		t.Helper()
		out, err := exec.Command("sh", script, repo).CombinedOutput() //nolint:gosec // the script of this package on a repository of the test
		if err != nil {
			t.Fatalf("tag.sh: %v - %s", err, out)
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

	//	a commit no library holds: empty
	if got := tag(); got != "" {
		t.Errorf("an unlabelled commit answers %q, want it empty", got)
	}

	//	the same commit as a library: the library
	git("tag", "P053.0")
	if got := tag(); got != "P053.0" {
		t.Errorf("a library answers %q, want P053.0", got)
	}

	//	the library changed in the tree: no library, empty
	write("changed")
	if got := tag(); got != "" {
		t.Errorf("a changed library answers %q, want it empty", got)
	}

	//	a commit after the library: empty, not P053.0
	git("commit", "-q", "-am", "two")
	if got := tag(); got != "" {
		t.Errorf("a commit after the library answers %q, want it empty", got)
	}
}
