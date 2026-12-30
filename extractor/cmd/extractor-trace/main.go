// Command extractor-trace reads the libraries of one repository through the
// connector of the system that holds it, and hands their files to its
// packages - programs of their own: extractyaml, extractcode and extractmd.
//
// The system and the address of the repository come from the configuration
// (SR_40, ARC_20 since 2026-12-11); the access from the environment, never
// from the configuration (ARC_283): <SYSTEM>_USER and <SYSTEM>_TOKEN, e.g.
// GITHUB_TOKEN.
//
// One run for every system, the connector chosen by the configuration and
// not by a program of its own.
//
// Usage:
//
//	extractor-trace -config <file> -repo <repository> [-lproject <subsystem>]
//	    -t <library>|'*' [-at <folder>[@<revision>]] [-release <release>]
//	    [-delete] [-delete-release <release>] [-delete-library <lproject>@<library>]
//	    [-fo <file> [-branch <branch>]]
//	    -plugin "<program> <args>" [-plugin ...] [-v]
//
// -at names where the library lies, below the url of the repository, e.g.
// trunk@1234 in SVN, motor/1.2.3 in JFROG and FILE, which keep no revisions; left
// out, the library is the tag or folder of its name
// (SR_33). -release names the release a library of a subsystem is delivered
// into, where the configuration names none for it (SR_36).
//
// -delete empties the storage the configuration names, -delete-release removes
// a release of the rproject - the release, the libraries it delivers and what
// they hold -, and -delete-library a library of an lproject, named by both,
// e.g. connector/svn@P0521.0: before any package is started, so that a
// release or a library imported again is held once (SR_43, SR_54), and its
// packages only add. A running reporter removes no release and no library:
// the run then ends before any file is read. -fo and -branch name the
// instance and the branch where that storage is gel, as for the packages.
//
// The packages of the extractor are extractyaml, extractcode and extractmd, in
// this order: each finds in the storage what the ones before it wrote, and
// the run closes them in the order of -plugin.
//
// A run ends with an error after the last library where a library or a
// package failed (SR_39), and goes on past it until then.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/treporting/connector"
	configuration "github.com/treporting/connector/configuration"
	"github.com/treporting/connector/file"
	"github.com/treporting/connector/github"
	"github.com/treporting/connector/jfrog"
	"github.com/treporting/connector/process"
	"github.com/treporting/connector/svn"
	extraction "github.com/treporting/trace/extractor/extract"
)

// connectors are the systems extractor-trace has a connector for.
var connectors = map[string]connector.New{
	"GITHUB": github.New,
	"SVN":    svn.New,
	"JFROG":  jfrog.New,
	"FILE":   file.New,
}

// plugins is the -plugin flag, given once per package.
type plugins []string

func (p *plugins) String() string     { return strings.Join(*p, ", ") }
func (p *plugins) Set(v string) error { *p = append(*p, v); return nil }

// main takes the parts of the configuration a run names on its command
// line; the rest is the file's, as connector-configuration reads it.
//
// @implements SR_1@3.1.1
func main() {

	var configFile, repository, lproject, library, at, release string
	var programs plugins
	var verbose bool
	var removal extraction.Removal
	var options, branch string
	flags := flag.NewFlagSet("extractor-trace", flag.ExitOnError)
	flags.StringVar(&configFile, "config", "", "the configuration of the project")
	flags.StringVar(&repository, "repo", "", "the repository the run reads")
	flags.StringVar(&lproject, "lproject", "", "the subsystem, where the repository holds several")
	flags.StringVar(&library, "t", "", "the library to read, or * for every one, oldest first")
	flags.StringVar(&at, "at", "", "where the library lies below the url of the repository: <folder>@<revision>, e.g. trunk@1234; in JFROG and FILE <folder>")
	flags.StringVar(&release, "release", "", "the release the library is delivered into, where the configuration names none")
	flags.Var(&programs, "plugin", "a package: the program and its arguments; once per package")
	flags.BoolVar(&removal.All, "delete", false, "empty the storage first")
	flags.StringVar(&removal.Release, "delete-release", "", "remove this release of the rproject first")
	flags.StringVar(&removal.Library, "delete-library", "", "remove this library first: <lproject>@<library>")
	flags.StringVar(&options, "fo", "", "the file of the options of the gel instance, where the storage is gel")
	flags.StringVar(&branch, "branch", "", "the branch of gel, where the storage is gel")
	flags.BoolVar(&verbose, "v", false, "verbose")
	_ = flags.Parse(os.Args[1:])
	if configFile == "" || repository == "" || library == "" || len(programs) == 0 {
		flags.Usage()
		os.Exit(2)
	}

	n := named{library: library, at: at, release: release}
	first := removing{Removal: removal, options: options, branch: branch}
	if err := extract(configFile, repository, lproject, n, first, programs, verbose); err != nil {
		sayError(err.Error())
		os.Exit(1)
	}
}

// named is what the command line names of the libraries of a run.
type named struct {
	// the library, or * for every one
	library string
	// where it lies, <folder>@<revision>; empty for the tag or folder of its name
	at string
	// the release it is delivered into, where the configuration names none
	release string
}

// removing is what the command line asks to remove first, and the gel
// instance and branch where the storage is gel.
type removing struct {
	extraction.Removal
	options, branch string
}

// extract is one run: everything checked before any file is read, what the
// command line names removed, then the libraries read.
//
// @implements SR_43@1.1.1, SR_54@1.1.1
func extract(configFile, repository, lproject string, n named, r removing, programs []string, verbose bool) error {

	config, content, err := configuration.Read(configFile)
	if err != nil {
		return err
	}
	if err := extraction.Removable(config, r.Removal); err != nil {
		return err
	}
	s, err := prepare(config, repository, lproject, n.release, accessOf)
	if err != nil {
		return err
	}
	if s.plan.labels, err = librariesOf(s.conn, n); err != nil {
		return err
	}
	if err := releasesNamed(s.plan); err != nil {
		return err
	}
	if err := extraction.Remove(config, r.options, r.branch, verbose, r.Removal); err != nil {
		return err
	}

	greeting := process.Greeting{Organization: config.Organization, Project: s.project, Base: s.url,
		System: s.conn.Name(), Repository: repository, Configuration: content}
	var packages []Package
	for _, each := range programs {
		fields := strings.Fields(each)
		extractor, err := process.New(verbose, greeting, fields[0], fields[1:]...)
		if err != nil {
			return err
		}
		packages = append(packages, program{extractor: extractor})
	}

	fmt.Printf(". %s: %d libraries of %s\n", s.conn.Name(), len(s.plan.labels), s.project)
	out := run(s.conn, s.plan, packages)
	fmt.Printf(". %d files handed\n", out.handed)
	if len(out.failed) > 0 {
		return fmt.Errorf("%d libraries or packages failed:\n%s", len(out.failed), strings.Join(out.failed, "\n"))
	}
	return nil
}

// setup is what a run knows before it reads a file.
type setup struct {
	conn    connector.Connector
	url     string
	project string
	plan    plan
}

// librariesOf is the libraries a run reads: the one named at the folder and
// revision -at names, or else the tag or folder of its name, or every
// library where the name is * (SR_33).
//
// @implements SR_33@2.1.1
func librariesOf(conn connector.Connector, n named) ([]connector.Label, error) {

	if n.at != "" {
		//	the revision left out where the system keeps none, as JFROG
		folder, revision, found := strings.Cut(n.at, "@")
		if n.library == "*" || folder == "" || (found && revision == "") {
			return nil, fmt.Errorf("-at %q: one library at <folder>@<revision>, e.g. -t L050.0 -at trunk@1234, or at <folder> in JFROG and FILE", n.at)
		}
		label, err := conn.At(n.library, folder, revision)
		if err != nil {
			return nil, fmt.Errorf("the library %s at %s: %w", n.library, n.at, err)
		}
		return []connector.Label{label}, nil
	}
	all, err := conn.Labels()
	if err != nil {
		return nil, fmt.Errorf("the libraries of %s: %w", conn.Name(), err)
	}
	labels, err := chooseLabels(all, n.library)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", conn.Name(), err)
	}
	return labels, nil
}

// releasesNamed is an error, before any file is read, for a library of a
// subsystem neither the configuration nor the command line names a release
// for (SR_35).
//
// @implements SR_35@2.1.1
func releasesNamed(p plan) error {

	if p.release == nil {
		return nil
	}
	var none []string
	for _, label := range p.labels {
		if _, ok := p.release(label.Name); !ok {
			none = append(none, label.Name)
		}
	}
	if len(none) > 0 {
		return fmt.Errorf("neither the configuration nor -release names a release for the library %s", strings.Join(none, ", "))
	}
	return nil
}

// prepare checks the configuration for the repository before any file is
// read: the project it is of (SR_35), the folder of a subsystem (SR_34), and
// the connector of its system at its address (SR_40). The release of a
// library is the one the configuration names for it, or else the one the
// command line names (SR_36).
//
// @implements SR_34@2.1.1, SR_35@2.1.1, SR_36@2.1.1, SR_40@1.1.1
func prepare(config *configuration.Configuration, repository, lproject, release string,
	access func(system string) connector.Access) (setup, error) {

	project, subsystem, ok := config.ProjectOf(repository, lproject)
	if !ok {
		var held []string
		for _, each := range config.SubsystemsIn(repository) {
			held = append(held, each.Name)
		}
		switch {
		case lproject == "" && len(held) > 1:
			return setup{}, fmt.Errorf("the repository %s holds the subsystems %s: name one with -lproject",
				repository, strings.Join(held, ", "))
		case lproject != "":
			return setup{}, fmt.Errorf("the configuration names no subsystem %s in the repository %s", lproject, repository)
		default:
			return setup{}, fmt.Errorf("the configuration names no project for the repository %s", repository)
		}
	}

	system, url := config.SystemOf(repository)
	conn, err := connectorOf(connectors, system, url, access(system))
	if err != nil {
		return setup{}, fmt.Errorf("the repository %s: %w", repository, err)
	}

	s := setup{conn: conn, url: url, project: project}
	if !subsystem {
		if release != "" {
			return setup{}, fmt.Errorf("the libraries of the rproject %s are its releases: -release names the release of a library of a subsystem", project)
		}
		return s, nil
	}
	s.plan.release = func(library string) (string, bool) {
		if into, ok := config.ReleaseOf(project, library); ok {
			return into, true
		}
		return release, release != ""
	}
	if folder := config.PathOf(project); folder != "" {
		s.plan.within = func(label connector.Label, file connector.File) bool {
			inLibrary := connector.InLibrary(label, file)
			return strings.HasPrefix(inLibrary, folder+"/") || isObjectCodeReport(inLibrary)
		}
	}
	return s, nil
}

// isObjectCodeReport says whether a file of a library, by its path in it, is
// an object code report: testreports/object-code.md at its root or in any
// folder. A function of a subsystem may be linked into a build output another
// folder builds, so a run reads them all.
//
// @implements SR_55@1.1.1
func isObjectCodeReport(inLibrary string) bool {
	return inLibrary == objectCodeReport || strings.HasSuffix(inLibrary, "/"+objectCodeReport)
}

// objectCodeReport is the path of an object code report below its folder
const objectCodeReport = "testreports/object-code.md"

// connectorOf is the connector of a system at the address the configuration
// names: an error, before any file is read, for a system it has no connector
// for.
//
// @implements SR_40@1.1.1
func connectorOf(connectors map[string]connector.New, system, url string, access connector.Access) (connector.Connector, error) {

	if system == "" || url == "" {
		return nil, fmt.Errorf("the configuration names no system or no url for the repository")
	}
	newConnector, known := connectors[system]
	if !known {
		return nil, fmt.Errorf("no connector for the system %s", system)
	}
	return newConnector(url, access)
}

// accessOf is the access to a system from the environment: <SYSTEM>_USER
// and <SYSTEM>_TOKEN.
//
// @implements SR_1@3.1.1
func accessOf(system string) connector.Access {
	return connector.Access{User: os.Getenv(system + "_USER"), Token: os.Getenv(system + "_TOKEN")}
}
