//go:build unit

package configuration

import (
	"strings"
	"testing"
)

// the configuration is what the generator builds from
//
//	A size of one's own is an entry and not code, which is what
//	configuration.yaml is for: an entry the generator was never told about is
//	read like the delivered ones.
//
// @implements TC_102@1.1.1
func Test_Read(t *testing.T) {

	own := strings.Replace(string(Delivered), "sizes:\n", "sizes:\n  perf: {organizations: 1, rprojects: 1, "+
		"lprojects: 1, releases: 5, libraries_per_release: [20], functions: 2, features: 2, streams: 1, "+
		"components: 2, units_per_component: 1, requirements_per_unit: 1, standards: 3, clauses_per_standard: 5}\n", 1)

	t.Run("a size of one's own is read", func(t *testing.T) {
		read, err := Read([]byte(own))
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}
		perf, ok := read.Sizes["perf"]
		if !ok || perf.Releases != 5 || len(perf.LibrariesPerRelease) != 1 || perf.LibrariesPerRelease[0] != 20 {
			t.Errorf("perf = %+v, %v; want 5 releases of 20 libraries", perf, ok)
		}
	})

	for _, tt := range []struct {
		name, from, to, want string
	}{
		{"a field the schema does not know", "release_days: 90", "release_days: 90\nrelase_days: 3", "relase_days"},
		{"no tiny to fall back to", "  tiny:", "  tinier:", `"tiny"`},
		{"another schema", "schema: generator/schemas/configuration.schema.json", "schema: other.json", "schema"},
		{"a start that is no date", "start: '2024-01-08'", "start: '2024-13-08'", "start"},
		{"priorities that are not ten in ten", "high: 3", "high: 4", "priorities"},
		{"a cut of fewer units than its least", "units_min: 6, units_max: 8", "units_min: 8, units_max: 6", "units_min"},
		{"states that are not the whole", "draft: 0.8, review: 0.2", "draft: 0.8, review: 0.3", "revision 2"},
		{"a level under one not above it", "under: SYS.1, per_parent: 2", "under: SYS.9, per_parent: 2", "SYS.9"},
		{"a level kept in no store", "orphans: 3, store: s-1", "orphans: 3, store: s-10", "s-10"},
		{"a placeholder the generator does not know", "module-r2tc:platform-{p}", "module-r2tc:platform-{q}", "placeholders"},
		{"a level listed twice", "{name: SYS.2, key: r2,", "{name: SYS.1, key: r2,", "twice"},
		{"two languages whose units end alike", "{unit: .m, test: .tpt", "{unit: .c, test: .tpt", "both languages"},
		{"a language with no extension", "test: .tpt, source: .c}", "test: tpt, source: .c}", "no extension"},
		{"one language", "  - {unit: .m, test: .tpt, source: .c}\n", "", "two entries"},
	} {
		t.Run(tt.name+" is refused", func(t *testing.T) {
			if !strings.Contains(string(Delivered), tt.from) {
				t.Fatalf("configuration.yaml has no %q to change", tt.from)
			}
			changed := strings.Replace(string(Delivered), tt.from, tt.to, 1)
			_, err := Read([]byte(changed))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Read() error = %v, want one naming %s", err, tt.want)
			}
		})
	}

	//	the delivered file reads, and holds the five sizes and the levels
	t.Run("configuration.yaml", func(t *testing.T) {
		read, err := Read(Delivered)
		if err != nil {
			t.Fatalf("configuration.yaml: %v", err)
		}
		for _, name := range []string{"tiny", "small", "medium", "large", "big"} {
			if _, ok := read.Sizes[name]; !ok {
				t.Errorf("configuration.yaml has no size %q", name)
			}
		}
		if len(read.Levels) == 0 || read.Levels[0].Name != "SYS.1" || len(read.Levels[0].ModuleRevisions) == 0 {
			t.Errorf("configuration.yaml does not start its levels with SYS.1 and its module revisions")
		}
	})
}
