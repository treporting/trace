// Command writesynthetic writes a data set generated in the size named into a
// store, for a reporter-trace to answer from it, or hands it to a running
// reporter-trace.
//
// usage: writesynthetic -format <size> [-configuration <file>]
//
//	(-sqlite <file> | -fo <options file> -branch <branch> | -rest <url>)
//
//	-format         the size, a preset of the configuration, e.g. tiny, small,
//	                medium, large
//	-configuration  the configuration of the generator, instead of the one
//	                built in
//	-sqlite         the sqlite file to write, created where it does not exist
//	-fo             the options file of the gel instance to write
//	-branch         the branch of that instance to write, instead of the one
//	                the options file names
//	-rest           the address of a running reporter-trace to hand it to,
//	                e.g. http://localhost:8086, which keeps it in its storage
//
// One store per run. A file or a branch has to be empty: one that holds data
// already is refused and left as it was. The reporter reads it with the same
// options, e.g.
//
//	go run ./storage/cmd/writesynthetic -format small -sqlite small.db
//	go run ./reporter/cmd/reporter-trace -sqlite small.db
//
//	go run ./storage/cmd/writesynthetic -format small -fo gel.json -branch small
//	go run ./reporter/cmd/reporter-trace -fo gel.json -branch small
//
// A running reporter keeps what it is handed in the storage it was started
// with, a sqlite file or a gel branch:
//
//	go run ./reporter/cmd/reporter-trace -sqlite small.db
//	go run ./storage/cmd/writesynthetic -format small -rest http://localhost:8086
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// options are the command line of one run
type options struct {
	format        string
	configuration string
	sqliteFile    string
	gelOptions    string
	gelBranch     string
	reporter      string
}

// parse reads the command line; a size the configuration has no preset of is
// refused before anything is generated
func parse(args []string, out io.Writer) (options, error) {

	var o options
	flags := flag.NewFlagSet("writesynthetic", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.StringVar(&o.format, "format", "", "the size, a preset of the configuration, e.g. tiny, small, medium, large")
	flags.StringVar(&o.configuration, "configuration", "", "the configuration of the generator, instead of the one built in")
	flags.StringVar(&o.sqliteFile, "sqlite", "", "the sqlite file to write, created where it does not exist")
	flags.StringVar(&o.gelOptions, "fo", "", "the options file of the gel instance to write")
	flags.StringVar(&o.gelBranch, "branch", "", "the branch of that instance to write, instead of the one the options file names")
	flags.StringVar(&o.reporter, "rest", "", "the address of a running reporter-trace to hand it to, e.g. http://localhost:8086")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if flags.NArg() > 0 {
		return o, fmt.Errorf("no argument is taken beside the options: %v", flags.Args())
	}
	if o.format == "" {
		return o, errors.New("-format names no size, e.g. -format small")
	}
	given := 0
	for _, store := range []string{o.sqliteFile, o.gelOptions, o.reporter} {
		if store != "" {
			given++
		}
	}
	switch {
	case given > 1:
		return o, errors.New("-sqlite writes a sqlite file, -fo a gel branch and -rest a running reporter: give one")
	case given == 0:
		return o, errors.New("no store to write: -sqlite <file>, -fo <options file> or -rest <url>")
	case o.gelBranch != "" && o.gelOptions == "":
		return o, errors.New("-branch names a branch of the instance -fo names, and -fo is not given")
	}
	return o, nil
}

// run generates the data set of one size and writes it
func run(args []string, out io.Writer) error {

	o, err := parse(args, out)
	if err != nil {
		return err
	}
	data, err := generated(o.format, o.configuration)
	if err != nil {
		return err
	}
	if o.sqliteFile != "" {
		return writeSqlite(o.sqliteFile, data, out)
	}
	if o.reporter != "" {
		return writeRest(o.reporter, data, out)
	}
	gel := storage.New(false)
	if err := gel.InitDatabases(o.gelOptions, o.gelBranch); err != nil {
		return fmt.Errorf("cannot connect to the instance %s names: %w", o.gelOptions, err)
	}
	branch := o.gelBranch
	if branch == "" {
		branch = "of " + o.gelOptions
	}
	return writeGel(gel, branch, data, out)
}

// generated is the data set of the size named, by the configuration named or
// the one built in
func generated(format, configuration string) (storage.SyntheticDataModel, error) {

	var data storage.SyntheticDataModel
	if configuration != "" {
		if err := generator.UseConfigurationFile(configuration); err != nil {
			return data, err
		}
	}
	sizes, known := generator.PresetSizes(format)
	if !known {
		return data, fmt.Errorf("-format %q: the configuration has no preset of this size", format)
	}
	generator.CreateSyntheticDataWith(sizes, &data)
	return data, nil
}

// writeSqlite writes the data set whole into the sqlite file, which has to
// hold no data yet
//
//	Store.Write refuses a store that holds rows already, so a file written
//	before keeps what it holds.
//
// @implements SR_60@1.1.1
func writeSqlite(path string, data storage.SyntheticDataModel, out io.Writer) error {

	start := time.Now()
	store, err := sqlstore.Open(sqlite.Open(path), false)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", path, err)
	}
	defer func() { _ = store.Close() }()

	written, err := store.Write(data)
	if err != nil {
		return fmt.Errorf("cannot write %s: %w", path, err)
	}
	rows := 0
	for _, n := range written {
		rows += n
	}
	_, err = fmt.Fprintf(out, "%s: %d rows, %d requirements, %d tests, %d test results, in %v\n",
		path, rows, written["requirement"], written["test"], written["testresult"],
		time.Since(start).Round(time.Millisecond))
	return err
}
