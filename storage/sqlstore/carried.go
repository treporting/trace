package sqlstore

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/treporting/trace/storage"
)

// Carried is what the objects Tree holds carry, read without the tree, as
// Branch.Carried.
//
// @implements SR_45@1.2.1
func (s Source) Carried(scope storage.FilterTrace, levels []string, of storage.ReadTypes) ([]storage.Carried, error) {

	read, err := s.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release
	read.Library = scope.Library
	read.Libraries = scope.Libraries

	carried, err := s.Store.ReadCarried(read, levels, of)
	if err != nil {
		return nil, s.fail(err)
	}
	return carried, nil
}

// ReadCarried is the function, feature and priority of the objects of some
// levels in one scope, each combination once - the ids of the links in
// subqueries, and no link table read into the process.
//
//	The objects Tree hands over, by the narrows ReadScopedOf takes and the
//	links load hangs - see Storage.ReadCarried for the same in EdgeQL:
//
//	    no level      the roots of the scope, by is_root, as Source.Roots
//	    requirement   the requirements of the scope at the level
//	    test          the tests of the scope a requirement of it is tested by,
//	                  and the tests of the scope those are implemented by -
//	                  ThroughProcedures
//	    code          the code of the scope a requirement of it is implemented
//	                  by, and the code of the scope built from code of the
//	                  scope that implements one - ThroughSourceCode
func (s *Store) ReadCarried(scope storage.ReadScope, levels []string, of storage.ReadTypes) ([]storage.Carried, error) {

	requirements := s.scoped(scope, storage.TypeRequirement)
	atLevel := func(query *gorm.DB) *gorm.DB { return query.Where(s.quote("level")+" IN ?", levels) }

	var set []narrow
	var t *table
	switch {
	case len(levels) == 0:
		t = tableRequirement
		set = []narrow{and(requirements, func(query *gorm.DB) *gorm.DB { return query.Where("is_root") })}
	case of&storage.TypeRequirement != 0:
		t = tableRequirement
		set = []narrow{and(requirements, atLevel)}
	case of&storage.TypeTestcase != 0:
		t = tableTest
		tests := s.scoped(scope, storage.TypeTestcase)
		cases := and(tests, s.targetsOf(linkNamed(tableRequirement, "tested_by"), requirements))
		procedures := and(tests, s.targetsOf(linkNamed(tableTest, "implemented_by"), cases))
		set = []narrow{and(cases, atLevel), and(procedures, atLevel)}
	case of&storage.TypeCode != 0:
		t = tableCode
		codes := s.scoped(scope, storage.TypeCode)
		direct := and(codes, s.targetsOf(linkNamed(tableRequirement, "implemented_by"), requirements))
		sources := and(codes, s.sourcesOf(linkNamed(tableCode, "implements"), requirements))
		objects := and(codes, s.sourcesOf(linkNamed(tableCode, "built_from"), sources))
		set = []narrow{and(direct, atLevel), and(objects, atLevel)}
	default:
		return nil, nil
	}

	columns := s.column(t, "mfunction") + ", " + s.column(t, "mfeature") + ", " + s.column(t, "mpriority")
	seen := map[storage.Carried]bool{}
	var carried []storage.Carried
	for _, n := range set {
		rows, err := n(s.db.Table(t.name).Select("DISTINCT " + columns)).Rows()
		if err != nil {
			return nil, fmt.Errorf("reading what the %s carry: %w", t.name, err)
		}
		for rows.Next() {
			var one storage.Carried
			if err := rows.Scan(&one.Function, &one.Feature, &one.Priority); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("reading what the %s carry: %w", t.name, err)
			}
			if !seen[one] {
				seen[one] = true
				carried = append(carried, one)
			}
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, fmt.Errorf("reading what the %s carry: %w", t.name, err)
		}
	}
	return carried, nil
}

// sourcesOf narrows a table to the sources of one link that reach the
// targets a narrow takes - targetsOf the other way round.
func (s *Store) sourcesOf(k *link, targets narrow) narrow {

	return func(query *gorm.DB) *gorm.DB {
		return query.Where("id IN (?)", s.db.Table(k.name).Select("source").
			Where("target IN (?)", s.idsOf(k.target, targets)))
	}
}

// column is one column of a table for a select: an empty string where the
// file lacks it, as readTable leaves the field it would fill.
func (s *Store) column(t *table, name string) string {

	if s.held != nil && !s.held[t.name][name] {
		return "''"
	}
	return "COALESCE(" + s.quote(name) + ", '')"
}
