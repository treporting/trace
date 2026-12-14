package storage

import (
	"fmt"

	"github.com/geldata/gel-go/geltypes"
)

// The clauses of a release's normative documents, n1, and what addresses
// them.
//
//	Their own type since 2026-10-18, the way the hazards are. A clause names
//	the requirements of any level that address it - only those, for a start,
//	the user's call - and the compliance route finds each of them in Tree's
//	answer by RequirementIdentity, so a branch and the tree in memory are
//	read the same way.

// Normatives is the clauses of the release this scope names. Read only.
func (Memory) Normatives(scope FilterTrace) ([]*EdgedbNormative, error) {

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
					return release.Normatives, nil
				}
			}
		}
	}
	return nil, nil
}

// Normatives is the clauses of one release, each with what names the
// requirements addressing it.
func (b Branch) Normatives(scope FilterTrace) ([]*EdgedbNormative, error) {

	if b.storage == nil || b.storage.client == nil {
		return nil, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	read, err := b.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release

	clauses, err := b.storage.ReadNormatives(read)
	if err != nil {
		return nil, &ReadError{Err: err}
	}
	return clauses, nil
}

// addressedOf is one clause and what names each requirement addressing it.
type addressedOf struct {
	ID           geltypes.UUID `gel:"id"`
	Requirements []struct {
		ModuleID  string `gel:"module_id"`
		ObjectID  int64  `gel:"object_id"`
		ObjectKey string `gel:"object_key"`
		Level     string `gel:"level"`
	} `gel:"requirements"`
}

// ReadNormatives is the clauses of a scope, each with the requirements
// addressing it.
func (s *Storage) ReadNormatives(scope ReadScope) ([]*EdgedbNormative, error) {

	if s.client == nil {
		return nil, fmt.Errorf("no connection; call InitDatabases first")
	}

	where := scope.where(TypeNormative)

	var rows []EdgedbNormative
	if err := s.client.Query(s.ctx, "select Normative { id, "+shapeNormative+" }"+where+
		" order by .object_id", &rows); err != nil {
		return nil, fmt.Errorf("reading the normatives: %w", err)
	}
	byID := make(map[geltypes.UUID]*EdgedbNormative, len(rows))
	for i := range rows {
		byID[rows[i].ID] = &rows[i]
	}

	var addressed []addressedOf
	if err := s.client.Query(s.ctx, "select Normative { id, "+
		"requirements := .addressedBy { module_id, object_id, object_key, level } }"+
		where, &addressed); err != nil {
		return nil, fmt.Errorf("reading what addresses the normatives: %w", err)
	}
	for _, row := range addressed {
		clause, there := byID[row.ID]
		if !there {
			continue
		}
		for _, r := range row.Requirements {
			clause.Requirements = append(clause.Requirements, &EdgedbRequirement{
				ModuleID: r.ModuleID, ObjectID: r.ObjectID, ObjectKey: r.ObjectKey, Level: r.Level})
		}
	}

	out := make([]*EdgedbNormative, 0, len(rows))
	for i := range rows {
		out = append(out, &rows[i])
	}
	return out, nil
}
