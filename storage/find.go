package storage

import (
	"fmt"
	"strings"

	"github.com/geldata/gel-go/geltypes"
)

// The reads of an import that is one run of several: what an earlier run
// wrote, found by what makes it one, so that this run links to it and does
// not write it a second time. Since 2026-11-15, when each repository of a
// project became a run of its own (the extractor): the release the process
// run wrote, which a run of a subsystem delivers its library into, and the
// requirements of that release its software requirements name.

const (
	findProject = `select Project {id}
filter .organization = <str>$0 and .name = <str>$1`

	findSystem = `select System {id}
filter .organization = <str>$0 and .name = <str>$1`

	//	with the releases a library is delivered into, by their names
	findBaseline = `select Baseline {id, start_at, end_at, releases := .<parentOf[is Baseline] {name, category}}
filter .organization = <str>$0 and .project = <str>$1 and .name = <str>$2 and .category = <str>$3`

	findComponent = `select Component {id}
filter .organization = <str>$0 and .project = <str>$1 and .release = <str>$2 and .name = <str>$3`

	//	the requirements of a key, in one release, at the level its prefix
	//	says, in one of the projects of the rproject - which version an id
	//	means its caller says
	findRequirement = `select Requirement {
	id, object_key, version, project, release, library, level, function, feature,
	mfunction, mfeature, component, priority, mpriority, safety, msafety, mplatform_launch
} filter .organization = <str>$0
	and .project in array_unpack(<array<str>>$1)
	and .release = <str>$2
	and .object_key = <str>$3
	and .level = <str>$4`

	findCodeDigests = `select Code {project, object_key, level, module_id, digest}
filter .organization = <str>$0 and .project = <str>$1 and .release = <str>$2 and .library = <str>$3`

	findTestDigests = `select Testprocedure {project, object_key, digest}
filter .organization = <str>$0 and .project = <str>$1 and .release = <str>$2 and .library = <str>$3`
)

type found struct {
	ID geltypes.UUID `gel:"id"`
}

// findOne is the id of the one object a query names, and whether there is one
func (s *Storage) findOne(what, query string, args ...interface{}) (geltypes.UUID, bool, error) {

	var all []found
	if err := s.client.Query(s.ctx, query, &all, args...); err != nil {
		return geltypes.UUID{}, false, fmt.Errorf("%s: %w", what, err)
	}
	switch len(all) {
	case 0:
		return geltypes.UUID{}, false, nil
	case 1:
		return all[0].ID, true, nil
	}
	return geltypes.UUID{}, false, fmt.Errorf("%s: %d of it", what, len(all))
}

// FindProject sets the id of a project written before, and says whether
// there is one
func (s *Storage) FindProject(project *EdgedbProject) (bool, error) {

	id, ok, err := s.findOne("project "+project.Name, findProject, project.Organization, project.Name)
	project.ID = id
	return ok, err
}

// FindSystem sets the id of a system written before, and says whether there
// is one
func (s *Storage) FindSystem(system *EdgedbSystem) (bool, error) {

	id, ok, err := s.findOne("system "+system.Name, findSystem, system.Organization, system.Name)
	system.ID = id
	return ok, err
}

// FindBaseline sets the id and the span of a release or library written
// before, and of a library the releases it is delivered into, and says
// whether there is one
//
// @implements SR_56@1.1.1
func (s *Storage) FindBaseline(baseline *EdgedbBaseline) (bool, error) {

	var all []baselineFound
	if err := s.client.Query(s.ctx, findBaseline, &all,
		baseline.Organization, baseline.Project, baseline.Name, baseline.Category); err != nil {
		return false, fmt.Errorf("baseline %s: %w", baseline.Name, err)
	}
	switch len(all) {
	case 0:
		return false, nil
	case 1:
		baseline.ID, baseline.StartAt, baseline.EndAt = all[0].ID, all[0].StartAt, all[0].EndAt
		baseline.ChildOf = all[0].releases()
		return true, nil
	}
	return false, fmt.Errorf("baseline %s: %d of it", baseline.Name, len(all))
}

// baselineFound is a baseline as a find reads it from gel, with the releases
// a library is delivered into
//
//	The releases are read backwards over their parentOf, the link every
//	write sets; childOf is written beside it only with the back references
//	on. And into a type of its own: the gel client decodes a link into a
//	slice of structs only, and EdgedbBaseline.ChildOf is a slice of pointers,
//	so a link read straight into it is refused - "expected
//	storage.EdgedbBaseline.childOf to be a Struct got ptr".
type baselineFound struct {
	ID       geltypes.UUID  `gel:"id"`
	StartAt  string         `gel:"start_at"`
	EndAt    string         `gel:"end_at"`
	Releases []baselineName `gel:"releases"`
}

// baselineName is a release a library is delivered into, by its name
type baselineName struct {
	Name     string `gel:"name"`
	Category string `gel:"category"`
}

// releases is the releases of a baseline found, the way EdgedbBaseline.ChildOf
// holds them
func (b baselineFound) releases() []*EdgedbBaseline {

	var releases []*EdgedbBaseline
	for _, each := range b.Releases {
		releases = append(releases, &EdgedbBaseline{Name: each.Name, Category: each.Category})
	}
	return releases
}

// findReleases reads the releases each of the baselines found is delivered
// into, and hands them in their ChildOf
func (s *Storage) findReleases(baselines []EdgedbBaseline) error {

	if len(baselines) == 0 {
		return nil
	}
	ids := make([]geltypes.UUID, len(baselines))
	for i := range baselines {
		ids[i] = baselines[i].ID
	}
	var found []baselineFound
	if err := s.client.Query(s.ctx, `select Baseline {id, releases := .<parentOf[is Baseline] {name, category}}
filter .id in array_unpack(<array<uuid>>$0)`, &found, ids); err != nil {
		return fmt.Errorf("releases of the baselines: %w", err)
	}
	of := map[geltypes.UUID][]*EdgedbBaseline{}
	for _, each := range found {
		of[each.ID] = each.releases()
	}
	for i := range baselines {
		baselines[i].ChildOf = of[baselines[i].ID]
	}
	return nil
}

// FindComponent sets the id of a component or unit written before into the
// same release, and says whether there is one
func (s *Storage) FindComponent(component *EdgedbComponent) (bool, error) {

	id, ok, err := s.findOne("component "+component.Name, findComponent,
		component.Organization, component.Project, component.Release, component.Name)
	component.ID = id
	return ok, err
}

// FindRequirements is the requirements of a key at a level in a release, in
// one of projects: one, as a rule, of whatever version
func (s *Storage) FindRequirements(organization string, projects []string, release, key, level string) (
	[]EdgedbRequirement, error) {

	var all []EdgedbRequirement
	if err := s.client.Query(s.ctx, findRequirement, &all, organization, projects, release, key, level); err != nil {
		return nil, fmt.Errorf("requirement %s in %s: %w", key, release, err)
	}
	return all, nil
}

// CodeDigests is the digest of each piece of code of a project in one
// release and library, by its CodeIdentity
func (s *Storage) CodeDigests(organization, project, release, library string) (map[string]string, error) {

	var all []EdgedbCode
	if err := s.client.Query(s.ctx, findCodeDigests, &all, organization, project, release, library); err != nil {
		return nil, fmt.Errorf("code of %s in %s %s: %w", project, release, library, err)
	}
	digests := map[string]string{}
	for _, each := range all {
		digests[CodeIdentity(each)] = each.Digest
	}
	return digests, nil
}

// CodeIdentity is what tells a piece of code from the others of its label,
// for its change against the label before: its key, where it is source code,
// and its level, its build output and its key, where it is object code - one
// function is a piece of object code per level and per build output that
// holds it, each with the key of the function.
func CodeIdentity(code EdgedbCode) string {

	if code.Level == "" || strings.HasPrefix(code.Level, "sc") {
		return code.ObjectKey
	}
	return code.Level + " " + code.ModuleID + " " + code.ObjectKey
}

// TestDigests is the digest of each test procedure of a project in one
// release and library, by its name: a test procedure is code, and changes as
// code does
func (s *Storage) TestDigests(organization, project, release, library string) (map[string]string, error) {

	var all []EdgedbTest
	if err := s.client.Query(s.ctx, findTestDigests, &all, organization, project, release, library); err != nil {
		return nil, fmt.Errorf("test procedures of %s in %s %s: %w", project, release, library, err)
	}
	digests := map[string]string{}
	for _, each := range all {
		digests[each.ObjectKey] = each.Digest
	}
	return digests, nil
}

// shapeOfType is the properties to read of each type of gel an import finds.
var shapeOfType = map[string]string{
	"Project": shapeProject, "System": shapeSystem, "Baseline": shapeBaseline, "Component": shapeComponent,
	"Artifact": shapeArtifact, "Requirement": shapeRequirement, "Testcase": shapeTestcase,
	"Testprocedure": shapeTestprocedure, "Testresult": shapeTestresult, "Hazard": shapeHazard, "Code": shapeCode,
	"Normative": shapeNormative, "Header": shapeHeader,
}

// Find reads the objects of a kind the narrowing takes into all, a pointer
// to a slice of the kind's type: each with its id and every property the
// insert sets, and a library with the releases it is delivered into.
//
// @implements SR_56@1.1.1
func (s *Storage) Find(kind string, narrowing Narrowing, all any) error {

	k, known := ImportKindNamed(kind)
	if !known {
		return fmt.Errorf("no kind %q", kind)
	}
	if _, err := sliceOf(k, all); err != nil {
		return err
	}
	conditions, err := narrowing.Conditions(k)
	if err != nil {
		return err
	}
	query := "select " + k.Gel + " { id, " + shapeOfType[k.Gel] + " }"
	args := map[string]interface{}{}
	for i, condition := range conditions {
		name := fmt.Sprintf("n%d", i)
		clause := "." + condition.Property + " = <str>$" + name
		args[name] = condition.Values[0]
		if len(condition.Values) > 1 {
			clause = "." + condition.Property + " in array_unpack(<array<str>>$" + name + ")"
			args[name] = condition.Values
		}
		if i == 0 {
			query += " filter " + clause
		} else {
			query += " and " + clause
		}
	}
	if len(args) == 0 {
		err = s.client.Query(s.ctx, query, all)
	} else {
		err = s.client.Query(s.ctx, query, all, args)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", kind, err)
	}
	if baselines, ok := all.(*[]EdgedbBaseline); ok {
		//	and the releases a library is delivered into
		return s.findReleases(*baselines)
	}
	return nil
}
