package main

import (
	"fmt"
	"path"
	"strings"
	"sync"

	"github.com/treporting/connector"
)

// Package is what a run hands the files to: a package of extractor-trace,
// a program of its own behind it (see packages.go).
type Package interface {
	Name() string
	// Open names a library before its first file, and the release it is
	// delivered into, empty for a library of the rproject (SR_36).
	Open(label connector.Label, release string) error
	// Wants says whether the package wants the content of a file, asked
	// before it is fetched (SR_38).
	Wants(label connector.Label, file connector.File, kind string) (bool, error)
	// Read hands the package the file: path, kind, content, and the revision
	// asked of revision where the package keeps the file (SR_37).
	Read(label connector.Label, file connector.File, kind string, content []byte, revision func() (string, error)) error
	// Close ends the run for the package: it makes its links and finishes.
	Close() error
}

// plan is what a run reads: the libraries chosen, in order, and what the
// configuration says of the project.
type plan struct {
	labels []connector.Label
	// release is the release a library of a subsystem is delivered into, and
	// whether there is one; nil for the rproject, whose libraries are its
	// releases
	release func(library string) (string, bool)
	// within says whether a file belongs to the project: one below the
	// folder of the subsystem in the library, where a repository holds
	// several, and an object code report of any folder (SR_34)
	within func(label connector.Label, file connector.File) bool
}

// outcome is what a run ends with: each library and package that failed,
// with why, and how many files were handed.
type outcome struct {
	failed []string
	handed int
}

// chooseLabels is the library named, or every library, oldest first, where
// the name is * (SR_33); a name the repository does not hold is an error.
//
// @implements SR_33@2.1.1
func chooseLabels(all []connector.Label, name string) ([]connector.Label, error) {

	if name == "*" {
		return all, nil
	}
	for _, label := range all {
		if label.Name == name {
			return []connector.Label{label}, nil
		}
	}
	return nil, fmt.Errorf("no library %s", name)
}

// kindOf is the kind of a file: the extension of its path, e.g. yaml.
func kindOf(file connector.File) string {
	return strings.TrimPrefix(path.Ext(file.Path), ".")
}

// run reads the libraries of the plan, library by library: it names each
// before its files, hands each package the files it wants with their
// content, fetched once and only where a package wants it, and goes on past
// a library or a package that fails - the outcome names each.
//
// @implements SR_34@2.1.1, SR_36@2.1.1, SR_37@1.1.1, SR_38@1.1.1, SR_39@1.1.1
func run(conn connector.Connector, p plan, packages []Package) outcome {

	var out outcome
	fail := func(format string, args ...any) {
		line := fmt.Sprintf(format, args...)
		sayError(line)
		out.failed = append(out.failed, line)
	}

	for _, label := range p.labels {

		release := ""
		if p.release != nil {
			into, ok := p.release(label.Name)
			if !ok {
				fail("library %s is delivered into no release the configuration names", label.Name)
				continue
			}
			release = into
		}
		line := ".. library " + label.Name + ", " + label.ID + ", " + label.Date.Format("2006-01-02")
		if release != "" {
			line += ", delivered into " + release
		}
		fmt.Println(line)
		for _, pkg := range packages {
			if err := pkg.Open(label, release); err != nil {
				fail("package %s, library %s: %v", pkg.Name(), label.Name, err)
			}
		}

		err := conn.Walk(label, func(file connector.File) error {
			if p.within != nil && !p.within(label, file) {
				return nil
			}
			kind := kindOf(file)
			var wanting []Package
			for _, pkg := range packages {
				want, err := pkg.Wants(label, file, kind)
				if err != nil {
					fail("package %s, file %s: %v", pkg.Name(), file.Path, err)
					continue
				}
				if want {
					wanting = append(wanting, pkg)
				}
			}
			if len(wanting) == 0 {
				return nil
			}
			content, err := conn.Content(label, file)
			if err != nil {
				fail("library %s, file %s not read: %v", label.Name, file.Path, err)
				return nil
			}
			revision := onceRevision(func() (string, error) { return conn.Revision(label, file) })
			for _, pkg := range wanting {
				if err := pkg.Read(label, file, kind, content, revision); err != nil {
					fail("package %s, file %s: %v", pkg.Name(), file.Path, err)
				}
			}
			out.handed++
			return nil
		})
		if err != nil {
			fail("library %s: %v", label.Name, err)
		}
	}

	for _, pkg := range packages {
		if err := pkg.Close(); err != nil {
			fail("package %s: %v", pkg.Name(), err)
		}
	}
	return out
}

// onceRevision asks the revision of a file once, however many packages keep
// it: each costs a call to the system.
func onceRevision(ask func() (string, error)) func() (string, error) {

	var once sync.Once
	var revision string
	var err error
	return func() (string, error) {
		once.Do(func() { revision, err = ask() })
		return revision, err
	}
}
