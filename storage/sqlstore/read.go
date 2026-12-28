package sqlstore

import (
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"

	"github.com/treporting/trace/storage"
)

// narrow is which rows of one table a read takes: a where on a query of it.
// nil takes every row.
type narrow func(query *gorm.DB) *gorm.DB

// loaded is the objects one read took, by table, in id order.
type loaded struct {
	ids     map[*table][]int64
	objects map[*table]map[int64]reflect.Value
}

// list is the objects of one table as the model's list of them - nil where
// there are none, as a list nothing was appended to is.
func list[T any](l *loaded, t *table) []*T {

	if len(l.ids[t]) == 0 {
		return nil
	}
	out := make([]*T, 0, len(l.ids[t]))
	for _, id := range l.ids[t] {
		out = append(out, l.objects[t][id].Interface().(*T))
	}
	return out
}

// load reads the rows of some tables and hangs every link between two of
// them, children in the order they hung.
//
//	A link to a row the read did not take hangs on nothing, as in a branch:
//	the link table is read for the sources taken, and a target that was not
//	taken is passed over.
func (s *Store) load(taken map[*table]narrow) (*loaded, error) {

	l := &loaded{ids: map[*table][]int64{}, objects: map[*table]map[int64]reflect.Value{}}
	for _, t := range tables {
		if _, there := taken[t]; !there {
			continue
		}
		if err := s.readTable(l, t, taken[t]); err != nil {
			return nil, err
		}
	}
	for _, t := range tables {
		if _, there := taken[t]; !there {
			continue
		}
		for _, k := range t.links {
			if _, there := taken[k.target]; !there {
				continue
			}
			if err := s.readLink(l, k, taken[t]); err != nil {
				return nil, err
			}
		}
	}
	return l, nil
}

// ids is the query of the ids a narrow takes, for a subquery.
func (s *Store) idsOf(t *table, n narrow) *gorm.DB {

	query := s.db.Table(t.name).Select("id")
	if n != nil {
		query = n(query)
	}
	return query
}

// targetsOf narrows a table to the targets one link reaches from the sources
// a narrow takes.
func (s *Store) targetsOf(k *link, sources narrow) narrow {

	return func(query *gorm.DB) *gorm.DB {
		return query.Where("id IN (?)", s.db.Table(k.name).Select("target").
			Where("source IN (?)", s.idsOf(k.source, sources)))
	}
}

// readTable reads the rows of one table a narrow takes, scanned straight into
// the fields of the struct.
func (s *Store) readTable(l *loaded, t *table, n narrow) error {

	//	the columns the file has - see Store.held
	var present []column
	for _, c := range t.columns {
		if s.held == nil || s.held[t.name][c.name] {
			present = append(present, c)
		}
	}
	names := []string{"id"}
	for _, c := range present {
		names = append(names, s.quote(c.name))
	}
	query := s.db.Table(t.name).Select(strings.Join(names, ", "))
	if n != nil {
		query = n(query)
	}
	rows, err := query.Order("id").Rows()
	if err != nil {
		return fmt.Errorf("reading %s: %w", t.name, err)
	}
	defer func() { _ = rows.Close() }()

	l.objects[t] = map[int64]reflect.Value{}
	for rows.Next() {
		var id int64
		object := reflect.New(t.typ)
		value := object.Elem()
		into := make([]any, 0, len(present)+1)
		into = append(into, &id)
		for _, c := range present {
			into = append(into, value.Field(c.field).Addr().Interface())
		}
		if err := rows.Scan(into...); err != nil {
			return fmt.Errorf("reading %s: %w", t.name, err)
		}
		if t.idField >= 0 {
			value.Field(t.idField).Set(reflect.ValueOf(uuidOf(t, id)))
		}
		l.ids[t] = append(l.ids[t], id)
		l.objects[t][id] = object
	}
	return rows.Err()
}

// readLink hangs one link for the sources a narrow takes.
//
//	Scanned by hand and not with Find, which spent 0.3 s of reflection on
//	182,588 pairs of numbers. Narrowed on the source alone: narrowed on the
//	target as well, sqlite looked up every pair of the two lists - 36 s for
//	requirement_parent_of of LAB1 in R150, 2026-11-26.
func (s *Store) readLink(l *loaded, k *link, sources narrow) error {

	query := s.db.Table(k.name).Select("source, target")
	if sources != nil {
		query = query.Where("source IN (?)", s.idsOf(k.source, sources))
	}
	rows, err := query.Order("source, position").Rows()
	if err != nil {
		return fmt.Errorf("reading %s: %w", k.name, err)
	}
	defer func() { _ = rows.Close() }()

	from, to := l.objects[k.source], l.objects[k.target]
	for rows.Next() {
		var source, target int64
		if err := rows.Scan(&source, &target); err != nil {
			return fmt.Errorf("reading %s: %w", k.name, err)
		}
		object, there := from[source]
		if !there {
			continue
		}
		child, there := to[target]
		if !there {
			continue
		}
		field := object.Elem().Field(k.field)
		field.Set(reflect.Append(field, child))
	}
	return rows.Err()
}

// scoped narrows a table to a scope, as ReadScope.where does in EdgeQL.
func (s *Store) scoped(scope storage.ReadScope, of storage.ReadTypes) narrow {

	return func(query *gorm.DB) *gorm.DB {
		if scope.Organization != "" && scope.Organization != "*" {
			query = query.Where("organization = ?", scope.Organization)
		}
		if len(scope.Projects) > 0 {
			query = query.Where("project IN ?", scope.Projects)
		}
		if scope.Release != "" && scope.Release != "*" {
			query = query.Where(s.quote("release")+" = ?", scope.Release)
		}
		if !(storage.FilterTrace{Library: scope.Library, Libraries: scope.Libraries}).NarrowsLibrary() {
			return query
		}
		mine, values := "library = ?", []any{scope.Library}
		if scope.Library == "*" {
			var each []string
			values = nil
			for _, library := range storage.LProjectsByLibrary(scope.Libraries) {
				each = append(each, "(library = ? AND project IN ?)")
				values = append(values, library.Name, library.LProjects)
			}
			mine = "(" + strings.Join(each, " OR ") + ")"
		}
		perLibrary := storage.PerLibraryLevels(of)
		if len(perLibrary) == 0 {
			return query.Where("("+mine+" OR library = '')", values...)
		}
		return query.Where("("+mine+" OR (library = '' AND "+s.quote("level")+" NOT IN ?))",
			append(values, perLibrary)...)
	}
}

// and is two narrows at once.
func and(first, second narrow) narrow {

	return func(query *gorm.DB) *gorm.DB {
		if first != nil {
			query = first(query)
		}
		return second(query)
	}
}

// ReadScoped is the requirements of one scope with their tests, results and
// code hung on them, as Storage.ReadScoped answers it from gel.
func (s *Store) ReadScoped(scope storage.ReadScope) (storage.SyntheticDataModel, error) {

	return s.ReadScopedOf(scope, storage.TypeRequirement|storage.TypeTestcase|storage.TypeTestresult|storage.TypeCode)
}

// ReadScopedOf is ReadScoped of the types this set names: a type not named is
// not read, and neither is a link one of whose ends is not.
func (s *Store) ReadScopedOf(scope storage.ReadScope, types storage.ReadTypes) (data storage.SyntheticDataModel, err error) {

	taken := map[*table]narrow{}
	for _, each := range []struct {
		of storage.ReadTypes
		t  *table
	}{
		{storage.TypeRequirement, tableRequirement},
		{storage.TypeTestcase, tableTest},
		{storage.TypeTestresult, tableTestresult},
		{storage.TypeHazard, tableHazard},
		{storage.TypeNormative, tableNormative},
		{storage.TypeCode, tableCode},
	} {
		if types&each.of != 0 {
			taken[each.t] = s.scoped(scope, each.of)
		}
	}
	l, err := s.load(taken)
	if err != nil {
		return data, err
	}
	data.Requirements = list[storage.EdgedbRequirement](l, tableRequirement)
	data.Testcases = list[storage.EdgedbTest](l, tableTest)
	data.Testresults = list[storage.EdgedbTestresult](l, tableTestresult)
	data.Hazards = list[storage.EdgedbHazard](l, tableHazard)
	data.Normatives = list[storage.EdgedbNormative](l, tableNormative)
	data.Codes = list[storage.EdgedbCode](l, tableCode)
	storage.ThroughProcedures(data.Requirements, data.Testcases)
	storage.ThroughSourceCode(data.Codes)
	return data, nil
}
