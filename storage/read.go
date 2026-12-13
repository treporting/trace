package storage

import (
	"errors"
)

// the shape and the filter of a read by object identity
//
// The filter is four query arguments rather than four pieces of text. An
// ObjectKey carries no quote, so the concatenation this replaces was not
// unsafe, but it drifted from the schema the same way the inserts did: the
// shape asked for name and text long after those properties had become
// object_key and object_text, and nothing said so until a query ran.
const (
	readRequirement = `select Requirement {
	object_key, organization, project, system, module_id, release, revision,
	object_id, version, level, function, feature, mfunction, mfeature, status, mstatus, platform_launch,
	mplatform_launch, component, unit, coverage, object_text
} filter .organization = <str>$0
	and .project = <str>$1
	and .release = <str>$2
	and .object_key = <str>$3`

	readTestcase = `select Test {
	object_key, organization, project, system, module_id, release, revision,
	object_id, version, level, stream, status, mstatus, component, unit,
	object_text
} filter .organization = <str>$0
	and .project = <str>$1
	and .release = <str>$2
	and .object_key = <str>$3`
)

// ReadRequirementByOPBN is the one requirement with this object key in this release.
//
//	OPBN is organization, project, release and the object key - which was
//	called the name until 2026-09-13, and gave the function the N it keeps.
func (s *Storage) ReadRequirementByOPBN(organization, project, release, objectKey string) (requirement EdgedbRequirement, err error) {

	var list_requirements []EdgedbRequirement

	err = s.client.Query(s.ctx, readRequirement, &list_requirements,
		organization, project, release, objectKey)
	if err != nil {
		GetLogger().Error("ReadRequirementByOPBN", "organization", organization, "project", project,
			"release", release, "objectKey", objectKey, "error", err)
		return requirement, err
	}
	if len(list_requirements) == 1 {
		requirement = list_requirements[0]
	} else {
		err = errors.New("error: requirement not found for: organization=" + organization + ", project=" + project + ", release=" + release + ", object_key=" + objectKey)
		return requirement, err
	}

	return requirement, err
}

// ReadTestcaseByOPBN is the one testcase with this object key in this release.
func (s *Storage) ReadTestcaseByOPBN(organization, project, release, objectKey string) (testcase EdgedbTest, err error) {

	var list_testcases []EdgedbTest

	//	the scan reads the list, not the one
	//
	//	It read into &testcase and then asked len(list_testcases), which is zero
	//	for a list nothing ever wrote to - so this answered "not found" whatever
	//	the database held.
	err = s.client.Query(s.ctx, readTestcase, &list_testcases,
		organization, project, release, objectKey)
	if err != nil {
		GetLogger().Error("ReadTestcaseByOPBN", "organization", organization, "project", project,
			"release", release, "objectKey", objectKey, "error", err)
		return testcase, err
	}
	if len(list_testcases) == 1 {
		testcase = list_testcases[0]
	} else {
		err = errors.New("error: testcase not found for organization=" + organization + ", project=" + project + ", release=" + release + ", object_key=" + objectKey)
		return testcase, err
	}

	return testcase, err
}
