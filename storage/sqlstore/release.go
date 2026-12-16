package sqlstore

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/treporting/trace/storage"
)

// DeleteRelease removes one release of an rproject - see storage.Import.
//
//	The objects carry their release, so they are found by it in the rproject
//	and its subsystems; the libraries hang under the release, and the
//	artifacts name the baseline they are in. A library another release
//	delivers too is kept with its objects and its artifacts. remove takes
//	the links from and to every row it deletes, so nothing else is touched.
//
// @implements SR_54@1.1.1
func (s *Store) DeleteRelease(organization, rproject, release string) (int, error) {

	of, found, err := findOne[storage.EdgedbBaseline](s, tableBaseline, "release "+release,
		s.equal("organization", organization, "project", rproject, "name", release, "category", "release"))
	if err != nil || !found {
		return 0, err
	}
	releaseRow, err := rowIDOf(tableBaseline, of.ID)
	if err != nil {
		return 0, err
	}

	subsystems, err := find[storage.EdgedbProject](s, tableProject, s.targetsOf(linkNamed(tableProject, "parent_of"),
		s.equal("organization", organization, "name", rproject)))
	if err != nil {
		return 0, err
	}
	projects := []string{rproject}
	for _, each := range subsystems {
		projects = append(projects, each.Name)
	}

	parentOf := linkNamed(tableBaseline, "parent_of")
	libraries, err := find[storage.EdgedbBaseline](s, tableBaseline, s.targetsOf(parentOf,
		func(query *gorm.DB) *gorm.DB { return query.Where("id = ?", releaseRow) }))
	if err != nil {
		return 0, err
	}
	baselines := []int64{releaseRow}
	var kept, gone []*storage.EdgedbBaseline
	for _, library := range libraries {
		row, err := rowIDOf(tableBaseline, library.ID)
		if err != nil {
			return 0, err
		}
		var others int64
		if err := s.db.Table(parentOf.name).Where("target = ? AND source <> ?", row, releaseRow).
			Count(&others).Error; err != nil {
			return 0, err
		}
		if others > 0 {
			kept = append(kept, library)
			continue
		}
		gone = append(gone, library)
		baselines = append(baselines, row)
	}

	removed := 0
	for _, t := range []*table{tableRequirement, tableTest, tableTestresult, tableHazard, tableCode,
		tableNormative, tableComponent} {
		n, err := s.remove(t, func(query *gorm.DB) *gorm.DB {
			query = query.Where(s.quote("organization")+" = ? AND "+s.quote("release")+" = ? AND "+
				s.quote("project")+" IN ?", organization, release, projects)
			if t.has("library") {
				for _, library := range kept {
					query = query.Where("NOT ("+s.quote("project")+" = ? AND "+s.quote("library")+" = ?)",
						library.Project, library.Name)
				}
			}
			return query
		})
		if err != nil {
			return removed, fmt.Errorf("removing the %s of release %s: %w", t.name, release, err)
		}
		removed += n
	}

	n, err := s.remove(tableArtifact, func(query *gorm.DB) *gorm.DB {
		in := s.db.Where(s.quote("project")+" = ? AND "+s.quote("baseline")+" = ?", rproject, release)
		for _, library := range gone {
			in = in.Or(s.quote("project")+" = ? AND "+s.quote("baseline")+" = ?", library.Project, library.Name)
		}
		return query.Where(s.quote("organization")+" = ?", organization).Where(in)
	})
	if err != nil {
		return removed, fmt.Errorf("removing the artifacts of release %s: %w", release, err)
	}
	removed += n

	n, err = s.remove(tableBaseline, func(query *gorm.DB) *gorm.DB { return query.Where("id IN ?", baselines) })
	if err != nil {
		return removed, fmt.Errorf("removing release %s and its libraries: %w", release, err)
	}
	return removed + n, nil
}
