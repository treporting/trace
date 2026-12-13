// Package configuration is the configuration of the generator: what it
// builds, read from configuration.yaml or from a file named on the command
// line.
//
// A package of its own and not part of the generator since 2026-12-04, so
// that the storage can read the stores and the levels from the same file:
// the generator imports the storage, and the storage cannot import the generator.
// It depends on nothing of this repository.
package configuration

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Delivered is the configuration delivered with the generator, read where no
// file is named on the command line.
//
//	A file and not code since 2026-12-04. The sizes were a switch over the
//	names until then, and the values every size shares were constants and
//	tables beside the code that read them; the reasons for them went into the
//	file with the values.
//
//go:embed configuration.yaml
var Delivered []byte

// Schema is what the file names as its schema, in trace.
const Schema = "generator/schemas/configuration.schema.json"

// Fallback is the size a name no entry has is generated as.
const Fallback = "tiny"

// the form of start
const dateForm = "2006-01-02"

// Configuration is a configuration file as read, in the form of
// configuration.schema.json.
type Configuration struct {
	Schema                 string           `yaml:"schema"`
	Sizes                  map[string]Size  `yaml:"sizes"`
	Start                  string           `yaml:"start"`
	ReleaseDays            int              `yaml:"release_days"`
	LibraryDays            int              `yaml:"library_days"`
	OtherLProjectLibraries int              `yaml:"other_lproject_libraries"`
	FunctionWeights        []float64        `yaml:"function_weights"`
	LaterFeatures          []LaterFeature   `yaml:"later_features"`
	Priorities             Priorities       `yaml:"priorities"`
	SharedSys2             SharedSys2       `yaml:"shared_sys2"`
	Revisions              []Revision       `yaml:"revisions"`
	Launches               [][]int          `yaml:"launches"`
	Components             []Cut            `yaml:"components"`
	Languages              []Language       `yaml:"languages"`
	Stores                 map[string]Store `yaml:"stores"`
	Levels                 []Level          `yaml:"levels"`
	SafetyClasses          []string         `yaml:"safety_classes"`
	SafetyRanking          []string         `yaml:"safety_ranking"`
	VerificationMethod     []string         `yaml:"verification_method"`
	DesignTechnique        string           `yaml:"design_technique"`

	//	start, read
	StartDate time.Time `yaml:"-"`
}

// Size is one size, under the names configuration.schema.json gives.
type Size struct {
	Organizations       int   `yaml:"organizations"`
	RProjects           int   `yaml:"rprojects"`
	LProjects           int   `yaml:"lprojects"`
	Releases            int   `yaml:"releases"`
	LibrariesPerRelease []int `yaml:"libraries_per_release"`
	Functions           int   `yaml:"functions"`
	Features            int   `yaml:"features"`
	Streams             int   `yaml:"streams"`
	Components          int   `yaml:"components"`
	UnitsPerComponent   int   `yaml:"units_per_component"`
	RequirementsPerUnit int   `yaml:"requirements_per_unit"`
	Standards           int   `yaml:"standards"`
	ClausesPerStandard  int   `yaml:"clauses_per_standard"`
	RepeatRuns          bool  `yaml:"repeat_runs"`
}

// LaterFeature is a feature a function gains from a later release on.
// @implements SR_14@1.1.1
type LaterFeature struct {
	Function    int   `yaml:"function"`
	FromRelease int   `yaml:"from_release"`
	Launches    []int `yaml:"launches"`
}

// Priorities is the shares in ten of the priorities of the SYS.1.
// @implements SR_26@2.2.1
type Priorities struct {
	High   int `yaml:"high"`
	Medium int `yaml:"medium"`
	Low    int `yaml:"low"`
}

// SharedSys2 is the SYS.2 that hang under more than one SYS.1.
// @implements SR_34@2.2.1
type SharedSys2 struct {
	ShareInTen int `yaml:"share_in_ten"`
	ParentsMin int `yaml:"parents_min"`
	ParentsMax int `yaml:"parents_max"`
}

// Revision is what one revision holds.
type Revision struct {
	Sys1PerFeature          int     `yaml:"sys1_per_feature"`
	TestCasesPerRequirement int     `yaml:"test_cases_per_requirement"`
	RunsPerTestCase         int     `yaml:"runs_per_test_case"`
	Draft                   float64 `yaml:"draft"`
	Review                  float64 `yaml:"review"`
	Approved                float64 `yaml:"approved"`
	Failed                  float64 `yaml:"failed"`
	Changed                 float64 `yaml:"changed"`
}

// Cut is how one subsystem is cut into components and units.
// @implements SR_31@4.1.1
type Cut struct {
	Components int `yaml:"components"`
	UnitsMin   int `yaml:"units_min"`
	UnitsMax   int `yaml:"units_max"`
}

// Language is one of the two languages a component is written in, with the
// extensions of its units, of their tests and of their source code.
type Language struct {
	Unit   string `yaml:"unit"`
	Test   string `yaml:"test"`
	Source string `yaml:"source"`
}

// LanguageOf is the language whose units carry the extension, and false for
// an extension no language has.
func (c *Configuration) LanguageOf(unitExtension string) (Language, bool) {
	for _, l := range c.Languages {
		if l.Unit == unitExtension {
			return l, true
		}
	}
	return Language{}, false
}

// Store is one store.
// @implements SR_18@3.2.1
type Store struct {
	Category string `yaml:"category"`
}

// Level is one level.
//
//	What a level needs beyond these stays in the storage and is matched
//	by the name, as the software requirements say.
type Level struct {
	Name             string   `yaml:"name"`
	Key              string   `yaml:"key"`
	Under            string   `yaml:"under"`
	PerParent        int      `yaml:"per_parent"`
	Orphans          int      `yaml:"orphans"`
	Per              string   `yaml:"per"`
	Full             int      `yaml:"full"`
	PerLibrary       bool     `yaml:"per_library"`
	Store            string   `yaml:"store"`
	StorePerPlatform []string `yaml:"store_per_platform"`
	Module           string   `yaml:"module"`
	ModuleRevisions  []int    `yaml:"module_revisions"`
	Path             string   `yaml:"path"`
	Category         string   `yaml:"category"`
}

// Stores is the stores of the level: store_per_platform, else store.
func (l Level) Stores() []string {
	if len(l.StorePerPlatform) > 0 {
		return l.StorePerPlatform
	}
	return []string{l.Store}
}

var (
	mutex sync.Mutex
	read  *Configuration
)

// UseFile makes the configuration that of a file - the one named on the
// command line. Without it Current is the delivered one.
//
//	Called once at the start, before anything is read: the storage
//	builds its level table from Current, and the generator tells it of the
//	change.
func UseFile(path string) (*Configuration, error) {
	//	the path is the operator's own, from the command line - cleaned the
	//	way the storage reads its data file
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	c, err := Read(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	read = c
	return c, nil
}

// UseDelivered makes the configuration the delivered one again - for a test
// that named a file of its own.
func UseDelivered() *Configuration {
	mutex.Lock()
	read = nil
	mutex.Unlock()
	return Current()
}

// Current is the configuration of the named file, else the delivered one.
//
//	A delivered file that cannot be read is a broken build and not a case to
//	go on from, so the first test that asks for it says so.
func Current() *Configuration {
	mutex.Lock()
	defer mutex.Unlock()
	if read == nil {
		c, err := Read(Delivered)
		if err != nil {
			panic("generator/configuration/configuration.yaml: " + err.Error())
		}
		read = c
	}
	return read
}

// the placeholders of module and path
var template = regexp.MustCompile(`^([^{}]|\{(rp|lp|p|s|f|standard|component|unit|unit_ext|test_ext|source_ext)\})+$`)

// the form of an extension
var extension = regexp.MustCompile(`^\.[A-Za-z0-9]+$`)

// Read reads a configuration and checks what the generator relies on.
//
//	A field the schema does not know is an error rather than a value nobody
//	reads - "relases: 3" would otherwise leave releases at zero. Beyond the
//	schema it checks what the generator would otherwise trip over: a date it
//	can read, shares that add up, a list where the generator takes the last
//	entry for everything past it, and levels that hang together.
func Read(data []byte) (*Configuration, error) {
	var c Configuration
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&c); err != nil {
		return nil, err
	}
	if c.Schema != Schema {
		return nil, fmt.Errorf("schema is %q, want %q", c.Schema, Schema)
	}
	if _, ok := c.Sizes[Fallback]; !ok {
		return nil, fmt.Errorf("no size %q, which a name no entry has is generated as", Fallback)
	}
	start, err := time.Parse(dateForm, c.Start)
	if err != nil {
		return nil, fmt.Errorf("start %q is no date: %w", c.Start, err)
	}
	c.StartDate = start
	if c.ReleaseDays < 1 || c.LibraryDays < 1 || c.OtherLProjectLibraries < 1 {
		return nil, fmt.Errorf("release_days, library_days and other_lproject_libraries must be at least 1")
	}
	if sum := c.Priorities.High + c.Priorities.Medium + c.Priorities.Low; sum != 10 {
		return nil, fmt.Errorf("the priorities add up to %d in ten, want 10", sum)
	}
	if s := c.SharedSys2; s.ShareInTen > 10 || s.ParentsMin < 2 || s.ParentsMax < s.ParentsMin {
		return nil, fmt.Errorf("shared_sys2 wants a share of at most ten and 2 <= parents_min <= parents_max")
	}
	if len(c.Launches) == 0 || len(c.Components) == 0 || len(c.Revisions) == 0 {
		return nil, fmt.Errorf("launches, components and revisions need an entry each")
	}
	for i, r := range c.Revisions {
		if sum := r.Draft + r.Review + r.Approved; sum < 0.999 || sum > 1.001 {
			return nil, fmt.Errorf("revision %d: draft, review and approved add up to %.3f, want 1", i+1, sum)
		}
	}
	for _, cut := range c.Components {
		if cut.Components < 1 || cut.UnitsMin < 1 || cut.UnitsMax < cut.UnitsMin {
			return nil, fmt.Errorf("components wants 1 <= units_min <= units_max")
		}
	}
	if err := checkLanguages(&c); err != nil {
		return nil, err
	}
	if len(c.SafetyClasses) == 0 || len(c.SafetyRanking) == 0 {
		return nil, fmt.Errorf("safety_classes and safety_ranking need a class each")
	}
	if err := checkLevels(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

// checkLanguages checks the two languages: each extension in its form, and
// the units of the two told apart by theirs.
func checkLanguages(c *Configuration) error {
	if len(c.Languages) != 2 {
		return fmt.Errorf("languages wants two entries, has %d", len(c.Languages))
	}
	for _, l := range c.Languages {
		for _, e := range []string{l.Unit, l.Test, l.Source} {
			if !extension.MatchString(e) {
				return fmt.Errorf("language %s: %q is no extension", l.Unit, e)
			}
		}
	}
	if c.Languages[0].Unit == c.Languages[1].Unit {
		return fmt.Errorf("the units of both languages end in %s", c.Languages[0].Unit)
	}
	return nil
}

// checkLevels checks that the levels hang together: a name once, a level
// above that is listed before it, a store that is listed, one store or a
// store per platform, and placeholders the generator knows.
func checkLevels(c *Configuration) error {
	if len(c.Stores) == 0 || len(c.Levels) == 0 {
		return fmt.Errorf("stores and levels need an entry each")
	}
	seen, keys := map[string]bool{}, map[string]bool{}
	for _, l := range c.Levels {
		switch {
		case l.Name == "" || l.Key == "" || l.Category == "":
			return fmt.Errorf("a level wants a name, a key and a category")
		case seen[l.Name]:
			return fmt.Errorf("level %s is listed twice", l.Name)
		case l.Under != "" && !seen[l.Under]:
			return fmt.Errorf("level %s hangs under %q, which is not listed above it", l.Name, l.Under)
		case (l.Store == "") == (len(l.StorePerPlatform) == 0):
			return fmt.Errorf("level %s wants either store or store_per_platform", l.Name)
		case l.Per != "" && l.Per != "platform" && l.Per != "stream":
			return fmt.Errorf("level %s: per is %q, want platform or stream", l.Name, l.Per)
		case !template.MatchString(l.Module) || !template.MatchString(l.Path):
			return fmt.Errorf("level %s: module and path want placeholders the generator knows", l.Name)
		}
		for _, store := range l.Stores() {
			if _, ok := c.Stores[store]; !ok {
				return fmt.Errorf("level %s is kept in %s, which is no store", l.Name, store)
			}
		}
		seen[l.Name] = true
		keys[l.Key] = true
	}

	//	the hazards and the clauses, which the generator builds apart from the
	//	level table and finds by their key
	for _, key := range []string{"h1", "n1"} {
		if !keys[key] {
			return fmt.Errorf("no level %s, which the generator builds the hazards and clauses with", key)
		}
	}
	return nil
}
