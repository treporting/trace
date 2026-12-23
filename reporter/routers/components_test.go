//go:build unit

package routers

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// the components route counts at the last requirement level of the head,
// whichever rN it is
//
//	The head of process & tools ends its requirements at r5, the generated
//	heads at r7. mcp-trace sent r7 for every head until 2026-11-25 and was
//	refused for tools - see componentColumn.
func Test_ComponentColumn_AtTheLastRequirementLevel(t *testing.T) {

	tools := model.Head{{Key: "r1", Name: "PROC"}, {Key: "r2", Name: "TOOL"}, {Key: "r5", Name: "SR"},
		{Key: "sc1", Name: "SC"}, {Key: "r5tc", Name: "SwVal"}, {Key: "r5tp", Name: "SwVal TP"},
		{Key: "r5tr", Name: "SwVal TR"}}
	generated := model.Head{{Key: "r5", Name: "SWE.1"}, {Key: "r7", Name: "SWE.3"}, {Key: "sc1", Name: "SC"},
		{Key: "r7tc", Name: "SWE.4 TC"}, {Key: "r5tp", Name: "SWE.6 TP"}}

	for _, tt := range []struct {
		named string
		head  model.Head
		kind  string
		want  string
	}{
		{"tools", tools, "R", "SR"},
		{"tools", tools, "SC", "SC"},
		{"tools", tools, "TP", "SwVal TP"},
		{"tools", tools, "TC", "SwVal"},
		{"tools", tools, "TR", "SwVal TR"},
		{"generated", generated, "R", "SWE.3"},
		{"generated", generated, "TC", "SWE.4 TC"},
		//	a procedure of r5, none of r7: not the column of the design
		{"generated", generated, "TP", ""},
		{"no requirement level", model.Head{{Key: "sc1", Name: "SC"}}, "R", ""},
	} {
		t.Run(tt.named+" "+tt.kind, func(t *testing.T) {
			column, there := componentColumn(tt.head, tt.kind)
			if there != (tt.want != "") || column.Name != tt.want {
				t.Errorf("componentColumn(%s) = %q, %v, want %q", tt.kind, column.Name, there, tt.want)
			}
		})
	}
}
