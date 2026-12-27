//go:build unit

package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/treporting/connector"
	configuration "github.com/treporting/connector/configuration"
)

// fake is a connector of libraries held in memory; a library named in
// broken cannot be listed, a path in unreadable cannot be fetched. fetched
// counts each fetch of a content.
type fake struct {
	libraries  map[string][]string
	dates      map[string]time.Time
	broken     map[string]bool
	unreadable map[string]bool
	fetched    map[string]int
	ats        []string
	walked     []string
}

func newFake() *fake {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	return &fake{
		libraries: map[string][]string{
			"T2": {"requirements.yaml", "tools/a.go"},
			"T1": {"requirements.yaml", "viewer/b.js", "tools/c.go"},
			"T3": {"requirements.yaml"},
		},
		dates:  map[string]time.Time{"T1": day(1), "T2": day(2), "T3": day(3)},
		broken: map[string]bool{}, unreadable: map[string]bool{}, fetched: map[string]int{},
	}
}

func (f *fake) Name() string { return "FILE/fake" }

func (f *fake) Labels() ([]connector.Label, error) {
	var labels []connector.Label
	for _, name := range []string{"T2", "T3", "T1"} {
		labels = append(labels, connector.Label{Name: name, ID: "id-" + name, Date: f.dates[name]})
	}
	slices.SortFunc(labels, func(a, b connector.Label) int { return a.Date.Compare(b.Date) })
	return labels, nil
}

func (f *fake) Walk(label connector.Label, visit func(connector.File) error) error {
	if f.broken[label.Name] {
		return errors.New("the tree of " + label.Name + " was cut short")
	}
	library := label.Name
	if label.Folder != "" {
		library = label.ID
	}
	f.walked = append(f.walked, label.Name)
	for _, name := range f.libraries[library] {
		below, found := strings.CutPrefix(name, label.Folder+"/")
		if label.Folder != "" && !found {
			continue
		}
		if err := visit(connector.File{Path: connector.PathOf(label, below), InRepository: name, Ref: name}); err != nil {
			return err
		}
	}
	return nil
}

// At is a library of the fake at a folder: the files of the library the
// revision names, below that folder; ats keeps what was asked.
func (f *fake) At(name, folder, revision string) (connector.Label, error) {
	f.ats = append(f.ats, name+" "+folder+"@"+revision)
	if _, held := f.libraries[revision]; !held {
		return connector.Label{}, errors.New("no revision " + revision)
	}
	return connector.Label{Name: name, ID: revision, Date: f.dates[revision], Folder: folder}, nil
}

func (f *fake) Content(_ connector.Label, file connector.File) ([]byte, error) {
	f.fetched[file.Path]++
	if f.unreadable[file.Path] {
		return nil, errors.New("rate limit")
	}
	return []byte("content of " + file.Path), nil
}

func (f *fake) Revision(label connector.Label, file connector.File) (string, error) {
	return "rev-" + label.Name + "-" + file.InRepository, nil
}

// recorder is a package that keeps what it is handed, in order; it wants
// the files whose kind it names.
type recorder struct {
	name  string
	kinds []string
	seen  []string
}

func (r *recorder) Name() string { return r.name }
func (r *recorder) Open(label connector.Label, release string) error {
	r.seen = append(r.seen, fmt.Sprintf("open %s %s %s %s", label.Name, label.ID, label.Date.Format("2006-01-02"), release))
	return nil
}
func (r *recorder) Wants(_ connector.Label, _ connector.File, kind string) (bool, error) {
	return slices.Contains(r.kinds, kind), nil
}
func (r *recorder) Read(_ connector.Label, file connector.File, kind string, content []byte, revision func() (string, error)) error {
	rev, err := revision()
	r.seen = append(r.seen, fmt.Sprintf("read %s %s %q %s", file.Path, kind, content, rev))
	return err
}
func (r *recorder) Close() error { r.seen = append(r.seen, "close"); return nil }

func opened(r *recorder) []string {
	var names []string
	for _, line := range r.seen {
		if strings.HasPrefix(line, "open ") {
			names = append(names, strings.Fields(line)[1])
		}
	}
	return names
}

// @implements TC_12@1.2.1
func Test_Run_EveryLibraryOldestFirst(t *testing.T) {

	f := newFake()
	all, _ := f.Labels()
	labels, err := chooseLabels(all, "*")
	if err != nil {
		t.Fatal(err)
	}
	r := &recorder{name: "r", kinds: []string{"yaml"}}
	run(f, plan{labels: labels}, []Package{r})
	if got := opened(r); !slices.Equal(got, []string{"T1", "T2", "T3"}) {
		t.Errorf("read %v, want T1, T2, T3 by their date", got)
	}
}

// @implements TC_13@1.2.1, TC_26@1.2.1
func Test_Run_TheLibraryNamed(t *testing.T) {

	f := newFake()
	all, _ := f.Labels()
	labels, err := chooseLabels(all, "T2")
	if err != nil {
		t.Fatal(err)
	}
	r := &recorder{name: "r", kinds: []string{"yaml"}}
	run(f, plan{labels: labels}, []Package{r})
	if got := opened(r); !slices.Equal(got, []string{"T2"}) {
		t.Errorf("read %v, want T2 alone", got)
	}
	if _, err := chooseLabels(all, "T9"); err == nil {
		t.Error("a library the repository does not hold was taken")
	}
}

// the configuration of the tests: an rproject in one repository, two
// subsystems in another, each in a folder of its own
const twoSubsystems = `
organization: o
rproject:
  name: p
  repositories:
    - name: specs
      system: FILE
      url: file:///specs
      head: [{key: r1, name: UN, prefix: UN}]
lproject:
  - name: tools
    repository: trace
    system: FILE
    url: file:///trace
    path: tools
    head: [{key: r5, name: SR, prefix: SR}]
  - name: viewer
    repository: trace
    system: FILE
    url: file:///trace
    path: viewer
    head: [{key: r5, name: SR, prefix: SR}]
releases:
  R1:
    tools: [T1]
    viewer: [T1]
`

func configured(t *testing.T, yaml string) *configuration.Configuration {
	t.Helper()
	config, err := configuration.Parse([]byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	return config
}

// withConnectors puts the fake behind the system FILE for the length of a
// test.
func withConnectors(t *testing.T, f *fake) {
	t.Helper()
	was := connectors
	connectors = map[string]connector.New{"FILE": func(string, connector.Access) (connector.Connector, error) { return f, nil }}
	t.Cleanup(func() { connectors = was })
}

func noAccess(string) connector.Access { return connector.Access{} }

// A repository of two subsystems, one named: of the folder of the other only
// its object code report is read, not its requirements.
//
// @implements TC_14@2.2.1, TC_17@1.2.1
func Test_Run_TheFolderOfTheSubsystemNamed(t *testing.T) {

	f := newFake()
	f.libraries["T1"] = append(f.libraries["T1"], "viewer/requirements.yaml", "viewer/testreports/object-code.md")
	withConnectors(t, f)
	s, err := prepare(configured(t, twoSubsystems), "trace", "tools", "", noAccess)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := f.Labels()
	s.plan.labels, _ = chooseLabels(all, "T1")
	r := &recorder{name: "r", kinds: []string{"yaml", "go", "js", "md"}}
	run(f, s.plan, []Package{r})

	want := []string{
		"open T1 id-T1 2026-12-01 R1",
		`read /tag/T1/tools/c.go go "content of /tag/T1/tools/c.go" rev-T1-tools/c.go`,
		`read /tag/T1/viewer/testreports/object-code.md md "content of /tag/T1/viewer/testreports/object-code.md" rev-T1-viewer/testreports/object-code.md`,
		"close",
	}
	if !slices.Equal(r.seen, want) {
		t.Errorf("seen\n%s\nwant\n%s", strings.Join(r.seen, "\n"), strings.Join(want, "\n"))
	}
}

// A repository with an object code report at its root, in the folder of the
// subsystem named and in the folder of another: all three are read.
//
// @implements TC_234@1.1.1
func Test_Run_EveryObjectCodeReportOfTheRepository(t *testing.T) {

	reports := []string{"testreports/object-code.md", "tools/testreports/object-code.md",
		"viewer/testreports/object-code.md"}
	if got := readOf(t, reports...); !slices.Equal(got, reports) {
		t.Errorf("read %q, want %q", got, reports)
	}
}

// A file object-code.md in the folder of another subsystem, outside
// testreports, is not read.
//
// @implements TC_235@1.1.1
func Test_Run_NoObjectCodeReportOutsideTestreports(t *testing.T) {

	if got := readOf(t, "viewer/object-code.md", "viewer/doc/object-code.md", "viewer/testreports-old/object-code.md"); len(got) > 0 {
		t.Errorf("read %q, want none", got)
	}
}

// readOf is the files of those given a run of the subsystem tools reads, by
// their path in the library T1, besides the files of T1 below tools
func readOf(t *testing.T, files ...string) []string {

	t.Helper()
	f := newFake()
	f.libraries["T1"] = append(f.libraries["T1"], files...)
	withConnectors(t, f)
	s, err := prepare(configured(t, twoSubsystems), "trace", "tools", "", noAccess)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := f.Labels()
	s.plan.labels, _ = chooseLabels(all, "T1")
	r := &recorder{name: "r", kinds: []string{"md"}}
	run(f, s.plan, []Package{r})
	var read []string
	for _, line := range r.seen {
		if path, ok := strings.CutPrefix(line, "read /tag/T1/"); ok {
			read = append(read, strings.Fields(path)[0])
		}
	}
	return read
}

// @implements TC_15@2.2.1, TC_16@2.2.1
func Test_Prepare_WhatTheConfigurationDoesNotName(t *testing.T) {

	f := newFake()
	withConnectors(t, f)
	config := configured(t, twoSubsystems)
	for _, c := range []struct{ repository, lproject, want string }{
		{"other", "", "names no project for the repository other"},
		{"trace", "mcp", "names no subsystem mcp in the repository trace"},
		{"trace", "", "holds the subsystems tools, viewer"},
	} {
		if _, err := prepare(config, c.repository, c.lproject, "", noAccess); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s %s: %v, want %q", c.repository, c.lproject, err, c.want)
		}
	}
	if len(f.fetched) != 0 {
		t.Errorf("files read before the error: %v", f.fetched)
	}
}

// @implements TC_18@1.1.1
func Test_Run_AFileHandedWithItsPathKindContentAndRevision(t *testing.T) {

	f := newFake()
	all, _ := f.Labels()
	labels, _ := chooseLabels(all, "T3")
	r := &recorder{name: "r", kinds: []string{"yaml"}}
	run(f, plan{labels: labels}, []Package{r})
	want := `read /tag/T3/requirements.yaml yaml "content of /tag/T3/requirements.yaml" rev-T3-requirements.yaml`
	if !slices.Contains(r.seen, want) {
		t.Errorf("seen %v, want %s", r.seen, want)
	}
}

// @implements TC_19@1.1.1, TC_20@1.1.1
func Test_Run_ContentFetchedOnceAndOnlyWhereWanted(t *testing.T) {

	f := newFake()
	all, _ := f.Labels()
	labels, _ := chooseLabels(all, "T2")
	one := &recorder{name: "one", kinds: []string{"yaml"}}
	two := &recorder{name: "two", kinds: []string{"yaml"}}
	run(f, plan{labels: labels}, []Package{one, two})

	if f.fetched["/tag/T2/requirements.yaml"] != 1 {
		t.Errorf("fetched %d times, want once for both", f.fetched["/tag/T2/requirements.yaml"])
	}
	for _, r := range []*recorder{one, two} {
		if !slices.ContainsFunc(r.seen, func(s string) bool { return strings.HasPrefix(s, "read /tag/T2/requirements.yaml") }) {
			t.Errorf("%s did not get the file: %v", r.name, r.seen)
		}
	}
	if f.fetched["/tag/T2/tools/a.go"] != 0 {
		t.Error("a file no package wants was fetched")
	}
}

// @implements TC_21@2.1.1, TC_22@1.1.1
func Test_Run_ALibraryThatFails(t *testing.T) {

	f := newFake()
	all, _ := f.Labels()
	r := &recorder{name: "r", kinds: []string{"yaml"}}
	if out := run(f, plan{labels: all}, []Package{r}); len(out.failed) != 0 {
		t.Errorf("nothing failed, and the run says %v", out.failed)
	}

	f = newFake()
	f.broken["T2"] = true
	r = &recorder{name: "r", kinds: []string{"yaml"}}
	out := run(f, plan{labels: all}, []Package{r})
	if len(out.failed) != 1 || !strings.Contains(out.failed[0], "library T2") {
		t.Errorf("failed %v, want library T2", out.failed)
	}
	if !slices.Contains(r.seen, `read /tag/T3/requirements.yaml yaml "content of /tag/T3/requirements.yaml" rev-T3-requirements.yaml`) {
		t.Errorf("the library after the one that failed was not read: %v", r.seen)
	}

	//	a file not read fails its library too
	f = newFake()
	f.unreadable["/tag/T1/requirements.yaml"] = true
	if out := run(f, plan{labels: all}, []Package{&recorder{name: "r", kinds: []string{"yaml"}}}); len(out.failed) != 1 ||
		!strings.Contains(out.failed[0], "library T1, file /tag/T1/requirements.yaml not read") {
		t.Errorf("failed %v", out.failed)
	}
}

// @implements TC_23@2.1.1
func Test_Prepare_TheConnectorOfGithubAtItsUrl(t *testing.T) {

	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Path {
		case "/repos/treporting/tools/tags":
			_, _ = w.Write([]byte(`[{"name": "T1", "commit": {"sha": "c1"}}]`))
		case "/repos/treporting/tools/commits/c1":
			_, _ = w.Write([]byte(`{"sha": "c1", "commit": {"committer": {"date": "2026-12-01T00:00:00Z"}}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	config := configured(t, strings.ReplaceAll(`
organization: o
rproject:
  name: p
  repositories:
    - name: tools
      system: GITHUB
      url: SERVER/repos/treporting/tools
      head: [{key: r5, name: SR, prefix: SR}]
`, "SERVER", server.URL))
	s, err := prepare(config, "tools", "", "", noAccess)
	if err != nil {
		t.Fatal(err)
	}
	labels, err := s.conn.Labels()
	if err != nil || len(labels) != 1 || labels[0].Name != "T1" || labels[0].ID != "c1" {
		t.Fatalf("labels %v, %v", labels, err)
	}
	if s.conn.Name() != "GITHUB/treporting/tools" || !slices.Equal(asked, []string{"/repos/treporting/tools/tags",
		"/repos/treporting/tools/commits/c1"}) {
		t.Errorf("name %s, asked %v", s.conn.Name(), asked)
	}
}

// @implements TC_24@1.1.1
func Test_Prepare_ASystemWithNoConnector(t *testing.T) {

	//	every system the configuration knows has its connector: one taken
	//	away stands for a system without
	was := connectors
	connectors = map[string]connector.New{}
	t.Cleanup(func() { connectors = was })
	config := configured(t, twoSubsystems)
	if _, err := prepare(config, "specs", "", "", noAccess); err == nil || !strings.Contains(err.Error(), "no connector for the system FILE") {
		t.Errorf("FILE: %v", err)
	}
	config = configured(t, `
organization: o
rproject:
  name: p
  repositories:
    - name: specs
      head: [{key: r1, name: UN, prefix: UN}]
`)
	if _, err := prepare(config, "specs", "", "", noAccess); err == nil || !strings.Contains(err.Error(), "no system or no url") {
		t.Errorf("no system: %v", err)
	}
	if _, err := configuration.Parse([]byte(strings.ReplaceAll(twoSubsystems, "system: FILE", "system: CVS"))); err == nil ||
		!strings.Contains(err.Error(), `system "CVS"`) {
		t.Errorf("CVS: %v", err)
	}
}

// -at names where the library lies: the connector is asked for that folder
// at that revision, and the files below it are read, with their path below
// it.
//
// @implements TC_28@1.1.1
func Test_LibrariesOf_TheFolderAndRevisionNamed(t *testing.T) {

	f := newFake()
	labels, err := librariesOf(f, named{library: "L050.0", at: "tools@T1"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.ats, []string{"L050.0 tools@T1"}) {
		t.Errorf("asked %v, want L050.0 at tools@T1", f.ats)
	}
	r := &recorder{name: "r", kinds: []string{"go"}}
	run(f, plan{labels: labels}, []Package{r})
	want := []string{
		"open L050.0 T1 2026-12-01 ",
		`read /tag/L050.0/c.go go "content of /tag/L050.0/c.go" rev-L050.0-tools/c.go`,
		"close",
	}
	if !slices.Equal(r.seen, want) {
		t.Errorf("seen\n%s\nwant\n%s", strings.Join(r.seen, "\n"), strings.Join(want, "\n"))
	}
	for _, wrong := range []named{{library: "*", at: "tools@T1"}, {library: "L", at: "tools@"}, {library: "L", at: "@T1"}} {
		if _, err := librariesOf(f, wrong); err == nil {
			t.Errorf("-t %s -at %s was taken", wrong.library, wrong.at)
		}
	}
}

// @implements TC_29@1.1.1
func Test_Extract_ALibraryWithNoReleaseNamed(t *testing.T) {

	f := newFake()
	withConnectors(t, f)
	config := configured(t, twoSubsystems)
	s, err := prepare(config, "trace", "tools", "", noAccess)
	if err != nil {
		t.Fatal(err)
	}
	s.plan.labels, _ = librariesOf(f, named{library: "L050.0", at: "tools@T2"})
	if err := releasesNamed(s.plan); err == nil || !strings.Contains(err.Error(), "release for the library L050.0") {
		t.Errorf("%v, want no release for L050.0", err)
	}
	if len(f.walked) != 0 || len(f.fetched) != 0 {
		t.Errorf("read before the error: walked %v, fetched %v", f.walked, f.fetched)
	}

	//	the libraries of the rproject are its releases: no -release for them
	if _, err := prepare(config, "specs", "", "T050", noAccess); err == nil || !strings.Contains(err.Error(), "are its releases") {
		t.Errorf("-release for the rproject: %v", err)
	}
}

// @implements TC_30@1.1.1
func Test_Extract_TheReleaseOfTheCommandLine(t *testing.T) {

	f := newFake()
	withConnectors(t, f)
	config := configured(t, twoSubsystems)
	s, err := prepare(config, "trace", "tools", "T050", noAccess)
	if err != nil {
		t.Fatal(err)
	}
	s.plan.labels, _ = librariesOf(f, named{library: "L050.0", at: "tools@T2"})
	if err := releasesNamed(s.plan); err != nil {
		t.Fatal(err)
	}
	r := &recorder{name: "r", kinds: []string{"go"}}
	run(f, s.plan, []Package{r})
	if len(r.seen) == 0 || r.seen[0] != "open L050.0 T2 2026-12-02 T050" {
		t.Errorf("seen %v, want L050.0 opened into T050", r.seen)
	}

	//	the release the configuration names goes first
	s.plan.labels, _ = librariesOf(f, named{library: "T1", at: "tools@T1"})
	r = &recorder{name: "r", kinds: []string{"go"}}
	run(f, s.plan, []Package{r})
	if len(r.seen) == 0 || r.seen[0] != "open T1 T1 2026-12-01 R1" {
		t.Errorf("seen %v, want T1 opened into R1", r.seen)
	}
}

// a file that cannot be read: an error with the time it happened and its
// cause
//
// @implements TC_45@1.1.1
func Test_Run_AFileNotReadIsSaidWithItsTimeAndCause(t *testing.T) {

	var said strings.Builder
	wasMessages, wasNow := messages, now
	messages = &said
	now = func() time.Time { return time.Date(2026, 12, 14, 21, 30, 5, 123e6, time.FixedZone("CET", 3600)) }
	t.Cleanup(func() { messages, now = wasMessages, wasNow })

	f := newFake()
	f.unreadable["/tag/T1/requirements.yaml"] = true
	all, _ := f.Labels()
	run(f, plan{labels: all}, []Package{&recorder{name: "r", kinds: []string{"yaml"}}})

	lines := strings.Split(strings.TrimSpace(said.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("said %q, want one line", said.String())
	}
	//	the time in UTC, to the millisecond, then what failed and why
	want := "2026-12-14T20:30:05.123Z error: library T1, file /tag/T1/requirements.yaml not read: "
	if !strings.HasPrefix(lines[0], want) || len(lines[0]) == len(want) {
		t.Errorf("said %q, want %q and its cause", lines[0], want)
	}
}
