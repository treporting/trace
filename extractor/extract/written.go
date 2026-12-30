package extract

import (
	"strings"

	storages "github.com/treporting/trace/storage"
)

//	What a program links to that another one reads, it finds where that one
//	wrote it: in the storage, in the same baseline - the project of the run,
//	the release and the library of the label. extractor-trace closes the
//	programs in the order of its -plugin, extractyaml before extractcode
//	before extractmd, so each finds what the ones before it wrote.

// narrowingOf is the baseline of a label, as the storage narrows by it.
func (e *extractor) narrowingOf(current *label) storages.Narrowing {

	library := current.library
	return storages.Narrowing{Organization: e.organization, Projects: []string{e.project}, Release: current.name,
		Library: &library}
}

// holdsAny says whether any file of the label holds something count counts.
func holdsAny(current *label, count func(*document) int) bool {

	for _, document := range current.files {
		if count(document) > 0 {
			return true
		}
	}
	return false
}

// writtenOf is every object of the kind the storage holds in the baseline of
// the label, by its key.
func writtenOf[T any](e *extractor, storage storages.Import, current *label, kind string,
	key func(*T) string) (map[string]*T, error) {

	var all []T
	if err := storage.Find(kind, e.narrowingOf(current), &all); err != nil {
		return nil, err
	}
	byKey := map[string]*T{}
	for i := range all {
		byKey[key(&all[i])] = &all[i]
	}
	return byKey, nil
}

// proceduresWritten is every test procedure the storage holds in the
// baseline of the label, by its name, as a verdict names it: the key is its
// file and its name, folder/file@TestID.
//
//	Its ids, the test cases it implements and the requirements it verifies,
//	are its target_ids: a verdict tells two of one name apart by a test case
//	or a requirement only one of them names, and their keys tell the two
//	kinds apart.
func (e *extractor) proceduresWritten(storage storages.Import, current *label) (map[string][]carried, error) {

	var all []storages.EdgedbTest
	if err := storage.Find("testprocedures", e.narrowingOf(current), &all); err != nil {
		return nil, err
	}
	procedures := map[string][]carried{}
	for i := range all {
		tp := &all[i]
		testName := tp.ObjectKey[strings.LastIndex(tp.ObjectKey, "@")+1:]
		var ids []string
		if tp.TargetIDs != "" {
			ids = strings.Split(tp.TargetIDs, ",")
		}
		procedures[testName] = append(procedures[testName], carried{tp, ids, ids})
	}
	return procedures, nil
}

// sourceCodeWritten is every piece of source code the storage holds in the
// baseline of the label.
func (e *extractor) sourceCodeWritten(storage storages.Import, current *label) ([]*storages.EdgedbCode, error) {

	narrowing := e.narrowingOf(current)
	narrowing.Level = "sc1"
	var all []storages.EdgedbCode
	if err := storage.Find("code", narrowing, &all); err != nil {
		return nil, err
	}
	pieces := make([]*storages.EdgedbCode, 0, len(all))
	for i := range all {
		pieces = append(pieces, &all[i])
	}
	return pieces, nil
}
