package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"log/slog"

	slogfiber "github.com/samber/slog-fiber"

	"sort"
	"strconv"

	generator "github.com/treporting/trace/generator"
	routers "github.com/treporting/trace/reporter/routers"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"

	"gorm.io/driver/sqlite"
)

// serve starts the http server.
//
//	it is a variable so a test can exercise the wiring without binding a
//	port
var serve = func(router *fiber.App, address string) error {
	model.GetLogger().Info("listening", "address", address)
	return router.Listen(address)
}

// exit ends the process.
//
//	it is a variable so a test can observe the failure path of main
var exit = os.Exit

// dataFilled is closed when the filling of the source has finished.
//
//	run returns as soon as the server stops, and the filling is a goroutine
//	that outlives it. In the process that does not matter - nothing else
//	touches the source and it ends with the process - but a caller that wants
//	to know has no way to ask, and a test that empties the generated tree
//	after run returned writes into a map the goroutine is still filling.
//	Which is a panic, and it is how this channel came to be.
//
//	Set by run, closed by the goroutine whichever way it went.
//
//	It starts closed, so a caller that asks before any run has happened is
//	told the truth - there is nothing being filled - rather than waiting for
//	a goroutine that does not exist. It blocked the whole test binary when it
//	started open.
var dataFilled = alreadyFilled()

func alreadyFilled() chan struct{} {

	filled := make(chan struct{})
	close(filled)
	return filled
}

// WaitForData blocks until the filling of the source has finished.
//
//	For a caller that has to know the source is settled - a test, today. The
//	requests do not wait: they are refused while it is pending, see
//	RefuseWhileDataIsPending.
func WaitForData() {

	<-dataFilled
}

// options holds the configuration read from the command line
type options struct {
	host      string
	verbose   bool
	debug     bool
	synthetic string
	dataFile  string

	//	the configuration the generator builds -synthetic from,
	//	configuration.yaml of the generator where none is named
	configurationFile string

	//	a sqlite file to read the data from, per request - written by
	//	the generator into a sqlite file, see storage/sqlstore
	sqliteFile string

	//	the instance to read the "edgedb" source from
	//
	//	The options file names the instance and holds its password, so it lives
	//	outside the repository; which branch to read is a decision of the run,
	//	the way it is for the generator. Without them the edgedb source is
	//	answered 422 rather than answered from the generated tree - see
	//	dataFor.
	edgedbOptions string
	edgedbBranch  string
}

func main() {

	if err := run(os.Args[1:]); err != nil {
		model.GetLogger().Error(err.Error())
		exit(1)
	}
}

// run configures the service from the given arguments and serves it until
// the server stops.
//
// @implements SR_64@1.2.1, SR_92@1.2.1
func run(args []string) error {

	//
	// logging
	model.GetLogger().Info(routers.BuildLine())
	applyDefaultLogLevel()

	//
	// define and handle flags
	options, err := parseOptions(args)
	if err != nil {
		return err
	}

	//
	// flag based initialization
	applyLogLevel(options)

	//
	// the port first, the data after it
	//
	//	prepareData ran here until 2026-10-14 and the port opened behind it.
	//	Generating the small preset is two seconds on a developer's machine
	//	and long enough on an instance woken from sleep that the viewer
	//	loads, makes its one call, fails, and shows its initial state - which
	//	looks finished. See RefuseWhileDataIsPending, which is what answers
	//	for as long as this runs.
	//
	//	The goroutine does not hand its error back: nothing is listening by
	//	then. A source that cannot be filled is logged and the process ends,
	//	the way it ended before - a server answering 503 forever would be a
	//	service that is up and useless, and a host would keep it running.
	model.SetDataPending(true)

	address := getIpAndPort(options.host)
	model.GetLogger().Info("running server on port " + address)

	filled := make(chan struct{})
	dataFilled = filled

	go func() {
		defer close(filled)

		if err := prepareData(options); err != nil {
			model.GetLogger().Error("cannot prepare the data: " + err.Error())
			exit(1)
			return
		}

		//
		// which data this process answers from, said once at the start and
		// answered by /api/v1/version for as long as it runs
		model.GetLogger().Info("data = " + model.Data.Describe())

		//	last, and after everything the filling wrote: this store is what
		//	makes those writes visible to the requests it lets through
		model.SetDataPending(false)
	}()

	return serve(newRouter(), address)
}

// read the configuration from the command line
//
// @implements SR_56@3.1.1, SR_68@2.1.1
func parseOptions(args []string) (options, error) {

	var thisOptions options

	flags := flag.NewFlagSet("reporter-trace", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	flags.StringVar(&thisOptions.host, "host", "localhost:5005", "server ip and port")
	flags.BoolVar(&thisOptions.verbose, "v", false, "verbose output")
	flags.BoolVar(&thisOptions.debug, "debug", false, "debug output")
	flags.StringVar(&thisOptions.synthetic, "synthetic", "tiny", "use synthetic data: small, medium, large, big")
	flags.StringVar(&thisOptions.dataFile, "fd", "", "file for synthetic data")
	flags.StringVar(&thisOptions.configurationFile, "configuration", "", "configuration of the generator, the sizes -synthetic names among it, instead of the one built in")
	flags.StringVar(&thisOptions.sqliteFile, "sqlite", "", "sqlite file to read the data from, per request")
	flags.StringVar(&thisOptions.edgedbOptions, "fo", "", "options file of a gel instance, to read the data from a branch")
	flags.StringVar(&thisOptions.edgedbBranch, "branch", "", "branch to read, instead of the one the options file names")

	if err := flags.Parse(args); err != nil {
		return thisOptions, fmt.Errorf("cannot parse the command line: %w", err)
	}

	//	exactly one source, said at the command line
	//
	//	A reporter answers from generated data, from the json file that data was
	//	written to, from a branch of a gel instance or from a sqlite file - one
	//	of them, for the life of the process. Which one was a parameter of the request for a
	//	few hours on 2026-10-12 and is a decision of the run again.
	//
	//	-synthetic together with -fd is the one pair that is not a conflict:
	//	-fd is a write target there and a read source only on its own. -fo is a
	//	conflict with either, and had to be, because -synthetic defaults to
	//	"tiny" - a reporter started against an instance would otherwise have
	//	generated a tree first and then overwritten it, and the generated data
	//	is close enough to what the branch holds that nothing would have shown.
	given := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { given[f.Name] = true })

	switch {
	case given["fo"] && (given["synthetic"] || given["fd"]):
		return thisOptions, fmt.Errorf(
			"-fo reads a gel branch, so -synthetic and -fd have nothing to say: give one source")

	case given["sqlite"] && (given["fo"] || given["synthetic"] || given["fd"]):
		return thisOptions, fmt.Errorf(
			"-sqlite reads a sqlite file, so -fo, -synthetic and -fd have nothing to say: give one source")

	case given["branch"] && !given["fo"]:
		return thisOptions, fmt.Errorf("-branch names a branch of the instance -fo gives, which is missing")

	case given["fo"], given["sqlite"]:
		//	the default of -synthetic, which nothing asked for
		thisOptions.synthetic = ""

	case given["fd"] && !given["synthetic"]:
		//	-fd alone reads the file, and the default of -synthetic must not
		//	generate a tree first: until 2026-10-23 it did, wrote that tiny
		//	tree over the file it was asked to read, and the read below was
		//	never reached
		thisOptions.synthetic = ""
	}

	return thisOptions, nil
}

// the level the service starts at: warnings and errors
//
//	WARN since 2026-12-09. It was ERROR, which dropped every warning
//	the service writes - a request that read nothing, a slow one - though the
//	requirement asks for each warning with its time and its cause.
func applyDefaultLogLevel() {
	model.GetLogger().Info("logLevel = 'WARN'")
	model.SetLogLevel(slog.LevelWarn)
}

// set the log level from the flags, the environment overrules nothing but
// adds to them
func applyLogLevel(thisOptions options) {

	if thisOptions.verbose || os.Getenv("LOG_LEVEL") == "INFO" {
		model.SetLogLevel(slog.LevelInfo)
		model.GetLogger().Info("change logLevel to 'INFO'")
	}

	if thisOptions.debug || os.Getenv("LOG_LEVEL") == "DEBUG" {
		model.SetLogLevel(slog.LevelDebug)
		model.GetLogger().Info("change logLevel to 'DEBUG'")
	}
}

// fill the model
//
//	One of three, see parseOptions: a branch of a gel instance, or generated
//	data optionally written to file, or that file read back.
//
// @implements SR_56@3.1.1, SR_90@2.1.1
func prepareData(thisOptions options) error {

	if thisOptions.edgedbOptions != "" {
		return prepareEdgedbData(thisOptions)
	}

	if thisOptions.sqliteFile != "" {
		return prepareSqliteData(thisOptions)
	}

	if thisOptions.synthetic != "" {

		start := time.Now()

		if thisOptions.configurationFile != "" {
			if err := generator.UseConfigurationFile(thisOptions.configurationFile); err != nil {
				return err
			}
		}

		model.GetLogger().Info("create synthetic test data in memory")
		generator.CreateSyntheticData(thisOptions.synthetic, &model.SyntheticData)
		model.Data = model.Memory{From: "mem=" + thisOptions.synthetic}

		if thisOptions.dataFile != "" {

			model.GetLogger().Info("write synthetic test data to file = " + thisOptions.dataFile)
			if err := model.SyntheticData.Write(thisOptions.dataFile); err != nil {
				return err
			}
		}

		model.GetLogger().Info("duration = " + time.Since(start).String())

		reportUnmappedLevels()
		return nil
	}

	if thisOptions.dataFile != "" {

		model.GetLogger().Info("read synthetic test data from file = " + thisOptions.dataFile)

		if err := model.SyntheticData.Read(thisOptions.dataFile); err != nil {
			return err
		}
		model.Data = model.Memory{From: "file=" + thisOptions.dataFile}
		reportUnmappedLevels()
		return nil
	}

	return nil
}

// fill the tree from a branch of a gel instance
//
//	Read once at startup and not per request: a whole branch is eight reads of
//	the objects and three of the links, seconds rather than milliseconds, and
//	the routes are written against a tree in memory from end to end. A query
//	per route is the shape for real volumes and a different piece of work.
//
//	It fills the same model.SyntheticData that the generator and the file fill.
//	Called only from prepareData, which has already established that this is
//	the chosen source; the guard below is what makes it safe to call directly
//	from a test.
//
// @implements SR_56@3.1.1
func prepareEdgedbData(thisOptions options) error {

	if thisOptions.edgedbOptions == "" {
		return nil
	}

	model.GetLogger().Info("answer from the gel instance named in " + thisOptions.edgedbOptions)

	storage := model.New(thisOptions.verbose)
	if err := storage.InitDatabases(thisOptions.edgedbOptions, thisOptions.edgedbBranch); err != nil {
		return fmt.Errorf("cannot reach the instance: %w", err)
	}

	//	a connection and not a tree
	//
	//	The branch was read here in full and assigned to model.SyntheticData
	//	until 2026-10-12 - 4.016 s for the small branch, 279 MB in memory, and
	//	a reporter that served whatever the branch held when it started. The
	//	routes read per request now, so what changes in the branch is answered
	//	without a restart.
	//
	//	One read stays: the connection is tested, so an instance that cannot be
	//	reached still keeps the process from starting rather than turning every
	//	route into a 503. A reporter that has no source has nothing to serve.
	model.Data = model.NewBranch(storage)
	routers.SetImportStore(storage)

	reportUnmappedLevels()

	return nil
}

// read the data from a sqlite file, per request, the way a gel branch is read
//
//	The file has to be there: opening a missing one would create it, empty,
//	and a reporter answering an empty store looks like one that works.
//
// @implements SR_58@2.1.1
func prepareSqliteData(thisOptions options) error {

	if _, err := os.Stat(thisOptions.sqliteFile); err != nil {
		return fmt.Errorf("no sqlite file to read: %w", err)
	}
	model.GetLogger().Info("answer from the sqlite file " + thisOptions.sqliteFile)

	store, err := sqlstore.Open(sqlite.Open(thisOptions.sqliteFile), false)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", thisOptions.sqliteFile, err)
	}
	model.Data = sqlstore.Source{Store: store, Name: "sqlite:" + thisOptions.sqliteFile}
	routers.SetImportStore(store)

	reportUnmappedLevels()
	return nil
}

// reportUnmappedLevels says, per rproject, which levels of its data
// its head does not name.
//
//	Every object of such a level resolves to no column, so it is in no table,
//	chart or filter, and nothing else would say so. Logged as an error and not
//	a refusal to start: the rest of the data is still answered right, and
//	/configuration carries the same list for the project a client chose. An
//	error and not a warning because the reporters log at ERROR by default, and
//	a warning would be dropped exactly where it is needed.
//
// @implements SR_67@1.2.1
func reportUnmappedLevels() {

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		model.GetLogger().Error("cannot check the levels against the heads: " + err.Error())
		return
	}

	for _, organization := range organizations {
		for _, rproject := range organization.RProjects {

			columns, err := model.Data.Header(organization.Name, rproject.Name)
			if err != nil {
				model.GetLogger().Error("cannot read the head of " + organization.Name + "/" + rproject.Name + ": " + err.Error())
				continue
			}
			counted, err := model.Data.LevelCounts(organization.Name, rproject.Name)
			if err != nil {
				model.GetLogger().Error("cannot count the levels of " + organization.Name + "/" + rproject.Name + ": " + err.Error())
				continue
			}

			unmapped := model.Head(columns).UnmappedLevels(counted)
			levels := make([]string, 0, len(unmapped))
			for level := range unmapped {
				levels = append(levels, level)
			}
			sort.Strings(levels)
			for _, level := range levels {
				model.GetLogger().Error("level not in the head: organization = " + organization.Name +
					", rproject = " + rproject.Name + ", level = " + level +
					", objects = " + strconv.Itoa(unmapped[level]))
			}
		}
	}
}

// build the rest-api
//
// @implements SR_109@2.1.1
func newRouter() *fiber.App {

	//	without fiber's banner: eight lines past the logger, the one output of
	//	the service that was not a log line. The address it named is logged
	//	at INFO in serve, since 2026-12-10.
	router := fiber.New(fiber.Config{DisableStartupMessage: true})

	// let use fiber the middleware logger
	router.Use(slogfiber.New(model.GetLogger()))
	router.Use(recover.New())

	//	every refusal recorded with its reason, the ones below included - see
	//	LogRefusals
	router.Use(routers.LogRefusals)

	//	before every route, because it stands between a request and the source
	//	- see RefuseWhileDataIsPending
	router.Use(routers.RefuseWhileDataIsPending)

	//	no route that answers one release answers for every one - see
	//	RefuseAStarRelease
	router.Use(routers.RefuseAStarRelease)

	//	a key the route does not read is refused, not ignored - see
	//	RefuseAnUnknownKey
	router.Use(routers.RefuseAnUnknownKey)

	//
	// static
	//
	// health
	router.Get("/api/v1/health", routers.GetHealth)
	router.Get("/api/v1/version", routers.GetVersion)
	//
	// for configuration
	router.Put("/api/v1/configuration", routers.GetConfiguration)
	router.Get("/api/v1/configuration/artefacts", routers.GetArtefacts)
	router.Get("/api/v1/configuration/projects", routers.GetProjects)
	router.Get("/api/v1/configuration/baselines", routers.GetBaselines)
	router.Get("/api/v1/configuration/functions", routers.GetFunctions)
	router.Get("/api/v1/configuration/safety", routers.GetSafety)
	router.Get("/api/v1/configuration/components", routers.GetComponentList)
	router.Get("/api/v1/configuration/features", routers.GetFeatures)
	router.Get("/api/v1/configuration/priorities", routers.GetPriorities)
	router.Get("/api/v1/configuration/systems", routers.GetSystems)
	//
	// requirements
	router.Get("/api/v1/requirements/features", routers.GetRequirementsForFeature)
	//
	// maturity
	router.Get("/api/v1/maturity/features", routers.GetMaturity)
	router.Get("/api/v1/maturity/states", routers.GetStates)
	router.Get("/api/v1/maturity/components", routers.GetComponentStates)
	router.Get("/api/v1/maturity/requirements", routers.GetRequirements)
	router.Get("/api/v1/maturity/compliance", routers.GetCompliance)
	router.Get("/api/v1/maturity/compliance/states", routers.GetComplianceStates)
	//
	// import: what an extractor hands, kept in the storage
	// answered from - see routers/import.go
	routers.RouteImport(router)
	//

	return router
}

// get ip and port
// os.Getenv("SERVER_ADDRESS") overwrites flagPort
//
// @implements SR_68@2.1.1
func getIpAndPort(flagHost string) string {

	host := os.Getenv("SERVER_ADDRESS")
	if host == "" {
		host = flagHost
	}

	return host
}
