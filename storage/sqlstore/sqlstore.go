// Package sqlstore holds the trace model in a relational database through
// gorm - sqlite, MySQL or PostgreSQL, whichever dialector it is opened with -
// beside gel and the tree in memory.
//
//	Since 2026-11-26 the third of the stores a reporter answers from, the
//	user's call: mem, gel and a database. It began as a trial against the
//	eleven minutes small took to write to gel (2026-10-13);
//	sqlite wrote it in 12.6 s.
//
//	The model is not touched. Every Edgedb type is a table and every link
//	field a table of its own, both read off the structs: a column is a field
//	with a gel tag, a link is a slice of an Edgedb type. So a field added to
//	the model is a column here without a second list.
//
//	A link row carries its position. The generator appends children in an
//	order no column holds, and a
//	branch of gel cannot give it back, so Branch sorts by what identifies a
//	row. Here the ids are given in the order the objects were written and the
//	children come back in the order they hung, which is the order the tree in
//	memory has.
package sqlstore

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/geldata/gel-go/geltypes"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/treporting/trace/storage"
)

// Store is one database the trace is written into.
//
// @implements SR_19@1.1.1
type Store struct {
	db *gorm.DB

	//	the columns each table of the file has, by table and column name
	//
	//	A file written before a column was added to the model has the table
	//	without it, and the reporter mounts the file read-only, so no ALTER
	//	can add it: readTable leaves such a column out and the field empty,
	//	which is what gel's default gives a branch that took the migration.
	//	First the projects' priorities and safeties, 2026-12-10.
	held map[string]map[string]bool
}

// Open connects through a gorm dialector - sqlite.Open(path),
// mysql.Open(dsn) or postgres.Open(dsn) - and creates the tables.
//
//	No default transaction: Write runs in one of its own, and a transaction
//	per batch around that would be one more round trip per batch. logged
//	prints every statement with its time, which is how a slow read is taken
//	apart.
func Open(dialector gorm.Dialector, logged bool) (*Store, error) {

	level := logger.Silent
	if logged {
		level = logger.Info
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger:                 logger.Default.LogMode(level),
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, err
	}
	store := &Store{db: db}
	if err := store.createTables(); err != nil {
		return store, err
	}
	return store, store.readColumns()
}

// readColumns notes the columns each table of the file has - see Store.held.
func (s *Store) readColumns() error {

	s.held = map[string]map[string]bool{}
	for _, t := range tables {
		types, err := s.db.Migrator().ColumnTypes(t.name)
		if err != nil {
			return fmt.Errorf("columns of %s: %w", t.name, err)
		}
		s.held[t.name] = map[string]bool{}
		for _, of := range types {
			s.held[t.name][of.Name()] = true
		}
	}
	return nil
}

// Close lets go of the connection.
func (s *Store) Close() error {

	db, err := s.db.DB()
	if err != nil {
		return err
	}
	return db.Close()
}

// table is one Edgedb type.
type table struct {
	name    string
	typ     reflect.Type
	columns []column
	links   []*link

	//	the field the uuid goes into, see uuidOf; -1 where there is none
	idField int

	//	the place in tables, which the uuid carries
	index int
}

// column is one field of a model struct that a table holds.
type column struct {
	name  string
	field int
	kind  reflect.Kind
}

// link is one link field: a table of (source, position, target).
type link struct {
	name   string
	source *table
	field  int
	target *table

	//	the properties of the link: the fields of the target whose gel tag
	//	starts with @, e.g. @result of resultOf; a column each in the link table
	properties []column
}

// the tables, in the order they are written
var (
	tableRequirement = newTable("requirement", storage.EdgedbRequirement{})
	tableTest        = newTable("test", storage.EdgedbTest{})
	tableTestresult  = newTable("testresult", storage.EdgedbTestresult{})
	tableHazard      = newTable("hazard", storage.EdgedbHazard{})
	tableCode        = newTable("code", storage.EdgedbCode{})
	tableNormative   = newTable("normative", storage.EdgedbNormative{})
	tableComponent   = newTable("component", storage.EdgedbComponent{})
	tableArtifact    = newTable("artifact", storage.EdgedbArtifact{})
	tableBaseline    = newTable("baseline", storage.EdgedbBaseline{})
	tableSystem      = newTable("system", storage.EdgedbSystem{})
	tableProject     = newTable("project", storage.EdgedbProject{})

	//	the head of an rproject, one row per column - no links
	tableHeader = newTable("header", storage.EdgedbHeader{})

	//	the reviews, after the head so the places of the tables before stay
	//	what they were, and with them the uuids
	tableReviewCriteria = newTable("review_criteria", storage.EdgedbReviewCriteria{})
	tableReviewResult   = newTable("review_result", storage.EdgedbReviewResult{})

	tables = []*table{tableRequirement, tableTest, tableTestresult, tableHazard, tableCode,
		tableNormative, tableComponent, tableArtifact, tableBaseline, tableSystem, tableProject,
		tableHeader, tableReviewCriteria, tableReviewResult}

	tableOf = map[reflect.Type]*table{}
)

func init() {

	for i, t := range tables {
		t.index = i
		tableOf[t.typ] = t
	}
	for _, t := range tables {
		for i := 0; i < t.typ.NumField(); i++ {
			field := t.typ.Field(i)
			if field.Type.Kind() != reflect.Slice || field.Type.Elem().Kind() != reflect.Pointer {
				continue
			}
			target, there := tableOf[field.Type.Elem().Elem()]
			if !there {
				continue
			}
			t.links = append(t.links, &link{name: t.name + "_" + snake(field.Tag.Get("gel")),
				source: t, field: i, target: target, properties: propertiesOf(target.typ)})
		}
	}
}

func newTable(name string, of any) *table {

	typ := reflect.TypeOf(of)
	t := &table{name: name, typ: typ, columns: columnsOf(typ), idField: -1}
	if field, there := typ.FieldByName("ID"); there && field.Type == reflect.TypeOf(geltypes.UUID{}) {
		t.idField = field.Index[0]
	}
	return t
}

// snake is a gel link name as a table name: parentOf is parent_of.
func snake(name string) string {

	var b strings.Builder
	for _, r := range name {
		if unicode.IsUpper(r) {
			b.WriteByte('_')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// columnsOf are the fields a table of this struct holds: every field with a
// gel tag that is a string, an integer or a bool, and not the id nor a
// property of a link.
//
//	The id is gel's own uuid, which another store does not have; a row here
//	gets an integer instead, see Write. The links are slices and become link
//	tables, and the properties of a link columns of those, see propertiesOf.
func columnsOf(of reflect.Type) []column {

	var columns []column
	for i := 0; i < of.NumField(); i++ {
		field := of.Field(i)
		name := field.Tag.Get("gel")
		if name == "" || name == "id" || strings.HasPrefix(name, "@") {
			continue
		}
		switch field.Type.Kind() {
		case reflect.String, reflect.Int64, reflect.Bool:
			columns = append(columns, column{name: name, field: i, kind: field.Type.Kind()})
		}
	}
	return columns
}

// propertiesOf are the properties a link to this struct carries: every string
// field whose gel tag starts with @, under its name without the @.
func propertiesOf(of reflect.Type) []column {

	var properties []column
	for i := 0; i < of.NumField(); i++ {
		field := of.Field(i)
		name, isProperty := strings.CutPrefix(field.Tag.Get("gel"), "@")
		if isProperty && field.Type.Kind() == reflect.String {
			properties = append(properties, column{name: name, field: i, kind: reflect.String})
		}
	}
	return properties
}

// scopeColumns are the columns every read filters on, so they are indexed and
// so they are a varchar: MySQL indexes no TEXT without a length.
var scopeColumns = []string{"organization", "project", "release", "library", "level"}

func isScopeColumn(name string) bool {
	for _, scope := range scopeColumns {
		if scope == name {
			return true
		}
	}
	return false
}

func (t *table) has(name string) bool {
	for _, c := range t.columns {
		if c.name == name {
			return true
		}
	}
	return false
}

func (s *Store) createTables() error {

	for _, t := range tables {
		statement := "CREATE TABLE IF NOT EXISTS " + t.name + " (id BIGINT PRIMARY KEY"
		for _, c := range t.columns {
			statement += ", " + s.quote(c.name) + " " + sqlType(c)
		}
		statement += ")"
		if err := s.db.Exec(statement).Error; err != nil {
			return fmt.Errorf("creating %s: %w", t.name, err)
		}

		var indexed []string
		for _, name := range scopeColumns {
			if t.has(name) {
				indexed = append(indexed, s.quote(name))
			}
		}
		if len(indexed) > 0 {
			if err := s.db.Exec("CREATE INDEX IF NOT EXISTS " + t.name + "_scope ON " + t.name +
				" (" + strings.Join(indexed, ", ") + ")").Error; err != nil {
				return fmt.Errorf("indexing %s: %w", t.name, err)
			}
		}

		for _, l := range t.links {
			create := "CREATE TABLE IF NOT EXISTS " + l.name +
				" (source BIGINT NOT NULL, position INTEGER NOT NULL, target BIGINT NOT NULL"
			for _, p := range l.properties {
				create += ", " + s.quote(p.name) + " VARCHAR(255) NOT NULL DEFAULT ''"
			}
			if err := s.db.Exec(create + ")").Error; err != nil {
				return fmt.Errorf("creating %s: %w", l.name, err)
			}
			//	source, position and target, so a read answers from the index
			//	alone, in the order the children hung
			if err := s.db.Exec("CREATE INDEX IF NOT EXISTS " + l.name + "_source ON " + l.name +
				" (source, position, target)").Error; err != nil {
				return fmt.Errorf("indexing %s: %w", l.name, err)
			}
		}
	}
	return nil
}

// quote is a column name as this dialect quotes one: release is a reserved
// word in MySQL.
func (s *Store) quote(name string) string {

	var b strings.Builder
	s.db.QuoteTo(&b, name)
	return b.String()
}

func sqlType(c column) string {

	switch {
	case c.kind == reflect.Int64:
		return "BIGINT"
	case c.kind == reflect.Bool:
		return "BOOLEAN"
	case isScopeColumn(c.name):
		return "VARCHAR(255)"
	}
	return "TEXT"
}

// Written is how many rows one Write put into each table.
type Written map[string]int

// Write puts a model into the store: every object it reaches, once, and
// every link where it hangs.
//
//	The objects of the model's lists first and in their order, then those
//	only a link reaches, and the heads of the hierarchy. The ids are that
//	order, so a read by id gives back the order the lists had.
//
//	Into an empty store only. The ids start at one, so a second write would
//	collide with the first - or, where the first wrote fewer rows of a
//	table, hang its links on the other write's objects.
func (s *Store) Write(data storage.SyntheticDataModel) (Written, error) {

	for _, t := range tables {
		var n int64
		if err := s.db.Table(t.name).Limit(1).Count(&n).Error; err != nil {
			return nil, fmt.Errorf("reading %s: %w", t.name, err)
		}
		if n > 0 {
			return nil, fmt.Errorf("the store holds %s rows already: write into an empty one", t.name)
		}
	}

	ids := map[*table]map[uintptr]int64{}
	objects := map[*table][]reflect.Value{}
	for _, t := range tables {
		ids[t] = map[uintptr]int64{}
	}
	var queue []reflect.Value
	add := func(v reflect.Value) {
		if v.IsNil() {
			return
		}
		t := tableOf[v.Type().Elem()]
		if _, seen := ids[t][v.Pointer()]; seen {
			return
		}
		ids[t][v.Pointer()] = int64(len(objects[t]) + 1)
		objects[t] = append(objects[t], v)
		queue = append(queue, v)
	}
	addAll := func(list any) {
		v := reflect.ValueOf(list)
		for i := 0; i < v.Len(); i++ {
			add(v.Index(i))
		}
	}
	addAll(data.Requirements)
	addAll(data.Testcases)
	addAll(data.Testresults)
	addAll(data.Hazards)
	addAll(data.Codes)
	addAll(data.Normatives)
	addAll(data.Components)
	addAll(data.Artifacts)
	addAll(data.Baselines)
	addAll(data.Systems)
	addAll(data.Projects)
	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			for _, release := range rproject.Releases {
				addAll(release.Requirements)
				addAll(release.Hazards)
				addAll(release.Normatives)
			}
		}
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, l := range tableOf[v.Type().Elem()].links {
			addAll(v.Elem().Field(l.field).Interface())
		}
	}

	rows := map[string][]map[string]any{}
	for _, t := range tables {
		for i, v := range objects[t] {
			rows[t.name] = append(rows[t.name], rowOf(v.Elem(), t.columns, int64(i+1)))
			for _, l := range t.links {
				targets := v.Elem().Field(l.field)
				position := 0
				for j := 0; j < targets.Len(); j++ {
					target := targets.Index(j)
					if target.IsNil() || throughProcedure(v, target) {
						continue
					}
					row := map[string]any{"source": int64(i + 1),
						"position": position, "target": ids[l.target][target.Pointer()]}
					for _, p := range l.properties {
						row[p.name] = target.Elem().Field(p.field).String()
					}
					rows[l.name] = append(rows[l.name], row)
					position++
				}
			}
		}
	}

	//	the heads, as gel holds them: one row per column, at its place
	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			if len(rproject.Header) == 0 {
				continue
			}
			columns, err := storage.ColumnsOfHeader(rproject.Header)
			if err != nil {
				return nil, err
			}
			for at := range columns {
				columns[at].Organization = organization.Name
				columns[at].Project = rproject.Name
				columns[at].At = int64(at)
				rows[tableHeader.name] = append(rows[tableHeader.name],
					rowOf(reflect.ValueOf(columns[at]), tableHeader.columns, int64(len(rows[tableHeader.name])+1)))
			}
		}
	}

	written := Written{}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		for _, t := range tables {
			names := []string{t.name}
			for _, l := range t.links {
				names = append(names, l.name)
			}
			for _, name := range names {
				if len(rows[name]) == 0 {
					continue
				}
				//	as many rows per statement as the parameters allow:
				//	sqlite takes 32,766 of them, and the others more
				batch := 32000 / len(rows[name][0])
				if err := tx.Table(name).CreateInBatches(rows[name], batch).Error; err != nil {
					return fmt.Errorf("writing %s: %w", name, err)
				}
				written[name] = len(rows[name])
			}
		}
		return nil
	})
	return written, err
}

// throughProcedure says whether a link is a case's result by way of its
// procedure: the read makes it, so it is not written - see
// storage.ThroughProcedure.
func throughProcedure(source, target reflect.Value) bool {
	test, isTest := source.Interface().(*storage.EdgedbTest)
	result, isResult := target.Interface().(*storage.EdgedbTestresult)
	return isTest && isResult && storage.ThroughProcedure(test, result)
}

// rowOf is one object as a row: its columns, and the id this store gave it.
func rowOf(object reflect.Value, columns []column, id int64) map[string]any {

	row := make(map[string]any, len(columns)+1)
	row["id"] = id
	for _, c := range columns {
		row[c.name] = object.Field(c.field).Interface()
	}
	return row
}

// uuidOf is the id an object read from this store carries: its table and its
// row, so two objects never share one.
//
//	The model keys maps on ID - the roots of hierarchyOf, the children of a
//	tree - and gel fills it. Left at zero every object would be the same one.
func uuidOf(t *table, id int64) geltypes.UUID {

	var uuid geltypes.UUID
	uuid[0] = byte(t.index + 1) //nolint:gosec // a table index, far below 255
	for i := 0; i < 8; i++ {
		uuid[15-i] = byte(id >> (8 * i)) //nolint:gosec // one byte of the id, cut on purpose
	}
	return uuid
}
