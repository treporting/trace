//go:build unit

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/treporting/trace/reporter/routers"
	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

//
// Unit tests for the server entry point.
//
// run does the complete wiring and hands the finished router to serve. serve
// and exit are variables, so the tests below can run the entry point without
// binding a port and without ending the test process.
//

// stubServe replaces the server start for the duration of a test and reports
// what run handed over.
func stubServe(t *testing.T, err error) *struct {
	called  bool
	address string
	router  *fiber.App
} {
	t.Helper()

	record := &struct {
		called  bool
		address string
		router  *fiber.App
	}{}

	original := serve
	serve = func(router *fiber.App, address string) error {
		record.called = true
		record.address = address
		record.router = router
		return err
	}

	t.Cleanup(func() { serve = original })

	return record
}

// cleanModel empties the generated data before and after a test.
//
//	It waits for the filling first. run fills the source in a goroutine since
//	2026-10-14 and returns when the server stops, so the goroutine outlives
//	the test that started it - and emptying the tree while it is being filled
//	panics with "assignment to entry in nil map". Which is what happened, and
//	is why WaitForData exists.
func cleanModel(t *testing.T) {
	t.Helper()

	WaitForData()
	model.SyntheticData = model.SyntheticDataModel{}
	model.SetDataPending(false)

	t.Cleanup(func() {
		WaitForData()
		model.SyntheticData = model.SyntheticDataModel{}
		model.SetDataPending(false)
	})
}

// get ip and port
//
//	the environment variable SERVER_ADDRESS overrules the flag
func Test_getIpAndPort(t *testing.T) {

	tests := []struct {
		name     string
		env      string
		flagHost string
		want     string
	}{
		{
			name:     "flag is used when the environment is empty",
			env:      "",
			flagHost: "localhost:5005",
			want:     "localhost:5005",
		},
		{
			name:     "environment overrules the flag",
			env:      "0.0.0.0:8080",
			flagHost: "localhost:5005",
			want:     "0.0.0.0:8080",
		},
		{
			name:     "empty flag and empty environment",
			env:      "",
			flagHost: "",
			want:     "",
		},
		{
			name:     "environment is used for an empty flag",
			env:      "127.0.0.1:9000",
			flagHost: "",
			want:     "127.0.0.1:9000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			t.Setenv("SERVER_ADDRESS", tt.env)

			got := getIpAndPort(tt.flagHost)
			if got != tt.want {
				t.Errorf("getIpAndPort(%q) with SERVER_ADDRESS=%q = %q, want %q", tt.flagHost, tt.env, got, tt.want)
			}
		})
	}
}

// read the configuration from the command line
//
// @implements TC_106@2.2.1, TC_107@2.2.1
func Test_parseOptions(t *testing.T) {

	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{
			name: "defaults",
			args: nil,
			want: options{host: "localhost:5005", synthetic: "tiny"},
		},
		{
			name: "every flag given",
			args: []string{"-host", "0.0.0.0:8080", "-v", "-debug", "-synthetic", "small", "-fd", "data.json"},
			want: options{host: "0.0.0.0:8080", verbose: true, debug: true, synthetic: "small", dataFile: "data.json"},
		},
		{
			name: "reading from file instead of generating",
			args: []string{"-synthetic", "", "-fd", "data.json"},
			want: options{host: "localhost:5005", dataFile: "data.json"},
		},
		//	-fd alone reads: the default of -synthetic is cleared, or the
		//	tree it generates is written over the file - which it was until
		//	2026-10-23, and the case above needed the empty -synthetic to
		//	get round it
		{
			name: "reading from file, -fd alone",
			args: []string{"-fd", "data.json"},
			want: options{host: "localhost:5005", dataFile: "data.json"},
		},
		{
			name:    "unknown flag",
			args:    []string{"-does-not-exist"},
			wantErr: true,
		},
		//	one source and not two, see parseOptions
		{
			name: "a branch of an instance",
			args: []string{"-fo", "instance.json", "-branch", "testdata"},
			want: options{host: "localhost:5005",
				edgedbOptions: "instance.json", edgedbBranch: "testdata"},
		},
		{
			name:    "an instance and generated data",
			args:    []string{"-fo", "instance.json", "-synthetic", "tiny"},
			wantErr: true,
		},
		{
			name:    "an instance and a file",
			args:    []string{"-fo", "instance.json", "-fd", "data.json"},
			wantErr: true,
		},
		{
			name:    "a branch without an instance",
			args:    []string{"-branch", "testdata"},
			wantErr: true,
		},
	}

	//	-fo clears the default of -synthetic, and that is not cosmetic
	//
	//	-synthetic defaults to "tiny", so a reporter started with -fo alone used
	//	to generate a tree in prepareData and then have it overwritten by the
	//	branch. Both trees hold synthetic data of the same shape, so the only
	//	way to see it was the startup time - which is why the case is written
	//	down rather than left to the struct comparison above.
	t.Run("-fo leaves nothing for the generator to do", func(t *testing.T) {

		got, err := parseOptions([]string{"-fo", "instance.json"})
		if err != nil {
			t.Fatalf("parseOptions(-fo) error = %v", err)
		}
		if got.synthetic != "" {
			t.Errorf("synthetic = %q, want it empty: prepareData would generate a tree first",
				got.synthetic)
		}
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := parseOptions(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseOptions(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("parseOptions(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}

// the service starts recording warnings and errors, and nothing below
//
//	It started at ERROR until 2026-12-09, so no warning was ever recorded.
//	The text handler writes the time of each record.
//
// @implements TC_128@1.1.1
func Test_applyDefaultLogLevel(t *testing.T) {

	applyDefaultLogLevel()
	t.Cleanup(func() { model.SetLogLevel(slog.LevelInfo) })

	ctx := context.Background()
	if !model.GetLogger().Enabled(ctx, slog.LevelWarn) {
		t.Error("a warning is not recorded")
	}
	if !model.GetLogger().Enabled(ctx, slog.LevelError) {
		t.Error("an error is not recorded")
	}
	if model.GetLogger().Enabled(ctx, slog.LevelInfo) {
		t.Error("an info is recorded at the default level")
	}
}

// set the log level
//
//	the flags and the environment variable both raise the level
func Test_applyLogLevel(t *testing.T) {

	tests := []struct {
		name    string
		options options
		env     string
	}{
		{name: "no flag and no environment", options: options{}},
		{name: "verbose flag", options: options{verbose: true}},
		{name: "debug flag", options: options{debug: true}},
		{name: "environment INFO", options: options{}, env: "INFO"},
		{name: "environment DEBUG", options: options{}, env: "DEBUG"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			t.Setenv("LOG_LEVEL", tt.env)

			// the log level is global, applying it must not panic and must
			// leave the process usable for the tests that follow
			applyLogLevel(tt.options)
		})
	}
}

// fill the model
//
// @implements TC_105@1.3.1, TC_203@1.2.1
func Test_prepareData(t *testing.T) {

	t.Run("generate without writing", func(t *testing.T) {

		cleanModel(t)

		if err := prepareData(options{synthetic: "tiny"}); err != nil {
			t.Fatalf("prepareData() error = %v", err)
		}
		if len(model.SyntheticData.Organizations) == 0 {
			t.Error("no data was generated")
		}
	})

	t.Run("generate and write to file", func(t *testing.T) {

		cleanModel(t)

		dataFile := filepath.Join(t.TempDir(), "data.json")

		if err := prepareData(options{synthetic: "tiny", dataFile: dataFile}); err != nil {
			t.Fatalf("prepareData() error = %v", err)
		}
		if _, err := os.Stat(dataFile); err != nil {
			t.Errorf("the file was not written: %v", err)
		}
	})

	t.Run("writing to a missing directory fails", func(t *testing.T) {

		cleanModel(t)

		dataFile := filepath.Join(t.TempDir(), "no-such-directory", "data.json")

		if err := prepareData(options{synthetic: "tiny", dataFile: dataFile}); err == nil {
			t.Error("prepareData() error = nil, want an error for a path that cannot be written")
		}
	})

	t.Run("read back from file", func(t *testing.T) {

		cleanModel(t)

		dataFile := filepath.Join(t.TempDir(), "data.json")
		if err := prepareData(options{synthetic: "tiny", dataFile: dataFile}); err != nil {
			t.Fatalf("cannot prepare the fixture: %v", err)
		}

		if err := prepareData(options{dataFile: dataFile}); err != nil {
			t.Errorf("prepareData() error = %v", err)
		}
	})

	t.Run("reading a missing file fails", func(t *testing.T) {

		cleanModel(t)

		dataFile := filepath.Join(t.TempDir(), "does-not-exist.json")

		if err := prepareData(options{dataFile: dataFile}); err == nil {
			t.Error("prepareData() error = nil, want an error for a file that does not exist")
		}
	})

	t.Run("neither generating nor reading", func(t *testing.T) {

		cleanModel(t)

		if err := prepareData(options{}); err != nil {
			t.Errorf("prepareData() error = %v", err)
		}
		if len(model.SyntheticData.Organizations) != 0 {
			t.Error("data was generated although no format was given")
		}
	})
}

// build the rest-api
//
//	the router answers on the registered routes
func Test_newRouter(t *testing.T) {

	router := newRouter()

	tests := []struct {
		name       string
		method     string
		route      string
		wantStatus int
	}{
		{name: "health", method: http.MethodGet, route: "/api/v1/health", wantStatus: http.StatusOK},
		// /api/v1/events stood here until 2026-08-26 and now answers 404, which
		// the case below already covers for every route that does not exist
		{name: "unknown route", method: http.MethodGet, route: "/api/v1/does-not-exist", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			resp, err := router.Test(httptest.NewRequest(tt.method, tt.route, nil), -1)
			if err != nil {
				t.Fatalf("%s %s error = %v", tt.method, tt.route, err)
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("%s %s = status %d, want %d", tt.method, tt.route, resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

// the router offers exactly the operations of the REST API: the routes of the
// swagger blocks, and nothing besides them - no /favicon.ico, which a
// middleware answered until 2026-12-09
//
// @implements TC_206@3.1.1
func Test_newRouter_OffersExactlyTheOperations(t *testing.T) {

	router := newRouter()

	var offered []string
	seen := map[string]bool{}
	for _, route := range router.GetRoutes(true) {
		if route.Method == http.MethodHead || seen[route.Path] {
			continue
		}
		seen[route.Path] = true
		offered = append(offered, route.Path)
	}
	sort.Strings(offered)
	if want := routers.Operations(); !slices.Equal(offered, want) {
		t.Errorf("the router offers %v, the REST API names %v", offered, want)
	}

	for _, route := range []string{"/favicon.ico", "/api/v1/favicon.ico", "/"} {
		resp, err := router.Test(httptest.NewRequest(http.MethodGet, route, nil), -1)
		if err != nil {
			t.Fatalf("GET %s: %v", route, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", route, resp.StatusCode)
		}
	}
}

// each operation of rest-api-trace.json reads exactly the query keys rest-api-trace.json
// names for it
//
//	rest-api-trace.json lies in specs-and-deploy-product, which the build checks
//	out and names in ABOVE; without it the test is skipped, and in the CI it
//	fails. swaggerkeys holds each handler's reads to its block, both ways,
//	and with -api each block to rest-api-trace.json; it
//	ran by hand until 2026-12-09, and read 2 of 22 handlers off for a day
//	without anyone seeing it. Test_RouteKeysAreTheSwaggerKeys holds the keys
//	RefuseAnUnknownKey lets through to the same blocks.
//
// @implements TC_207@2.1.1
func Test_EveryOperationReadsTheKeysItNames(t *testing.T) {

	if testing.Short() {
		t.Skip("builds swaggerkeys")
	}
	above := os.Getenv("ABOVE")
	if above == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("ABOVE names no checkout of specs-and-deploy-product, so rest-api-trace.json cannot be read")
		}
		t.Skip("ABOVE names no checkout of specs-and-deploy-product with rest-api-trace.json")
	}
	api, err := filepath.Abs(filepath.Join(above, "architecture", "rest-api-trace.json"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "./reporter/cmd/swaggerkeys", "-api", api, "reporter") //nolint:gosec // the file of the repo above
	cmd.Dir = filepath.Join("..", "..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("swaggerkeys: %v\n%s", err, out)
	}
	t.Log(strings.TrimSpace(string(out)))
}

// configure and serve
func Test_run(t *testing.T) {

	t.Run("the router is handed to serve", func(t *testing.T) {

		cleanModel(t)
		record := stubServe(t, nil)
		t.Setenv("SERVER_ADDRESS", "")

		if err := run([]string{"-host", "localhost:5099", "-synthetic", "tiny"}); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if !record.called {
			t.Fatal("serve was not called")
		}
		if record.address != "localhost:5099" {
			t.Errorf("serve got address %q, want %q", record.address, "localhost:5099")
		}
		if record.router == nil {
			t.Error("serve got no router")
		}
	})

	t.Run("a bad command line is reported", func(t *testing.T) {

		cleanModel(t)
		record := stubServe(t, nil)

		if err := run([]string{"-does-not-exist"}); err == nil {
			t.Error("run() error = nil, want an error for an unknown flag")
		}
		if record.called {
			t.Error("serve was called although the command line is invalid")
		}
	})

	//	the port is opened whatever the data does
	//
	//	It used to be the other way round: prepareData ran first and a failure
	//	meant run returned an error and serve was never called. The server
	//	comes first since 2026-10-14, so a source that cannot be filled is no
	//	longer a reason not to listen - it is logged and the process ends, by
	//	exit from the goroutine.
	t.Run("the server is started before the data and a failure ends the process", func(t *testing.T) {

		cleanModel(t)
		record := stubServe(t, nil)

		var exited bool
		var exitCode int
		original := exit
		exit = func(code int) {
			exited = true
			exitCode = code
		}
		t.Cleanup(func() { exit = original })

		dataFile := filepath.Join(t.TempDir(), "does-not-exist.json")

		if err := run([]string{"-synthetic", "", "-fd", dataFile}); err != nil {
			t.Fatalf("run() error = %v, want none - the server started", err)
		}
		if !record.called {
			t.Error("serve was not called, so the port waits for the data again")
		}

		WaitForData()

		if !exited {
			t.Error("the data could not be filled and the process did not end")
		}
		if exited && exitCode != 1 {
			t.Errorf("exit code = %d, want 1", exitCode)
		}
	})

	//	and the source is pending until the filling says otherwise
	t.Run("the data is pending while it is being filled", func(t *testing.T) {

		cleanModel(t)
		stubServe(t, nil)

		if err := run([]string{"-synthetic", "tiny"}); err != nil {
			t.Fatalf("run() error = %v", err)
		}

		//	run has returned and the goroutine may or may not be done, so what
		//	is held here is the two ends: pending is set by run itself, and
		//	cleared only by the filling.
		WaitForData()
		if model.DataIsPending() {
			t.Error("the data was filled and the source still says pending")
		}
	})

	t.Run("a failing server is reported", func(t *testing.T) {

		cleanModel(t)
		stubServe(t, errors.New("port is in use"))

		if err := run([]string{"-synthetic", "tiny"}); err == nil {
			t.Error("run() error = nil, want the error of the server")
		}
	})
}

// start the server
//
//	the default implementation of serve really listens. The test binds
//	127.0.0.1 on a port assigned by the operating system and shuts the
//	server down again, so nothing outside the machine is touched.
func Test_serve(t *testing.T) {

	router := fiber.New(fiber.Config{DisableStartupMessage: true})

	stopped := make(chan error, 1)
	go func() {
		stopped <- serve(router, "127.0.0.1:0")
	}()

	// Shutdown reports an error as long as the server is not up yet
	var err error
	for i := 0; i < 500; i++ {
		time.Sleep(10 * time.Millisecond)
		if err = router.Shutdown(); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatalf("the server did not come up: %v", err)
	}

	if err := <-stopped; err != nil {
		t.Errorf("serve() error = %v", err)
	}
}

// the entry point
func Test_main(t *testing.T) {

	originalArgs := os.Args
	originalExit := exit
	t.Cleanup(func() {
		os.Args = originalArgs
		exit = originalExit
	})

	tests := []struct {
		name       string
		args       []string
		serveErr   error
		wantExited bool
	}{
		{
			name:       "a server that stops cleanly does not end the process",
			args:       []string{"reporter-trace", "-synthetic", "tiny"},
			wantExited: false,
		},
		{
			name:       "a failing server ends the process",
			args:       []string{"reporter-trace", "-synthetic", "tiny"},
			serveErr:   errors.New("port is in use"),
			wantExited: true,
		},
		{
			name:       "a bad command line ends the process",
			args:       []string{"reporter-trace", "-does-not-exist"},
			wantExited: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			cleanModel(t)
			stubServe(t, tt.serveErr)

			var exited bool
			var exitCode int
			exit = func(code int) {
				exited = true
				exitCode = code
			}

			os.Args = tt.args

			main()

			if exited != tt.wantExited {
				t.Fatalf("process ended = %v, want %v", exited, tt.wantExited)
			}
			if tt.wantExited && exitCode != 1 {
				t.Errorf("exit code = %d, want 1", exitCode)
			}
		})
	}
}
