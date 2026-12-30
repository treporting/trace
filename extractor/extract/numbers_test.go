//go:build unit

package extract

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

// The object_id of a requirement or a test case is the number its key ends
// in, so the ids sort as the keys count; within one file each number once.
func Test_Numbers_TheNumberTheKeyEndsIn(t *testing.T) {

	n := numbers{}
	for key, want := range map[string]int64{"PROC_01": 1, "SR_112": 112, "UN_TRACE_05": 5, "TC_07": 7} {
		got, err := n.of(key)
		if err != nil || got != want {
			t.Errorf("%s: got %d, %v; want %d", key, got, err, want)
		}
	}
}

func Test_Numbers_ASecondKeyOfTheSameNumberIsTaken(t *testing.T) {

	n := numbers{}
	if _, err := n.of("UN_ALL_01"); err != nil {
		t.Fatal(err)
	}
	_, err := n.of("UN_ASR_01")
	var taken takenNumber
	if !errors.As(err, &taken) || !strings.Contains(err.Error(), "UN_ALL_01") || !strings.Contains(err.Error(), "UN_ASR_01") {
		t.Errorf("got %v; want a taken number naming both keys", err)
	}
}

// A file of requirements whose second key has the number of the first, as
// ARCR_1 and ARCD_1 at P0511 of specs-and-deploy-product: a warning names
// both keys and the file, the second is not read, and the rest of the file
// is - the run goes on.
func Test_RequirementsOf_ASecondKeyOfTheSameNumberIsNotRead(t *testing.T) {

	var out bytes.Buffer
	before := messages
	messages = &out
	defer func() { messages = before }()

	e := &extractor{columnOfPrefix: map[string]map[string]string{"": {"ARCR": "r3", "ARCD": "r3"}}}
	document := &document{modulePath: "architecture/system-architecture.yaml", sources: map[string][]string{}}
	list := []Requirement{{ObjectKey: "ARCR_1"}, {ObjectKey: "ARCD_1"}, {ObjectKey: "ARCD_2"}}
	if err := e.requirementsOf(document, list, "r3", "P0511"); err != nil {
		t.Fatalf("the file is refused: %v", err)
	}
	var read []string
	for _, r := range document.requirements {
		read = append(read, r.ObjectKey)
	}
	if !slices.Equal(read, []string{"ARCR_1", "ARCD_2"}) {
		t.Errorf("%v read, want ARCR_1 and ARCD_2", read)
	}
	said := out.String()
	for _, part := range []string{"warning:", "architecture/system-architecture.yaml", "ARCR_1", "ARCD_1 not read"} {
		if !strings.Contains(said, part) {
			t.Errorf("the run said %q, want %q in it", said, part)
		}
	}
}

// The same for a file of test cases: TC_2 of the same number as TC_02 is not
// read, TC_3 is.
func Test_TestcasesOf_ASecondKeyOfTheSameNumberIsNotRead(t *testing.T) {

	var out bytes.Buffer
	before := messages
	messages = &out
	defer func() { messages = before }()

	e := &extractor{columnOfPrefix: map[string]map[string]string{"": {"TC": "r5tc"}}}
	document := &document{modulePath: "testcases/software.yaml"}
	file := File{Level: "r5tc", Testcases: []Testcase{{ObjectKey: "TC_02"}, {ObjectKey: "TC_2"}, {ObjectKey: "TC_3"}}}
	if err := e.testcasesOf(document, file, "P0511"); err != nil {
		t.Fatalf("the file is refused: %v", err)
	}
	var read []string
	for _, tc := range document.testcases {
		read = append(read, tc.ObjectKey)
	}
	if !slices.Equal(read, []string{"TC_02", "TC_3"}) {
		t.Errorf("%v read, want TC_02 and TC_3", read)
	}
	if !strings.Contains(out.String(), "TC_2 not read") {
		t.Errorf("the run said %q, want TC_2 not read", out.String())
	}
}

func Test_Numbers_AKeyWithoutANumberIsRefused(t *testing.T) {

	for _, key := range []string{"PROC", "PROC_", "PROC_1a", "17", ""} {
		if _, err := (numbers{}).of(key); err == nil {
			t.Errorf("%q: no error", key)
		}
	}
}

// A key whose prefix the head does not name is dropped before writing, so
// its number is not checked: the UN that T044 of specs-and-deploy-process
// still holds, two of them numbered 1.
func Test_Numbers_AKeyTheHeadDoesNotNameIsNotCounted(t *testing.T) {

	e := &extractor{columnOfPrefix: map[string]map[string]string{"process & tools": {"PROC": "r1"}}}
	n := numbers{}
	for _, key := range []string{"UN_PM_01", "UN_RM_01", "UN"} {
		if id, err := e.numberOf(n, "process & tools", key); err != nil || id != 0 {
			t.Errorf("%s: got %d, %v; want 0 and no error", key, id, err)
		}
	}
	if id, err := e.numberOf(n, "process & tools", "PROC_01"); err != nil || id != 1 {
		t.Errorf("PROC_01: got %d, %v; want 1", id, err)
	}
}

// The same for a file of hazards: HAZ_1 of the same number as HAZ_01 is not
// read, HAZ_2 is.
func Test_HazardsOf_ASecondKeyOfTheSameNumberIsNotRead(t *testing.T) {

	var out bytes.Buffer
	before := messages
	messages = &out
	defer func() { messages = before }()

	e := &extractor{}
	document := &document{modulePath: "hazards/hazards.yaml"}
	file := File{Level: "h1", Hazards: []Requirement{{ObjectKey: "HAZ_01"}, {ObjectKey: "HAZ_1"}, {ObjectKey: "HAZ_2"}}}
	if err := e.hazardsOf(document, file, "P0511"); err != nil {
		t.Fatalf("the file is refused: %v", err)
	}
	var read []string
	for _, h := range document.hazards {
		read = append(read, h.ObjectKey)
	}
	if !slices.Equal(read, []string{"HAZ_01", "HAZ_2"}) {
		t.Errorf("%v read, want HAZ_01 and HAZ_2", read)
	}
	if !strings.Contains(out.String(), "HAZ_1 not read") {
		t.Errorf("the run said %q, want HAZ_1 not read", out.String())
	}
}
