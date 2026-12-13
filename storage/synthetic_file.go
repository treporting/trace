package storage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// The file a generated set is written to and read back from.
//
//	What a deployment without gel answers from - a sqlite was the idea, and
//	while the models are not one yet, a file of the generated data is what
//	gives such a deployment something to answer and its tests something to
//	cover. The user's reason, 2026-10-23.
//
//	The json of the tree could not carry it, and did not: it wrote a shared
//	SYS.2 and a testcase under three requirements as copies, it left out
//	every field marked json:"-" - the flat lists the routes read, the
//	artifacts, the systems, a testcase's TestFor, a measure's Controls, a
//	clause's Requirements, IsRoot - and Read filled a copy of the model and
//	threw it away. A tree read back from it answered almost nothing.
//
//	So the file holds every object once, in a table of its type, and a link
//	is the place of its target in that table. Every exported field travels,
//	whatever its json tag says; a pointer to an Edgedb type is a link, and
//	everything else is written as it is. The tables and the links are found
//	by walking the model, so a type or a field added later travels without
//	this file being touched. The unexported fields are the generator's
//	bookkeeping - its indexes and counters - which no reader asks for.
const syntheticFileFormat = "trace/synthetic-data/2"

// isLinked says whether a type is a pointer to an object the model shares -
// an Edgedb struct - and answers the struct.
func isLinked(t reflect.Type) (reflect.Type, bool) {
	if t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct &&
		strings.HasPrefix(t.Elem().Name(), "Edgedb") {
		return t.Elem(), true
	}
	return nil, false
}

// syntheticFile is the file as it is read: the tables and the model.
type syntheticFile struct {
	Format  string                       `json:"format"`
	Objects map[string][]json.RawMessage `json:"objects"`
	Model   json.RawMessage              `json:"model"`
}

// fileEncoder numbers the objects of a model and writes it.
type fileEncoder struct {
	tables map[string][]reflect.Value
	places map[uintptr]int
	queue  []reflect.Value
}

// Write writes the model to a file, every object once. No name is no file,
// and no error - the way it always was.
func (sdm SyntheticDataModel) Write(fileName string) error {

	if fileName == "" {
		return nil
	}

	encoder := &fileEncoder{tables: map[string][]reflect.Value{}, places: map[uintptr]int{}}

	//	the objects, found by walking - a queue and not recursion, because
	//	the links run across the whole graph and a walk down them would be as
	//	deep as the graph is large
	root := reflect.ValueOf(&sdm).Elem()
	encoder.find(root)
	for len(encoder.queue) > 0 {
		object := encoder.queue[0]
		encoder.queue = encoder.queue[1:]
		encoder.find(object.Elem())
	}

	//	the operator's path, from -fd - cleaned, not confined
	file, err := os.Create(filepath.Clean(fileName))
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	w := &sticky{bufio.NewWriterSize(file, 1<<20)}

	w.str(`{"format":` + strconv.Quote(syntheticFileFormat) + `,"objects":{`)
	names := make([]string, 0, len(encoder.tables))
	for name := range encoder.tables {
		names = append(names, name)
	}
	sort.Strings(names)
	for i, name := range names {
		if i > 0 {
			w.char(',')
		}
		w.str(strconv.Quote(name) + ":[")
		for j, object := range encoder.tables[name] {
			if j > 0 {
				w.char(',')
			}
			if err := encoder.write(w, object.Elem()); err != nil {
				return fmt.Errorf("%s %d: %w", name, j, err)
			}
		}
		w.char(']')
	}
	w.str(`},"model":`)
	if err := encoder.write(w, root); err != nil {
		return fmt.Errorf("model: %w", err)
	}
	w.str("}\n")

	if err := w.w.Flush(); err != nil {
		return err
	}
	return file.Close()
}

// sticky writes to a buffered writer and lets it keep the first error: a
// bufio.Writer stops writing once one failed and answers it at Flush, which
// Write asks and returns. So a write on the way need not be asked one by one.
type sticky struct{ w *bufio.Writer }

func (s *sticky) str(text string) { _, _ = s.w.WriteString(text) }
func (s *sticky) char(c byte)     { _ = s.w.WriteByte(c) }
func (s *sticky) bytes(b []byte)  { _, _ = s.w.Write(b) }

// find numbers the objects a value reaches, queueing each new one.
func (e *fileEncoder) find(v reflect.Value) {

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		if t, linked := isLinked(v.Type()); linked {
			if _, seen := e.places[v.Pointer()]; seen {
				return
			}
			e.places[v.Pointer()] = len(e.tables[t.Name()])
			e.tables[t.Name()] = append(e.tables[t.Name()], v)
			e.queue = append(e.queue, v)
			return
		}
		e.find(v.Elem())
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				e.find(v.Field(i))
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			e.find(v.Index(i))
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			e.find(v.MapIndex(key))
		}
	}
}

// write writes one value, a link as the place of its target.
func (e *fileEncoder) write(w *sticky, v reflect.Value) error {

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			w.str("null")
			return nil
		}
		if _, linked := isLinked(v.Type()); linked {
			w.str(strconv.Itoa(e.places[v.Pointer()]))
			return nil
		}
		return e.write(w, v.Elem())
	case reflect.Struct:
		w.char('{')
		first := true
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			//	a zero value is left out: reading leaves it zero
			if !field.IsExported() || v.Field(i).IsZero() {
				continue
			}
			if !first {
				w.char(',')
			}
			first = false
			w.str(strconv.Quote(field.Name) + ":")
			if err := e.write(w, v.Field(i)); err != nil {
				return fmt.Errorf("%s: %w", field.Name, err)
			}
		}
		w.char('}')
	case reflect.Slice, reflect.Array:
		w.char('[')
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				w.char(',')
			}
			if err := e.write(w, v.Index(i)); err != nil {
				return err
			}
		}
		w.char(']')
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return fmt.Errorf("a map keyed on %s cannot be written", v.Type().Key())
		}
		keys := make([]string, 0, v.Len())
		for _, key := range v.MapKeys() {
			keys = append(keys, key.String())
		}
		sort.Strings(keys)
		w.char('{')
		for i, key := range keys {
			if i > 0 {
				w.char(',')
			}
			w.str(strconv.Quote(key) + ":")
			if err := e.write(w, v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key()))); err != nil {
				return err
			}
		}
		w.char('}')
	case reflect.Interface, reflect.Func, reflect.Chan:
		return fmt.Errorf("a %s cannot be written", v.Kind())
	default:
		raw, err := json.Marshal(v.Interface())
		if err != nil {
			return err
		}
		w.bytes(raw)
	}
	return nil
}

// Read reads a model written by Write, every object once and every link
// where it was.
//
// @implements SR_43@1.1.1
func (sdm *SyntheticDataModel) Read(fileName string) error {

	raw, err := os.ReadFile(filepath.Clean(fileName))
	if err != nil {
		return err
	}
	var content syntheticFile
	if err := json.Unmarshal(raw, &content); err != nil {
		return fmt.Errorf("%s: %w", fileName, err)
	}
	if content.Format != syntheticFileFormat {
		return fmt.Errorf("%s is %q, want %q - a file of another format, or the tree's json written before 2026-10-23",
			fileName, content.Format, syntheticFileFormat)
	}

	//	the objects first, empty, so every link has a target to point at
	types := linkedTypes()
	d := &fileDecoder{tables: map[string][]reflect.Value{}}
	for name, objects := range content.Objects {
		t, known := types[name]
		if !known {
			return fmt.Errorf("%s holds objects of %s, which the model does not know", fileName, name)
		}
		table := make([]reflect.Value, len(objects))
		for i := range objects {
			table[i] = reflect.New(t)
		}
		d.tables[name] = table
	}
	for name, objects := range content.Objects {
		for i, object := range objects {
			if err := d.read(object, d.tables[name][i].Elem()); err != nil {
				return fmt.Errorf("%s %d: %w", name, i, err)
			}
		}
	}

	var model SyntheticDataModel
	if err := d.read(content.Model, reflect.ValueOf(&model).Elem()); err != nil {
		return fmt.Errorf("model: %w", err)
	}
	*sdm = model

	//	the filter values of the baselines, worked out again from what was read
	//
	//	A file written before 2026-11-26 carries none, and this is the data
	//	they are made of - the same pass the generator ends with.
	SummarizeBaselines(sdm)
	return nil
}

// linkedTypes is every Edgedb type the model can reach, by name.
func linkedTypes() map[string]reflect.Type {

	types := map[string]reflect.Type{}
	seen := map[reflect.Type]bool{}
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		if seen[t] {
			return
		}
		seen[t] = true
		if object, linked := isLinked(t); linked {
			types[object.Name()] = object
			walk(object)
			return
		}
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array:
			walk(t.Elem())
		case reflect.Map:
			walk(t.Elem())
		case reflect.Struct:
			for i := 0; i < t.NumField(); i++ {
				if t.Field(i).IsExported() {
					walk(t.Field(i).Type)
				}
			}
		}
	}
	walk(reflect.TypeOf(SyntheticDataModel{}))
	return types
}

// fileDecoder reads values into the model, a link out of the tables.
type fileDecoder struct {
	tables map[string][]reflect.Value
}

// read reads one value into a settable place.
func (d *fileDecoder) read(raw json.RawMessage, v reflect.Value) error {

	if string(raw) == "null" {
		v.Set(reflect.Zero(v.Type()))
		return nil
	}

	switch v.Kind() {
	case reflect.Pointer:
		if t, linked := isLinked(v.Type()); linked {
			var place int
			if err := json.Unmarshal(raw, &place); err != nil {
				return err
			}
			table := d.tables[t.Name()]
			if place < 0 || place >= len(table) {
				return fmt.Errorf("a link to %s %d, which the file does not hold", t.Name(), place)
			}
			v.Set(table[place])
			return nil
		}
		target := reflect.New(v.Type().Elem())
		if err := d.read(raw, target.Elem()); err != nil {
			return err
		}
		v.Set(target)
	case reflect.Struct:
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return err
		}
		for name, value := range fields {
			field, known := v.Type().FieldByName(name)
			if !known || !field.IsExported() {
				return fmt.Errorf("%s has no field %s", v.Type().Name(), name)
			}
			if err := d.read(value, v.FieldByIndex(field.Index)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	case reflect.Slice:
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return err
		}
		slice := reflect.MakeSlice(v.Type(), len(items), len(items))
		for i, item := range items {
			if err := d.read(item, slice.Index(i)); err != nil {
				return err
			}
		}
		v.Set(slice)
	case reflect.Array:
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return err
		}
		for i := 0; i < len(items) && i < v.Len(); i++ {
			if err := d.read(items[i], v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		var entries map[string]json.RawMessage
		if err := json.Unmarshal(raw, &entries); err != nil {
			return err
		}
		m := reflect.MakeMapWithSize(v.Type(), len(entries))
		for key, value := range entries {
			item := reflect.New(v.Type().Elem()).Elem()
			if err := d.read(value, item); err != nil {
				return err
			}
			m.SetMapIndex(reflect.ValueOf(key).Convert(v.Type().Key()), item)
		}
		v.Set(m)
	default:
		return json.Unmarshal(raw, v.Addr().Interface())
	}
	return nil
}
