// Package contains the definition of model=gelclient.
package storage

import "github.com/geldata/gel-go/geltypes"

type EdgedbResult struct {
	ID geltypes.UUID `gel:"id" json:"-"`
}

// swagger:model
//
// @implements SR_50@1.1.1
type EdgedbRequirement struct {
	Type string `edgedb:"$type" value:"default::Requirement" json:"-"`

	//	ID is the database's own key and is not answered
	//
	//	json:"-" on every type since 2026-10-12. It was serialised into every
	//	row of every payload as "ID", nothing in any viewer reads it, and for
	//	the file source it is the zero uuid - a value that says nothing. It was
	//	also the only difference left between an answer from source=file and
	//	the same answer from source=edgedb: 161 leaves of 3098 on the feature
	//	tree of tiny, every one of them this field.

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	Version      string        `gel:"version" json:"version,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`

	//	the library this object was delivered in, empty above SWE.3
	//
	//	A library is a delivery of the subsystem, and an object belongs to one
	//	of them. Without it the status of a library is not a question that can
	//	be asked: every object would be in every one.
	Library string `gel:"library" json:"library,omitempty"`

	ModulePrefix string `gel:"module_prefix" json:"module_prefix,omitempty"`

	Category        string `gel:"category" json:"category,omitempty"`
	Level           string `gel:"level" json:"level,omitempty"`
	Function        string `gel:"function" json:"function,omitempty"`
	MFunction       string `gel:"mfunction" json:"mfunction,omitempty"`
	Feature         string `gel:"feature" json:"feature,omitempty"`
	MFeature        string `gel:"mfeature" json:"mfeature,omitempty"`
	Status          string `gel:"status" json:"status,omitempty"`
	IStatus         string `gel:"istatus" json:"istatus,omitempty"`
	MStatus         string `gel:"mstatus" json:"mstatus,omitempty"`
	Priority        string `gel:"priority" json:"priority,omitempty"`
	IPriority       string `gel:"ipriority" json:"ipriority,omitempty"`
	MPriority       string `gel:"mpriority" json:"mpriority,omitempty"`
	PlatformLaunch  string `gel:"platform_launch" json:"platform_launch,omitempty"`
	MPlatformLaunch string `gel:"mplatform_launch" json:"mplatform_launch,omitempty"`
	Coverage        string `gel:"coverage" json:"coverage,omitempty"`
	Component       string `gel:"component" json:"component,omitempty"`
	Unit            string `gel:"unit" json:"unit,omitempty"`
	ObjectText      string `gel:"object_text" json:"object_text,omitempty"`

	//	the title of the object, as the extractor wrote it: its own, or the
	//	first 100 characters of its text where its source holds none
	ObjectTitle string `gel:"object_title" json:"object_title,omitempty"`

	//	the safety the requirement is classified with, one bare value
	//
	//	Drawn on a root and carried down the trace the way the priority is,
	//	onto the testcases and their results; a shared requirement takes the
	//	higher of its parents' - see HigherIn. Since 2026-10-17.
	Safety  string `gel:"safety" json:"safety,omitempty"`
	MSafety string `gel:"msafety" json:"msafety,omitempty"`

	//	how the requirement is to be verified, as its source names it -
	//	test, inspection, demonstration, analysis - comma-separated; "" where
	//	the source names none. Since 2026-11-16.
	VerificationMethod string `gel:"verification_method" json:"verification_method,omitempty"`

	//	the object as DOORS numbers and names it
	ObjectHID     string `gel:"object_hid" json:"object_hid,omitempty"`
	ObjectHeading string `gel:"object_heading" json:"object_heading,omitempty"`
	Changes       string `gel:"changes" json:"changes,omitempty"`

	//	the keys - the persisted form of a relation, beside the links below,
	//	which are the in-memory form
	SourceIDs    string `gel:"source_ids" json:"source_ids,omitempty"`
	TargetIDs    string `gel:"target_ids" json:"target_ids,omitempty"`
	TestIDs      string `gel:"test_ids" json:"test_ids,omitempty"`
	SignalIDs    string `gel:"signal_ids" json:"signal_ids,omitempty"`
	ParameterIDs string `gel:"parameter_ids" json:"parameter_ids,omitempty"`
	IssueIDs     string `gel:"issue_ids" json:"issue_ids,omitempty"`

	//	IsRoot says that nothing has this requirement in its parentOf
	//
	//	A property, because the question cannot be indexed as a link: see
	//	default.gel. Set by CreateSyntheticData over the finished tree, so the
	//	tree in memory and a branch agree on it.
	//
	//	json:"-" because no client reads it. It is a structural fact the
	//	reporter derives for itself where it needs it - hierarchyOf counts
	//	parents, Branch.Tree keeps a map of them - and a field in an answer
	//	that nobody reads is a field two sources can disagree about unnoticed.
	IsRoot bool `gel:"is_root" json:"-"`

	ParentOf []*EdgedbRequirement `gel:"parentOf" json:"parentOf,omitempty"`
	ChildOf  []*EdgedbRequirement `gel:"childOf" json:"childOf,omitempty"`
	TestedBy []*EdgedbTest        `gel:"testedBy" json:"testedBy,omitempty"`

	//	the code that implements it, the bottom of the V - see EdgedbCode
	ImplementedBy []*EdgedbCode `gel:"implementedBy" json:"implementedBy,omitempty"`

	//	declared in default.gel since the schema was written, read by nothing
	//	until now - InsertLinkComponentRequirement writes the link and no type
	//	carried it back
	AssignedTo []*EdgedbComponent `gel:"assignedTo" json:"assignedTo,omitempty"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbHazard is a hazard (h1) or a measure that controls one (h2).
//
//	Its own type since 2026-10-18: a hazard is not a requirement, and the
//	requirements a measure asks for stay roots of their own trees. See
//	default.gel.
//
// swagger:model
type EdgedbHazard struct {
	Type string `edgedb:"$type" value:"default::Hazard" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	Version      string        `gel:"version" json:"version,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`
	Library      string        `gel:"library" json:"library,omitempty"`
	ModulePrefix string        `gel:"module_prefix" json:"module_prefix,omitempty"`
	ObjectText   string        `gel:"object_text" json:"object_text,omitempty"`
	//	the title of the object, as the extractor wrote it: its own, or the
	//	first 100 characters of its text where its source holds none
	ObjectTitle string `gel:"object_title" json:"object_title,omitempty"`

	Category        string `gel:"category" json:"category,omitempty"`
	Level           string `gel:"level" json:"level,omitempty"`
	Function        string `gel:"function" json:"function,omitempty"`
	MFunction       string `gel:"mfunction" json:"mfunction,omitempty"`
	Feature         string `gel:"feature" json:"feature,omitempty"`
	MFeature        string `gel:"mfeature" json:"mfeature,omitempty"`
	Status          string `gel:"status" json:"status,omitempty"`
	MStatus         string `gel:"mstatus" json:"mstatus,omitempty"`
	Priority        string `gel:"priority" json:"priority,omitempty"`
	MPriority       string `gel:"mpriority" json:"mpriority,omitempty"`
	PlatformLaunch  string `gel:"platform_launch" json:"platform_launch,omitempty"`
	MPlatformLaunch string `gel:"mplatform_launch" json:"mplatform_launch,omitempty"`

	//	drawn on the hazard and carried to its measures, and from there down
	//	the requirements they control
	Safety  string `gel:"safety" json:"safety,omitempty"`
	MSafety string `gel:"msafety" json:"msafety,omitempty"`

	//	a hazard to its measures
	ParentOf []*EdgedbHazard `gel:"parentOf" json:"parentOf,omitempty"`

	//	a measure to the SYS.1 requirements it asks for
	//
	//	json:"-": each of them carries its whole tree, and an answer about
	//	hazards would carry every one of those again.
	Controls []*EdgedbRequirement `gel:"controls" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbCode is what was built: a function of a source file (sc1), and the
// same function in a build output, its object code (oc1).
//
//	Its own type since 2026-11-11, the user's call: code is not a requirement,
//	source code implements one and object code is built from source code.
//	MStatus is no state of review but the change against the library before -
//	new, changed, unchanged. See default.gel.
//
// @implements SR_58@1.1.1
//
// swagger:model
type EdgedbCode struct {
	Type string `edgedb:"$type" value:"default::Code" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	Version      string        `gel:"version" json:"version,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`
	Library      string        `gel:"library" json:"library,omitempty"`
	ModulePrefix string        `gel:"module_prefix" json:"module_prefix,omitempty"`
	ObjectText   string        `gel:"object_text" json:"object_text,omitempty"`
	//	the title of the object, as the extractor wrote it: its own, or the
	//	first 100 characters of its text where its source holds none
	ObjectTitle string `gel:"object_title" json:"object_title,omitempty"`
	//	a hash of the text, for the change against the label before - not
	//	answered, it says nothing to a reader
	Digest string `gel:"digest" json:"-"`

	Category string `gel:"category" json:"category,omitempty"`
	Level    string `gel:"level" json:"level,omitempty"`
	//	how far the tests cover it, at the level it was measured at: whether
	//	they call it and the statements they run of all, in one text,
	//	"called; 7/15". The object code report measures on the source code, so
	//	its coverage stands on the source code and the object code has none
	//	(attributes.md 25.1.1, coverage)
	Coverage string `gel:"coverage" json:"coverage,omitempty"`
	//	the same as numbers, so that a library can be counted without taking
	//	the text apart: whether the tests call it, its statements and those
	//	they run. Measured where Coverage is not empty; false and 0 where it
	//	is (attributes.md 33.1.1, coverage_called, coverage_statements,
	//	coverage_statements_run)
	CoverageCalled        bool   `gel:"coverage_called" json:"coverage_called,omitempty"`
	CoverageStatements    int64  `gel:"coverage_statements" json:"coverage_statements,omitempty"`
	CoverageStatementsRun int64  `gel:"coverage_statements_run" json:"coverage_statements_run,omitempty"`
	Function              string `gel:"function" json:"function,omitempty"`
	MFunction             string `gel:"mfunction" json:"mfunction,omitempty"`
	Feature               string `gel:"feature" json:"feature,omitempty"`
	MFeature              string `gel:"mfeature" json:"mfeature,omitempty"`
	Component             string `gel:"component" json:"component,omitempty"`
	Status                string `gel:"status" json:"status,omitempty"`
	MStatus               string `gel:"mstatus" json:"mstatus,omitempty"`
	Priority              string `gel:"priority" json:"priority,omitempty"`
	MPriority             string `gel:"mpriority" json:"mpriority,omitempty"`
	PlatformLaunch        string `gel:"platform_launch" json:"platform_launch,omitempty"`
	MPlatformLaunch       string `gel:"mplatform_launch" json:"mplatform_launch,omitempty"`
	Safety                string `gel:"safety" json:"safety,omitempty"`
	MSafety               string `gel:"msafety" json:"msafety,omitempty"`

	//	the requirements it implements
	//
	//	Stored for source code only. Object code gets those of the source code
	//	it is built from when it is read, see ThroughSourceCode.
	//
	//	json:"-": a requirement carries its code, and the code carrying the
	//	requirement back would make the answer a cycle.
	Implements []*EdgedbRequirement `gel:"implements" json:"-"`

	//	object code: the source code it is built from, one piece; source code:
	//	the object code built from it, one piece per build output that holds
	//	it (attributes.md 25.1.1, builtFrom)
	//
	//	json:"-": each end carries the other, which would make the answer a
	//	cycle.
	BuiltFrom []*EdgedbCode `gel:"builtFrom" json:"-"`
	BuiltInto []*EdgedbCode `gel:"builtInto" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbNormative is a clause of a normative document (n1).
//
//	Its own type since 2026-10-18, like EdgedbHazard: what addresses a clause
//	stays where it is, and a clause only names it. See default.gel.
//
// swagger:model
type EdgedbNormative struct {
	Type string `edgedb:"$type" value:"default::Normative" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	Version      string        `gel:"version" json:"version,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`
	Library      string        `gel:"library" json:"library,omitempty"`
	ModulePrefix string        `gel:"module_prefix" json:"module_prefix,omitempty"`
	ObjectText   string        `gel:"object_text" json:"object_text,omitempty"`
	//	the title of the object, as the extractor wrote it: its own, or the
	//	first 100 characters of its text where its source holds none
	ObjectTitle string `gel:"object_title" json:"object_title,omitempty"`
	Category    string `gel:"category" json:"category,omitempty"`
	Level       string `gel:"level" json:"level,omitempty"`
	Status      string `gel:"status" json:"status,omitempty"`
	MStatus     string `gel:"mstatus" json:"mstatus,omitempty"`

	//	the domain the clause applies to, and why the product does not
	//	realize it where it does not; empty where the source holds none
	AppliesTo   string `gel:"applies_to" json:"applies_to,omitempty"`
	NotRealized string `gel:"not_realized" json:"not_realized,omitempty"`

	//	the requirements of any level that address the clause
	//
	//	json:"-": each of them carries its own tree, and an answer about
	//	clauses would carry every one of those again. The compliance route
	//	answers what it reads off them.
	Requirements []*EdgedbRequirement `gel:"addressedBy" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbReviewCriteria is one criterion of a level that work products are
// reviewed against (RC), e.g. necessary for a software requirement.
//
//	Apart from the types of the tests, though of the same shape: the criterion
//	is to a review what a test case is to a test. See default.gel.
//
// swagger:model
type EdgedbReviewCriteria struct {
	Type string `edgedb:"$type" value:"default::ReviewCriteria" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`
	Library      string        `gel:"library" json:"library,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	ObjectText   string        `gel:"object_text" json:"object_text,omitempty"`
	ObjectTitle  string        `gel:"object_title" json:"object_title,omitempty"`
	Level        string        `gel:"level" json:"level,omitempty"`

	//	the results reviewed against the criterion; each carries in Result
	//	whether it passed the criterion or failed it
	Results []*EdgedbReviewResult `gel:"resultOf" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbReviewResult is one review of one work product (RR): per criterion
// passed or failed, and its verdict.
//
// swagger:model
type EdgedbReviewResult struct {
	Type string `edgedb:"$type" value:"default::ReviewResult" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`
	Library      string        `gel:"library" json:"library,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	ObjectText   string        `gel:"object_text" json:"object_text,omitempty"`
	ObjectTitle  string        `gel:"object_title" json:"object_title,omitempty"`
	Level        string        `gel:"level" json:"level,omitempty"`

	//	the revision of the work product reviewed, and of the criteria
	Revision         string `gel:"revision" json:"revision,omitempty"`
	CriteriaRevision string `gel:"criteria_revision" json:"criteria_revision,omitempty"`

	//	passed or failed; open or completed, and when it was decided
	Verdict     string `gel:"verdict" json:"verdict,omitempty"`
	Status      string `gel:"status" json:"status,omitempty"`
	CompletedAt string `gel:"completed_at" json:"completed_at,omitempty"`

	//	passed or failed for one criterion: the property of the link resultOf,
	//	filled where the result is read over that link from its criterion
	Result string `gel:"@result" json:"result,omitempty"`

	//	the work product reviewed, one link per kind: reviewOf links one of
	//	them, and a store without links of several kinds holds it so
	//
	//	json:"-": each carries its own tree, as the requirements of a clause do.
	Requirements []*EdgedbRequirement `gel:"reviewOfRequirement" json:"-"`
	Tests        []*EdgedbTest        `gel:"reviewOfTest" json:"-"`
	Artifacts    []*EdgedbArtifact    `gel:"reviewOfArtifact" json:"-"`
	Codes        []*EdgedbCode        `gel:"reviewOfCode" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); created_by is the
	//	reviewer
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbTest is a test: a test case or a test procedure.
//
//	The struct of the abstract gel type Test, and of the two types extending
//	it, Testcase and Testprocedure - told apart by the kind of the level,
//	r<n>tc or r<n>tp. It was EdgedbTestcase until 2026-11-10, when both
//	were one gel type.
//
// @implements SR_50@1.1.1
type EdgedbTest struct {
	Type string `edgedb:"$type" value:"default::Test" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	Version      string        `gel:"version" json:"version,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`

	//	the library this object was delivered in, empty above SWE.3
	//
	//	A library is a delivery of the subsystem, and an object belongs to one
	//	of them. Without it the status of a library is not a question that can
	//	be asked: every object would be in every one.
	Library string `gel:"library" json:"library,omitempty"`

	Category  string `gel:"category" json:"category,omitempty"`
	Level     string `gel:"level" json:"level,omitempty"`
	Stream    string `gel:"stream" json:"stream,omitempty"`
	Status    string `gel:"status" json:"status,omitempty"`
	MStatus   string `gel:"mstatus" json:"mstatus,omitempty"`
	Component string `gel:"component" json:"component,omitempty"`
	Unit      string `gel:"unit" json:"unit,omitempty"`

	//	the three it inherits from the requirement it was written for
	//
	//	A testcase has none of its own. They are carried here instead of being
	//	followed over TestFor on every read, because the requirements and the
	//	testcases tab filter by them and the filter runs where the row is made,
	//	which is before the link back up is available.
	Feature   string `gel:"feature" json:"feature,omitempty"`
	MFeature  string `gel:"mfeature" json:"mfeature,omitempty"`
	Function  string `gel:"function" json:"function,omitempty"`
	MFunction string `gel:"mfunction" json:"mfunction,omitempty"`
	//	both forms, as Status and MStatus above are both forms
	//
	//	MPriority is the bare value and is what the filter compares; Priority
	//	carries the "Priority = high" the requirement side writes. One field
	//	would have had to mean the bare value here and the decorated one on
	//	Requirement, under the same name.
	Priority  string `gel:"priority" json:"priority,omitempty"`
	MPriority string `gel:"mpriority" json:"mpriority,omitempty"`

	//	the safety of the requirement it tests, see EdgedbRequirement.MSafety
	Safety  string `gel:"safety" json:"safety,omitempty"`
	MSafety string `gel:"msafety" json:"msafety,omitempty"`

	ObjectText string `gel:"object_text" json:"object_text,omitempty"`

	//	the title of the object, as the extractor wrote it: its own, or the
	//	first 100 characters of its text where its source holds none
	ObjectTitle string `gel:"object_title" json:"object_title,omitempty"`

	SourceIDs string `gel:"source_ids" json:"source_ids,omitempty"`
	TargetIDs string `gel:"target_ids" json:"target_ids,omitempty"`
	//	the hash of a test procedure's text, see Testprocedure in
	//	default.gel; a test case has none
	Digest string `gel:"digest" json:"-"`
	//	how a test case was designed, as its source names it, e.g.
	//	equivalence partitioning; a test procedure and a result have none
	DesignTechnique string `gel:"design_technique" json:"design_technique,omitempty"`
	//	the requirements this testcase was written for, the way back up
	//
	//	Out of the JSON on purpose: a requirement carries its TestedBy, so
	//	requirement -> testcase -> requirement is a cycle, and a router that
	//	hands out a whole requirement would recurse until the stack is gone.
	//	EdgedbComponent.ChildOf is held back for the same reason. Anything
	//	that wants to show it builds a row of its own.
	TestFor  []*EdgedbRequirement `gel:"testFor" json:"-"`
	ResultOf []*EdgedbTestresult  `gel:"resultOf" json:"resultOf,omitempty"`
	//	implements, from a test procedure to the test cases it carries out,
	//	and implementedBy back - one struct carries both kinds of test, so it
	//	carries both ends; gel declares implements on Testprocedure and
	//	implementedBy on Testcase. Declared since 2026-11-10; written since
	//	2026-11-12 by the extractor, read by both reads of a branch, and
	//	followed once after the read by ThroughProcedures. The generator
	//	joins its procedures to their cases since 2026-11-30, see
	//	implementCases.
	Implements    []*EdgedbTest `gel:"implements" json:"-"`
	ImplementedBy []*EdgedbTest `gel:"implementedBy" json:"-"`
	//	the component this testcase was written for
	//
	//	Declared because default.gel declares it and a reader may ask for it,
	//	the way EdgedbRequirement carries the same link. Not filled: the
	//	component is the Component field above, which is the key form of the
	//	same relation - "the keys, which is the persisted form of a relation" -
	//	and nothing writes the edge.
	//
	//	It was the last name in schema_test.go's knownDrift: declared in the
	//	schema and read by nothing, so a reader asking for it got an empty
	//	answer without being told the field was never filled.
	AssignedTo []*EdgedbComponent `gel:"assignedTo" json:"-"`

	//	the abbreviation of the document the object stands in, which its
	//	ObjectKey begins with
	ModulePrefix string `gel:"module_prefix" json:"module_prefix,omitempty"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// @implements SR_50@1.1.1
type EdgedbTestresult struct {
	Type string `edgedb:"$type" value:"default::Testresult" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	ObjectID     int64         `gel:"object_id" json:"object_id,omitempty"`
	ObjectKey    string        `gel:"object_key" json:"object_key,omitempty"`
	Version      string        `gel:"version" json:"version,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`

	//	the library this object was delivered in, empty above SWE.3
	//
	//	A library is a delivery of the subsystem, and an object belongs to one
	//	of them. Without it the status of a library is not a question that can
	//	be asked: every object would be in every one.
	Library string `gel:"library" json:"library,omitempty"`

	Category   string `gel:"category" json:"category,omitempty"`
	Level      string `gel:"level" json:"level,omitempty"`
	Stream     string `gel:"stream" json:"stream,omitempty"`
	Status     string `gel:"status" json:"status,omitempty"`
	MStatus    string `gel:"mstatus" json:"mstatus,omitempty"`
	ObjectText string `gel:"object_text" json:"object_text,omitempty"`

	//	the title of the object, as the extractor wrote it: its own, or the
	//	first 100 characters of its text where its source holds none
	ObjectTitle string `gel:"object_title" json:"object_title,omitempty"`

	//	propagated from the testcase this result came out of
	//
	//	A testresult has no feature, function or priority of its own - it is a
	//	run of a testcase - and GetStates read them off that testcase until
	//	2026-10-13, which meant a result could only be reached by walking to
	//	it. With them here, a TR level is answered from the testresults alone.
	//	See default.gel.
	Feature   string        `gel:"feature" json:"feature,omitempty"`
	MFeature  string        `gel:"mfeature" json:"mfeature,omitempty"`
	Function  string        `gel:"function" json:"function,omitempty"`
	MFunction string        `gel:"mfunction" json:"mfunction,omitempty"`
	Priority  string        `gel:"priority" json:"priority,omitempty"`
	MPriority string        `gel:"mpriority" json:"mpriority,omitempty"`
	Safety    string        `gel:"safety" json:"safety,omitempty"`
	MSafety   string        `gel:"msafety" json:"msafety,omitempty"`
	SourceIDs string        `gel:"source_ids" json:"source_ids,omitempty"`
	TargetIDs string        `gel:"target_ids" json:"target_ids,omitempty"`
	ResultFor []*EdgedbTest `gel:"resultFor" json:"resultFor,omitempty"`

	//	the abbreviation of the document the object stands in, which its
	//	ObjectKey begins with
	ModulePrefix string `gel:"module_prefix" json:"module_prefix,omitempty"`

	//	the component of the test case the result came out of
	Component string `gel:"component" json:"component,omitempty"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}
type EdgedbComponent struct {
	Type string `edgedb:"$type" value:"default::Component" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Name         string        `gel:"name" json:"name,omitempty"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	Release      string        `gel:"release" json:"release,omitempty"`

	Category     string               `gel:"category" json:"category,omitempty"`
	Level        string               `gel:"level" json:"level,omitempty"`
	Stream       string               `gel:"stream" json:"stream,omitempty"`
	Status       string               `gel:"status" json:"status,omitempty"`
	MStatus      string               `gel:"mstatus" json:"mstatus,omitempty"`
	Text         string               `gel:"text" json:"text,omitempty"`
	AssignedFrom []*EdgedbRequirement `gel:"assignedFrom" json:"assignedFrom,omitempty"`

	//	the design tree: a component is cut into units
	//
	//	Only ParentOf is filled. ChildOf is declared because the schema has it
	//	and a reader may ask for it, but writing a link from both ends is the
	//	same link said twice - and a json of the pair would not terminate.
	ParentOf []*EdgedbComponent `gel:"parentOf" json:"parentOf,omitempty"`
	ChildOf  []*EdgedbComponent `gel:"childOf" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// swagger:model
type EdgedbArtifact struct {
	Type string `edgedb:"$type" value:"default::Artifact" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Name         string        `gel:"name" json:"name,omitempty"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`
	System       string        `gel:"system" json:"system,omitempty"`
	ModuleID     string        `gel:"module_id" json:"module_id,omitempty"`
	Revision     string        `gel:"revision" json:"revision,omitempty"`
	Baseline     string        `gel:"baseline" json:"baseline,omitempty"`

	Category string `gel:"category" json:"category,omitempty"`
	Level    string `gel:"level" json:"level,omitempty"`
	Stream   string `gel:"stream" json:"stream,omitempty"`
	Status   string `gel:"status" json:"status,omitempty"`
	MStatus  string `gel:"mstatus" json:"mstatus,omitempty"`
	Text     string `gel:"text" json:"text,omitempty"`

	//	the platform the artifact was delivered on, beside the stream
	//
	//	A SYS or vehicle test is written against a platform, a SWE test in a
	//	stream, and the artifact said both under Stream until 2026-10-17. Empty
	//	where the level is not written per platform - a requirement, a
	//	specification, every SWE level.
	Platform string `gel:"platform" json:"platform,omitempty"`

	//	the module prefix, which every ObjectKey in the module begins with
	//
	//	A DOORS module has a prefix of its own, and an artifact is a module at
	//	one revision, so this is where it is written down: R1F2, R7U1.1.2.3,
	//	R7TCU1.1.2.3STREAM1 out of the generator, the configured ModulePrefix out
	//	of the converter - both in the one spelling ObjectKeyPrefix gives it.
	ModulePrefix string `gel:"module_prefix" json:"module_prefix,omitempty"`

	//	where the artifact's module sits in the design tree
	//
	//	SWE.3 is written per unit, so its artifacts are one per unit and
	//	ModuleID is the unit. This is the whole path to it,
	//	"component-5/unit-5-9", beside the ModuleID itself.
	ModulePath string `gel:"module_path" json:"module_path,omitempty"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}
type EdgedbBaseline struct {
	Type string `edgedb:"$type" value:"default::Baseline" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Name         string        `gel:"name" json:"name,omitempty"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`

	//	the span of time this baseline covers
	//
	//	A release and a library are both "a time span in which a process is
	//	used to do the necessary work needed to increment the content of the
	//	product" - and both form baselines. This is where
	//	that reaches the stored model: the spans were on the synthetic structs
	//	only, which have no gel tags and never leave the file.
	StartAt string `gel:"start_at" json:"start_at,omitempty"`
	EndAt   string `gel:"end_at" json:"end_at,omitempty"`

	//	"release" or "library" - which of the two this baseline is
	//
	//	Both form baselines, and they are not the
	//	same thing: one labels the product, the other a portion of it. The
	//	field was in the struct and in no schema, so nothing could be stored
	//	or asked.
	Category string `gel:"category" json:"category,omitempty"`

	Level   string `gel:"level" json:"level,omitempty"`
	Status  string `gel:"status" json:"status,omitempty"`
	MStatus string `gel:"mstatus" json:"mstatus,omitempty"`
	Text    string `gel:"text" json:"text,omitempty"`

	//	what the filter can offer for this baseline, worked out where the data
	//	is written - see SummarizeBaselines
	//
	//	Platforms and Safeties on a release baseline, Streams on both kinds.
	//	Newline-separated lists; a platform is "platform=launch,launch".
	Platforms string `gel:"platforms" json:"platforms,omitempty"`
	Safeties  string `gel:"safeties" json:"safeties,omitempty"`
	Streams   string `gel:"streams" json:"streams,omitempty"`

	ConsistOf []*EdgedbArtifact `gel:"consistOf" json:"consistOf,omitempty"`
	//	the back reference, not serialised
	//
	//	Project.ConsistOf points here and this points back. As values the copy
	//	was taken before the other side was set, so json terminated by accident;
	//	as pointers it is a real cycle and json refuses the whole document. The
	//	forward direction is kept, the back reference is read from it.
	AssignedTo []*EdgedbProject `gel:"assignedTo" json:"-"`

	//	the delivery: which libraries went into a release
	//
	//	A release is a span of the product, a library a span of a subsystem,
	//	and neither contains the other - so which library went into which
	//	release is a relation and nothing else says it. A release baseline
	//	names the library baselines delivered into it; only ParentOf is filled,
	//	the way EdgedbComponent and EdgedbProject carry their trees.
	//
	//	It was two string properties until 2026-10-12, Release and Library.
	//	Measured over tiny, small and medium: Library was the baseline's own
	//	name on every library baseline and empty on every release baseline,
	//	never anything else, so Name and Category already held it. Release was
	//	the baseline's own name on a release baseline and the other baseline's
	//	name on a library one, which is this link. Stream went with them -
	//	empty on all 130 baselines of medium, and addBaseline never set it.
	ParentOf []*EdgedbBaseline `gel:"parentOf" json:"parentOf,omitempty"`

	//	the releases a library is delivered into, each by its name, as a
	//	find hands them; the REST API carries them as childOf, see
	//	releasesOnTheWire
	ChildOf []*EdgedbBaseline `gel:"childOf" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}
type EdgedbSystem struct {
	Type string `edgedb:"$type" value:"default::System" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Name         string        `gel:"name" json:"name,omitempty"`
	Organization string        `gel:"organization" json:"organization,omitempty"`

	Category  string            `gel:"category" json:"category,omitempty"`
	Status    string            `gel:"status" json:"status,omitempty"`
	MStatus   string            `gel:"mstatus" json:"mstatus,omitempty"`
	Text      string            `gel:"text" json:"text,omitempty"`
	ConsistOf []*EdgedbArtifact `gel:"consistOf" json:"consistOf,omitempty"`
	//	the back reference, not serialised - see EdgedbBaseline.AssignedTo
	AssignedTo []*EdgedbProject `gel:"assignedTo" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}
type EdgedbProject struct {
	Type string `edgedb:"$type" value:"default::Project" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Name         string        `gel:"name" json:"name,omitempty"`
	Organization string        `gel:"organization" json:"organization,omitempty"`

	//	"rproject" or "lproject" - see default.gel, where the reason is
	//	written down
	Category string `gel:"category" json:"category,omitempty"`

	Status  string `gel:"status" json:"status,omitempty"`
	MStatus string `gel:"mstatus" json:"mstatus,omitempty"`
	Text    string `gel:"text" json:"text,omitempty"`

	//	the priorities and the safety classes of the project, in order from the
	//	lowest to the highest, newline-separated - see RankingOf. Empty where
	//	the data were written before 2026-12-10; the defaults stand for them.
	Priorities string `gel:"priorities" json:"priorities,omitempty"`
	Safeties   string `gel:"safeties" json:"safeties,omitempty"`

	ConsistOf []*EdgedbBaseline `gel:"consistOf" json:"consistOf,omitempty"`
	StoredAt  []*EdgedbSystem   `gel:"storedAt" json:"storedAt,omitempty"`

	//	the project tree: an rproject is split into subsystems
	//
	//	Only ParentOf is filled - an rproject names its subsystems - the
	//	way EdgedbComponent carries the design tree. ChildOf is declared
	//	because the schema has it and a reader may ask for it; writing a link
	//	from both ends is the same link said twice, and a json of the pair
	//	would not terminate.
	ParentOf []*EdgedbProject `gel:"parentOf" json:"parentOf,omitempty"`
	ChildOf  []*EdgedbProject `gel:"childOf" json:"-"`

	//	creation, modification and approval: when and by whom, as the source
	//	system records them (attributes.md, All types); empty where nothing
	//	writes them
	CreatedAt  string `gel:"created_at" json:"created_at,omitempty"`
	CreatedBy  string `gel:"created_by" json:"created_by,omitempty"`
	ModifiedAt string `gel:"modified_at" json:"modified_at,omitempty"`
	ModifiedBy string `gel:"modified_by" json:"modified_by,omitempty"`
	ApprovedAt string `gel:"approved_at" json:"approved_at,omitempty"`
	ApprovedBy string `gel:"approved_by" json:"approved_by,omitempty"`
}

// EdgedbHeader is one column of the trace table's head of one rproject.
//
//	The head is a flat list: one row per column, in the order At gives, with
//	the organization and the project in front - the shape the settings
//	database keeps its lists in.
//
//	Project is the rproject, the way it is on every other type here. A head is
//	valid for an rproject: not for a release and not for a library, so
//	the head is the same for every release of a project, and that is what
//	makes two of them comparable.
type EdgedbHeader struct {
	Type string `edgedb:"$type" value:"default::Header" json:"-"`

	ID           geltypes.UUID `gel:"id" json:"-"`
	Organization string        `gel:"organization" json:"organization,omitempty"`
	Project      string        `gel:"project" json:"project,omitempty"`

	//	the place in the head, counted from 0
	//
	//	Not omitempty: the first column is at 0, and omitempty would drop it
	//	from the json. The reader would then see a head that begins at 1 and
	//	put the first column somewhere else, without a word.
	At int64 `gel:"at" json:"at"`

	//	what the column is called: "SWE.4 TC"
	Name string `gel:"name" json:"name,omitempty"`

	//	the json key the cell is carried under: "r7tc"
	//
	//	The column's place in the V and not a spelling of Name: r3 is verified
	//	by r3tc and r3tr. See keyColumns in header.go, where every key stands
	//	and the reason it cannot be read off the name with it.
	Key string `gel:"key" json:"key,omitempty"`

	//	the views this column stands in: "sys", "swe" or "sys,swe"
	Views string `gel:"views" json:"views,omitempty"`

	//	the abbreviation the work product at this level goes by: "LH", "PH"
	//
	//	The project's vocabulary for what the level holds - Lastenheft at
	//	SYS.2, Pflichtenheft at SYS.3. Empty where there is none; an invented
	//	abbreviation would be worse.
	Prefix string `gel:"prefix" json:"prefix,omitempty"`

	//	whether the requirements of this column are verified
	//
	//	false where the configuration says verification_method: false - PROC,
	//	the rules, approved by their merge - and then none of them misses a
	//	test. true for every other column: columnOfKey sets it, so a head built
	//	from keys alone, the generated data's, has every column verified.
	//	Since 2026-11-17.
	VerificationMethod bool `gel:"verification_method" json:"verification_method"`

	//	what this column is, and which requirement column it verifies
	//
	//	No gel tag: both are what the key says, so they are filled when the
	//	columns are built and never stored - a stored copy of a derived value
	//	is a second place to keep in step. See KindOfKey and VerifiesOfKey.
	//
	//	The client needs them. Kind puts a column in the right select, and
	//	Verifies is how one select of requirement levels can still reach their
	//	tests: r3tc verifies r3.
	Kind     string `json:"kind,omitempty"`
	Verifies string `json:"verifies,omitempty"`
}
