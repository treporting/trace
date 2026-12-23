//go:build integration && roundtrip

package storage

import "flag"

// The instance and the branch the gel tests write and read, for the tests
// inside this package and, as GelOptions and GelBranch, for those of
// storage_test: one test binary holds both, so the flags are declared once,
// here, where the inside is initialized first.
var (
	gelOptions = flag.String("gel-options", "", "the options file for the instance")
	gelBranch  = flag.String("gel-branch", "", "the branch to write and read")

	GelOptions = gelOptions
	GelBranch  = gelBranch
)
