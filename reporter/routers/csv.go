package routers

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// The csv of a route is its json, laid out as a sheet - since 2026-12-09.
// Each route wrote a csv of its own until then, field by field, and
// each had dropped some of what its json said: the levels of a system, the
// states of a component, the summary of a trace table, the organization of
// an artifact. Written from the json, a field cannot be in one and not in
// the other.
//
//	A list of names is one name per line. A list of objects is a sheet: a
//	column per field, in the order the json names them, headed by the json's
//	name for it. A tree - an object whose parentOf holds objects - is one row
//	per object, with childOf naming the object_key of the one above. A value
//	that is a list of names is one cell, a name per line; anything deeper is
//	its json.
//
//	The separator is ";", as it always was here.

// answerCsv answers v as the csv of its json.
//
// @implements SR_69@2.1.1
func answerCsv(c *fiber.Ctx, v any) error {
	text, err := csvOf(v)
	if err != nil {
		return c.Status(500).SendString("csv: " + err.Error())
	}
	return c.SendString(text)
}

// csvOf is the csv of the json of v.
func csvOf(v any) (string, error) {

	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	root, err := readOrdered(json.NewDecoder(bytes.NewReader(raw)))
	if err != nil {
		return "", err
	}

	switch value := root.(type) {
	case []any:
		if allScalar(value) {
			lines := make([]string, 0, len(value))
			for _, item := range value {
				lines = append(lines, cellOf(item))
			}
			return strings.Join(lines, "\n"), nil
		}
		var rows []*ordered
		for _, item := range value {
			row, ok := item.(*ordered)
			if !ok {
				return "", fmt.Errorf("a list of objects and other values")
			}
			rows = append(rows, row)
		}
		return sheetOf(rows)
	case *ordered:
		if _, isTree := value.get("parentOf"); isTree {
			return sheetOf(flattened(value, ""))
		}
		return sheetOf([]*ordered{value})
	case nil:
		return "", nil
	default:
		return cellOf(value), nil
	}
}

// tableCsv is the csv of a trace table as its json says it: id, mode and
// method, a column per entry of the header, and the summary as the last row.
//
//	The header names the columns and the rows are keyed on the columns' keys,
//	so columns - the head the table was written with - says which key a name
//	stands for.
//
// @implements SR_69@2.1.1
func tableCsv(table model.ReactTraceTable, columns []model.EdgedbHeader) (string, error) {

	keyOf := map[string]string{}
	for _, column := range columns {
		keyOf[column.Name] = column.Key
	}

	var out bytes.Buffer
	w := csv.NewWriter(&out)
	w.Comma = ';'

	heading := append([]string{"id", "object_key", "feature", "row", "method"}, table.Header...)
	if err := w.Write(heading); err != nil {
		return "", err
	}
	line := func(row model.ReactTraceRow, id string) error {
		count := ""
		if row.Row != 0 {
			count = fmt.Sprint(row.Row)
		}
		values := []string{id, row.ObjectKey, row.Feature, count, row.Method}
		for _, name := range table.Header {
			values = append(values, row.Cells[keyOf[name]])
		}
		return w.Write(values)
	}
	for _, row := range table.Rows {
		id := ""
		if row.ID != 0 {
			id = fmt.Sprint(row.ID)
		}
		if err := line(row, id); err != nil {
			return "", err
		}
	}
	if table.Summary != nil {
		if err := line(*table.Summary, ""); err != nil {
			return "", err
		}
	}
	w.Flush()
	return strings.TrimSuffix(out.String(), "\n"), w.Error()
}

// answerTable answers a trace table as json, or as its csv - see tableCsv.
//
// @implements SR_69@2.1.1
func answerTable(c *fiber.Ctx, format string, table model.ReactTraceTable, columns []model.EdgedbHeader) error {
	if format != "csv" {
		return c.JSON(table)
	}
	text, err := tableCsv(table, columns)
	if err != nil {
		return c.Status(500).SendString("csv: " + err.Error())
	}
	return c.SendString(text)
}

// ordered is a json object with its fields in the order they were written.
type ordered struct {
	keys   []string
	values map[string]any
}

func (o *ordered) get(key string) (any, bool) {
	v, ok := o.values[key]
	return v, ok
}

// readOrdered reads one json value, its objects as ordered.
func readOrdered(d *json.Decoder) (any, error) {
	d.UseNumber()
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	return valueOf(d, token)
}

func valueOf(d *json.Decoder, token json.Token) (any, error) {
	switch t := token.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := &ordered{values: map[string]any{}}
			for d.More() {
				keyToken, err := d.Token()
				if err != nil {
					return nil, err
				}
				key := keyToken.(string)
				next, err := d.Token()
				if err != nil {
					return nil, err
				}
				v, err := valueOf(d, next)
				if err != nil {
					return nil, err
				}
				o.keys = append(o.keys, key)
				o.values[key] = v
			}
			if _, err := d.Token(); err != nil && err != io.EOF {
				return nil, err
			}
			return o, nil
		case '[':
			list := []any{}
			for d.More() {
				next, err := d.Token()
				if err != nil {
					return nil, err
				}
				v, err := valueOf(d, next)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			if _, err := d.Token(); err != nil && err != io.EOF {
				return nil, err
			}
			return list, nil
		}
	}
	return token, nil
}

// flattened is the objects of a tree, each once with childOf naming the
// object_key of the object above it, parentOf left out.
func flattened(node *ordered, above string) []*ordered {

	row := &ordered{values: map[string]any{}}
	for _, key := range node.keys {
		if key == "parentOf" {
			continue
		}
		row.keys = append(row.keys, key)
		row.values[key] = node.values[key]
	}
	row.keys = append(row.keys, "childOf")
	row.values["childOf"] = above

	rows := []*ordered{row}
	children, _ := node.values["parentOf"].([]any)
	key, _ := node.values["object_key"].(string)
	for _, child := range children {
		if o, ok := child.(*ordered); ok {
			rows = append(rows, flattened(o, key)...)
		}
	}
	return rows
}

// sheetOf is the rows as a sheet: a column per field any row has, in the
// order they are first met.
func sheetOf(rows []*ordered) (string, error) {

	var columns []string
	seen := map[string]bool{}
	for _, row := range rows {
		for _, key := range row.keys {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}

	var out bytes.Buffer
	w := csv.NewWriter(&out)
	w.Comma = ';'
	if err := w.Write(columns); err != nil {
		return "", err
	}
	for _, row := range rows {
		values := make([]string, 0, len(columns))
		for _, column := range columns {
			values = append(values, cellOf(row.values[column]))
		}
		if err := w.Write(values); err != nil {
			return "", err
		}
	}
	w.Flush()
	return strings.TrimSuffix(out.String(), "\n"), w.Error()
}

func allScalar(list []any) bool {
	for _, item := range list {
		switch item.(type) {
		case *ordered, []any:
			return false
		}
	}
	return true
}

// cellOf is one value as a cell.
func cellOf(v any) string {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		return fmt.Sprint(value)
	case []any:
		if allScalar(value) {
			names := make([]string, 0, len(value))
			for _, item := range value {
				names = append(names, cellOf(item))
			}
			return strings.Join(names, "\n")
		}
	}
	raw, err := json.Marshal(plain(v))
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}

// plain is v with its ordered objects as maps, for json.Marshal.
func plain(v any) any {
	switch value := v.(type) {
	case *ordered:
		m := make(map[string]any, len(value.keys))
		for _, key := range value.keys {
			m[key] = plain(value.values[key])
		}
		return m
	case []any:
		out := make([]any, 0, len(value))
		for _, item := range value {
			out = append(out, plain(item))
		}
		return out
	}
	return v
}
