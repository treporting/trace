//go:build unit

package generator

import (
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"sync"
	"testing"

	"github.com/treporting/trace/storage"
)

//
// Shared helpers for the synthetic data tests of this package.
//

// freshData generates the data of a preset into the global SyntheticData, and
// empties it again when the test ends.
func freshData(t *testing.T, format string) {
	t.Helper()

	freshDataWith(t, format, nil)
}

// freshDataWith works like freshData but lets change alter the preset's sizes
// before the data is generated - one dimension scaled, or RepeatRuns switched
// on - without paying for one of the larger presets.
//
//	The sizes are this run's alone: the generator is handed them and keeps
//	nothing, so there is nothing to put back afterwards. Until 2026-10-15 the
//	presets set package variables and tiny left them as they stood, so a test
//	that asked for small left small behind for every tiny after it.
func freshDataWith(t *testing.T, format string, change func(*storage.SyntheticSizeSet)) {
	t.Helper()

	sizes, known := PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	if change != nil {
		change(&sizes)
	}

	storage.SyntheticData = storage.SyntheticDataModel{}
	CreateSyntheticDataWith(sizes, &storage.SyntheticData)

	t.Cleanup(func() {
		storage.SyntheticData = storage.SyntheticDataModel{}
	})
}

// sizesOf is the sizes of a preset, failing the test on a name no preset has.
func sizesOf(t *testing.T, format string) storage.SyntheticSizeSet {
	t.Helper()

	sizes, known := PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	return sizes
}

// heavyPreset is the preset of the tests that need more than one project:
// small, or the one TRACE_TEST_PRESET names.
//
//	Small holds an rproject with its lproject, releases and libraries, so
//	these tests have something to check. On medium the tests of storage and generator, run
//	side by side, need more memory than a runner of the build has; medium
//	stays for a run by hand, with TRACE_TEST_PRESET=medium.
func heavyPreset(t *testing.T) string {
	t.Helper()

	format := os.Getenv("TRACE_TEST_PRESET")
	if format == "" {
		format = "small"
	}
	if _, known := PresetSizes(format); !known {
		t.Fatalf("TRACE_TEST_PRESET=%q is no preset", format)
	}
	return format
}

// sharedData is the data of a preset, generated once per test binary.
//
//	Medium took about 37 s with -race, and nine tests generated it each for
//	themselves - half the time of this package, measured on 2026-10-17. They
//	only read it, so they read one copy. A test that changes the data takes
//	freshData instead.
var sharedData sync.Map //	format -> *sharedPreset

type sharedPreset struct {
	once sync.Once
	data storage.SyntheticDataModel
	//	what it held when it was generated, taken by the first readOnlyData of
	//	the preset and held against it when every test has run - see TestMain
	printOnce   sync.Once
	fingerprint string
}

func sharedDataOf(t *testing.T, format string) *storage.SyntheticDataModel {
	t.Helper()

	return sharedDataWith(t, format, format, nil)
}

// sharedDataWith is the data of a preset with change applied to its sizes,
// generated once per test binary and shared under name.
func sharedDataWith(t *testing.T, name, format string, change func(*storage.SyntheticSizeSet)) *storage.SyntheticDataModel {
	t.Helper()

	sizes, known := PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	if change != nil {
		change(&sizes)
	}

	entry, _ := sharedData.LoadOrStore(name, &sharedPreset{})
	shared := entry.(*sharedPreset)
	shared.once.Do(func() {
		CreateSyntheticDataWith(sizes, &shared.data)
	})
	return &shared.data
}

// twoRprojectsData is tiny with a second rproject of three lprojects and four
// releases, generated once per test binary.
//
//	The first rproject of a size has one lproject and every later one the
//	lprojects the size gives, so this holds both shapes - which of the
//	file's sizes only medium does. Three lprojects and four releases are
//	what the test cases name: lproject-1.2.3, and library-1.1.1.20 after
//	the 2, 4, 6 and 8 libraries of the first lproject. Medium held 11.3 GB
//	with -race, and next to the tests of storage the package needed more
//	memory than a runner of the build has.
func twoRprojectsData(t *testing.T) *storage.SyntheticDataModel {
	t.Helper()

	return sharedDataWith(t, "tiny with two rprojects", "tiny", func(s *storage.SyntheticSizeSet) {
		s.RProjects = 2
		s.LProjects = 3
		s.Releases = 4
	})
}

// sharedHeavyData puts the shared data of the heavy preset into the global
// SyntheticData for one test, the way freshData does with a fresh one.
func sharedHeavyData(t *testing.T) {
	t.Helper()

	storage.SyntheticData = *sharedDataOf(t, heavyPreset(t))
	t.Cleanup(func() {
		storage.SyntheticData = storage.SyntheticDataModel{}
	})
}

// nameOf is the generator's name of a level the data carries.
//
//	The generated data carries keys since 2026-10-17 - r1, r7tc - and the
//	tests of this package speak of the levels in the generator's own words,
//	SYS.1 and SWE.4 TC, which is how the level table spells them. A name
//	answers itself, so the same test reads data written before that day.
func nameOf(level string) string {
	for _, column := range storage.SyntheticHeader {
		if column.Key == level {
			return column.Name
		}
	}
	return level
}

// readOnlyData puts the shared data of a preset into the global
// SyntheticData for a test that only reads it, the way freshData does with a
// fresh one: generated once per test binary instead of once per test.
//
//	Seventy-one tests generated small each for themselves, two thirds of the
//	time of this package - 276 of 425 s, measured on 2026-12-12 - and with
//	-race the package outran the 30 minutes of the gate. A test that changes
//	the data would change it for every test after it, so TestMain holds the
//	data against what it was generated as once every test has run. That
//	names no test: held after each test, the digest cost 8 s apiece with
//	-race, 71 times. A test that changes the data takes freshData.
func readOnlyData(t *testing.T, format string) {
	t.Helper()

	readOnlyDataWith(t, format, format, nil)
}

// readOnlyDataWith is readOnlyData of a preset with change applied to its
// sizes, shared under name.
func readOnlyDataWith(t *testing.T, name, format string, change func(*storage.SyntheticSizeSet)) {
	t.Helper()

	shared := sharedDataWith(t, name, format, change)
	entry, _ := sharedData.Load(name)
	preset := entry.(*sharedPreset)
	preset.printOnce.Do(func() {
		preset.fingerprint = fingerprintOf(shared)
	})
	storage.SyntheticData = *shared
	t.Cleanup(func() {
		storage.SyntheticData = storage.SyntheticDataModel{}
	})
}

// TestMain runs the tests of this package and then holds the data
// readOnlyData shared against what it was generated as: a test that changed
// it fails the package.
func TestMain(m *testing.M) {

	code := m.Run()
	sharedData.Range(func(format, entry any) bool {
		preset := entry.(*sharedPreset)
		if preset.fingerprint != "" && fingerprintOf(&preset.data) != preset.fingerprint {
			fmt.Fprintf(os.Stderr, "a test changed the shared data of %s; a test that changes the data takes freshData\n", format)
			code = 1
		}
		return true
	})
	os.Exit(code)
}

// fingerprintOf is a digest of everything reachable from v: every value, and
// which pointers lead to the same object.
//
//	An object reached a second time - a requirement hangs from several
//	parents - is written as the number it was first reached under, so the
//	walk ends and a link moved elsewhere changes the digest. Map keys in the
//	order of their text, so the same data gives the same digest.
func fingerprintOf(v any) string {

	h := sha256.New()
	seen := map[uintptr]int{}
	var buf []byte
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if v.IsNil() {
				_, _ = h.Write([]byte("nil;"))
				return
			}
			if n, ok := seen[v.Pointer()]; ok {
				_, _ = fmt.Fprintf(h, "@%d;", n)
				return
			}
			seen[v.Pointer()] = len(seen)
			walk(v.Elem())
		case reflect.Interface:
			if v.IsNil() {
				_, _ = h.Write([]byte("nil;"))
				return
			}
			walk(v.Elem())
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				walk(v.Field(i))
			}
		case reflect.Slice, reflect.Array:
			_, _ = fmt.Fprintf(h, "[%d;", v.Len())
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
			_, _ = h.Write([]byte("];"))
		case reflect.Map:
			keys := v.MapKeys()
			sort.Slice(keys, func(i, j int) bool {
				return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j])
			})
			_, _ = fmt.Fprintf(h, "{%d;", len(keys))
			for _, key := range keys {
				walk(key)
				walk(v.MapIndex(key))
			}
			_, _ = h.Write([]byte("};"))
		case reflect.String:
			buf = append(append(buf[:0], v.String()...), ';')
			_, _ = h.Write(buf)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			_, _ = h.Write(append(strconv.AppendInt(buf[:0], v.Int(), 10), ';'))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			_, _ = h.Write(append(strconv.AppendUint(buf[:0], v.Uint(), 10), ';'))
		case reflect.Float32, reflect.Float64:
			_, _ = h.Write(append(strconv.AppendFloat(buf[:0], v.Float(), 'g', -1, 64), ';'))
		case reflect.Bool:
			_, _ = h.Write(append(strconv.AppendBool(buf[:0], v.Bool()), ';'))
		default:
			_, _ = fmt.Fprintf(h, "%s;", v.Kind())
		}
	}
	walk(reflect.ValueOf(v))
	return fmt.Sprintf("%x", h.Sum(nil))
}
