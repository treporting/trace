package extract

import (
	"fmt"
	"strings"

	configuration "github.com/treporting/connector/configuration"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
)

// Removal is what the command line of extractor-trace asks to remove from the
// storage before the first library of the run is handed: all of it, a
// release of the rproject, or a library of an lproject - each where it is
// set.
//
//	Removed once, by extractor-trace, and not by its packages: each of them
//	writes at its end, one after the other, and a package that removed then
//	would remove what the one before it wrote. A package only adds.
type Removal struct {
	// All empties the storage: every requirement, test, piece of code,
	// artifact, baseline, system, project and head
	All bool
	// Release is the release of the rproject to remove, with the libraries
	// it delivers and what they hold
	Release string
	// Library is the library to remove, as -delete-library names it:
	// <lproject>@<library>
	Library string
}

// none says whether the removal removes nothing.
func (r Removal) none() bool { return !r.All && r.Release == "" && r.Library == "" }

// namedLibrary is a library as -delete-library names it: its lproject and its
// name, both empty where none is named
type namedLibrary struct {
	lproject, name string
}

func (l namedLibrary) String() string { return l.lproject + "@" + l.name }

// libraryNamed is the library a value of -delete-library names,
// <lproject>@<library>: split at its last @, since a name of an lproject
// holds slashes and no @
func libraryNamed(value string) (namedLibrary, error) {

	at := strings.LastIndex(value, "@")
	if at <= 0 || at == len(value)-1 {
		return namedLibrary{}, fmt.Errorf("-delete-library %q: name the lproject and the library, "+
			"<lproject>@<library>, e.g. connector/svn@P0521.0", value)
	}
	return namedLibrary{lproject: value[:at], name: value[at+1:]}, nil
}

// Removable is an error before any file is read: a library -delete-library
// names that names no lproject, or a release or a library to remove where
// the storage is a running reporter, which removes none.
//
// @implements SR_43@1.1.1, SR_54@1.1.1
func Removable(config *configuration.Configuration, r Removal) error {

	if r.Library != "" {
		if _, err := libraryNamed(r.Library); err != nil {
			return err
		}
	}
	if r.Release == "" && r.Library == "" {
		return nil
	}
	mode, _, err := config.StorageMode()
	if err != nil {
		return err
	}
	if mode != "reporter" {
		return nil
	}
	if r.Release != "" {
		return fmt.Errorf("-delete-release %s: %w", r.Release, rest.ErrNoReleaseRemoval)
	}
	return fmt.Errorf("-delete-library %s: %w", r.Library, rest.ErrNoLibraryRemoval)
}

// Remove removes from the storage the configuration names what the removal
// asks, before the first library of the run is handed, so that a release or
// a library imported again is held once: the storage emptied, then the
// release, then the library. Where it asks nothing, the storage is not
// opened.
//
//	The removal first, as it was asked for, and on its own: a file the walk
//	refuses writes nothing, and still the release is gone. Until 2026-12-24
//	a refused file removed nothing either, so a release whose old tag held
//	one file the extractor of the day refuses could not be imported again -
//	its libraries stayed kept already.
//
// @implements SR_43@1.1.1, SR_54@1.1.1
func Remove(config *configuration.Configuration, options, branch string, verbose bool, r Removal) error {

	if r.none() {
		return nil
	}
	if err := Removable(config, r); err != nil {
		return err
	}
	storage, done, err := open(config, options, branch, verbose)
	if err != nil {
		return err
	}
	defer done()
	return remove(storage, config.Organization, config.RProject.Name, r)
}

// remove is Remove on a storage open already.
func remove(storage storages.Import, organization, rproject string, r Removal) error {

	if r.All {
		if err := clear(storage); err != nil {
			return err
		}
	}
	if r.Release != "" {
		count, err := storage.DeleteRelease(organization, rproject, r.Release)
		if err != nil {
			return err
		}
		fmt.Printf("release %s of %s, %d objects removed from the storage\n", r.Release, rproject, count)
	}
	if r.Library != "" {
		library, err := libraryNamed(r.Library)
		if err != nil {
			return err
		}
		count, err := storage.DeleteLibrary(organization, library.lproject, library.name)
		if err != nil {
			return err
		}
		fmt.Printf("library %s, %d objects removed from the storage\n", library, count)
	}
	return nil
}

// clear removes what an earlier run wrote into the storage
func clear(storage storages.Import) error {

	for _, remove := range []struct {
		what string
		run  func() (int, error)
	}{
		{"requirements", func() (int, error) { return storage.DeleteRequirement("") }},
		{"test cases", func() (int, error) { return storage.DeleteTestcase("") }},
		{"test procedures", func() (int, error) { return storage.DeleteTestprocedure("") }},
		{"test results", func() (int, error) { return storage.DeleteTestresult("") }},
		{"hazards and measures", func() (int, error) { return storage.DeleteHazard("") }},
		{"code", storage.DeleteCode},
		{"components", storage.DeleteComponent},
		{"artifacts", storage.DeleteArtifact},
		{"baselines", storage.DeleteBaseline},
		{"systems", storage.DeleteSystem},
		{"projects", storage.DeleteProject},
		{"head columns", storage.DeleteHeader},
	} {
		count, err := remove.run()
		if err != nil {
			return fmt.Errorf("removing the %s: %w", remove.what, err)
		}
		fmt.Printf("%d %s removed from the storage\n", count, remove.what)
	}
	return nil
}
