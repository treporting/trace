package main

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions are sent to the agent when it connects, so it knows the order
// before its first call.
const instructions = `This server answers what viewer-trace shows, from the same reporter-trace.
viewer-trace is the web GUI over that reporter; its tabs show the tables these tools answer.
Each tool is named after a tab of viewer-trace; tell the user which tab and which filters show
the same thing, so the user can check it there.

- the user names at least the project (rproject); projects lists them. The
  organization is set by the server and is never asked.
- where nothing else is named, the latest baseline: the newest release of the rproject and the
  newest library that release delivered.
- every answer carries the scope it was asked with, the baseline the server chose included.
  version names the reporter and the data it answers from.
- an answer shortened by limit says how many rows it left out; never present it as complete.
- the figures are the reporter's; do not add to them, and say what this server cannot answer
  instead of answering from something near.`

// instructionsFor adds where viewer-trace is, so the agent can send the user
// there - or says that this server was not told.
//
// @implements SR_4@1.2.1, SR_19@1.1.1
func instructionsFor(viewer string) string {

	if viewer == "" {
		return instructions + "\n\nThis server was not told where viewer-trace runs; say so when asked."
	}
	return instructions + "\n\nviewer-trace runs at " + viewer + "."
}

// defaultLimit is how many rows an answer carries when the agent names no
// limit: the artifacts of one rproject are 5505 rows and 2 MB in the medium
// preset, which is no answer an agent can read.
const defaultLimit = 100

// scope is what a call narrows the reporter to, without the organization.
type scope struct {
	RProject string
	Release  string
	LProject string
	Library  string
	Process  string
}

// answer is what every tool hands back.
//
//	answered is what the reporter sent, matching what is left after the
//	narrowing this server does itself, and omitted what the limit left out of
//	matching - each a count of rows, none of them a figure of the data.
type answer struct {
	Scope    map[string]string     `json:"scope"`
	Answered int                   `json:"answered"`
	Matching int                   `json:"matching"`
	Omitted  int                   `json:"omitted"`
	Rows     []map[string]any      `json:"rows"`
	Summary  map[string]any        `json:"summary,omitempty"`
	Columns  map[string]headColumn `json:"columns,omitempty"`
	Notes    []string              `json:"notes,omitempty"`
}

type projectsInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type systemsInput struct {
	Process string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Limit   int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type baselinesInput struct {
	RProject string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type artifactsInput struct {
	RProject string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	LProject string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Baseline string `json:"baseline,omitempty" jsonschema:"a release or a library; the latest release and the latest library if not named"`
	Process  string `json:"process,omitempty" jsonschema:"the process the levels of the artifacts are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type maturityInput struct {
	RProject string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Release  string `json:"release,omitempty" jsonschema:"a release of the rproject; the latest if not named"`
	LProject string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Library  string `json:"library,omitempty" jsonschema:"a library of the lproject; the latest the release delivered if not named"`
	Level    string `json:"level,omitempty" jsonschema:"the level the rows count from, by name as the head says it (SYS.1, SWE.2 ...); the first requirement level if not named"`
	Platform string `json:"platform,omitempty" jsonschema:"the platform the results ran on; every one, *, if not named"`
	Launch   string `json:"launch,omitempty" jsonschema:"a launch of the platform; every one, *, if not named"`
	Stream   string `json:"stream,omitempty" jsonschema:"the stream; every one, *, if not named"`
	Function string `json:"function,omitempty" jsonschema:"only the requirements of this function; every function if not named"`
	Feature  string `json:"feature,omitempty" jsonschema:"only the requirements of this feature, which are then the rows; every feature if not named"`
	Priority string `json:"priority,omitempty" jsonschema:"high, medium or low; every priority if not named"`
	Safety   string `json:"safety,omitempty" jsonschema:"the safety class; every class if not named"`
	Process  string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type requirementsInput struct {
	View        string `json:"view,omitempty" jsonschema:"table - one row per requirement of the level, in one baseline - or chart - the states of the level per release; table if not named"`
	RProject    string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Release     string `json:"release,omitempty" jsonschema:"table only: a release of the rproject; the latest if not named"`
	LProject    string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Library     string `json:"library,omitempty" jsonschema:"table only: a library of the lproject; the latest the release delivered if not named"`
	Level       string `json:"level,omitempty" jsonschema:"the level, by name as the head says it (SYS.1, SWE.2, HARA ...); the first requirement level if not named, or where a requirement is named the level that holds it"`
	Requirement string `json:"requirement,omitempty" jsonschema:"table only: one requirement, by its key as the rows name it in object_key (R1F1:1 ...), at the level named or, where none is named, at the level that holds it; every requirement of the level if not named"`
	Platform    string `json:"platform,omitempty" jsonschema:"the platform the results ran on; every one, *, if not named"`
	Launch      string `json:"launch,omitempty" jsonschema:"a launch of the platform; every one, *, if not named"`
	Stream      string `json:"stream,omitempty" jsonschema:"the stream; every one, *, if not named"`
	Function    string `json:"function,omitempty" jsonschema:"only the requirements of this function; every function if not named"`
	Feature     string `json:"feature,omitempty" jsonschema:"only the requirements of this feature; every feature if not named"`
	Priority    string `json:"priority,omitempty" jsonschema:"high, medium or low; every priority if not named"`
	Safety      string `json:"safety,omitempty" jsonschema:"the safety class; every class if not named"`
	Process     string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Above       bool   `json:"above,omitempty" jsonschema:"table only: true adds the levels above each row, up to the roots, with their tests; not if not named"`
	Keys        bool   `json:"keys,omitempty" jsonschema:"table only: true writes in each cell its keys with their states (SYS_4 = approved, SYS_5 = draft) instead of their count; the count if not named"`
	Limit       int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type testsInput struct {
	View     string `json:"view,omitempty" jsonschema:"table - one row per test of the kind at the level, in one baseline - or chart - their states per release; table if not named"`
	RProject string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Release  string `json:"release,omitempty" jsonschema:"table only: a release of the rproject; the latest if not named"`
	LProject string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Library  string `json:"library,omitempty" jsonschema:"table only: a library of the lproject; the latest the release delivered if not named"`
	Level    string `json:"level,omitempty" jsonschema:"the requirement level the tests verify (SWE.1 ...), or the test level by its own name (SWE.6 ...); the first requirement level that has tests if not named"`
	Kind     string `json:"kind,omitempty" jsonschema:"TP test procedures, TC test cases or TR test results - TR in the chart only; TC if not named"`
	Platform string `json:"platform,omitempty" jsonschema:"the platform the results ran on; every one, *, if not named"`
	Launch   string `json:"launch,omitempty" jsonschema:"a launch of the platform; every one, *, if not named"`
	Stream   string `json:"stream,omitempty" jsonschema:"the stream; every one, *, if not named"`
	Function string `json:"function,omitempty" jsonschema:"only the tests of requirements of this function; every function if not named"`
	Feature  string `json:"feature,omitempty" jsonschema:"only the tests of requirements of this feature; every feature if not named"`
	Priority string `json:"priority,omitempty" jsonschema:"high, medium or low; every priority if not named"`
	Safety   string `json:"safety,omitempty" jsonschema:"the safety class; every class if not named"`
	Process  string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Above    bool   `json:"above,omitempty" jsonschema:"table only: true adds the levels above each row, up to the roots, with their tests; not if not named"`
	Keys     bool   `json:"keys,omitempty" jsonschema:"table only: true writes in each cell its keys with their states (SYS_4 = approved, SYS_5 = draft) instead of their count; the count if not named"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type codeInput struct {
	View      string `json:"view,omitempty" jsonschema:"table - one row per function of the code, in one baseline - or chart - their changes per library; table if not named"`
	RProject  string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Release   string `json:"release,omitempty" jsonschema:"table only: a release of the rproject; the latest if not named"`
	LProject  string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Library   string `json:"library,omitempty" jsonschema:"table only: a library of the lproject; the latest the release delivered if not named"`
	Kind      string `json:"kind,omitempty" jsonschema:"SC the source code or OC the object code - the kinds that are built; SC if not named"`
	Platform  string `json:"platform,omitempty" jsonschema:"the platform the results ran on; every one, *, if not named"`
	Launch    string `json:"launch,omitempty" jsonschema:"a launch of the platform; every one, *, if not named"`
	Stream    string `json:"stream,omitempty" jsonschema:"the stream; every one, *, if not named"`
	Function  string `json:"function,omitempty" jsonschema:"only the code of this function (function-1 ...), the one the requirements it implements carry; every function if not named"`
	Component string `json:"component,omitempty" jsonschema:"only the code of this component of the detailed design (component-1-1-1 ...); every component if not named"`
	Unit      string `json:"unit,omitempty" jsonschema:"only the code that implements the design of this unit (unit-1-1-1-1.c ...); every unit if not named"`
	Feature   string `json:"feature,omitempty" jsonschema:"only the code of this feature; every feature if not named"`
	Priority  string `json:"priority,omitempty" jsonschema:"high, medium or low; every priority if not named"`
	Safety    string `json:"safety,omitempty" jsonschema:"the safety class; every class if not named"`
	Process   string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Keys      bool   `json:"keys,omitempty" jsonschema:"table only: true writes in each cell its keys with their states (SYS_4 = approved, SYS_5 = draft) instead of their count; the count if not named"`
	Limit     int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type complianceInput struct {
	View     string `json:"view,omitempty" jsonschema:"table - the clauses of the standards in one release, each with the requirements that address it and its state - or chart - per release how many clauses are open, addressed and verified; table if not named"`
	RProject string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Release  string `json:"release,omitempty" jsonschema:"table only: a release of the rproject; the latest if not named"`
	LProject string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Library  string `json:"library,omitempty" jsonschema:"a library of the lproject; the latest the release delivered if not named"`
	Process  string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

type componentsInput struct {
	RProject string `json:"rproject" jsonschema:"the project - an rproject, as configuration names it"`
	Release  string `json:"release,omitempty" jsonschema:"a release of the rproject; the latest if not named"`
	LProject string `json:"lproject,omitempty" jsonschema:"the subsystem of the rproject; the reporter chooses the first if not named"`
	Kind     string `json:"kind,omitempty" jsonschema:"what is counted per component: R the requirements of the last requirement level of the head - what the table shows - or SC the code that implements them, or TP, TC or TR the tests of them, as the chart can; R if not named"`
	Process  string `json:"process,omitempty" jsonschema:"the process the levels are named in - automotive, airborne, railway, medical, industrial or software; the reporter's own if not named"`
	Limit    int    `json:"limit,omitempty" jsonschema:"how many rows to answer at most, 100 if not named"`
}

func (in testsInput) maturityInput() maturityInput {
	return maturityInput{RProject: in.RProject, Release: in.Release, LProject: in.LProject, Library: in.Library,
		Level: in.Level, Platform: in.Platform, Launch: in.Launch, Stream: in.Stream, Function: in.Function,
		Feature: in.Feature, Priority: in.Priority, Safety: in.Safety, Process: in.Process}
}

func (in codeInput) maturityInput() maturityInput {
	return maturityInput{RProject: in.RProject, Release: in.Release, LProject: in.LProject, Library: in.Library,
		Platform: in.Platform, Launch: in.Launch, Stream: in.Stream, Function: in.Function,
		Feature: in.Feature, Priority: in.Priority, Safety: in.Safety, Process: in.Process}
}

func (in requirementsInput) maturityInput() maturityInput {
	return maturityInput{RProject: in.RProject, Release: in.Release, LProject: in.LProject, Library: in.Library,
		Level: in.Level, Platform: in.Platform, Launch: in.Launch, Stream: in.Stream, Function: in.Function,
		Feature: in.Feature, Priority: in.Priority, Safety: in.Safety, Process: in.Process}
}

// @implements SR_1@1.2.1, SR_4@1.2.1
func addTools(server *mcp.Server, r *reporter) {

	mcp.AddTool(server, &mcp.Tool{
		Name: "projects",
		Description: "The projects tab: the rprojects of the organization and the " +
			"subsystems (lproject) each is split into, with the stores each keeps its work in and how " +
			"many baselines and artifacts it has. The baselines of a subsystem include the releases " +
			"it is assigned to, so they are not to be added to the rproject's.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in projectsInput) (*mcp.CallToolResult, answer, error) {
		a, err := projects(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "systems",
		Description: "The systems tab: the stores of the organization - each with its kind (DOORS, GIT ...) " +
			"and how many objects of which level it holds. The system an artifact names is one of these.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in systemsInput) (*mcp.CallToolResult, answer, error) {
		a, err := systems(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "baselines",
		Description: "The baselines tab: every baseline of a project - its releases and the libraries " +
			"of its subsystems - with category, start, end and how many artifacts each holds.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in baselinesInput) (*mcp.CallToolResult, answer, error) {
		a, err := baselines(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "version",
		Description: "No tab: the revision reporter-trace was built from, when, which data it answers " +
			"from and how many objects of each type it holds.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, map[string]any, error) {
		v, err := r.version(ctx)
		return nil, v, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "maturity",
		Description: "The maturity tab: one row per feature with the states of its requirements and " +
			"their tests on every level below the chosen one, and a summary row over all of them - " +
			"in one baseline, on the platform, launch and stream named, every one where none is. Named a feature, the rows are its " +
			"requirements. columns names the head's column of each key in the rows, by its name and the prefixes of the keys in it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in maturityInput) (*mcp.CallToolResult, answer, error) {
		a, err := maturity(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "requirements",
		Description: "The requirements tab. view table: one row per requirement of the chosen level, " +
			"keyed in mode, with what traces to it on the levels below - and, with above, the levels " +
			"above it up to the roots - and their tests and results, and a summary row; one baseline. view chart: the states of the level " +
			"per release - draft, review, approved, obsolete, passed, failed, total. columns names the " +
			"head's column of each key in the rows, by its name and the prefixes of the keys in it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in requirementsInput) (*mcp.CallToolResult, answer, error) {
		a, err := requirements(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "code",
		Description: "The code tab: the functions that implement the detailed design, SWE.3. view table: " +
			"one row per function, keyed in mode; its column - SC - holds its change against the library " +
			"before, new, changed or unchanged, and beside it stand the SWE.3 it implements and the chain " +
			"above them up to SYS.1 and the hazards, each with its tests and results, and a summary row; one " +
			"baseline. view chart: per library how many functions are new, changed and unchanged. columns " +
			"names the head's column of each key in the rows, by its name and the prefixes of the keys in it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in codeInput) (*mcp.CallToolResult, answer, error) {
		a, err := code(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "tests",
		Description: "The tests tab: the tests of one kind - test procedures, test cases or test results - " +
			"that verify a requirement level. view table: one row per test, with its states and the trace " +
			"below it - and, with above, the levels above it - and a summary row; one baseline, test " +
			"procedures and test cases only. view chart: their states " +
			"per release. columns names the head's column of each key in the rows, by its name and the prefixes of the keys in it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in testsInput) (*mcp.CallToolResult, answer, error) {
		a, err := tests(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "compliance",
		Description: "The compliance tab: the clauses of the standards and how far they are shown. view " +
			"table: one row per clause in one release, with the levels and requirements that address " +
			"it, how many address and verify it, and its status. view chart: per release how many " +
			"clauses are open, addressed and verified.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in complianceInput) (*mcp.CallToolResult, answer, error) {
		a, err := compliance(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "components",
		Description: "The components tab: one row per component and per unit of the last requirement level of the head, " +
			"of one subsystem in one release, over its libraries, with how many of its requirements - or " +
			"of the code that implements them, or of the tests of them, by kind - are in each state; " +
			"the code's states are its changes, new, changed and unchanged. The table and the chart of the tab " +
			"show these rows; the chart counts any kind, the table the requirements.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in componentsInput) (*mcp.CallToolResult, answer, error) {
		a, err := components(ctx, r, in)
		return nil, a, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "artifacts",
		Description: "The artifacts tab: the documents of a project and its subsystem, each with system, " +
			"module, revision, baseline and level - narrowed to one baseline.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in artifactsInput) (*mcp.CallToolResult, answer, error) {
		a, err := artifacts(ctx, r, in)
		return nil, a, err
	})
}

// projects answers GET /configuration/projects for the organization.
//
//	The one tool that takes no rproject: it is where the agent learns which
//	there are.
//
// @implements SR_2@1.3.1
func projects(ctx context.Context, r *reporter, in projectsInput) (answer, error) {

	var rows []map[string]any
	if err := r.get(ctx, "/configuration/projects", url.Values{}, &rows); err != nil {
		return answer{}, err
	}

	a := newAnswer(map[string]string{"organization": r.organization})
	a.Answered = len(rows)
	if len(rows) == 0 {
		a.note("the reporter answered no project for organization %s", r.organization)
	}
	a.limit(rows, in.Limit)
	return a, nil
}

// systems answers GET /configuration/systems for the organization.
//
//	Like projects it takes no rproject: the stores are the organization's,
//	and every project keeps its work in some of them.
//
// @implements SR_2@1.3.1, SR_7@1.3.1
func systems(ctx context.Context, r *reporter, in systemsInput) (answer, error) {

	query := url.Values{}
	if in.Process != "" {
		query.Set("process", in.Process)
	}
	var rows []map[string]any
	if err := r.get(ctx, "/configuration/systems", query, &rows); err != nil {
		return answer{}, err
	}

	scope := map[string]string{"organization": r.organization}
	if in.Process != "" {
		scope["process"] = in.Process
	}
	a := newAnswer(scope)
	a.Answered = len(rows)
	if len(rows) == 0 {
		a.note("the reporter answered no store for organization %s", r.organization)
	}
	a.limit(rows, in.Limit)
	return a, nil
}

// baselines answers GET /configuration/baselines for an rproject.
//
// @implements SR_2@1.3.1, SR_6@1.3.1
func baselines(ctx context.Context, r *reporter, in baselinesInput) (answer, error) {

	c, err := resolve(ctx, r, scope{RProject: in.RProject})
	if err != nil {
		return answer{}, err
	}

	var rows []map[string]any
	if err := r.get(ctx, "/configuration/baselines", url.Values{"rproject": {c.RProject}}, &rows); err != nil {
		return answer{}, err
	}

	a := newAnswer(map[string]string{"organization": c.Organization, "rproject": c.RProject})
	a.Answered = len(rows)
	a.limit(rows, in.Limit)
	return a, nil
}

// artifacts answers GET /configuration/artefacts for an rproject and an
// lproject, narrowed to the baselines asked for.
//
//	The route answers the artifacts of every baseline at once and takes no
//	baseline, so the narrowing is this server's own - and is said so in the
//	answer, with the rows it left out because they carry no baseline at all
//	(UN_PSF_03).
//
// @implements SR_2@1.3.1, SR_5@1.2.1, SR_6@1.3.1, SR_7@1.3.1
func artifacts(ctx context.Context, r *reporter, in artifactsInput) (answer, error) {

	c, err := resolve(ctx, r, scope{RProject: in.RProject, LProject: in.LProject, Process: in.Process})
	if err != nil {
		return answer{}, err
	}

	var rows []map[string]any
	query := url.Values{"rproject": {c.RProject}, "lproject": {c.LProject}}
	//	the process the levels of the artifacts are named in, as with every
	//	other tool whose route reads a head - this one sent none until
	//	2026-12-11 (SR_7)
	if in.Process != "" {
		query.Set("process", in.Process)
	}
	if err := r.get(ctx, "/configuration/artefacts", query, &rows); err != nil {
		return answer{}, err
	}

	wanted := []string{in.Baseline}
	if in.Baseline == "" {
		wanted = nonEmpty(c.Release, c.Library)
	}

	a := newAnswer(map[string]string{
		"organization": c.Organization,
		"rproject":     c.RProject,
		"lproject":     c.LProject,
		"baseline":     strings.Join(wanted, ", "),
		"process":      c.Process,
	})
	a.Answered = len(rows)

	if in.LProject == "" && len(c.LProjects) > 1 {
		a.note("lproject %s was chosen by the reporter; the subsystems of %s are %s",
			c.LProject, c.RProject, strings.Join(c.LProjects, ", "))
	}
	if in.Baseline == "" {
		a.note("no baseline was named: the latest release %s and the latest library %s", c.Release, c.Library)
	}

	kept := make([]map[string]any, 0, len(rows))
	without := 0
	for _, row := range rows {
		baseline, _ := row["baseline"].(string)
		if baseline == "" {
			without++
			continue
		}
		for _, w := range wanted {
			if baseline == w {
				kept = append(kept, row)
				break
			}
		}
	}
	a.note("narrowed by this server to baseline %s: the reporter answers every baseline at once",
		strings.Join(wanted, ", "))
	if without > 0 {
		a.note("%d artifacts carry no baseline and are in the answer of none", without)
	}
	if len(kept) == 0 {
		a.note("no artifact carries baseline %s; the baselines tool lists the baselines of %s",
			strings.Join(wanted, ", "), c.RProject)
	}

	a.limit(kept, in.Limit)
	return a, nil
}

// maturity answers GET /maturity/features for a scope, a level and the
// platform, launch and stream the results are read from.
//
// @implements SR_2@1.3.1
func maturity(ctx context.Context, r *reporter, in maturityInput) (answer, error) {

	t, err := traceOf(ctx, r, in, true)
	if err != nil {
		return answer{}, err
	}
	var table struct {
		Rows    []map[string]any `json:"rows"`
		Summary map[string]any   `json:"summary"`
	}
	if err := r.get(ctx, "/maturity/features", t.query, &table); err != nil {
		return answer{}, err
	}
	a := t.answer
	a.Answered = len(table.Rows)
	a.Summary = table.Summary
	a.limit(table.Rows, in.Limit)
	return a, nil
}

// requirements answers the requirements tab: GET /maturity/requirements in
// the table view, one row per requirement of the level, and GET
// /maturity/states in the chart view, the states of the level per release.
//
//	The chart is over the releases, so it takes no baseline; the table is
//	one baseline's. A requirement is asked of the reporter by its key, and
//	without a level the reporter finds the level that holds it.
//
// @implements SR_1@1.2.1, SR_2@1.3.1, SR_11@1.3.1, SR_12@1.3.1, SR_21@1.1.1
func requirements(ctx context.Context, r *reporter, in requirementsInput) (answer, error) {

	view := in.View
	if view == "" {
		view = "table"
	}
	if view != "table" && view != "chart" {
		return answer{}, fmt.Errorf("view %s is neither table nor chart", in.View)
	}
	if view == "chart" && (in.Release != "" || in.Library != "" || in.Requirement != "") {
		return answer{}, fmt.Errorf("the chart is over every release: it takes no release, library or requirement")
	}
	if view == "chart" && in.Above {
		return answer{}, fmt.Errorf("above is the table's: the chart counts the level alone")
	}
	if view == "chart" && in.Keys {
		return answer{}, fmt.Errorf("keys is the table's: the chart counts")
	}

	t, err := traceOf(ctx, r, in.maturityInput(), view == "table")
	if err != nil {
		return answer{}, err
	}
	a := t.answer
	a.Scope["view"] = view
	askAbove(t, a, in.Above)
	askKeys(t, a, in.Keys)
	if in.Requirement != "" {
		a = askKey(t, a, in.Requirement, in.Level == "")
	}

	if view == "chart" {
		var rows []map[string]any
		if err := r.get(ctx, "/maturity/states", t.query, &rows); err != nil {
			return answer{}, err
		}
		a.Answered = len(rows)
		a.limit(rows, in.Limit)
		return a, nil
	}

	var table struct {
		Level   string           `json:"level"`
		Rows    []map[string]any `json:"rows"`
		Summary map[string]any   `json:"summary"`
	}
	if err := r.get(ctx, "/maturity/requirements", t.query, &table); err != nil {
		return answer{}, err
	}
	a.Answered = len(table.Rows)
	a.Summary = table.Summary
	if in.Requirement != "" && in.Level == "" {
		a.Scope["level"] = a.Columns[table.Level].Name
		a.note("no level was named: %s, the level that holds requirement %s", a.Scope["level"], in.Requirement)
	}
	if in.Requirement != "" && len(table.Rows) == 0 {
		a.note("no requirement %s at level %s in this scope", in.Requirement, a.Scope["level"])
	}
	a.limit(table.Rows, in.Limit)
	return a, nil
}

// askKey asks the route for the one requirement of a key, and where no level
// was named for the level that holds it rather than the first one.
//
// @implements SR_21@1.1.1
func askKey(t trace, a answer, key string, anyLevel bool) answer {

	t.query.Set("key", key)
	a.Scope["requirement"] = key
	if !anyLevel {
		return a
	}
	t.query.Del("level")
	delete(a.Scope, "level")
	var notes []string
	for _, n := range a.Notes {
		if !strings.HasPrefix(n, "no level was named") {
			notes = append(notes, n)
		}
	}
	a.Notes = notes
	return a
}

// tests answers the tests tab: the routes of the requirements tab, asked at
// the test column of a kind that verifies the chosen requirement level.
//
//	The pairing of level and test column is the head's - a test column says
//	which requirement column it verifies - as viewer-trace reads it
//	(testColumnOf in tabs.js). The table is a table of tests and the route
//	refuses a result column, so TR is the chart's alone.
//
// @implements SR_1@1.2.1, SR_9@1.3.1, SR_11@1.3.1, SR_12@1.3.1
func tests(ctx context.Context, r *reporter, in testsInput) (answer, error) {

	view, err := viewOf(in.View)
	if err != nil {
		return answer{}, err
	}
	if view == "chart" && (in.Release != "" || in.Library != "") {
		return answer{}, fmt.Errorf("the chart is over every release: it takes no release or library")
	}
	kind := strings.ToUpper(in.Kind)
	if kind == "" {
		kind = "TC"
	}
	columnKind := map[string]string{"TP": "testprocedure", "TC": "testcase", "TR": "testresult"}[kind]
	if columnKind == "" {
		return answer{}, fmt.Errorf("kind %s is none of TP, TC and TR", in.Kind)
	}
	if kind == "TR" && view == "table" {
		return answer{}, fmt.Errorf("the table is one of test procedures or test cases; test results are in the chart")
	}
	if view == "chart" && in.Above {
		return answer{}, fmt.Errorf("above is the table's: the chart counts the level alone")
	}
	if view == "chart" && in.Keys {
		return answer{}, fmt.Errorf("keys is the table's: the chart counts")
	}

	t, err := traceAt(ctx, r, in.maturityInput(), view == "table", "the first requirement level of the head that has tests",
		func(columns []column) (column, string, error) {
			return testColumnOf(columns, in.Level, columnKind)
		})
	if err != nil {
		return answer{}, err
	}
	a := t.answer
	a.Scope["view"] = view
	a.Scope["kind"] = kind
	a.Scope["column"] = a.Columns[t.query.Get("level")].Name
	askAbove(t, a, in.Above)
	askKeys(t, a, in.Keys)
	if in.Kind == "" {
		a.note("no kind was named: TC, the test cases")
	}
	return askTrace(ctx, r, t, a, view, in.Limit)
}

// codeKinds are the kinds of code the code tab switches between, and the
// column of each - viewer-trace's codeKinds in tabs.js. SC since
// 2026-11-11, OC since 2026-12-19: one level per kind of code, the kinds of
// coverage are no levels of their own (attributes.md 25.1.1).
var codeKinds = map[string]string{"SC": "sc1", "OC": "oc1"}

// code answers the code tab: the routes of the requirements tab, asked at
// the column of the kind of code. The reporter makes a row of each function
// with the chain above it, and counts their changes per library.
//
// @implements SR_1@1.2.1, SR_10@1.3.1, SR_12@1.3.1
func code(ctx context.Context, r *reporter, in codeInput) (answer, error) {

	view, err := viewOf(in.View)
	if err != nil {
		return answer{}, err
	}
	if view == "chart" && (in.Release != "" || in.Library != "") {
		return answer{}, fmt.Errorf("the chart is over every library: it takes no release or library")
	}
	if view == "chart" && in.Keys {
		return answer{}, fmt.Errorf("keys is the table's: the chart counts")
	}
	kind := strings.ToUpper(in.Kind)
	if kind == "" {
		kind = "SC"
	}
	key, known := codeKinds[kind]
	if !known {
		return answer{}, fmt.Errorf("kind %s is not built; the kinds are SC and OC", in.Kind)
	}

	//	the column is the level, so traceAt notes no level left open: the
	//	kind says which column, and the note on the kind says what was chosen
	at := in.maturityInput()
	at.Level = key
	t, err := traceAt(ctx, r, at, view == "table", "the code",
		func(columns []column) (column, string, error) {
			for _, col := range columns {
				if col.Key == key {
					return col, col.Name, nil
				}
			}
			return column{}, "", fmt.Errorf("the head of this project has no %s column", kind)
		})
	if err != nil {
		return answer{}, err
	}
	a := t.answer
	a.Scope["view"] = view
	a.Scope["kind"] = kind
	askKeys(t, a, in.Keys)
	for key, value := range map[string]string{"component": in.Component, "unit": in.Unit} {
		if value != "" {
			t.query.Set(key, value)
			a.Scope[key] = value
		}
	}
	if in.Kind == "" {
		a.note("no kind was named: SC, the source code")
	}
	return askTrace(ctx, r, t, a, view, in.Limit)
}

// compliance answers the compliance tab: GET /maturity/compliance in the
// table view, the clauses of one release, and GET /maturity/compliance/states
// in the chart view, the clauses counted per release.
//
// @implements SR_1@1.2.1, SR_2@1.3.1, SR_5@1.2.1, SR_6@1.3.1, SR_7@1.3.1
func compliance(ctx context.Context, r *reporter, in complianceInput) (answer, error) {

	view, err := viewOf(in.View)
	if err != nil {
		return answer{}, err
	}
	if view == "chart" && in.Release != "" {
		return answer{}, fmt.Errorf("the chart is over every release: it takes no release")
	}
	c, err := resolve(ctx, r, scope{RProject: in.RProject, Release: in.Release, LProject: in.LProject,
		Library: in.Library, Process: in.Process})
	if err != nil {
		return answer{}, err
	}
	if in.Release != "" && c.Release != in.Release {
		return answer{}, fmt.Errorf("release %s is no release of %s; its releases are %s",
			in.Release, c.RProject, strings.Join(c.Releases, ", "))
	}
	if in.Library != "" && c.Library != in.Library {
		return answer{}, fmt.Errorf("library %s is no library of %s; its libraries are %s",
			in.Library, c.LProject, strings.Join(c.Libraries, ", "))
	}

	query := url.Values{"rproject": {c.RProject}, "lproject": {c.LProject}, "library": {c.Library}}
	scope := map[string]string{"organization": c.Organization, "rproject": c.RProject,
		"lproject": c.LProject, "library": c.Library, "process": c.Process, "view": view}
	route := "/maturity/compliance/states"
	if view == "table" {
		query.Set("release", c.Release)
		scope["release"] = c.Release
		route = "/maturity/compliance"
	}
	if in.Process != "" {
		query.Set("process", in.Process)
	}

	var rows []map[string]any
	if err := r.get(ctx, route, query, &rows); err != nil {
		return answer{}, err
	}
	a := newAnswer(scope)
	a.Answered = len(rows)
	if in.LProject == "" && len(c.LProjects) > 1 {
		a.note("lproject %s was chosen by the reporter; the subsystems of %s are %s",
			c.LProject, c.RProject, strings.Join(c.LProjects, ", "))
	}
	if view == "table" && in.Release == "" && in.Library == "" {
		a.note("no baseline was named: the latest release %s and the latest library %s", c.Release, c.Library)
	}
	if view == "chart" && in.Library == "" {
		a.note("no library was named: %s, the latest library the latest release delivered", c.Library)
	}
	a.limit(rows, in.Limit)
	return a, nil
}

// components answers the components tab: GET /maturity/components, the
// components of one lproject in the library the configuration resolved - the
// newest it delivered where none is named, as the viewer sends it.
//
//	library was a star here until 2026-11-25, and a star on the library is
//	every lproject since, each in its newest library: the lproject named
//	would have been answered for all of them.
//
//	One route for table and chart: they differ in what is counted, the
//	requirements of the last requirement level for R, its code for SC, the
//	test column verifying it for TP, TC and TR. The reporter chooses the
//	column off the head and names it in each row; this sent the column as
//	level until 2026-11-25, r7 for every head, and refused tools, whose head
//	ends its requirements at r5.
//
// @implements SR_2@1.3.1, SR_5@1.2.1, SR_6@1.3.1, SR_7@1.3.1
func components(ctx context.Context, r *reporter, in componentsInput) (answer, error) {

	kind := strings.ToUpper(in.Kind)
	if kind == "" {
		kind = "R"
	}
	switch kind {
	case "R", "SC", "TP", "TC", "TR":
	default:
		return answer{}, fmt.Errorf("kind %s is none of R, SC, TP, TC and TR", in.Kind)
	}
	c, err := resolve(ctx, r, scope{RProject: in.RProject, Release: in.Release, LProject: in.LProject, Process: in.Process})
	if err != nil {
		return answer{}, err
	}
	if in.Release != "" && c.Release != in.Release {
		return answer{}, fmt.Errorf("release %s is no release of %s; its releases are %s",
			in.Release, c.RProject, strings.Join(c.Releases, ", "))
	}

	//	the chosen lproject, the first where none is named
	query := url.Values{"rproject": {c.RProject}, "release": {c.Release}, "lproject": {c.LProject},
		"library": {c.Library}, "kind": {kind}}
	if in.Process != "" {
		query.Set("process", in.Process)
	}
	var rows []map[string]any
	if err := r.get(ctx, "/maturity/components", query, &rows); err != nil {
		return answer{}, err
	}
	//	the column the reporter counted, as the head names it
	counted := ""
	if len(rows) > 0 {
		counted, _ = rows[0]["counted"].(string)
	}
	a := newAnswer(map[string]string{"organization": c.Organization, "rproject": c.RProject,
		"release": c.Release, "lproject": c.LProject, "library": c.Library, "kind": kind, "column": counted,
		"process": c.Process})
	a.Answered = len(rows)
	if in.Release == "" {
		a.note("no release was named: the latest, %s", c.Release)
	}
	if in.Kind == "" {
		a.note("no kind was named: R, the requirements of the last requirement level")
	}
	a.limit(rows, in.Limit)
	return a, nil
}

// viewOf answers the view a tool is asked in, table where none is named.
//
// @implements SR_1@1.2.1
func viewOf(view string) (string, error) {

	switch view {
	case "", "table":
		return "table", nil
	case "chart":
		return "chart", nil
	}
	return "", fmt.Errorf("view %s is neither table nor chart", view)
}

// askAbove asks the route for the levels above each row, where above is
// named - the reporter walks the chain only then, as the viewer's switch
// asks it, since 2026-11-18
//
// @implements SR_11@1.3.1
func askAbove(t trace, a answer, above bool) {
	if above {
		t.query.Set("above", "true")
		a.Scope["above"] = "true"
	}
}

// askKeys asks the route for the keys in the cells instead of their count,
// where keys is named, as the viewer's switch asks it, since 2026-11-18
//
// @implements SR_12@1.3.1
func askKeys(t trace, a answer, keys bool) {
	if keys {
		t.query.Set("keys", "true")
		a.Scope["keys"] = "true"
	}
}

// askTrace asks the table or the chart route of a trace and puts the rows
// into the answer - /maturity/requirements with its summary, or
// /maturity/states.
//
// @implements SR_2@1.3.1
func askTrace(ctx context.Context, r *reporter, t trace, a answer, view string, limit int) (answer, error) {

	if view == "chart" {
		var rows []map[string]any
		if err := r.get(ctx, "/maturity/states", t.query, &rows); err != nil {
			return answer{}, err
		}
		a.Answered = len(rows)
		a.limit(rows, limit)
		return a, nil
	}
	var table struct {
		Rows    []map[string]any `json:"rows"`
		Summary map[string]any   `json:"summary"`
	}
	if err := r.get(ctx, "/maturity/requirements", t.query, &table); err != nil {
		return answer{}, err
	}
	a.Answered = len(table.Rows)
	a.Summary = table.Summary
	a.limit(table.Rows, limit)
	return a, nil
}

// testColumnOf finds the test column of a kind that verifies a requirement
// level. Where no level is named, the level is the first requirement column
// of the head that any test column verifies - viewer-trace's default - and
// a kind that level lacks is refused, as the viewer greys it out.
//
// @implements SR_9@1.3.1
func testColumnOf(columns []column, levelName, columnKind string) (column, string, error) {

	verified := map[string]bool{}
	for _, col := range columns {
		if col.Verifies != "" {
			verified[col.Verifies] = true
		}
	}
	//	a test level said by its own name - SWE.6 for SWE.6 TP - is the
	//	requirement level its column verifies
	for _, col := range columns {
		if levelName != "" && col.Kind == columnKind && col.Verifies != "" &&
			(strings.EqualFold(col.Name, levelName) || strings.HasPrefix(strings.ToUpper(col.Name), strings.ToUpper(levelName)+" ")) {
			for _, req := range columns {
				if req.Key == col.Verifies {
					return col, req.Name, nil
				}
			}
		}
	}
	var level column
	var tested []string
	for _, col := range columns {
		if col.Kind != "requirement" || !verified[col.Key] {
			continue
		}
		tested = append(tested, col.Name)
		if level.Key == "" && (levelName == "" || strings.EqualFold(col.Name, levelName) || col.Key == levelName) {
			level = col
		}
	}
	if level.Key == "" {
		if levelName == "" {
			return column{}, "", fmt.Errorf("the head of this project has no requirement level with tests")
		}
		return column{}, "", fmt.Errorf("level %s has no tests; the levels that have are %s",
			levelName, strings.Join(tested, ", "))
	}
	var having []string
	for _, col := range columns {
		if col.Kind == columnKind && col.Verifies == level.Key {
			return col, level.Name, nil
		}
	}
	for _, col := range columns {
		if col.Kind == columnKind && col.Verifies != "" {
			for _, req := range columns {
				if req.Key == col.Verifies {
					having = append(having, req.Name)
				}
			}
		}
	}
	return column{}, "", fmt.Errorf("level %s has no %s column; the levels that have one are %s",
		level.Name, columnKind, strings.Join(having, ", "))
}

// trace is what the trace routes are asked with, and the answer begun with
// its scope, the head's columns and a note for every choice made.
type trace struct {
	query  url.Values
	answer answer
}

// traceOf resolves the scope of a trace route. What the agent leaves open is
// chosen as viewer-trace chooses it: the latest baseline, the first
// requirement level of the head, the first platform with its first launch,
// the first stream - and the answer says each choice.
//
//	withBaseline is false for /maturity/states, which is over every release
//	and takes neither release nor library.
func traceOf(ctx context.Context, r *reporter, in maturityInput, withBaseline bool) (trace, error) {
	return traceAt(ctx, r, in, withBaseline, "the first requirement level of the head",
		func(columns []column) (column, string, error) {
			level, err := levelOf(columns, in.Level)
			return level, level.Name, err
		})
}

// traceAt is traceOf with the column the route is asked at chosen by pick,
// which answers the column and the name the scope says the level by; first
// says which level pick chooses where none is named.
//
// @implements SR_5@1.2.1, SR_6@1.3.1, SR_7@1.3.1, SR_8@1.3.1, SR_9@1.3.1
func traceAt(ctx context.Context, r *reporter, in maturityInput, withBaseline bool, first string,
	pick func([]column) (column, string, error)) (trace, error) {

	c, err := resolve(ctx, r, scope{RProject: in.RProject, Release: in.Release, LProject: in.LProject,
		Library: in.Library, Process: in.Process})
	if err != nil {
		return trace{}, err
	}
	if in.Release != "" && c.Release != in.Release {
		return trace{}, fmt.Errorf("release %s is no release of %s; its releases are %s",
			in.Release, c.RProject, strings.Join(c.Releases, ", "))
	}
	if in.Library != "" && c.Library != in.Library {
		return trace{}, fmt.Errorf("library %s is no library of %s; its libraries are %s",
			in.Library, c.LProject, strings.Join(c.Libraries, ", "))
	}
	level, levelName, err := pick(c.Columns)
	if err != nil {
		return trace{}, err
	}
	p, launch, stream, err := runOf(c, in.Platform, in.Launch, in.Stream)
	if err != nil {
		return trace{}, err
	}

	query := url.Values{"rproject": {c.RProject}, "lproject": {c.LProject},
		"level": {level.Key}, "platform": {p}, "launch": {launch}, "stream": {stream}}
	scope := map[string]string{"organization": c.Organization, "rproject": c.RProject,
		"lproject": c.LProject, "level": levelName, "platform": p, "launch": launch, "stream": stream,
		"process": c.Process}
	if withBaseline {
		query.Set("release", c.Release)
		query.Set("library", c.Library)
		scope["release"], scope["library"] = c.Release, c.Library
	}
	for key, value := range map[string]string{"function": in.Function, "feature": in.Feature,
		"priority": in.Priority, "safety": in.Safety, "process": in.Process} {
		if value != "" {
			query.Set(key, value)
			scope[key] = value
		}
	}

	a := newAnswer(scope)
	a.Columns = columnsOf(c.Columns)
	if withBaseline && in.Release == "" && in.Library == "" {
		a.note("no baseline was named: the latest release %s and the latest library %s", c.Release, c.Library)
	}
	if in.LProject == "" && len(c.LProjects) > 1 {
		a.note("lproject %s was chosen by the reporter; the subsystems of %s are %s",
			c.LProject, c.RProject, strings.Join(c.LProjects, ", "))
	}
	if in.Level == "" {
		a.note("no level was named: %s, %s", levelName, first)
	}
	if in.Platform == "" || in.Launch == "" || in.Stream == "" {
		a.note("the results are read from platform %s, launch %s and stream %s - every one, *, where none was named",
			p, launch, stream)
	}
	return trace{query: query, answer: a}, nil
}

// levelOf finds the column a level name stands for, or the first
// requirement level where none is named - viewer-trace's default.
//
//	A key is taken as well, though the user never says one.
//
// @implements SR_9@1.3.1
func levelOf(columns []column, name string) (column, error) {

	var levels []string
	for _, col := range columns {
		if col.Kind != "requirement" && col.Kind != "hazard" {
			continue
		}
		if name == "" && col.Kind == "requirement" {
			return col, nil
		}
		if name != "" && (strings.EqualFold(col.Name, name) || col.Key == name) {
			return col, nil
		}
		levels = append(levels, col.Name)
	}
	if name == "" {
		return column{}, fmt.Errorf("the head of this project names no requirement level")
	}
	return column{}, fmt.Errorf("level %s is not in the head of this project; its levels are %s",
		name, strings.Join(levels, ", "))
}

// runOf picks the platform, launch and stream results are read from: the
// named one, or every one, *, where none is named - as viewer-trace shows them
// with nothing chosen. A launch belongs to one platform and is looked up in
// that platform's list, or in every platform's where the platform is every one.
//
// @implements SR_8@1.3.1
func runOf(c configuration, platformName, launch, stream string) (string, string, string, error) {

	var names []string
	var chosen []platform
	for _, p := range c.Platforms {
		names = append(names, p.Platform)
		if every(platformName) || p.Platform == platformName {
			chosen = append(chosen, p)
		}
	}
	if len(chosen) == 0 {
		return "", "", "", fmt.Errorf("platform %s is not one of %s; its platforms are %s",
			platformName, c.RProject, strings.Join(names, ", "))
	}
	if every(platformName) {
		platformName = all
	}

	if every(launch) {
		launch = all
	} else {
		var launches []string
		for _, p := range chosen {
			launches = append(launches, p.Launches...)
		}
		if !slices.Contains(launches, launch) {
			return "", "", "", fmt.Errorf("launch %s is no launch of platform %s; its launches are %s",
				launch, platformName, strings.Join(launches, ", "))
		}
	}

	if every(stream) {
		stream = all
	} else if !slices.Contains(c.Streams, stream) {
		return "", "", "", fmt.Errorf("stream %s is not one of %s; its streams are %s",
			stream, c.RProject, strings.Join(c.Streams, ", "))
	}
	return platformName, launch, stream, nil
}

// all is every value of a narrowing, as the reporter takes it
const all = "*"

// every says whether a value left open or named as every one stands for all
func every(named string) bool { return named == "" || named == all }

// resolve asks the reporter which scope a call stands for, and refuses a
// value the reporter does not know.
//
//	PUT /configuration answers an empty rproject for one it does not know,
//	and GET /configuration/baselines answers null with a 200 - so without
//	this an unknown project reads as a project without baselines.
//
// @implements SR_6@1.3.1
func resolve(ctx context.Context, r *reporter, s scope) (configuration, error) {

	if s.RProject == "" {
		return configuration{}, fmt.Errorf("name the project (rproject)")
	}
	c, err := r.configuration(ctx, s)
	if err != nil {
		return c, err
	}
	if c.RProject == "" {
		return c, fmt.Errorf("rproject %s is no project of %s; its projects are %s",
			s.RProject, r.organization, strings.Join(c.RProjects, ", "))
	}
	if s.LProject != "" && c.LProject == "" {
		return c, fmt.Errorf("lproject %s is no subsystem of %s; its subsystems are %s",
			s.LProject, c.RProject, strings.Join(c.LProjects, ", "))
	}
	return c, nil
}

// newAnswer starts an answer with its scope.
func newAnswer(scope map[string]string) answer {
	return answer{Scope: scope, Rows: []map[string]any{}}
}

// headColumn is a column of the head as an answer names it: by its name and
// the prefixes of the keys that stand in it, so that an assistant can tell
// which column holds a key - ARCR_338 under ARC.
type headColumn struct {
	Name     string   `json:"name"`
	Prefixes []string `json:"prefixes"`
}

// columnsOf names the columns of the head by their key, each with its name
// and its prefixes in the order of the head; a column whose head names no
// prefix has an empty list, never none.
//
// @implements SR_20@1.1.1
func columnsOf(columns []column) map[string]headColumn {

	named := map[string]headColumn{}
	for _, col := range columns {
		prefixes := []string{}
		for _, prefix := range strings.Split(col.Prefix, ",") {
			if prefix = strings.TrimSpace(prefix); prefix != "" {
				prefixes = append(prefixes, prefix)
			}
		}
		named[col.Key] = headColumn{Name: col.Name, Prefixes: prefixes}
	}
	return named
}

// limit puts the first rows into the answer and counts the rest.
//
// @implements SR_3@1.2.1, SR_15@1.2.1
func (a *answer) limit(rows []map[string]any, limit int) {

	if limit <= 0 {
		limit = defaultLimit
	}
	a.Matching = len(rows)
	if len(rows) > limit {
		a.Omitted = len(rows) - limit
		rows = rows[:limit]
		a.note("%d of %d rows left out by limit %d", a.Omitted, a.Matching, limit)
	}
	a.Rows = append(a.Rows, rows...)
}

func (a *answer) note(format string, args ...any) {
	a.Notes = append(a.Notes, fmt.Sprintf(format, args...))
}

func nonEmpty(values ...string) []string {
	var kept []string
	for _, v := range values {
		if v != "" {
			kept = append(kept, v)
		}
	}
	return kept
}
