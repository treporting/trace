//go:build unit

package main

import (
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// a text of more than 100 characters, and its first 100
var (
	longText  = "hand every requirement with its title " + strings.Repeat("0123456789", 8)
	longFirst = longText[:100]
)

// A requirement whose file holds a title is handed with that title, one whose
// file holds none with the first 100 characters of its text.
//
// @implements TC_72@1.1.1
func Test_RequirementsOf_TheTitleAsHeldOrFromTheText(t *testing.T) {

	e := &extractor{}
	document := &document{modulePath: "requirements/software-requirements.yaml", sources: map[string][]string{}}
	list := []Requirement{
		{ObjectKey: "SR_1", ObjectText: longText, ObjectTitle: "the title as held"},
		{ObjectKey: "SR_2", ObjectText: longText},
	}
	if err := e.requirementsOf(document, list, "r5", "T001"); err != nil {
		t.Fatal(err)
	}
	if len(document.requirements) != 2 {
		t.Fatalf("%d requirements, want 2", len(document.requirements))
	}
	if got := document.requirements[0].ObjectTitle; got != "the title as held" {
		t.Errorf("SR_1 holds a title and is handed with %q", got)
	}
	if got := document.requirements[1].ObjectTitle; got != longFirst {
		t.Errorf("SR_2 holds none and is handed with %q, want %q", got, longFirst)
	}
}

// A test case whose file holds no title is handed with the first 100
// characters of its text.
//
// @implements TC_73@1.1.1
func Test_TestcasesOf_TheTitleFromTheText(t *testing.T) {

	e := &extractor{}
	document := &document{modulePath: "testcases/software.yaml", targets: map[string][]string{}}
	file := File{Level: "r5tc", Testcases: []Testcase{{ObjectKey: "TC_1", ObjectText: longText}}}
	if err := e.testcasesOf(document, file, "T001"); err != nil {
		t.Fatal(err)
	}
	if got := document.testcases[0].ObjectTitle; got != longFirst {
		t.Errorf("TC_1 is handed with %q, want %q", got, longFirst)
	}
}

// A test procedure and a test result, whose files hold no title, are handed
// with the first 100 characters of their text: the runs write them into a
// sqlite file, and each row of the file holds its title.
//
// @implements TC_73@1.1.1
func Test_Storage_TheTitleOfAProcedureAndAResult(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)

	opened, err := gorm.Open(sqlite.Open(file), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db, err := opened.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	for table, query := range map[string]string{
		"test":       "SELECT object_key, level, object_text, object_title FROM test",
		"testresult": "SELECT object_key, level, object_text, object_title FROM testresult",
	} {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		seen := 0
		for rows.Next() {
			var key, level, text, title string
			if err := rows.Scan(&key, &level, &text, &title); err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(level, "tp") && !strings.HasSuffix(level, "tr") {
				continue
			}
			seen++
			if want := titleOf("", text); title != want || title == "" {
				t.Errorf("%s %s is handed with the title %q, want %q", level, key, title, want)
			}
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		if seen == 0 {
			t.Errorf("no test procedure or test result in %s", table)
		}
	}
}

// A text of 100 characters is the title whole, one of 101 characters with
// umlauts its first 100 characters, no character cut in two.
//
// @implements TC_74@1.1.1
func Test_TitleOf_HundredCharactersNotBytes(t *testing.T) {

	hundred := strings.Repeat("a", 100)
	umlauts := strings.Repeat("ä", 99) + "öü"

	if got := titleOf("", hundred); got != hundred {
		t.Errorf("a text of 100 characters gives %q, want it whole", got)
	}
	got := titleOf("", umlauts)
	if want := strings.Repeat("ä", 99) + "ö"; got != want {
		t.Errorf("a text of 101 characters gives %q, want %q", got, want)
	}
	if n := len([]rune(got)); n != 100 {
		t.Errorf("the title has %d characters, want 100", n)
	}
	if !strings.HasSuffix(got, "ö") || strings.ContainsRune(got, '\uFFFD') {
		t.Errorf("a character is cut in two: %q", got)
	}
}
