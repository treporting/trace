//go:build unit && perf

// The data set of each size handed to a running reporter-trace over the REST
// API, and what its storage holds compared with the same data set in memory.
//
//	Behind the tags unit and perf, as the test of the sqlite file: no run of
//	the CI sets perf. The reporter answers on a port of this machine with the
//	routes of reporter-trace, and keeps what it is handed in a sqlite file. It
//	is run by hand:
//
//	  go test -tags unit,perf -timeout 0 -run Test_HandsEachSize ./storage/cmd/writesynthetic
package main

import (
	"io"
	"net"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/reporter/routers"
	"github.com/treporting/trace/storage/sqlstore"
)

// the address of a reporter that keeps what it is handed in the sqlite file,
// for the length of the test
func reporterOn(t *testing.T, path string) string {
	t.Helper()

	store, err := sqlstore.Open(sqlite.Open(path), false)
	if err != nil {
		t.Fatalf("Open %s: %v", path, err)
	}
	routers.SetImportStore(store)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(routers.RefuseAnUnknownKey)
	routers.RouteImport(app)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() {
		_ = app.Shutdown()
		routers.SetImportStore(nil)
		_ = store.Close()
	})
	return "http://" + listener.Addr().String()
}

// a data set of each size, e.g. small, medium, large, handed to a running
// reporter-trace over the REST API: its storage hands back every object and
// every link of it, the same as the data set in memory
//
// @implements TC_83@1.1.1
func Test_HandsEachSizeToARunningReporter(t *testing.T) {

	for _, format := range []string{"small", "medium", "large"} {
		t.Run(format, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), format+".db")
			if err := run([]string{"-format", format, "-rest", reporterOn(t, path)}, io.Discard); err != nil {
				t.Fatalf("run: %v", err)
			}
			sameAnswers(t, memoryOf(t, format), sqliteSource(t, path), false)
		})
	}
}
