//go:build unit

package extract

import (
	"reflect"
	"testing"
	"time"

	process "github.com/treporting/connector/process"
)

const productHead = `
organization: treporting
rproject:
  name: product
  repositories:
    - name: specs-and-deploy-product
      head:
        - {key: h1, name: HAZ/THR, paths: [safety/hazards.yaml]}
        - {key: h2, name: HAZC/THRC}
        - {key: r2, name: SYS, prefix: SYS}
        - {key: r3, name: ARC, prefix: ARC, paths: [architecture/system-architecture.yaml]}
`

// greetedForProduct is an extractor greeted for the product's repository,
// with a release open
func greetedForProduct(t *testing.T) *extractor {

	e := &extractor{kept: map[string]*document{}}
	if answer := e.handle(process.Request{Op: "hello", Project: "product", System: "GITHUB/treporting/specs-and-deploy-product",
		Repository: "specs-and-deploy-product", Configuration: []byte(productHead)}); answer.Error != "" {
		t.Fatal(answer.Error)
	}
	e.open("P048", "", time.Now())
	return e
}

// A hazards file holds the hazards at its level and the measures one below:
// each measure with the hazards it controls and the requirements it asks
// for. The hazards keep the number of their key, the measures are numbered
// by their key, so HAZ_1 and HAZC_1 do not share an object_id.
//
// @implements TC_241@1.1.1
func Test_HazardsOf_HazardsAndTheirMeasures(t *testing.T) {

	e := greetedForProduct(t)
	kept, err := e.extract(process.Request{Op: "content", Path: "/tag/P048/safety/hazards.yaml", Content: []byte(`
type: hazards
level: h1
hazards:
- object_key: HAZ_1
  object_version: '1.1.1'
  object_text: a gap in the trace is shown as covered
  status: draft
controls:
- object_key: HAZC_1
  object_version: '1.1.1'
  object_text: a gap is marked as gap
  source_ids: [HAZ_1@1.1.1]
  controls: [SYS_2@1.1.1, ' SYS_48@1.1.1']
  status: draft
`)})
	if err != nil || !kept {
		t.Fatalf("kept %v, %v", kept, err)
	}
	document := e.current.files[0]
	if document.category != "Hazard" || len(document.hazards) != 2 {
		t.Fatalf("category %s, %d hazards", document.category, len(document.hazards))
	}
	hazard, measure := document.hazards[0], document.hazards[1]
	if hazard.Level != "h1" || measure.Level != "h2" || hazard.ObjectID != 1 || measure.ObjectID == 1 {
		t.Errorf("hazard %s %d, measure %s %d", hazard.Level, hazard.ObjectID, measure.Level, measure.ObjectID)
	}
	if hazard.MStatus != "draft" || hazard.Status != "Status = draft" || hazard.ModulePrefix != "HAZ" {
		t.Errorf("hazard status %q / %q, prefix %q", hazard.MStatus, hazard.Status, hazard.ModulePrefix)
	}
	if !reflect.DeepEqual(document.causes["HAZC_1"], []string{"HAZ_1@1.1.1"}) ||
		!reflect.DeepEqual(document.controls["HAZC_1"], []string{"SYS_2@1.1.1", "SYS_48@1.1.1"}) {
		t.Errorf("causes %v, controls %v", document.causes, document.controls)
	}
}

// The requirements of an architecture file are read as those of a
// requirements file: ARC at r3, with their sources.
func Test_ArchitectureFile_HoldsRequirements(t *testing.T) {

	e := greetedForProduct(t)
	kept, err := e.extract(process.Request{Op: "content", Path: "/tag/P048/architecture/system-architecture.yaml",
		Content: []byte(`
type: architecture
level: r3
requirements:
- object_key: ARC_23
  object_version: '2.1.1'
  component: trace/storage
  interface: StorageSource
  object_text: keep the data sets in a database server
  source_ids: [SYS_20@1.1.1]
elements:
- object_key: ARCE_1
  object_text: trace/storage
`)})
	if err != nil || !kept {
		t.Fatalf("kept %v, %v", kept, err)
	}
	document := e.current.files[0]
	if len(document.requirements) != 1 || document.requirements[0].ObjectKey != "ARC_23" ||
		document.requirements[0].Component != "trace/storage" {
		t.Fatalf("requirements %v", document.requirements)
	}
	if !reflect.DeepEqual(document.sources["ARC_23"], []string{"SYS_20@1.1.1"}) {
		t.Errorf("sources %v", document.sources)
	}
}

// An architecture file with a rationale and decisions: each is read as a
// requirement of the level of the file, with its key, its text and its
// state, beside the requirements of the file.
//
// @implements TC_56@2.1.1
func Test_ArchitectureFile_HoldsItsRationaleAndDecisions(t *testing.T) {

	e := greetedForProduct(t)
	kept, err := e.extract(process.Request{Op: "content", Path: "/tag/P048/architecture/system-architecture.yaml",
		Content: []byte(`
type: architecture
level: r3
requirements:
- object_key: ARC_59
  object_version: '2.1.1'
  component: connector/system
  object_text: count of its own
  source_ids: [SYS_23@2.1.1, ARCD_1@2.1.1]
  status: approved
decisions:
- object_key: ARCR_1
  object_version: '1.1.1'
  object_text: Read only
  status: approved
- object_key: ARCD_1
  object_version: '2.1.1'
  object_text: Independent count (SYS_23)
  status: draft
`)})
	if err != nil || !kept {
		t.Fatalf("kept %v, %v", kept, err)
	}
	got := map[string]string{}
	for _, r := range e.current.files[0].requirements {
		got[r.ObjectKey] = r.Level + " | " + r.ObjectText + " | " + r.MStatus
	}
	want := map[string]string{
		"ARC_59": "r3 | count of its own | approved",
		"ARCR_1": "r3 | Read only | approved",
		"ARCD_1": "r3 | Independent count (SYS_23) | draft",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("requirements %v, want %v", got, want)
	}
}

// An architecture file with requirements and elements - a subsystem, an
// interface, a model -, no rationale and no decision: its requirements are
// read, and nothing beside them.
//
// @implements TC_57@2.1.1
func Test_ArchitectureFile_LeavesItsElements(t *testing.T) {

	e := greetedForProduct(t)
	kept, err := e.extract(process.Request{Op: "content", Path: "/tag/P048/architecture/system-architecture.yaml",
		Content: []byte(`
type: architecture
level: r3
requirements:
- object_key: ARC_129
  object_version: '3.1.1'
  component: trace/generator
  object_text: build in every fault
  source_ids: [SYS_27@2.1.1]
  status: approved
elements:
- object_key: ARC_291
  object_version: '2.1.1'
  kind: subsystem
  repo: trace/generator
  object_text: generates a data set of known content
  status: approved
- object_key: ARC_292
  object_version: '2.1.1'
  kind: interface
  object_text: generated data generator-trace - storage-trace
  status: approved
- object_key: ARC_21
  object_version: '1.6.1'
  kind: model
  object_text: the information model
  status: approved
`)})
	if err != nil || !kept {
		t.Fatalf("kept %v, %v", kept, err)
	}
	var keys []string
	for _, r := range e.current.files[0].requirements {
		keys = append(keys, r.ObjectKey)
	}
	if !reflect.DeepEqual(keys, []string{"ARC_129"}) {
		t.Errorf("requirements %v, want only ARC_129", keys)
	}
}
