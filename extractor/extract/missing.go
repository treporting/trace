package extract

import (
	"strings"

	storages "github.com/treporting/trace/storage"
)

// notRead is the target of a link whose end no file of the run holds
const notRead = "not read"

// sayMissing says a link read whose end is missing: its source, the id it
// names, and what was read under that key
//
// @implements SR_12@3.1.1
func sayMissing(release, source, id, target string) {
	sayWarning("%s in %s names %s, %s", source, release, id, target)
}

// ofObject is the source of a link as sayMissing says it: its key, version
// and status, e.g. SR_5@1.1.2 obsolete
func ofObject(key, version, status string) string {

	if version != "" {
		key += "@" + version
	}
	return strings.TrimSpace(key + " " + status)
}

// readWith is a requirement read under the key a link names, by its version
// and status, e.g. read 4.1.1 approved
func readWith(requirement *storages.EdgedbRequirement) string {
	return strings.TrimSpace("read " + requirement.Version + " " + requirement.MStatus)
}

// ofRequirement is a requirement as the source of a link, its key alone
// where it was not kept
func ofRequirement(key string, requirement *storages.EdgedbRequirement) string {

	if requirement == nil {
		return key
	}
	return ofObject(requirement.ObjectKey, requirement.Version, requirement.MStatus)
}

// readAs is what was read under the key of an id whose end is missing: the
// version and status of each requirement of the key, read in this run or by
// an earlier run of the release - with another first number of its version,
// or the link would have found it - else not read
//
// @implements SR_12@3.1.1
func (e *extractor) readAs(storage storages.Import, read map[string]*storages.EdgedbRequirement,
	id, release string) (string, error) {

	key, _, _ := strings.Cut(id, "@")
	if requirement, ok := read[key]; ok {
		return readWith(requirement), nil
	}
	level, ok := e.config.LevelOfPrefix(prefix(key))
	if !ok {
		return notRead, nil
	}
	all, err := storage.FindRequirements(e.organization, append([]string{e.rproject}, e.lprojects...),
		release, key, level)
	if err != nil {
		return "", err
	}
	if len(all) == 0 {
		return notRead, nil
	}
	var as []string
	for _, requirement := range all {
		as = append(as, readWith(&requirement))
	}
	return strings.Join(as, ", "), nil
}
