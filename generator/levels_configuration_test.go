//go:build unit

package generator

import (
	"strings"
	"testing"

	"github.com/treporting/trace/generator/configuration"
)

// the level table is the file's levels with what the code adds to them
//
//	The file says where a level is kept, what it hangs under, how many and
//	what kind of document; the code adds the label and what the file has no
//	place for. A file the code cannot build from is refused whole, and the
//	table stays what it was.
func Test_TheLevelsAreThoseOfTheFile(t *testing.T) {

	c := configuration.Current()

	t.Run("the levels of the file in its order, hazards and clauses apart", func(t *testing.T) {
		var names []string
		for _, entry := range c.Levels {
			if entry.Category != "Hazard" && entry.Category != "Normative" {
				names = append(names, entry.Name)
			}
		}
		if len(names) != len(Levels) {
			t.Fatalf("%d levels in the table, %d in the file", len(Levels), len(names))
		}
		for i, lvl := range Levels {
			if lvl.Name != names[i] {
				t.Errorf("level %d is %s, the file has %s", i+1, lvl.Name, names[i])
			}
		}
	})

	t.Run("the stores and what they hold", func(t *testing.T) {
		for _, s := range Stores() {
			if c.Stores[s.Name].Category != s.Category {
				t.Errorf("%s: %s, the file says %s", s.Name, s.Category, c.Stores[s.Name].Category)
			}
		}
		holds := map[string]string{}
		for _, s := range Stores() {
			holds[s.Name] = s.Text
		}
		//	by the names of the head: h1 and h2 in s-9, n1 in s-8
		if holds["s-9"] != "HARA, Safety Goal" || holds["s-8"] != "Standards" {
			t.Errorf("s-8 holds %q and s-9 %q, want the clauses and the hazards", holds["s-8"], holds["s-9"])
		}
	})

	t.Run("a module per function with its revisions (SR_50)", func(t *testing.T) {
		sys1 := LevelByName()["SYS.1"]
		want := c.Levels[0].ModuleRevisions
		if len(sys1.Modules) != len(want) {
			t.Fatalf("SYS.1 has %d modules, the file %d", len(sys1.Modules), len(want))
		}
		for i, m := range sys1.Modules {
			if m.Revisions != want[i] || !strings.HasSuffix(m.Name, "function-"+string(rune('1'+i))) {
				t.Errorf("module %d is %s at %d revisions, want function-%d at %d", i+1, m.Name, m.Revisions, i+1, want[i])
			}
		}
	})

	for _, tt := range []struct {
		name, from, to, want string
	}{
		//	renamed with the levels under it, so the file itself still reads
		{"a level the code knows nothing of", "SYS.2,", "SYS.9,", "SYS.9"},
		{"a key the head does not give the level", "{name: SYS.2, key: r2,", "{name: SYS.2, key: r9,", "key r9"},
		{"a category the code does not make", "path: 'system/system-{rp}/testcases/vehicle/KuFu', category: Testprocedure",
			"path: 'system/system-{rp}/testcases/vehicle/KuFu', category: Testspecification", "category"},
	} {
		t.Run(tt.name+" is refused", func(t *testing.T) {
			if !strings.Contains(string(configuration.Delivered), tt.from) {
				t.Fatalf("configuration.yaml has no %q to change", tt.from)
			}
			changed := strings.ReplaceAll(string(configuration.Delivered), tt.from, tt.to)
			read, err := configuration.Read([]byte(changed))
			if err != nil {
				t.Fatalf("Read() error = %v", err)
			}
			before := len(Levels)
			err = UseConfiguration(read)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("UseConfiguration() error = %v, want one naming %s", err, tt.want)
			}
			if err == nil {
				_ = UseConfiguration(c)
			}
			if len(Levels) != before {
				t.Error("a refused file changed the level table")
			}
		})
	}
}
