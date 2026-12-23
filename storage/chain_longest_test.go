//go:build unit

package storage

import (
	"slices"
	"strings"
	"testing"
)

// a request with no process reference model: the chain is the one of
// ASPICE, 27 steps and 29 with risk
//
//	27 of the V - three requirement levels of SYS, the one SYS and SWE
//	share, three of SWE, the source code and the object code, and a test
//	procedure, a test case and a test result at each of the six test levels -
//	and the two of risk.
//
// @implements TC_52@2.2.1
func Test_WithoutAProcessTheChainIsASPICEs(t *testing.T) {

	chain, err := LongestChain("")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"h1", "h2",
		"r1", "r2", "r3", "r4", "r5", "r6", "r7",
		"sc1", "oc1",
		"r7tp", "r7tc", "r7tr", "r6tp", "r6tc", "r6tr", "r5tp", "r5tc", "r5tr",
		"r3tp", "r3tc", "r3tr", "r2tp", "r2tc", "r2tr", "r1tp", "r1tc", "r1tr",
	}
	if !slices.Equal(chain, want) {
		t.Errorf("the chain is %v (%d), want %v (%d)", chain, len(chain), want, len(want))
	}
	if len(chain) != 29 {
		t.Errorf("%d steps, want 29: 27 of the V and 2 of risk", len(chain))
	}
}

// a request with a process reference model: the chain is the longest of that
// model, with a level each for source code and object code coverage
//
//	Every model: its own levels - a model without SYS.3 has none in its chain -
//	and a test procedure beside the test case at each of its test levels.
//
// @implements TC_53@2.1.1
func Test_AProcessChainHasALevelForSourceAndObjectCode(t *testing.T) {

	for _, process := range Processes {
		chain, err := LongestChain(process.Name)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"sc1", "oc1"} {
			if !slices.Contains(chain, key) {
				t.Errorf("%s: the chain %v has no %s", process.Name, chain, key)
			}
		}
		cases := 0
		for _, key := range chain {
			if !strings.HasSuffix(key, "tc") {
				continue
			}
			cases++
			if !slices.Contains(chain, strings.TrimSuffix(key, "tc")+"tp") {
				t.Errorf("%s: the chain has the test case %s and no test procedure beside it", process.Name, key)
			}
		}
		if cases == 0 {
			t.Errorf("%s: no test case in the chain %v", process.Name, chain)
		}
		without, _ := LongestChain("")
		if process.Name == "automotive" && !slices.Equal(chain, without) {
			t.Errorf("automotive's chain %v is not the default %v", chain, without)
		}
		t.Logf("%-10s %d steps", process.Name, len(chain))
	}

	if _, err := LongestChain("no-such-process"); err == nil {
		t.Error("a process nobody knows has a chain")
	}
}
