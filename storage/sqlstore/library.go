package sqlstore

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/treporting/trace/storage"
)

// DeleteLibrary removes one library of a subsystem - see storage.Import.
//
//	The objects carry their project and their library, so they are found by
//	both: a name alone would find the library of that name of every
//	subsystem. The artifacts name the baseline they are in. remove takes the
//	links from and to every row it deletes, so the releases the library is
//	delivered into lose only their link to it.
//
// @implements SR_64@1.1.1
func (s *Store) DeleteLibrary(organization, lproject, library string) (int, error) {

	of, found, err := findOne[storage.EdgedbBaseline](s, tableBaseline, "library "+library,
		s.equal("organization", organization, "project", lproject, "name", library, "category", "library"))
	if err != nil || !found {
		return 0, err
	}
	row, err := rowIDOf(tableBaseline, of.ID)
	if err != nil {
		return 0, err
	}

	removed := 0
	for _, t := range []*table{tableRequirement, tableTest, tableTestresult, tableHazard, tableCode,
		tableNormative, tableReviewCriteria, tableReviewResult} {
		n, err := s.remove(t, func(query *gorm.DB) *gorm.DB {
			return query.Where(s.quote("organization")+" = ? AND "+s.quote("project")+" = ? AND "+
				s.quote("library")+" = ?", organization, lproject, library)
		})
		if err != nil {
			return removed, fmt.Errorf("removing the %s of library %s of %s: %w", t.name, library, lproject, err)
		}
		removed += n
	}

	n, err := s.remove(tableArtifact, func(query *gorm.DB) *gorm.DB {
		return query.Where(s.quote("organization")+" = ? AND "+s.quote("project")+" = ? AND "+
			s.quote("baseline")+" = ?", organization, lproject, library)
	})
	if err != nil {
		return removed, fmt.Errorf("removing the artifacts of library %s of %s: %w", library, lproject, err)
	}
	removed += n

	n, err = s.remove(tableBaseline, func(query *gorm.DB) *gorm.DB { return query.Where("id = ?", row) })
	if err != nil {
		return removed, fmt.Errorf("removing library %s of %s: %w", library, lproject, err)
	}
	return removed + n, nil
}
