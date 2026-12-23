//go:build unit

package storage

import "fmt"

// What the external tests of this package - package edgedb_test, the ones
// that generate their data - ask of its inside.
//
//	External since 2026-12-03, when the generator moved out of this package:
//	a test that generates its data imports the generator, and the generator
//	imports this package, so such a test cannot be inside it. What they need
//	of the inside is named here, once, rather than exported for everyone.
var (
	IsProcedure                 = isProcedure
	ScalarsOfRequirement        = scalarsOfRequirement
	ProcessFilterOnRequirements = processFilterOnRequirements
	BlockOf                     = blockOf
	ColumnKey                   = columnKey
	HeaderOf                    = headerOf
	RenderedRows                = renderedRows
	CloneTree                   = cloneTree
)

// a row as text. fmt prints a map in key order, so this is stable.
func renderedRows(table EdgedbTraceTable) []string {
	out := make([]string, 0, len(table.Rows))
	for i := range table.Rows {
		out = append(out, fmt.Sprintf("%v", table.Rows[i]))
	}
	return out
}
