package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/geldata/gel-go/geltypes"
)

const findLibrary = `select Baseline { id }
filter .organization = <str>$0 and .project = <str>$1 and .name = <str>$2 and .category = 'library'`

// ofLibrary is a filter on the objects of one library of one subsystem.
const ofLibrary = `.organization = <str>$0 and .project = <str>$1 and .library = <str>$2`

// DeleteLibrary removes one library of a subsystem - see Import.
//
//	In one transaction, and every link of an object cut before it is
//	deleted, as DeleteRelease does: deleted with its links, the baseline
//	would take its project along. A link to an object deleted goes with it,
//	so the releases and the components lose only their links to the
//	library.
//
// @implements SR_64@1.1.1
func (s *Storage) DeleteLibrary(organization, lproject, library string) (int, error) {

	var held []struct {
		ID geltypes.UUID `gel:"id"`
	}
	if err := s.client.Query(s.ctx, findLibrary, &held, organization, lproject, library); err != nil {
		return 0, fmt.Errorf("library %s of %s: %w", library, lproject, err)
	}
	if len(held) != 1 {
		return 0, nil
	}

	removed := 0
	err := s.client.Tx(s.ctx, func(ctx context.Context, tx geltypes.Tx) error {

		removed = 0
		count := func(command string, args ...any) error {
			var n int64
			if err := tx.QuerySingle(ctx, "select count((delete "+command+"))", &n, args...); err != nil {
				return err
			}
			removed += int(n)
			return nil
		}
		cut := func(typ, filter string, links []string, args ...any) error {
			var set []string
			for _, link := range links {
				set = append(set, link+" := {}")
			}
			return tx.Execute(ctx, "update "+typ+" filter "+filter+" set { "+strings.Join(set, ", ")+" }", args...)
		}

		//	the types of unlinked that hold a library: a component stands on
		//	a release and stays
		for _, each := range unlinked {
			if each.typ == "Component" {
				continue
			}
			if err := cut(each.typ, ofLibrary, each.links, organization, lproject, library); err != nil {
				return fmt.Errorf("the links of the %s: %w", each.typ, err)
			}
			if err := count(each.typ+" filter "+ofLibrary, organization, lproject, library); err != nil {
				return fmt.Errorf("the %s: %w", each.typ, err)
			}
		}
		if err := count(`Artifact filter .organization = <str>$0 and .project = <str>$1 and .baseline = <str>$2`,
			organization, lproject, library); err != nil {
			return fmt.Errorf("the artifacts: %w", err)
		}
		isLibrary := ".id = <uuid>$0"
		if err := cut("Baseline", isLibrary, []string{"parentOf", "childOf", "assignedTo", "consistOf"},
			held[0].ID); err != nil {
			return fmt.Errorf("the links of the library: %w", err)
		}
		return count("Baseline filter "+isLibrary, held[0].ID)
	})
	if err != nil {
		return 0, fmt.Errorf("removing library %s of %s: %w", library, lproject, err)
	}
	return removed, nil
}
