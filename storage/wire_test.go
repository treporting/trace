package storage

import (
	"strings"
	"testing"

	"github.com/geldata/gel-go/geltypes"
)

// Over the REST API an object keeps what the json of the type leaves out -
// the id, the digest - and loses its links, which go as pairs of ids; a
// field the type does not know is refused.
//
// @verifies SR_112@1.1.1
func Test_Wire_EveryFieldAStoreKeeps(t *testing.T) {

	id, err := geltypes.ParseUUID("01000000-0000-0000-0000-000000000007")
	if err != nil {
		t.Fatal(err)
	}
	sent := []*EdgedbTest{{ID: id, ObjectKey: "TC_1", Level: "r5tc", Digest: "d1", SourceIDs: "SR_1@1.1.1",
		TestFor: []*EdgedbRequirement{{ObjectKey: "SR_1"}}}}
	data, err := MarshalStored(sent)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "testFor") {
		t.Errorf("a link went as a field: %s", data)
	}
	got, err := UnmarshalStored[EdgedbTest](data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != id || got[0].Digest != "d1" || got[0].ObjectKey != "TC_1" ||
		got[0].SourceIDs != "SR_1@1.1.1" || got[0].TestFor != nil {
		t.Errorf("got %+v", got)
	}

	if _, err := UnmarshalStored[EdgedbTest]([]byte(`[{"object_kee": "TC_1"}]`)); err == nil {
		t.Error("a field the type does not know is taken")
	}
}
