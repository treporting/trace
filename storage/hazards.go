package storage

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/geldata/gel-go/geltypes"
)

// The hazards of a release and the measures that control them, h1 and h2.
//
//	Their own type since 2026-10-18, the user's call: a hazard is not a
//	requirement, and the SYS.1 requirements a measure asks for stay roots of
//	their own trees. So a hazard's trace is told in two reads - Hazards for
//	h1 and h2, Tree for the requirements - and joined on what names a
//	requirement within a release, RequirementIdentity.

// RequirementIdentity is what names one requirement within a release: its
// module and the number the module counts it with.
//
//	The rule of one object, one version per release and library makes these two enough, and they survive the copy Tree makes
//	and a read from a branch alike. A pointer survives neither.
func RequirementIdentity(requirement *EdgedbRequirement) string {
	return requirement.ModuleID + "|" + strconv.FormatInt(requirement.ObjectID, 10)
}

// Hazards is the hazards of the release this scope names, h1, each with its
// measures in ParentOf. Read only: the measures' Controls are the tree's own
// requirements, see Source.Hazards.
func (Memory) Hazards(scope FilterTrace) ([]*EdgedbHazard, error) {

	for o := range SyntheticData.Organizations {
		if SyntheticData.Organizations[o].Name != scope.Organization {
			continue
		}
		for p := range SyntheticData.Organizations[o].RProjects {
			if SyntheticData.Organizations[o].RProjects[p].Name != scope.RProject {
				continue
			}
			for r := range SyntheticData.Organizations[o].RProjects[p].Releases {
				release := &SyntheticData.Organizations[o].RProjects[p].Releases[r]
				if release.Name == scope.Release {
					return release.Hazards, nil
				}
			}
		}
	}
	return nil, nil
}

// hazardsOf is the hazards and measures of one organization, as a list.
func (Memory) hazardsOf(organization string) []*EdgedbHazard {

	var out []*EdgedbHazard
	for _, hazard := range SyntheticData.Hazards {
		if hazard.Organization == organization {
			out = append(out, hazard)
		}
	}
	return out
}

// Hazards is the hazards of one release, h1, each with its measures in
// ParentOf and each measure with the requirements it controls.
//
//	A controlled requirement comes back with what names it and no more -
//	module, number, key, version, level, project: enough for
//	RequirementIdentity to find it in Tree's answer, which is where a trace
//	that starts at a hazard takes it from.
func (b Branch) Hazards(scope FilterTrace) ([]*EdgedbHazard, error) {

	if b.storage == nil || b.storage.client == nil {
		return nil, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	read, err := b.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release

	hazards, err := b.storage.ReadHazards(read)
	if err != nil {
		return nil, &ReadError{Err: err}
	}
	return hazards, nil
}

// controlledOf is one measure and what names each requirement it controls.
type controlledOf struct {
	ID      geltypes.UUID `gel:"id"`
	Targets []struct {
		ModuleID  string `gel:"module_id"`
		ObjectID  int64  `gel:"object_id"`
		ObjectKey string `gel:"object_key"`
		Version   string `gel:"version"`
		Level     string `gel:"level"`
		Project   string `gel:"project"`
	} `gel:"targets"`
}

// ReadHazards is the hazards of a scope, h1 at the top with their measures
// below them and each measure with the requirements it controls.
//
//	A hazard is a hazard nothing has in its parentOf, the way a root is a
//	requirement nothing has there.
func (s *Storage) ReadHazards(scope ReadScope) ([]*EdgedbHazard, error) {

	if s.client == nil {
		return nil, fmt.Errorf("no connection; call InitDatabases first")
	}

	where := scope.where(TypeHazard)

	var rows []EdgedbHazard
	if err := s.client.Query(s.ctx, "select Hazard { id, "+shapeHazard+" }"+where+
		" order by .object_id", &rows); err != nil {
		return nil, fmt.Errorf("reading the hazards: %w", err)
	}
	byID := make(map[geltypes.UUID]*EdgedbHazard, len(rows))
	for i := range rows {
		byID[rows[i].ID] = &rows[i]
	}

	parentOf, err := s.linkTable("hazard parentOf links",
		"select Hazard { id, targets := .parentOf { id } }"+where)
	if err != nil {
		return nil, err
	}
	var controlled []controlledOf
	if err := s.client.Query(s.ctx, "select Hazard { id, targets := .controls "+
		"{ module_id, object_id, object_key, version, level, project } }"+where, &controlled); err != nil {
		return nil, fmt.Errorf("reading the controls links: %w", err)
	}

	isChild := map[*EdgedbHazard]bool{}
	for i := range rows {
		hazard := &rows[i]
		for _, id := range parentOf[hazard.ID] {
			if measure, there := byID[id]; there {
				hazard.ParentOf = append(hazard.ParentOf, measure)
				isChild[measure] = true
			}
		}
		sortHazards(hazard.ParentOf)
	}
	for _, row := range controlled {
		measure, there := byID[row.ID]
		if !there {
			continue
		}
		for _, target := range row.Targets {
			measure.Controls = append(measure.Controls, &EdgedbRequirement{
				ModuleID: target.ModuleID, ObjectID: target.ObjectID, ObjectKey: target.ObjectKey,
				Version: target.Version, Level: target.Level, Project: target.Project,
			})
		}
		sortRequirements(measure.Controls)
	}

	var top []*EdgedbHazard
	for i := range rows {
		if !isChild[&rows[i]] {
			top = append(top, &rows[i])
		}
	}
	return top, nil
}

func sortHazards(hazards []*EdgedbHazard) {
	sort.SliceStable(hazards, func(i, j int) bool {
		return hazards[i].ObjectID < hazards[j].ObjectID
	})
}
