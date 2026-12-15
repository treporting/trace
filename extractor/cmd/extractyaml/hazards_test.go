package main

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
        - {key: h1, name: HAZ/THR}
        - {key: h2, name: HAZC/THRC}
        - {key: r2, name: SYS, prefix: SYS}
        - {key: r3, name: ARC, prefix: ARC}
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
// @verifies SR_42@1.1.1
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
