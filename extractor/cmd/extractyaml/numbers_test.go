//go:build unit

package main

import (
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

func Test_Numbers_ASecondKeyOfTheSameNumberIsRefused(t *testing.T) {

	n := numbers{}
	if _, err := n.of("UN_ALL_01"); err != nil {
		t.Fatal(err)
	}
	_, err := n.of("UN_ASR_01")
	if err == nil || !strings.Contains(err.Error(), "UN_ALL_01") || !strings.Contains(err.Error(), "UN_ASR_01") {
		t.Errorf("got %v; want both keys named", err)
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
