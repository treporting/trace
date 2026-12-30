//go:build unit

package extract

import (
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"
	"github.com/treporting/trace/reporter/routers"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The storage the configuration names, written the same way in every mode:
// two runs, the repository of the rproject and then that of a subsystem
// delivered into its release, as an import of process & tools makes them.

// A configuration naming sqlite:<file> has the runs write that file, which a
// reporter then reads: no -fo, no gel.
//
// @implements TC_50@1.1.1, TC_52@1.1.1
func Test_Storage_TheSqliteFileTheConfigurationNames(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	got := strings.Join(keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + file}), "\n")
	t.Log("\n" + got)
	for _, want := range []string{
		"release treporting/process & tools/T046",
		"library process & tools/tools/T046.0",
		"head 0 r1 PROC",
		"head 3 r5tc SwVal",
		`requirement PROC_1@1.1.1 r1 process & tools T046  priority="" mpriority= child=TOOL_1`,
		`requirement TOOL_1@1.1.1 r2 process & tools T046  priority="Priority = high" mpriority=high child=SR_1 child=SR_2`,
		"requirement SR_1@1.1.1 r5 tools T046 T046.0",
		"code=check/check.go@Check test=TC_1/r5tc/TestCheck:Status = passed " +
			"test=check/check_test.go@TestCheck/r5tp/TestCheck:Status = passed",
		"requirement SR_2@1.1.1 r5 tools T046 T046.0",
		"test=check/check_test.go@TestReport/r5tp/TestReport:Status = failed",
		"counts {Requirements:4 Testcases:1 Testprocedures:2 Testresults:2 Hazards:0 Normatives:0 Codes:1 Artifacts:7}",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in what the file holds", want)
		}
	}
}

// A configuration naming reporter:<url> has the runs hand everything to the
// reporter there, which keeps it in its storage: what it keeps is what the
// runs keep in a sqlite file of their own.
//
// @implements TC_53@1.1.1
func Test_Storage_ARunningReporterTheConfigurationNames(t *testing.T) {

	behind := filepath.Join(t.TempDir(), "reporter.db")
	store, err := sqlstore.Open(sqlite.Open(behind), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	extractInto(t, withTests+"storage: reporter:"+reporterOn(t, store)+"\n", "", "", false)
	handed := keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + behind})

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)
	direct, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direct.Close() })
	written := keptIn(t, sqlstore.Source{Store: direct, Name: "sqlite:" + file})

	if len(written) < 10 {
		t.Fatalf("the file holds next to nothing:\n%v", written)
	}
	if !slices.Equal(handed, written) {
		t.Errorf("the reporter keeps\n%s\n\nthe file\n%s", strings.Join(handed, "\n"), strings.Join(written, "\n"))
	}
}

// reporterOn is the address of a reporter's routes of an import, writing
// into store, for the length of the test.
func reporterOn(t *testing.T, store storages.Import) string {
	t.Helper()

	routers.SetImportStore(store)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	routers.RouteImport(app)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() {
		_ = app.Shutdown()
		routers.SetImportStore(nil)
	})
	return "http://" + listener.Addr().String()
}

// A configuration naming neither gel nor sqlite is refused, and so is gel
// without the file of its instance; sqlite with no file says that it is missing.
//
// @implements TC_25@1.1.1, TC_51@1.1.1
func Test_Storage_AModeNotKnownIsRefused(t *testing.T) {

	for storage, says := range map[string]string{
		"pg:trace":                       "gel, sqlite:<file> or reporter:<url>",
		"file:trace.json":                "gel, sqlite:<file> or reporter:<url>",
		"sqlite:":                        "names no file",
		"reporter:reporter.example:8080": "names no address",
	} {
		e := &extractor{kept: map[string]*document{}}
		//	quoted: a bare sqlite: would be a mapping, refused before the mode is read
		answer := e.handle(process.Request{Op: "hello", Project: "tools", Repository: "tools",
			Configuration: []byte(processAndTools + "storage: \"" + storage + "\"\n")})
		if !strings.Contains(answer.Error, says) {
			t.Errorf("storage %s: error %q, want %q", storage, answer.Error, says)
		}
	}
	e := greeted(t)
	if _, _, err := open(e.config, "", "", false); err == nil {
		t.Error("gel is opened without -fo")
	}
}
