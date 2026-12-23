//go:build unit

package model

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"sync"
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"
)

//
// Shared helpers for the tests of this package.
//

// freshData generates the data of a preset into the global SyntheticData, and
// empties it again when the test ends.
func freshData(t *testing.T, format string) {
	t.Helper()

	freshDataWith(t, format, nil)
}

// freshDataWith works like freshData but lets change alter the preset's sizes
// before the data is generated - one dimension scaled without paying for one
// of the larger presets.
//
//	The sizes are this run's alone, so there is nothing to put back. Until
//	2026-10-15 the presets set package variables and tiny left them as they
//	stood, so a test that asked for small left small behind for every tiny
//	after it.
func freshDataWith(t *testing.T, format string, change func(*model.SyntheticSizeSet)) {
	t.Helper()

	sizes, known := generator.PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	if change != nil {
		change(&sizes)
	}

	model.SyntheticData = model.SyntheticDataModel{}
	generator.CreateSyntheticDataWith(sizes, &model.SyntheticData)

	t.Cleanup(func() {
		model.SyntheticData = model.SyntheticDataModel{}
	})
}

// tinyFilter returns a filter matching the data generated for format "tiny".
func tinyFilter() model.FilterTrace {
	return model.FilterTrace{
		//	the head the generator gives every project, which is what its
		//	level names resolve through
		Header:       model.SyntheticHead(),
		Organization: "organization-1",
		RProject:     "rproject-1.1",
		Release:      "release-1.1.1",
		LProject:     "lproject-1.1.1",
		Library:      "library-1.1.1.1",
		Launch:       "1_branch-1",
		Status:       "Status",
		Platform:     "platform-1",
		Stream:       "stream-1",
	}
}

// writeTempFile writes content to a file inside the test's temp directory and
// returns its path.
func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("cannot prepare fixture %q: %v", name, err)
	}

	return path
}

// missingPath returns a path below a directory that does not exist, so that
// both reading and writing it must fail.
func missingPath(t *testing.T) string {
	t.Helper()

	return filepath.Join(t.TempDir(), "no-such-directory", "file.json")
}

// heavyPreset is the preset of the tests that need more than one project:
// small, or the one TRACE_TEST_PRESET names - see heavyPreset in the storage
// and the generator, which this mirrors.
func heavyPreset(t *testing.T) string {
	t.Helper()

	format := os.Getenv("TRACE_TEST_PRESET")
	if format == "" {
		format = "small"
	}
	if _, known := generator.PresetSizes(format); !known {
		t.Fatalf("TRACE_TEST_PRESET=%q is no preset", format)
	}
	return format
}

// sharedData is the data of a preset, generated once per test binary.
//
//	The same helper as the generator's. A test that only reads the data reads
//	one copy; a test that changes the data takes freshData instead.
var sharedData sync.Map //	format -> *sharedPreset

type sharedPreset struct {
	once sync.Once
	data model.SyntheticDataModel
	//	what it held when it was generated, taken by the first readOnlyData of
	//	the preset and held against it when every test has run - see TestMain
	printOnce   sync.Once
	fingerprint string
}

func sharedDataOf(t *testing.T, format string) *model.SyntheticDataModel {
	t.Helper()

	return sharedDataWith(t, format, format, nil)
}

// sharedDataWith is the data of a preset with change applied to its sizes,
// generated once per test binary and shared under name.
func sharedDataWith(t *testing.T, name, format string, change func(*model.SyntheticSizeSet)) *model.SyntheticDataModel {
	t.Helper()

	sizes, known := generator.PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	if change != nil {
		change(&sizes)
	}

	entry, _ := sharedData.LoadOrStore(name, &sharedPreset{})
	shared := entry.(*sharedPreset)
	shared.once.Do(func() {
		generator.CreateSyntheticDataWith(sizes, &shared.data)
	})
	return &shared.data
}

// readOnlyData puts the shared data of a preset into the global
// SyntheticData for a test that only reads it, the way freshData does with a
// fresh one: generated once per test binary instead of once per test.
//
//	Forty-five tests generated small or tiny each for themselves, and with
//	-race the package took 15 minutes and 7.6 GB, measured on 2026-12-14.
//	A test that changes
//	the data would change it for every test after it, so TestMain holds the
//	data against what it was generated as once every test has run. That
//	names no test: held after each test, the digest cost 8 s apiece with
//	-race, 71 times. A test that changes the data takes freshData.
func readOnlyData(t *testing.T, format string) {
	t.Helper()

	shared := sharedDataOf(t, format)
	entry, _ := sharedData.Load(format)
	preset := entry.(*sharedPreset)
	preset.printOnce.Do(func() {
		preset.fingerprint = fingerprintOf(shared)
	})
	model.SyntheticData = *shared
	t.Cleanup(func() {
		model.SyntheticData = model.SyntheticDataModel{}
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
