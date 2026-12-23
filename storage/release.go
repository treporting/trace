package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/geldata/gel-go/geltypes"
)

// heldRelease is a release as DeleteRelease reads it: its libraries, each
// with how many releases deliver it.
type heldRelease struct {
	ID        geltypes.UUID `gel:"id"`
	Libraries []heldLibrary `gel:"libraries"`
}

type heldLibrary struct {
	ID       geltypes.UUID `gel:"id"`
	Project  string        `gel:"project"`
	Name     string        `gel:"name"`
	Releases int64         `gel:"releases"`
}

const findRelease = `select Baseline {
	id,
	libraries := .parentOf { id, project, name, releases := count(.<parentOf[is Baseline]) }
} filter .organization = <str>$0 and .project = <str>$1 and .name = <str>$2 and .category = 'release'`

const findSubsystems = `select (select Project filter .organization = <str>$0 and .name = <str>$1).parentOf.name`

// ofRelease is a filter on the objects of a release in the projects named,
// leaving out those of the libraries kept, by project|library.
const ofRelease = `.organization = <str>$0 and .release = <str>$1 and .project in array_unpack(<array<str>>$2)`
const notKept = ` and not ((.project ++ '|' ++ .library) in array_unpack(<array<str>>$3))`

// unlinked is each type an import writes with its links: a link is cut
// before its source is deleted, since nearly every one deletes its target
// with its source - a baseline its project, a requirement its parents.
var unlinked = []struct {
	typ, filter string
	links       []string
}{
	{"Requirement", ofRelease + notKept, []string{"assignedTo", "childOf", "parentOf", "testedBy", "implementedBy"}},
	{"Testcase", ofRelease + notKept, []string{"testFor", "resultOf", "assignedTo", "implementedBy"}},
	{"Testprocedure", ofRelease + notKept, []string{"testFor", "resultOf", "assignedTo", "implements"}},
	{"Testresult", ofRelease + notKept, []string{"resultFor"}},
	{"Hazard", ofRelease + notKept, []string{"parentOf", "controls"}},
	{"Code", ofRelease + notKept, []string{"implements", "builtFrom", "builtInto"}},
	{"Normative", ofRelease + notKept, []string{"addressedBy"}},
	{"Component", ofRelease, []string{"assignedFrom", "parentOf", "childOf"}},
}

// DeleteRelease removes one release of an rproject - see Import.
//
//	In one transaction, and every link of an object cut before it is
//	deleted: deleted with its links, a baseline would take its project
//	along, and the project the other baselines. A link to an object deleted
//	goes with it, so what stays loses only its links to the release.
//
// @implements SR_54@1.1.1
func (s *Storage) DeleteRelease(organization, rproject, release string) (int, error) {

	var held []heldRelease
	if err := s.client.Query(s.ctx, findRelease, &held, organization, rproject, release); err != nil {
		return 0, fmt.Errorf("release %s: %w", release, err)
	}
	if len(held) != 1 {
		return 0, nil
	}
	var subsystems []string
	if err := s.client.Query(s.ctx, findSubsystems, &subsystems, organization, rproject); err != nil {
		return 0, fmt.Errorf("the subsystems of %s: %w", rproject, err)
	}
	projects := append([]string{rproject}, subsystems...)

	baselines := []geltypes.UUID{held[0].ID}
	artifacts := []string{rproject + "|" + release}
	kept := []string{}
	for _, library := range held[0].Libraries {
		if library.Releases > 1 {
			kept = append(kept, library.Project+"|"+library.Name)
			continue
		}
		baselines = append(baselines, library.ID)
		artifacts = append(artifacts, library.Project+"|"+library.Name)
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

		for _, each := range unlinked {
			args := []any{organization, release, projects}
			if strings.HasSuffix(each.filter, notKept) {
				args = append(args, kept)
			}
			if err := cut(each.typ, each.filter, each.links, args...); err != nil {
				return fmt.Errorf("the links of the %s: %w", each.typ, err)
			}
			if err := count(each.typ+" filter "+each.filter, args...); err != nil {
				return fmt.Errorf("the %s: %w", each.typ, err)
			}
		}
		if err := count(`Artifact filter .organization = <str>$0 and
			(.project ++ '|' ++ .baseline) in array_unpack(<array<str>>$1)`, organization, artifacts); err != nil {
			return fmt.Errorf("the artifacts: %w", err)
		}
		inBaselines := ".id in array_unpack(<array<uuid>>$0)"
		if err := cut("Baseline", inBaselines, []string{"parentOf", "childOf", "assignedTo", "consistOf"},
			baselines); err != nil {
			return fmt.Errorf("the links of the baselines: %w", err)
		}
		if err := count("Baseline filter "+inBaselines, baselines); err != nil {
			return fmt.Errorf("the baselines: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("removing release %s: %w", release, err)
	}
	return removed, nil
}
