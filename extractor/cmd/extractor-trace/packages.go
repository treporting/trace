package main

import (
	"github.com/treporting/connector"
	"github.com/treporting/connector/process"
)

// program is a package that runs as a program of its own - extractYaml, for
// instance - spoken to over the protocol of connector/process.
type program struct {
	extractor *process.Extractor
}

func (p program) Name() string { return p.extractor.GetName() }

func (p program) Open(label connector.Label, release string) error {
	if release != "" {
		return p.extractor.MarkWithTagInto(label.ID, label.Date, label.Name, release)
	}
	return p.extractor.MarkWithTag(label.ID, label.Date, label.Name)
}

func (p program) Wants(label connector.Label, file connector.File, kind string) (bool, error) {
	return p.extractor.Wants(label.ID, "modify", label.Date, file.Path, kind)
}

func (p program) Read(label connector.Label, file connector.File, kind string, content []byte,
	revision func() (string, error)) error {

	p.extractor.Revision = func(string) (string, error) { return revision() }
	return p.extractor.ReadContentOfKind(label.ID, "modify", label.Date, file.Path, kind, content)
}

func (p program) Close() error { return p.extractor.Close() }
