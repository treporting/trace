// Package contains the definition of edgedb model and methods to access it via edgedb-api, sql or file.
//
// V-Models according:
//   - (ISO 21434, 1007), 26262
//   - EN 50128
//   - (ISO 13485, ISO 14971), IEC 62304, GAMP
//   - DO 178
//   - ISO 12107
//
// reminder which shouldn't be here:
//
//	@todo: model different headers for different v-model references?
//	@todo: usage of sql .. hence old model
//	@todo: move to global model
//	@todo: re-factor tests bast on synthetic data
//	@todo: component-test vs. unit-test vs. method-tests (! john institute !)
//	@todo: documentation about rproject(release), lproject(library)
//	@todo: separate baselines for release and library .. consequences
//	@todo: chart for requirements and tests .. from reporter-requirements/tests
package storage

import (
	"fmt"
	"slices"
	"strings"
)

// NamedColumn is one column of a header: which column, and what it is called.
//
//	A header is this in order. Not a comma-separated string of names, which is
//	what it was until 2026-10-15 - a string joins the data to the column by
//	spelling, and the spelling belongs to the project: two names mean one
//	column where a project does not separate the specification from the
//	implementation. The key is the column and the name is what this header
//	calls it.
//
//	Views and Prefix are not here. They hang on the column and are looked up
//	by the key in keyColumns, so they are not said twice.
type NamedColumn struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// DefaultHeader is the head a project gets when it names none.
//
//	HeaderASPICE for now, which is what every project read when there was only
//	one head. Which process should be the default is not decided, and naming
//	the question is better than letting the answer sit inside the other uses
//	of HeaderASPICE.
//
// @implements SR_48@3.1.1
var DefaultHeader = HeaderASPICE

// HeaderASPICE is the head of a project that follows ASPICE.
//
//	This is the target picture, not a fixture: a test level at every stage, on
//	the SYS branch and on the SWE branch alike. What a project actually has is
//	in its own configuration, and the distance between the two is a statement
//	about that project rather than a gap in the test data.
//
//	TP and TC are kept apart since 2026-10-15 - what was specified and what
//	was implemented - and this header takes the implementation of each test
//	level, which is the testcase that ran. Which of the two a column is stands
//	in its key: ts a specification, ti an implementation, tr a result.
//
//	h1 and h2 stand first since 2026-10-18: the hazard and the measure that
//	controls it, each process under its own names - HARA and Safety Goal
//	here, after ISO 26262-3. A trace starts at r1 or at h1. n1 beside them,
//	the clauses of the standards the project chose to meet, which the
//	compliance tab reads and no trace table shows. "Standards" in every
//	process: which standards they are is the project's choice and stands in
//	the data, not in the process - the user's correction of the same day.
var HeaderASPICE = []NamedColumn{
	{Key: "h1", Name: "HARA"},
	{Key: "h2", Name: "Safety Goal"},
	{Key: "n1", Name: "Standards"},
	{Key: "r1", Name: "SYS.1"},
	{Key: "r2", Name: "SYS.2"},
	{Key: "r3", Name: "SYS.3"},
	{Key: "r4", Name: "SYS.3=SWE.1"},
	{Key: "r5", Name: "SWE.1"},
	{Key: "r6", Name: "SWE.2"},
	{Key: "r7", Name: "SWE.3"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "r7tp", Name: "SWE.4 TP"},
	{Key: "r7tc", Name: "SWE.4 TC"},
	{Key: "r7tr", Name: "SWE.4 TR MiL"},
	{Key: "r6tp", Name: "SWE.5 TP"},
	{Key: "r6tc", Name: "SWE.5 TC"},
	{Key: "r6tr", Name: "SWE.5 TR SiL"},
	{Key: "r5tp", Name: "SWE.6 TP"},
	{Key: "r5tc", Name: "SWE.6 TC"},
	{Key: "r5tr", Name: "SWE.6 TR PiL"},
	{Key: "r3tp", Name: "SYS.4 TP"},
	{Key: "r3tc", Name: "SYS.4 TC"},
	{Key: "r3tr", Name: "SYS.4 TR HiL"},
	{Key: "r2tp", Name: "SYS.5 TP"},
	{Key: "r2tc", Name: "SYS.5 TC"},
	{Key: "r2tr", Name: "SYS.5 TR"},
	{Key: "r1tp", Name: "VAL.1 TP"},
	{Key: "r1tc", Name: "VAL.1 TC"},
	{Key: "r1tr", Name: "VAL.1 TR"},
}

// System ARP4754A/B
// Aircraft-Level Requirements (ALR) -> System-Level Requirements (SLR) -> Item-Level Requirements (ILR) -> DO-178C / DO-254)
// Software-System DO-178C, DO-254
// High Level Requirements (HLR) -> Software Architecture (SwArch) -> Low Level Requirements (LLR)
//
//	The software tests carry the names of DO-178C's test levels since
//	2026-10-18: low-level tests (LLT) against the LLR, software integration
//	tests (SWIT) against the architecture, hardware/software integration tests
//	(HSIT) against the HLR - all of them requirements-based. They were LLRbT
//	and HLRbT, which no standard says, and the architecture had no test level.
var HeaderAirborne = []NamedColumn{
	{Key: "h1", Name: "FHA"},
	{Key: "h2", Name: "Safety Req"},
	{Key: "n1", Name: "Standards"},
	{Key: "r1", Name: "ALR"},
	{Key: "r2", Name: "SLR"},
	{Key: "r3", Name: "ILR"},
	{Key: "r4", Name: "ILR=SysReq"},
	{Key: "r5", Name: "HLR"},
	{Key: "r6", Name: "SwArch"},
	{Key: "r7", Name: "LLR"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "r7tp", Name: "LLT TP"},
	{Key: "r7tc", Name: "LLT TC"},
	{Key: "r7tr", Name: "LLT TR"},
	{Key: "r6tp", Name: "SWIT TP"},
	{Key: "r6tc", Name: "SWIT TC"},
	{Key: "r6tr", Name: "SWIT TR"},
	{Key: "r5tp", Name: "HSIT TP"},
	{Key: "r5tc", Name: "HSIT TC"},
	{Key: "r5tr", Name: "HSIT TR"},
	{Key: "r3tp", Name: "ILbT TP"},
	{Key: "r3tc", Name: "ILbT TC"},
	{Key: "r3tr", Name: "ILbT TR"},
	{Key: "r2tp", Name: "SLbT TP"},
	{Key: "r2tc", Name: "SLbT TC"},
	{Key: "r2tr", Name: "SLbT TR"},
	{Key: "r1tp", Name: "ALbT TP"},
	{Key: "r1tc", Name: "ALbT TC"},
	{Key: "r1tr", Name: "ALbT TR"},
}

// EN 50126-1 (System-RAMS)
// EN 50716:2023, which replaced EN 50128 (signalling) and EN 50657 (rolling
// stock) in November 2023 and keeps their software life cycle
//
// StRS:  Stakeholder Requirements Specification (ISO/IEC/IEEE 29148)
// SysRS: System Requirements Specification (EN 50126-1 phase 7)
// SSRS:  Subsystem Requirements Specification (EN 50126-1 phase 8, apportionment)
// SRS:   Software Requirements Specification (EN 50128 7.2)
// SAS:   Software Architecture Specification (EN 50128 7.3)
// SCDS:  Software Component Design Specification (EN 50128 7.4)
// SCT:   Software Component Test (EN 50128 7.5)
// SIT:   Software Integration Test (EN 50128 7.6)
// OST:   Overall Software Test (EN 50128 7.7)
// SysInt: System Integration (EN 50126-1 phase 11)
// SysVal: System Validation (EN 50126-1 phase 12)
//
// [SysRS]  🠞 Traced zu 🠞  [SysVal]
//
//	│                         ▲
//
// [SSRS]   🠞 Traced zu 🠞  [SysInt]
//
//	│                         ▲
//
// [SRS]    🠞 Traced zu 🠞  [OST]
//
//	│                         ▲
//
// [SAS]    🠞 Traced zu 🠞  [SIT]
//
//	│                         ▲
//
// [SCDS]   🠞 Traced zu 🠞  [SCT]
//
// Hazard Log→StRS→SysRS→SSRS→SRS→SAS→SCDS→Code
//
//	Since 2026-10-18 the names are the standards' own - they were SAD, SDD,
//	UT/CT, SWIT and SWVT, the words of software engineering at large - and the
//	system validation stands against the SysRS, where EN 50126 puts it. It
//	stood against the SSRS, which the integration verifies.
var HeaderRailway = []NamedColumn{
	{Key: "h1", Name: "Hazard Log"},
	{Key: "h2", Name: "Safety Req"},
	{Key: "n1", Name: "Standards"},
	{Key: "r1", Name: "StRS"},
	{Key: "r2", Name: "SysRS"},
	{Key: "r3", Name: "SSRS"},
	{Key: "r4", Name: "SSRS=SysReq"},
	{Key: "r5", Name: "SRS"},
	{Key: "r6", Name: "SAS"},
	{Key: "r7", Name: "SCDS"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "r7tp", Name: "SCT TP"},
	{Key: "r7tc", Name: "SCT TC"},
	{Key: "r7tr", Name: "SCT TR"},
	{Key: "r6tp", Name: "SIT TP"},
	{Key: "r6tc", Name: "SIT TC"},
	{Key: "r6tr", Name: "SIT TR"},
	{Key: "r5tp", Name: "OST TP"},
	{Key: "r5tc", Name: "OST TC"},
	{Key: "r5tr", Name: "OST TR"},
	{Key: "r3tp", Name: "SysInt TP"},
	{Key: "r3tc", Name: "SysInt TC"},
	{Key: "r3tr", Name: "SysInt TR"},
	{Key: "r2tp", Name: "SysVal TP"},
	{Key: "r2tc", Name: "SysVal TC"},
	{Key: "r2tr", Name: "SysVal TR"},
}

// ISO 13485, IEC 60601-1, ISO-14971, IEC-62304
//
// Risk Management
//
//	│
//	▼
//
// Risk Control Measure
//
//	│
//	│
//
// User Needs
//
//	│  │
//	▼  ▼
//
// System Requirements Specification (SyRS)
// 60601-1 Safety System Requirements Specification (SyRS)
//
//	│
//	▼
//
// Software Requirements Specification (SRS)
//
//	│
//	▼
//
// SW Architecture (IEC 62304 5.3)
//
//	│
//	▼
//
// SW Detailed Design (IEC 62304 5.4)
//
//	│
//	▼
//
// SW Unit Implementation (Code / SOUP)
//
//	│
//	▼
//
// SW Unit Verification, Integration Testing, System Testing (5.5 - 5.7)
//
//	│
//	▼
//
// System Verification & Validation (Test Cases & Results)
//
//	The architecture and its integration test are here since 2026-10-18:
//	IEC 62304 asks both of software of class B and C, and the head went from
//	the requirements straight to the detailed design.
var HeaderMedical = []NamedColumn{
	{Key: "h1", Name: "Hazard"},
	{Key: "h2", Name: "RCM"},
	{Key: "n1", Name: "Standards"},
	{Key: "r1", Name: "User Needs"},
	{Key: "r2", Name: "SysReq"},
	{Key: "r5", Name: "SwReq"},
	{Key: "r6", Name: "SwArch"},
	{Key: "r7", Name: "SwDD"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "r7tp", Name: "UT TP"},
	{Key: "r7tc", Name: "UT TC"},
	{Key: "r7tr", Name: "UT TR"},
	{Key: "r6tp", Name: "SwIT TP"},
	{Key: "r6tc", Name: "SwIT TC"},
	{Key: "r6tr", Name: "SwIT TR"},
	{Key: "r5tp", Name: "SwVT TP"},
	{Key: "r5tc", Name: "SwVT TC"},
	{Key: "r5tr", Name: "SwVT TR"},
	{Key: "r2tp", Name: "SysVT TP"},
	{Key: "r2tc", Name: "SysVT TC"},
	{Key: "r2tr", Name: "SysVT TR"},
	{Key: "r1tp", Name: "PVT TP"},
	{Key: "r1tc", Name: "PVT TC"},
	{Key: "r1tr", Name: "PVT TR"},
}

// IEC 61508 (functional safety of E/E/PE systems), the standard ISO 26262,
// EN 50128 and IEC 62061 are derived from - for industry, machinery and the
// process industry
//
// OSR:    Overall Safety Requirements (61508-1 7.5)
// SysSRS: E/E/PE System Safety Requirements Specification (61508-2 7.2)
// SysArch: E/E/PE System Architecture (61508-2 7.4)
// SwSRS:  Software Safety Requirements Specification (61508-3 7.2)
// SwArch: Software Architecture (61508-3 7.4.3)
// SwMD:   Software Module Design (61508-3 7.4.5)
// MT:     Module Testing (61508-3 7.4.7)
// SwIT:   Software Integration Testing (61508-3 7.4.8)
// PEIT:   PE Integration, hardware and software (61508-3 7.5, 61508-2 7.5)
// SwVal:  Software Safety Validation (61508-3 7.7)
// SysVal: E/E/PE System Safety Validation (61508-2 7.7)
// OSV:    Overall Safety Validation (61508-1 7.14)
//
//	Added on 2026-10-18 as the fifth process. Like medical it has no level
//	between the system architecture and the software requirements.
var HeaderIndustrial = []NamedColumn{
	{Key: "h1", Name: "H&RA"},
	{Key: "h2", Name: "Safety Function"},
	{Key: "n1", Name: "Standards"},
	{Key: "r1", Name: "OSR"},
	{Key: "r2", Name: "SysSRS"},
	{Key: "r3", Name: "SysArch"},
	{Key: "r5", Name: "SwSRS"},
	{Key: "r6", Name: "SwArch"},
	{Key: "r7", Name: "SwMD"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "r7tp", Name: "MT TP"},
	{Key: "r7tc", Name: "MT TC"},
	{Key: "r7tr", Name: "MT TR"},
	{Key: "r6tp", Name: "SwIT TP"},
	{Key: "r6tc", Name: "SwIT TC"},
	{Key: "r6tr", Name: "SwIT TR"},
	{Key: "r5tp", Name: "SwVal TP"},
	{Key: "r5tc", Name: "SwVal TC"},
	{Key: "r5tr", Name: "SwVal TR"},
	{Key: "r3tp", Name: "PEIT TP"},
	{Key: "r3tc", Name: "PEIT TC"},
	{Key: "r3tr", Name: "PEIT TR"},
	{Key: "r2tp", Name: "SysVal TP"},
	{Key: "r2tc", Name: "SysVal TC"},
	{Key: "r2tr", Name: "SysVal TR"},
	{Key: "r1tp", Name: "OSV TP"},
	{Key: "r1tc", Name: "OSV TC"},
	{Key: "r1tr", Name: "OSV TR"},
}

// ISO12207 (software life cycle processes) with the test levels of ISO29119 -
// the process the product itself follows. Its levels and their short forms
// are those of levels.yaml of specs-and-deploy-product:
//
// UN:   user needs (ISO12207, clause 6.4.2)
// SYS:  system requirements (ISO12207, clause 6.4.3)
// ARC:  system architecture (ISO12207, clause 6.4.4)
// SR:   software requirements (ISO12207, clause 6.4.3)
// SA:   software architecture (ISO12207, clause 6.4.4)
// SD:   software design (ISO12207, clause 6.4.5)
// SC:   source code (ISO12207, clause 6.4.7)
// MT, SwIT, SwVal, SysIT, SysQT, Val: unit, integration, subsystem, system
// integration, system and acceptance test (ISO29119)
//
//	ISO12207 knows no safety, so the hazards and their controls come from the
//	method of IEC 61508-1, clause 7.4, as the product takes them. Added on
//	2026-12-09 as the sixth process. Like medical and industrial it
//	has no level between the system architecture and the software
//	requirements, and a test procedure only where the generated data has one.
var HeaderSoftware = []NamedColumn{
	{Key: "h1", Name: "HAZ"},
	{Key: "h2", Name: "HAZC"},
	{Key: "n1", Name: "REG"},
	{Key: "r1", Name: "UN"},
	{Key: "r2", Name: "SYS"},
	{Key: "r3", Name: "ARC"},
	{Key: "r5", Name: "SR"},
	{Key: "r6", Name: "SA"},
	{Key: "r7", Name: "SD"},
	{Key: "sc1", Name: "SC"},
	{Key: "oc1", Name: "OC"},
	{Key: "r7tp", Name: "MT TP"},
	{Key: "r7tc", Name: "MT"},
	{Key: "r7tr", Name: "MT TR"},
	{Key: "r6tp", Name: "SwIT TP"},
	{Key: "r6tc", Name: "SwIT"},
	{Key: "r6tr", Name: "SwIT TR"},
	{Key: "r5tp", Name: "SwVal TP"},
	{Key: "r5tc", Name: "SwVal"},
	{Key: "r5tr", Name: "SwVal TR"},
	{Key: "r3tp", Name: "SysIT TP"},
	{Key: "r3tc", Name: "SysIT"},
	{Key: "r3tr", Name: "SysIT TR"},
	{Key: "r2tp", Name: "SysQT TP"},
	{Key: "r2tc", Name: "SysQT"},
	{Key: "r2tr", Name: "SysQT TR"},
	{Key: "r1tp", Name: "Val TP"},
	{Key: "r1tc", Name: "Val"},
	{Key: "r1tr", Name: "Val TR"},
}

// Process is a process a project can be read as, and the head that names its
// columns.
type Process struct {
	Name   string
	Header []NamedColumn
}

// Processes are the processes generated data can be read as, the default
// first.
//
//	The generated data carries keys since 2026-10-17 and exists once; which
//	process it is read as is a question of the head alone. The reporter
//	answers a request with the head of the process it names - online, for a
//	source that holds generated data - and the generator writes the head
//	of one of them beside the data it writes to a branch. A key the head of a
//	process has no column for is a level that process does not have: the
//	trace walks through it, and no column shows it.
//
// @implements SR_33@1.1.1, SR_35@1.1.1, SR_48@3.1.1
var Processes = []Process{
	{Name: "automotive", Header: HeaderASPICE},
	{Name: "airborne", Header: HeaderAirborne},
	{Name: "railway", Header: HeaderRailway},
	{Name: "medical", Header: HeaderMedical},
	{Name: "industrial", Header: HeaderIndustrial},
	{Name: "software", Header: HeaderSoftware},
}

// LongestChain is the longest chain of the process of this name, the
// default process's where it names none: the keys of its head in the order of
// the head, every level of the V and the two of risk, without the clauses of
// the standards, which stand beside the chain and not in it.
//
//	ASPICE has 29: HARA and Safety Goal, then 27 of the V - three requirement
//	levels of SYS, the one SYS and SWE share, three of SWE, the source code
//	and the object code, and a test procedure, a test case and a test result
//	at each of the six test levels.
//
// @implements SR_48@3.1.1
func LongestChain(process string) ([]string, error) {

	header := DefaultHeader
	if process != "" {
		named, known := ProcessHeader(process)
		if !known {
			return nil, fmt.Errorf("no process %q", process)
		}
		header = named
	}

	var chain []string
	for _, column := range header {
		if KindOfColumn(column.Key) != LevelNormative {
			chain = append(chain, column.Key)
		}
	}
	return chain, nil
}

// HeaderOver is the head of a process over a data set: the columns of the
// process, in its order and under its names, of the keys the data set
// carries, and no other.
//
//	A head answers what the data holds. Read as a process, generated data is
//	named the way that process names its levels, but a level the data has no
//	objects of is no column - the generator makes no SWE.4 TP, so automotive
//	over its data has none either, and a table would show it empty.
//
// @implements SR_33@1.1.1
func HeaderOver(process []NamedColumn, carried []string) []NamedColumn {

	var over []NamedColumn
	for _, column := range process {
		if slices.Contains(carried, column.Key) {
			over = append(over, column)
		}
	}
	return over
}

// ProcessHeader is the header of the process of this name.
//
// @implements SR_33@1.1.1
func ProcessHeader(name string) ([]NamedColumn, bool) {
	for _, process := range Processes {
		if process.Name == name {
			return process.Header, true
		}
	}
	return nil, false
}

type Organization struct {
	Name      string     `json:"name"`
	RProjects []RProject `json:"rprojects"`
}

//	An rproject is a release project: the project on the level of the system
//	requirements, which are marked with a release - SYS.1 to SYS.3 come into
//	being in it. At SYS.3 the work is split across subsystems, e.g. a control
//	unit such as a steering unit or a camera. Those subsystems are the
//	lprojects.
//
//	Each of the two carries its own states, and they are two branches beside
//	one another rather than one inside the other:
//
//	  rproject  -  release      requirements are specified
//	  lproject  -  library      a set of requirements is implemented
//
//	A release is the requirements release - what has been specified at that
//	point. A library is what an lproject makes of it.
//
//	The two dependencies that tie them together: an lproject comes out of an
//	rproject, which is why it sits under one, and a library comes out of a
//	release, which is why a baseline row carries both.
//
//	Which release a library came out of is a field and not a part of its name.
//	It was the name until 2026-10-11: "o-1.rp-1.lp-1.l-7" said subsystem and
//	running number, and the release was worked out from the date. From
//	2026-11-10 to 2026-12-03 a library was called after the week the first
//	library of its release closed in, "v1.24.29.02". It is now called after its
//	lproject and counted over all releases of it, "library-1.1.1.7". That says
//	the order the libraries were delivered in, but not which release they are
//	of, so anything that wants the release reads the baseline row.
//
//	Until 2026-09-15 the lproject sat under the release, so choosing another
//	release gave other lprojects - "o-1.rp-1.r-2.lp-1" and "o-1.rp-1.r-5.lp-1"
//	were two objects with nothing connecting them, and the question how one
//	subsystem developed across the releases could not be asked at all.

type RProject struct {
	Name string `json:"name"`
	//	the head this rproject uses, as a list of columns
	//
	//	A string of names until 2026-10-15. The key is the column and the name
	//	is what this project calls it, so a list of pairs - see NamedColumn.
	Header []NamedColumn `json:"header"`

	//	the states of the rproject, and the subsystems it is split into
	Releases  []Release  `json:"releases"`
	LProjects []LProject `json:"lprojects"`
}
type Release struct {
	Name string `json:"name"`

	//	the span of time the release covers
	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`

	// including parent-child-relation
	Requirements []*EdgedbRequirement `json:"requirements"`

	//	the hazards of the release, h1, each with its measures below it
	//
	//	Beside the requirements and not among them: a measure's Controls
	//	name SYS.1 requirements that stay roots here. Since 2026-10-18.
	Hazards []*EdgedbHazard `json:"hazards,omitempty"`

	//	the clauses of the normative documents of the release, n1
	//
	//	Beside the requirements and the hazards: a clause names what
	//	addresses it and is no part of their trees. Since 2026-10-18.
	Normatives []*EdgedbNormative `json:"normatives,omitempty"`
}
type LProject struct {
	Name      string    `json:"name"`
	Libraries []Library `json:"libraries"`
}
type Library struct {
	Name string `json:"name"`

	//	the span of time the library covers
	//
	//	A release and a library are both time spans - "a time span in which a
	//	process is used to do the necessary work needed to increment the
	//	content of the product". The one is the span of the
	//	product, the other the span of a portion of it, and the two run at
	//	their own pace: x releases and y libraries that do not line up.
	//
	//	Which library belongs to which release is not read off these dates,
	//	and as of 2026-10-14 it is not read anywhere: this said the artifacts
	//	are the delivery list and say it row by row, "see
	//	EdgedbArtifact.Library" - and that field does not exist. An artifact
	//	carries one baseline, which is a library name or a release name, and
	//	nothing ties the two together. GetArtifacts therefore narrows by the
	//	library and not by the release.
	//
	//	The dates are what a report shows, and what a delivery list can be
	//	held against.
	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`

	// including parent-child-relation
	Requirements []*EdgedbRequirement
}

// swagger:model
type ConfigurationModel struct {
	Organization string `json:"organization"`

	//	the trace table's head of the chosen rproject, twice
	//
	//	Header is the comma-separated names, which is what it always was and
	//	what the status band shows. HeaderColumns is the same head with the key
	//	each cell travels under and the views each column stands in.
	//
	//	The viewer held those two itself, in referenceColumns: twenty entries
	//	whose names were overwritten from Header on every render and whose keys
	//	and views were not. It worked while both were nineteen columns long -
	//	one off and the table kept the template's own names, which are levels
	//	the server does not have.
	Header        string         `json:"header"`
	HeaderColumns []EdgedbHeader `json:"headerColumns,omitempty"`

	//	the processes this source can be read as, and the one this answer is
	//
	//	Only where the source holds generated data, which carries keys and is
	//	read as any of them - see Processes. Empty for a branch, whose
	//	projects carry their own heads: the viewer offers the choice only
	//	where it is answered.
	Processes []string `json:"processes,omitempty"`
	Process   string   `json:"process,omitempty"`

	Organizations []string `json:"organizations"`
	RProject      string   `json:"rproject"`
	RProjects     []string `json:"rprojects"`
	Release       string   `json:"release"`
	Releases      []string `json:"releases"`
	LProject      string   `json:"lproject"`
	LProjects     []string `json:"lprojects"`
	Library       string   `json:"library"`
	Libraries     []string `json:"libraries"`

	//	the band's other three selects, for the scope this answer resolved to
	//
	//	Here and not on routes of their own: this is the route that answers
	//	what can be chosen, the viewer calls it on every scope change and
	//	adopts what comes back, and the three were written out in the viewer
	//	until 2026-10-10 - two platforms with three launches each and two
	//	streams, which was true of the generated data and of nothing else.
	//
	//	The whole walk that fills them costs 41 microseconds against the 1.8
	//	milliseconds this route already took - 1630 requirements and 3913
	//	testcases in the medium preset, measured, not the hundreds of
	//	thousands the artifact count suggests.
	Platforms []*PlatformLaunches `json:"platforms"`
	Streams   []string            `json:"streams"`
}

// PlatformLaunches is one platform with the launches it has.
//
//	A launch belongs to one platform - it is the right half of a pair whose
//	left half is the platform - so it hangs under it. A stream does not: every
//	platform is tested in every stream, so the streams are a list of their own
//	and the two selects are n by m.
type PlatformLaunches struct {
	Platform string   `json:"platform"`
	Launches []string `json:"launches"`
}

// EntryEmpty is the feature of a requirement that has none.
//
//	A requirement written without a link to the level above it carries no
//	function and no feature - those come down the tree from the root. It has
//	to be called something all the same: the trace table needs a row to write
//	into, and the gui needs an entry in the feature list to pick.
//
//	Named here rather than spelled out where it is used, because the trace
//	table and the feature list have to agree on it and nothing else would
//	notice if they stopped.
//	the priorities a requirement can carry, highest first
//
//	The order is the rule: the generator's HigherPriority reads it to say
//	which of two wins, and the gui offers the same three. A fourth value
//	added here is offered and compared without anything else being touched.
var Priorities = []string{"high", "medium", "low"}

// HigherIn is the higher of two values in a ranking, lowest first, or empty
// where neither has one - for the priorities and the safety classes of a
// project alike, see RankingOf. A value the ranking does not name stands
// below every one it does, and where neither is named the first that is not
// empty stands.
//
//	No requirement of its own: the extractor and the generator apply it where
//	they carry a value down, and those name what they realize.
func HigherIn(a, b string, ranking []string) string {
	for i := len(ranking) - 1; i >= 0; i-- {
		if a == ranking[i] || b == ranking[i] {
			return ranking[i]
		}
	}
	if a != "" {
		return a
	}
	return b
}

// DefaultPriorities and DefaultSafeties are the rankings of a project whose
// configuration names none, lowest first.
//
//	EMPTY is the lowest safety class: not classified, which the filter
//	offers as a choice of its own - see processFilterOnRequirements.
var (
	DefaultPriorities = []string{"low", "medium", "high"}
	DefaultSafeties   = []string{EntryEmpty, "QM", "A", "B", "C", "D"}
)

// RankingOf is a project's ranking as its field holds it, one value per line
// and lowest first, or the default where it holds none - data written before
// 2026-12-10, or a project no configuration named them for.
func RankingOf(field string, fallback []string) []string {
	if ranking := ListOf(field); len(ranking) > 0 {
		return ranking
	}
	return fallback
}

// InRanking is the values in the order of a ranking, lowest first, each
// once; a value the ranking does not name comes after those it does, in the
// order it was met.
//
// @implements SR_39@1.1.1
func InRanking(values, ranking []string) []string {
	ordered := make([]string, 0, len(values))
	for _, rank := range ranking {
		if slices.Contains(values, rank) && !slices.Contains(ordered, rank) {
			ordered = append(ordered, rank)
		}
	}
	for _, value := range values {
		if !slices.Contains(ordered, value) {
			ordered = append(ordered, value)
		}
	}
	return ordered
}

// IsPriority says whether this is one of the three.
func IsPriority(priority string) bool {
	for _, p := range Priorities {
		if p == priority {
			return true
		}
	}
	return false
}

const EntryEmpty = "EMPTY"

// EntriesOf are the features a requirement carries, one per entry.
//
//	The column holds them one per line. Measured in the real data on
//	2026-10-06: of 5300 requirements in SR at revision "0.107,", 1823 carry
//	more than one and the widest carries 27 - and not one carries a comma. The
//	names hold spaces, umlauts and apostrophes, so a comma would be a poor
//	separator for them anyway.
//
//	Every reader compared the whole field until now: GetRequirements with ==,
//	the trace with HasPrefix, and the feature list deduplicated with Contains
//	over the joined names. So a requirement with two features was findable
//	under neither of them, and `feature-1.1` matched `feature-1.10` - both
//	silently, and invisible in the generated data where every requirement
//	carries exactly one.
//
//	A requirement with none is in EntryEmpty, so that picking that entry in
//	the gui selects the ones written without a link upwards.
//
// @implements SR_25@1.1.1
func EntriesOf(feature string) []string {

	if features := ListOf(feature); len(features) > 0 {
		return features
	}
	return []string{EntryEmpty}
}

// ListOf are the entries of a newline-separated field.
//
//	Feature and Function are both written this way - a requirement reached from
//	several above it carries the feature and the function of each. Blank entries
//	are left out rather than carried as "": a trailing newline is not an entry.
//
//	One place for the shape, because three readers and the generator have to
//	agree on it. The three had three different answers once - ==, HasPrefix and
//	Contains - and two of them were wrong.
func ListOf(field string) []string {

	var entries []string
	for _, e := range strings.Split(field, "\n") {
		if e = strings.TrimSpace(e); e != "" {
			entries = append(entries, e)
		}
	}
	return entries
}

// InList says whether a newline-separated field holds this entry.
func InList(field, wanted string) bool {

	for _, e := range ListOf(field) {
		if e == wanted {
			return true
		}
	}
	return false
}

// InListAlike says whether a newline-separated field holds this entry, in
// upper or lower case alike.
//
//	The filter by function, feature and safety class asks it: the levels of a
//	project write the same name as TRACE on one and as Trace on another, and
//	a narrowing by the one found nothing of the other until 2026-12-30.
//	InList stays exact, for what writes a field and must keep its entries.
//
// @implements SR_27@3.1.1
func InListAlike(field, wanted string) bool {

	for _, e := range ListOf(field) {
		if strings.EqualFold(e, wanted) {
			return true
		}
	}
	return false
}

// AddedToList is the field with entry appended, or unchanged if it is in already.
//
//	The order is the order entries arrived, so the first parent of a requirement
//	stays its first feature.
func AddedToList(field, entry string) string {

	if entry = strings.TrimSpace(entry); entry == "" || InList(field, entry) {
		return field
	}
	if len(ListOf(field)) == 0 {
		return entry
	}
	return field + "\n" + entry
}

// FilterWanted says whether an object whose field holds these entries is asked for.
//
//	One rule for function, feature and priority. Three rules that have to agree
//	is three places to get it half right, and all three had been: priority had
//	both exceptions written out, feature had neither, and function compared
//	with strings.HasPrefix - so a requirement reached from two functions was
//	findable under the first of them alone, and function-1 matched function-10.
//
//	Three cases, and the first two are the whole of it:
//
//	  no filter   "" or "*" is every one of them, the way "*" is every library.
//	  no value    an object that carries none is kept. The attribute does not
//	              have to be set anywhere: it comes down the tree in the
//	              generated data, and the real data sets it where it sets it.
//	              An object that makes no claim is not the one to drop, and
//	              dropping it loses the row rather than narrowing it.
//	  otherwise   equality per entry. The field holds one per line, and the
//	              names are prefixes of one another - feature-1.1 stands beside
//	              feature-1.10 in the generated data already.
//
//	EntryEmpty needs no case of its own: an object with no feature is kept by
//	the second, and one that has features answers to no "EMPTY" in the third.
//	So picking that entry selects exactly the objects that carry none.
//
// @implements SR_29@1.1.1
func FilterWanted(field, wanted string) bool {

	if !FilterChosen(wanted) {
		return true
	}
	if field == "" {
		return true
	}

	return InList(field, wanted)
}

// FilterWantedAlike is FilterWanted with the entry found in upper or lower
// case alike, for the priority.
//
//	The selects name entries alike in case once, the priority among them: a
//	select offering high has to find the objects that carry High, which the
//	generated data spell on purpose - see buildSpellingThatDiffers. The
//	stream keeps FilterWanted.
//
// @implements SR_27@3.1.1
func FilterWantedAlike(field, wanted string) bool {

	if !FilterChosen(wanted) {
		return true
	}
	if field == "" {
		return true
	}

	return InListAlike(field, wanted)
}

// FilterWantedEntry is FilterWanted where the gui offers EntryEmpty.
//
//	feature and function are offered with EMPTY at the head of the list, so
//	"carries none" is a choice of its own there. A chosen name then has to mean
//	that name: FilterWanted keeps the carriers of none as well, which put the
//	EMPTY row in among the rows of every feature that was ever picked. The list
//	already has the entry that asks for them.
//
//	priority and stream have no such entry, so they keep FilterWanted: an
//	object carrying no priority would otherwise be reachable through no filter
//	value at all, and dropping it loses the row rather than narrowing it.
//
//	EntryEmpty is answered here rather than left to InListAlike, which knows
//	nothing of that name: picking it selects exactly the objects whose field is
//	empty. A chosen name finds its entry in upper or lower case alike - see
//	InListAlike.
//
// @implements SR_27@3.1.1
func FilterWantedEntry(field, wanted string) bool {

	if !FilterChosen(wanted) {
		return true
	}
	if wanted == EntryEmpty {
		return len(ListOf(field)) == 0
	}

	return InListAlike(field, wanted)
}

// FilterChosen says whether this filter value names something.
//
//	The first case of FilterWanted, on its own, because a second reader asks a
//	different question of the same value: GetMaturity decides the shape of the
//	table by whether a feature was *chosen*, not by whether the trace is
//	narrowed. It asked `!= ""` and so read "*" as a choice - which it is not,
//	and the table then listed single requirements where it should have summed
//	up. Written once so the two readings cannot drift apart.
//
// @implements SR_29@1.1.1
func FilterChosen(wanted string) bool {
	return wanted != "" && wanted != "*"
}

//	EntriesOf rather than InList, because a requirement with no feature answers
//	to EntryEmpty and InList knows nothing of that name.

// ProjectsOfRProject is the rproject together with every subsystem cut
// from it, as the set of names a row's project is compared against.
//
//	Read off the tree, because the names no longer say it. Until 2026-10-11 a
//	subsystem was called "o-1.rp-1.lp-1" and its rproject was the prefix
//	"o-1.rp-1", so one strings.HasPrefix answered this question. "LAA1" and
//	"PAA" stood in no such relation until 2026-12-03; "lproject-1.1.1" and
//	"rproject-1.1" do again, in their numbers - and comparing those would be
//	the name counted out a second time, which is the mistake the prefix was.
//
//	nil where nothing is asked for, and nil means every project: a filter of ""
//	or "*" is no narrowing. Call it once per request, not once per row - the
//	walk is over the projects and not over the artifacts, but it is a walk.
//
//	The hierarchy is passed in and not fetched here, since 2026-10-12. It used
//	to call Data.Hierarchy() itself, and so did RProjectOfProject, so one
//	request of GetBaselines asked the source for the same hierarchy twice -
//	free against a tree in memory and a second round trip against a branch.
func ProjectsOfRProject(organizations []Organization, rproject string) map[string]bool {

	if rproject == "" || rproject == "*" {
		return nil
	}

	wanted := map[string]bool{rproject: true}
	for o := range organizations {
		for r := range organizations[o].RProjects {
			found := &organizations[o].RProjects[r]
			if found.Name != rproject {
				continue
			}
			for l := range found.LProjects {
				wanted[found.LProjects[l].Name] = true
			}
		}
	}
	return wanted
}

// RProjectOfProject is the rproject each project name belongs to:
// itself where it is one, and the one it was cut from where it is a subsystem.
//
//	The other direction of ProjectsOfRProject, and read off the same tree for
//	the same reason. The whole map and not one lookup, because the caller asks
//	it once per artifact - a walk of the tree per row would be the cost of the
//	rows times the cost of the projects.
func RProjectOfProject(organizations []Organization) map[string]string {

	of := map[string]string{}
	for o := range organizations {
		for r := range organizations[o].RProjects {
			rproject := &organizations[o].RProjects[r]
			of[rproject.Name] = rproject.Name
			for l := range rproject.LProjects {
				of[rproject.LProjects[l].Name] = rproject.Name
			}
		}
	}
	return of
}
