package main

import (
	"fmt"
	"strings"

	storages "github.com/treporting/trace/storage"
)

// namedLibrary is a library as -delete-library names it: its lproject and its
// name, both empty where none is named
type namedLibrary struct {
	lproject, name string
}

func (l namedLibrary) String() string { return l.lproject + "@" + l.name }

// is says whether this is the library of the lproject and the name given
func (l namedLibrary) is(lproject, library string) bool {
	return l.name != "" && library == l.name && lproject == l.lproject
}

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

// removeLibrary removes the library -delete-library names from the storage,
// before the first library is handed to it, so that a library imported again
// is held once. Where it names none, nothing is removed.
//
// @implements SR_54@1.1.1
func (e *extractor) removeLibrary(storage storages.Import) error {

	if e.removingLibrary.name == "" {
		return nil
	}
	count, err := storage.DeleteLibrary(e.organization, e.removingLibrary.lproject, e.removingLibrary.name)
	if err != nil {
		return err
	}
	fmt.Printf("%s: library %s, %d objects removed from the storage\n", name, e.removingLibrary, count)
	return nil
}
