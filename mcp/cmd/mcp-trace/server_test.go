//go:build unit

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeReporter answers the four routes this server asks, with the shapes
// reporter-trace answers them in - taken from the container on 8086.
//
//	It knows the rprojects rproject-1.1, with one subsystem, and rproject-1.2, with three.
//	asked collects the query of every GET, so a test can see what was sent.
func fakeReporter(t *testing.T, asked *[]string) *httptest.Server {

	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("PUT /api/v1/configuration", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &body)
		c := configuration{Organization: "organization-1", RProjects: []string{"rproject-1.1", "rproject-1.2"}}
		switch body["rproject"] {
		case "rproject-1.1":
			c.RProject, c.Release, c.LProject, c.Library = "rproject-1.1", "release-1.1.5", "lproject-1.1.1", "library-1.1.1.30"
			c.LProjects = []string{"lproject-1.1.1"}
			c.Releases = []string{"release-1.1.4", "release-1.1.5"}
			if body["release"] == "release-1.1.4" {
				c.Release, c.Library = "release-1.1.4", "library-1.1.1.20"
			}
			c.Process = "automotive"
			c.Columns = []column{{Name: "HARA", Key: "h1", Kind: "hazard"}, {Name: "SYS.1", Key: "r4", Prefix: "SYS1", Kind: "requirement"},
				{Name: "SYS.2", Key: "r5", Kind: "requirement"}, {Name: "SYS.2 TC", Key: "r5tc", Kind: "testcase"},
				{Name: "SWE.6 TP", Key: "r5tp", Kind: "testprocedure", Verifies: "r5"},
				{Name: "SWE.6 TC", Key: "r5tci", Kind: "testcase", Verifies: "r5"},
				{Name: "SWE.6 TR PiL", Key: "r5tr", Kind: "testresult", Verifies: "r5"},
				{Name: "SWE.3", Key: "r7", Kind: "requirement"},
				{Name: "SC", Key: "sc1", Kind: "implementation"},
				{Name: "OC", Key: "oc1", Kind: "implementation"},
				{Name: "SWE.4 TC", Key: "r7tc", Kind: "testcase", Verifies: "r7"}}
			c.Platforms = []platform{{Platform: "platform-1", Launches: []string{"1_branch-1", "2_branch-1"}},
				{Platform: "platform-2", Launches: []string{"1_branch-2"}}}
			c.Streams = []string{"stream-1", "stream-2"}
		case "rproject-1.2":
			c.RProject, c.Release, c.Library = "rproject-1.2", "release-1.2.5", "library-1.2.1.30"
			c.LProjects = []string{"lproject-1.2.1", "lproject-1.2.2", "lproject-1.2.3"}
			c.LProject = "lproject-1.2.1"
			if body["lproject"] != "" && body["lproject"] != "lproject-1.2.1" {
				c.LProject = ""
			}
		}
		_ = json.NewEncoder(w).Encode(c)
	})
	mux.HandleFunc("GET /api/v1/version", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"service":"reporter-trace","revision":"236419f","data":"mem=medium"}`))
	})
	mux.HandleFunc("GET /api/v1/configuration/projects", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`[{"name":"rproject-1.1","category":"rproject","childOf":"","baselines":5},
			{"name":"lproject-1.1.1","category":"lproject","childOf":"rproject-1.1","baselines":35}]`))
	})
	mux.HandleFunc("GET /api/v1/configuration/systems", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		if p := r.URL.Query().Get("process"); p != "" && p != "airborne" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte("unknown value on parameter=process"))
			return
		}
		_, _ = w.Write([]byte(`[{"name":"s-1","category":"DOORS","total":66},{"name":"s-3","category":"GIT","total":8644}]`))
	})
	mux.HandleFunc("GET /api/v1/configuration/baselines", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`[{"name":"release-1.1.1","category":"release","artifacts":30},
			{"name":"library-1.1.1.1","category":"library","artifacts":104}]`))
	})
	mux.HandleFunc("GET /api/v1/maturity/features", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`{"header":["SYS.1","SYS.2"],
			"rows":[{"id":1,"feature":"feature-1.1","r4":"approved=22"},{"id":2,"feature":"feature-1.2","r4":"draft=2"}],
			"summary":{"row":2,"r4":"approved=22, draft=2"}}`))
	})
	mux.HandleFunc("GET /api/v1/maturity/requirements", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		if q := r.URL.Query(); q.Get("key") != "" {
			keyAnswer(w, q)
			return
		}
		_, _ = w.Write([]byte(`{"rows":[{"id":1,"object_key":"R1F1:1","r4":"approved=1","r5":"approved=2"},
			{"id":2,"object_key":"R1F1:2","r4":"draft=1"}],"summary":{"row":2,"r4":"approved=1, draft=1"}}`))
	})
	mux.HandleFunc("GET /api/v1/maturity/states", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`[{"name":"release-1.1.4","kind":"release","draft":90,"total":90},
			{"name":"release-1.1.5","kind":"release","approved":96,"total":120}]`))
	})
	mux.HandleFunc("GET /api/v1/maturity/compliance", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`[{"clause":"N1S1:1","status":"verified"},{"clause":"N1S1:2","status":"addressed"}]`))
	})
	mux.HandleFunc("GET /api/v1/maturity/compliance/states", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`[{"name":"release-1.1.4","open":5,"total":75},{"name":"release-1.1.5","open":0,"total":75}]`))
	})
	mux.HandleFunc("GET /api/v1/maturity/components", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		_, _ = w.Write([]byte(`[{"name":"component-1-1-1","category":"component","level":"SWE.3","total":18,"counted":"SWE.3"},
			{"name":"unit-1-1-1-1.c","category":"unit","parent":"component-1-1-1","total":3}]`))
	})
	mux.HandleFunc("GET /api/v1/configuration/artefacts", func(w http.ResponseWriter, r *http.Request) {
		*asked = append(*asked, r.URL.RawQuery)
		if p := r.URL.Query().Get("process"); p != "" && p != "airborne" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte("unknown value on parameter=process"))
			return
		}
		_, _ = w.Write([]byte(`[{"name":"a","baseline":"release-1.1.1"},{"name":"b","baseline":"release-1.1.5"},
			{"name":"c","baseline":"library-1.1.1.30"},{"name":"d","baseline":"library-1.1.1.30"},{"name":"e"}]`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// keyAnswer is what the fake reporter answers a key with: R9 is held at no
// level, every other key at r4, the cells with keys and the hazard above
// where asked for.
func keyAnswer(w http.ResponseWriter, q url.Values) {

	key, level := q.Get("key"), q.Get("level")
	if key == "R9" && level == "" {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("the baseline holds no requirement R9"))
		return
	}
	if level == "" {
		level = "r4"
	}
	if level != "r4" {
		_ = json.NewEncoder(w).Encode(map[string]any{"level": level, "summary": map[string]any{"row": 0}})
		return
	}
	row := map[string]any{"id": 1, "object_key": key, "r4": "draft=1"}
	if q.Get("keys") == "true" {
		row["r4"] = key + " = draft"
	}
	if q.Get("above") == "true" {
		row["h1"] = "HAZ_1 = approved"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"level": "r4", "rows": []any{row},
		"summary": map[string]any{"row": 1}})
}

// connect starts the server against base and answers a client session on it.
func connect(t *testing.T, base string) *mcp.ClientSession {

	t.Helper()
	ctx := context.Background()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := newServer(newReporter(base, "organization-1"), "").Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// call calls a tool and answers its answer, or the text of its error.
func call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (answer, string) {

	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	text := result.Content[0].(*mcp.TextContent).Text
	if result.IsError {
		return answer{}, text
	}
	var a answer
	if err := json.Unmarshal([]byte(text), &a); err != nil {
		t.Fatal(err)
	}
	return a, ""
}

func Test_connect_sendsTheInstructions(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	if got := session.InitializeResult().Instructions; got != instructionsFor("") {
		t.Errorf("instructions = %q", got)
	}
}

// @implements TC_56@1.1.1, TC_57@1.1.1
func Test_instructions_sayWhereTheViewerIs(t *testing.T) {

	if got := instructionsFor("https://viewer.example.com/app-trace.html"); !strings.HasSuffix(got,
		"viewer-trace runs at https://viewer.example.com/app-trace.html.") {
		t.Errorf("instructions = %q", got)
	}
	if got := instructionsFor(""); !strings.Contains(got, "not told where viewer-trace runs") {
		t.Errorf("instructions = %q", got)
	}
}

// @implements TC_4@1.2.1
func Test_projects_needsNoProject(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "projects", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	if a.Answered != 2 || len(a.Rows) != 2 || a.Rows[1]["childOf"] != "rproject-1.1" {
		t.Errorf("answered %d, rows %v", a.Answered, a.Rows)
	}
	if a.Scope["organization"] != "organization-1" || len(a.Scope) != 1 {
		t.Errorf("scope = %v", a.Scope)
	}
	if len(asked) != 1 || asked[0] != "format=json&organization=organization-1" {
		t.Errorf("asked %v", asked)
	}
}

// @implements TC_27@1.2.1
func Test_systems(t *testing.T) {

	tests := []struct {
		name      string
		args      map[string]any
		wantQuery string
		wantRows  int
		wantError string
	}{
		{name: "the reporter's process", args: map[string]any{},
			wantQuery: "format=json&organization=organization-1", wantRows: 2},
		{name: "a named process", args: map[string]any{"process": "airborne"},
			wantQuery: "format=json&organization=organization-1&process=airborne", wantRows: 2},
		{name: "an unknown process", args: map[string]any{"process": "nautical"},
			wantQuery: "format=json&organization=organization-1&process=nautical", wantError: "422"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked []string
			session := connect(t, fakeReporter(t, &asked).URL)

			a, failed := call(t, session, "systems", tt.args)
			if tt.wantError != "" {
				if !strings.Contains(failed, tt.wantError) {
					t.Errorf("error = %q", failed)
				}
			} else if failed != "" || len(a.Rows) != tt.wantRows {
				t.Errorf("error %q, rows %v", failed, a.Rows)
			}
			if len(asked) != 1 || asked[0] != tt.wantQuery {
				t.Errorf("asked %v", asked)
			}
		})
	}
}

// @implements TC_54@1.1.1
func Test_version(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "version"})
	if err != nil || result.IsError {
		t.Fatalf("err %v, result %v", err, result)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &v); err != nil {
		t.Fatal(err)
	}
	if v["revision"] != "236419f" || v["data"] != "mem=medium" {
		t.Errorf("version = %v", v)
	}
}

func Test_baselines(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "baselines", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	if a.Answered != 2 || a.Matching != 2 || a.Omitted != 0 || len(a.Rows) != 2 {
		t.Errorf("answered %d, matching %d, omitted %d, rows %d", a.Answered, a.Matching, a.Omitted, len(a.Rows))
	}
	if a.Scope["organization"] != "organization-1" || a.Scope["rproject"] != "rproject-1.1" {
		t.Errorf("scope = %v", a.Scope)
	}
	if len(asked) != 1 || !strings.Contains(asked[0], "organization=organization-1") || !strings.Contains(asked[0], "rproject=rproject-1.1") {
		t.Errorf("asked %v", asked)
	}
}

// @implements TC_24@2.1.1
func Test_baselines_refusesAnUnknownProject(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	_, failed := call(t, session, "baselines", map[string]any{"rproject": "NOPE"})
	if !strings.Contains(failed, "NOPE is no project of organization-1") || !strings.Contains(failed, "rproject-1.1, rproject-1.2") {
		t.Errorf("error = %q", failed)
	}
	if len(asked) != 0 {
		t.Errorf("baselines asked although the project is unknown: %v", asked)
	}
}

func Test_baselines_requiresTheProject(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	if _, failed := call(t, session, "baselines", map[string]any{}); failed == "" {
		t.Error("no rproject was accepted")
	}
}

// @implements TC_6@1.2.1, TC_18@2.1.1
func Test_artifacts_answersTheLatestBaselineByDefault(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "artifacts", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	if a.Answered != 5 || a.Matching != 3 || len(a.Rows) != 3 {
		t.Errorf("answered %d, matching %d, rows %d", a.Answered, a.Matching, len(a.Rows))
	}
	if a.Scope["baseline"] != "release-1.1.5, library-1.1.1.30" || a.Scope["lproject"] != "lproject-1.1.1" {
		t.Errorf("scope = %v", a.Scope)
	}
	notes := strings.Join(a.Notes, "\n")
	for _, want := range []string{"latest release release-1.1.5", "narrowed by this server", "1 artifacts carry no baseline"} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes do not say %q:\n%s", want, notes)
		}
	}
	if strings.Contains(notes, "was chosen by the reporter") {
		t.Errorf("rproject-1.1 has one subsystem, nothing was chosen:\n%s", notes)
	}
}

// The process the assistant names goes with the request of the artifacts,
// as with every tool whose route reads a head; none where it names none.
//
// @implements TC_27@1.2.1
func Test_artifacts_sendTheProcess(t *testing.T) {

	for _, c := range []struct {
		name, process, wantQuery, wantError string
	}{
		{name: "the reporter's own", wantQuery: "format=json&lproject=lproject-1.1.1&organization=organization-1&rproject=rproject-1.1"},
		{name: "a named one", process: "airborne",
			wantQuery: "format=json&lproject=lproject-1.1.1&organization=organization-1&process=airborne&rproject=rproject-1.1"},
		{name: "an unknown one", process: "nautical", wantError: "422"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var asked []string
			session := connect(t, fakeReporter(t, &asked).URL)
			args := map[string]any{"rproject": "rproject-1.1"}
			if c.process != "" {
				args["process"] = c.process
			}
			_, failed := call(t, session, "artifacts", args)
			if c.wantError != "" {
				if !strings.Contains(failed, c.wantError) {
					t.Errorf("failed %q, want %s", failed, c.wantError)
				}
				return
			}
			if failed != "" {
				t.Fatal(failed)
			}
			if len(asked) != 1 || asked[0] != c.wantQuery {
				t.Errorf("asked %v, want %s", asked, c.wantQuery)
			}
		})
	}
}

// @implements TC_18@2.1.1
func Test_artifacts_namesTheSubsystemTheReporterChose(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "artifacts", map[string]any{"rproject": "rproject-1.2"})
	if failed != "" {
		t.Fatal(failed)
	}
	if !strings.Contains(strings.Join(a.Notes, "\n"), "lproject lproject-1.2.1 was chosen by the reporter; the subsystems of rproject-1.2 are lproject-1.2.1, lproject-1.2.2, lproject-1.2.3") {
		t.Errorf("notes = %v", a.Notes)
	}
}

func Test_artifacts_refusesAnUnknownSubsystem(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	_, failed := call(t, session, "artifacts", map[string]any{"rproject": "rproject-1.2", "lproject": "LXX"})
	if !strings.Contains(failed, "LXX is no subsystem of rproject-1.2") {
		t.Errorf("error = %q", failed)
	}
}

// @implements TC_10@1.2.1, TC_13@1.2.1
func Test_artifacts_namedBaselineAndLimit(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "artifacts", map[string]any{"rproject": "rproject-1.1", "baseline": "library-1.1.1.30", "limit": 1})
	if failed != "" {
		t.Fatal(failed)
	}
	if a.Matching != 2 || a.Omitted != 1 || len(a.Rows) != 1 {
		t.Errorf("matching %d, omitted %d, rows %d", a.Matching, a.Omitted, len(a.Rows))
	}
	if !strings.Contains(strings.Join(a.Notes, "\n"), "1 of 2 rows left out by limit 1") {
		t.Errorf("notes = %v", a.Notes)
	}
}

// @implements TC_7@1.2.1
func Test_artifacts_saysWhenNoArtifactCarriesTheBaseline(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "artifacts", map[string]any{"rproject": "rproject-1.1", "baseline": "R999"})
	if failed != "" {
		t.Fatal(failed)
	}
	if a.Matching != 0 || !strings.Contains(strings.Join(a.Notes, "\n"), "no artifact carries baseline R999") {
		t.Errorf("matching %d, notes %v", a.Matching, a.Notes)
	}
}

// @implements TC_45@2.1.1, TC_47@2.1.1
func Test_reporterError_isHandedOn(t *testing.T) {

	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("the data source cannot be read"))
	}))
	defer gone.Close()
	session := connect(t, gone.URL)

	_, failed := call(t, session, "baselines", map[string]any{"rproject": "rproject-1.1"})
	if !strings.Contains(failed, "503") || !strings.Contains(failed, "the data source cannot be read") {
		t.Errorf("error = %q", failed)
	}
}

func Test_unreachableReporter_isSaid(t *testing.T) {

	gone := httptest.NewServer(http.NotFoundHandler())
	base := gone.URL
	gone.Close()
	session := connect(t, base)

	_, failed := call(t, session, "baselines", map[string]any{"rproject": "rproject-1.1"})
	if !strings.Contains(failed, "cannot be reached") {
		t.Errorf("error = %q", failed)
	}
}

// @implements TC_49@2.1.1, TC_50@3.1.1
func Test_parseOptions(t *testing.T) {

	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{name: "default host", args: []string{"-organization", "organization-1"},
			want: options{host: "http://localhost:8086", organization: "organization-1"}},
		{name: "host", args: []string{"-organization", "organization-1", "-host", "http://reporter.example.com:8086"},
			want: options{host: "http://reporter.example.com:8086", organization: "organization-1"}},
		{name: "http", args: []string{"-organization", "organization-1", "-http", "127.0.0.1:8090"},
			want: options{host: "http://localhost:8086", organization: "organization-1", http: "127.0.0.1:8090"}},
		{name: "viewer", args: []string{"-organization", "organization-1", "-viewer", "https://viewer.example.com/app-trace.html"},
			want: options{host: "http://localhost:8086", organization: "organization-1", viewer: "https://viewer.example.com/app-trace.html"}},
		{name: "an option it does not take", args: []string{"-organization", "organization-1", "-port", "8090"}, wantErr: true},
		{name: "no organization", args: []string{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOptions(tt.args, io.Discard)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// @implements TC_55@1.1.1
func Test_http_answersLikeStdio(t *testing.T) {

	var asked []string
	reporter := fakeReporter(t, &asked)
	web := httptest.NewServer(httpHandler(newServer(newReporter(reporter.URL, "organization-1"), "")))
	t.Cleanup(web.Close)

	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).
		Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: web.URL}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })

	if got := session.InitializeResult().Instructions; got != instructionsFor("") {
		t.Errorf("instructions = %q", got)
	}
	a, failed := call(t, session, "baselines", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" || a.Answered != 2 {
		t.Errorf("answer = %+v, error = %q", a, failed)
	}
}

// A proxy in front of the server has to send a loopback host: a public one is refused.
func Test_http_refusesAPublicHostOnTheLoopback(t *testing.T) {

	web := httptest.NewServer(httpHandler(newServer(newReporter("http://127.0.0.1:1", "organization-1"), "")))
	t.Cleanup(web.Close)

	req, _ := http.NewRequest(http.MethodPost, web.URL, strings.NewReader("{}"))
	req.Host = "mcp.example.com"
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403", res.StatusCode)
	}
}

// @implements TC_5@1.2.1, TC_18@2.1.1, TC_20@1.2.1, TC_30@1.2.1, TC_32@1.2.1, TC_35@1.2.1, TC_64@1.1.1
func Test_maturity_choosesAsTheViewerDoes(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "maturity", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	want := "format=json&launch=%2A&level=r4&library=library-1.1.1.30&lproject=lproject-1.1.1&organization=organization-1" +
		"&platform=%2A&release=release-1.1.5&rproject=rproject-1.1&stream=%2A"
	if asked[len(asked)-1] != want {
		t.Errorf("asked %s", asked[len(asked)-1])
	}
	if a.Scope["level"] != "SYS.1" || a.Answered != 2 || a.Summary["row"] != float64(2) || a.Columns["r4"].Name != "SYS.1" {
		t.Errorf("answer = %+v", a)
	}
	if a.Scope["platform"] != "*" || a.Scope["launch"] != "*" || a.Scope["stream"] != "*" {
		t.Errorf("scope = %v, want platform, launch and stream as *", a.Scope)
	}
	if len(a.Notes) != 3 {
		t.Errorf("notes = %q", a.Notes)
	}
	if notes := strings.Join(a.Notes, "\n"); !strings.Contains(notes, "platform *, launch * and stream * - every one, *, where none was named") {
		t.Errorf("the notes do not name platform, launch and stream as every one:\n%s", notes)
	}
}

// A launch named and no platform: it is looked up in every platform, and the
// platform stays every one; a launch named as every one is sent as *.
//
// @implements TC_32@1.2.1, TC_64@1.1.1
func Test_maturity_aLaunchOfEveryPlatform(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	for _, c := range []struct{ launch, want string }{
		{"1_branch-2", "launch=1_branch-2&"},
		{"*", "launch=%2A&"},
	} {
		if _, failed := call(t, session, "maturity", map[string]any{"rproject": "rproject-1.1", "launch": c.launch}); failed != "" {
			t.Fatalf("launch %s: %s", c.launch, failed)
		}
		got := asked[len(asked)-1]
		if !strings.Contains(got, c.want) || !strings.Contains(got, "platform=%2A&") {
			t.Errorf("launch %s: asked %s, want %s and platform=%%2A", c.launch, got, c.want)
		}
	}
	if _, failed := call(t, session, "maturity", map[string]any{"rproject": "rproject-1.1", "launch": "9_none"}); !strings.Contains(failed,
		"launch 9_none is no launch of platform *; its launches are 1_branch-1, 2_branch-1, 1_branch-2") {
		t.Errorf("error = %q", failed)
	}
}

// @implements TC_33@1.2.1
func Test_maturity_namedLevelPlatformAndFilters(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	_, failed := call(t, session, "maturity", map[string]any{"rproject": "rproject-1.1", "release": "release-1.1.4",
		"level": "sys.2", "platform": "platform-2", "stream": "stream-2", "priority": "high"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	for _, part := range []string{"level=r5", "platform=platform-2", "launch=%2A", "stream=stream-2",
		"priority=high", "release=release-1.1.4", "library=library-1.1.1.20"} {
		if !strings.Contains(got, part) {
			t.Errorf("asked %s, without %s", got, part)
		}
	}
}

// @implements TC_24@2.1.1, TC_36@2.1.1
func Test_maturity_refusesWhatTheProjectDoesNotHave(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	for args, want := range map[string]string{
		`{"level":"SWE.9"}`:                               "its levels are HARA, SYS.1, SYS.2",
		`{"release":"R999"}`:                              "its releases are release-1.1.4, release-1.1.5",
		`{"platform":"platform-9"}`:                       "its platforms are platform-1, platform-2",
		`{"platform":"platform-2","launch":"1_branch-1"}`: "its launches are 1_branch-2",
		`{"stream":"stream-9"}`:                           "its streams are stream-1, stream-2",
	} {
		var m map[string]any
		_ = json.Unmarshal([]byte(args), &m)
		m["rproject"] = "rproject-1.1"
		if _, failed := call(t, session, "maturity", m); !strings.Contains(failed, want) {
			t.Errorf("%s: error = %q", args, failed)
		}
	}
}

// @implements TC_2@1.2.1, TC_5@1.2.1, TC_33@1.2.1
func Test_requirements_tableIsOneBaseline(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "level": "SYS.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if !strings.Contains(got, "release=release-1.1.5") || !strings.Contains(got, "level=r4") {
		t.Errorf("asked %s", got)
	}
	if a.Scope["view"] != "table" || a.Answered != 2 || a.Summary["row"] != float64(2) {
		t.Errorf("answer = %+v", a)
	}
}

// @implements TC_7@1.2.1
func Test_requirements_oneRequirementNotAtTheLevel(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "requirement": "R1F1:2",
		"level": "SYS.2"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if !strings.Contains(got, "key=R1F1%3A2") || !strings.Contains(got, "level=r5") {
		t.Errorf("asked %s", got)
	}
	if a.Answered != 0 || len(a.Rows) != 0 || !strings.Contains(strings.Join(a.Notes, "|"), "no requirement R1F1:2 at level SYS.2") {
		t.Errorf("answer = %+v", a)
	}
}

// @implements TC_61@1.1.1
func Test_requirements_keyWithoutLevel(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "requirement": "R1F1:2"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if !strings.Contains(got, "key=R1F1%3A2") || strings.Contains(got, "level=") {
		t.Errorf("asked %s", got)
	}
	if a.Answered != 1 || a.Rows[0]["object_key"] != "R1F1:2" || a.Scope["requirement"] != "R1F1:2" || a.Scope["level"] != "SYS.1" {
		t.Errorf("answer = %+v", a)
	}
	notes := strings.Join(a.Notes, "|")
	if !strings.Contains(notes, "no level was named: SYS.1, the level that holds requirement R1F1:2") ||
		strings.Contains(notes, "the first requirement level") {
		t.Errorf("notes = %q", a.Notes)
	}
}

// @implements TC_62@1.1.1
func Test_requirements_keyWithWhatIsLinked(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "requirement": "R1F1:2",
		"above": true, "keys": true})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if !strings.Contains(got, "above=true") || !strings.Contains(got, "keys=true") {
		t.Errorf("asked %s", got)
	}
	if a.Answered != 1 || a.Rows[0]["h1"] != "HAZ_1 = approved" || a.Rows[0]["r4"] != "R1F1:2 = draft" {
		t.Errorf("rows = %+v", a.Rows)
	}
}

// @implements TC_63@1.1.1
func Test_requirements_keyHeldNowhere(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	_, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "requirement": "R9"})
	if !strings.Contains(failed, "the baseline holds no requirement R9") {
		t.Errorf("error = %q", failed)
	}
}

// @implements TC_3@2.1.1
func Test_requirements_chartIsOverTheReleases(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "view": "chart"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if strings.Contains(got, "release=") || strings.Contains(got, "library=") {
		t.Errorf("asked %s", got)
	}
	if _, ok := a.Scope["release"]; ok || a.Answered != 2 || a.Scope["view"] != "chart" {
		t.Errorf("answer = %+v", a)
	}
	if _, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "view": "chart",
		"release": "release-1.1.5"}); !strings.Contains(failed, "takes no release") {
		t.Errorf("error = %q", failed)
	}
	if _, failed := call(t, session, "requirements", map[string]any{"rproject": "rproject-1.1", "view": "tree"}); !strings.Contains(failed, "neither table nor chart") {
		t.Errorf("error = %q", failed)
	}
}

// @implements TC_34@1.2.1
func Test_tests_askTheTestColumnOfTheLevel(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "tests", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	if !strings.Contains(asked[len(asked)-1], "level=r5tci") {
		t.Errorf("asked %s", asked[len(asked)-1])
	}
	if a.Scope["level"] != "SYS.2" || a.Scope["kind"] != "TC" || a.Scope["column"] != "SWE.6 TC" || a.Summary == nil {
		t.Errorf("scope = %v", a.Scope)
	}

	//	the test level by its own name
	if _, failed := call(t, session, "tests", map[string]any{"rproject": "rproject-1.1", "level": "SWE.6", "kind": "TP"}); failed != "" {
		t.Fatal(failed)
	}
	if !strings.Contains(asked[len(asked)-1], "level=r5tp") {
		t.Errorf("asked %s", asked[len(asked)-1])
	}
}

func Test_tests_resultsAreTheChartsAlone(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	if _, failed := call(t, session, "tests", map[string]any{"rproject": "rproject-1.1", "kind": "TR"}); !strings.Contains(failed, "test results are in the chart") {
		t.Errorf("error = %q", failed)
	}
	a, failed := call(t, session, "tests", map[string]any{"rproject": "rproject-1.1", "kind": "TR", "view": "chart"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if !strings.Contains(got, "level=r5tr") || strings.Contains(got, "release=") || a.Answered != 2 {
		t.Errorf("asked %s, answer %+v", got, a)
	}
	if _, failed := call(t, session, "tests", map[string]any{"rproject": "rproject-1.1", "level": "SYS.1"}); !strings.Contains(failed, "the levels that have are SYS.2") {
		t.Errorf("error = %q", failed)
	}
	if _, failed := call(t, session, "tests", map[string]any{"rproject": "rproject-1.1", "kind": "XY"}); !strings.Contains(failed, "none of TP, TC and TR") {
		t.Errorf("error = %q", failed)
	}
}

// the code tab asks the routes of the requirements tab at the code column
//
// @implements TC_37@1.2.1
func Test_code_asksTheColumnOfTheKind(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)

	a, failed := call(t, session, "code", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if !strings.Contains(got, "level=sc1") || !strings.Contains(got, "release=release-1.1.5") || a.Summary == nil {
		t.Errorf("asked %s, answer %+v", got, a)
	}
	if a.Scope["level"] != "SC" || a.Scope["kind"] != "SC" || a.Scope["view"] != "table" {
		t.Errorf("scope = %v", a.Scope)
	}
	for _, note := range a.Notes {
		if strings.HasPrefix(note, "no level was named") {
			t.Errorf("a level note on the code tab, which has no level to choose: %q", note)
		}
	}

	//	the chart is over every library
	a, failed = call(t, session, "code", map[string]any{"rproject": "rproject-1.1", "view": "chart"})
	if failed != "" {
		t.Fatal(failed)
	}
	got = asked[len(asked)-1]
	if !strings.Contains(got, "level=sc1") || strings.Contains(got, "release=") || a.Answered != 2 {
		t.Errorf("asked %s, answer %+v", got, a)
	}
	if _, failed := call(t, session, "code", map[string]any{"rproject": "rproject-1.1", "view": "chart", "library": "library-1.1.1.30"}); !strings.Contains(failed, "takes no release or library") {
		t.Errorf("error = %q", failed)
	}
	//	the object code, at its own column
	a, failed = call(t, session, "code", map[string]any{"rproject": "rproject-1.1", "kind": "oc"})
	if failed != "" {
		t.Fatal(failed)
	}
	if got = asked[len(asked)-1]; !strings.Contains(got, "level=oc1") || a.Scope["kind"] != "OC" || a.Scope["level"] != "OC" {
		t.Errorf("asked %s, scope %v", got, a.Scope)
	}
	if _, failed := call(t, session, "code", map[string]any{"rproject": "rproject-1.1", "kind": "HW"}); !strings.Contains(failed, "kind HW is not built; the kinds are SC and OC") {
		t.Errorf("error = %q", failed)
	}
	//	narrowed to a component and a unit, in the table and the chart
	for _, view := range []string{"table", "chart"} {
		a, failed = call(t, session, "code", map[string]any{"rproject": "rproject-1.1", "view": view,
			"component": "component-1-1-1", "unit": "unit-1-1-1-1.c"})
		if failed != "" {
			t.Fatal(failed)
		}
		got = asked[len(asked)-1]
		if !strings.Contains(got, "component=component-1-1-1") || !strings.Contains(got, "unit=unit-1-1-1-1.c") ||
			a.Scope["component"] != "component-1-1-1" || a.Scope["unit"] != "unit-1-1-1-1.c" {
			t.Errorf("%s: asked %s, scope %v", view, got, a.Scope)
		}
	}

	//	a project whose head has no code column
	if _, failed := call(t, session, "code", map[string]any{"rproject": "rproject-1.2"}); !strings.Contains(failed, "no SC column") {
		t.Errorf("error = %q", failed)
	}
}

func Test_compliance_tableAndChart(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "compliance", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	if !strings.Contains(asked[len(asked)-1], "release=release-1.1.5") || a.Answered != 2 || a.Scope["view"] != "table" {
		t.Errorf("asked %s, answer %+v", asked[len(asked)-1], a)
	}
	a, failed = call(t, session, "compliance", map[string]any{"rproject": "rproject-1.1", "view": "chart"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	if strings.Contains(got, "release=") || !strings.Contains(got, "library=library-1.1.1.30") || a.Answered != 2 {
		t.Errorf("asked %s, answer %+v", got, a)
	}
	if _, failed := call(t, session, "compliance", map[string]any{"rproject": "rproject-1.1", "view": "chart", "release": "release-1.1.5"}); !strings.Contains(failed, "takes no release") {
		t.Errorf("error = %q", failed)
	}
}

// @implements TC_22@1.2.1
func Test_components_ofTheChosenSubsystemOfARelease(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "components", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := asked[len(asked)-1]
	for _, want := range []string{"release=release-1.1.5", "lproject=lproject-1.1.1", "library=library-1.1.1.30", "kind=R"} {
		if !strings.Contains(got, want) {
			t.Errorf("asked %s, want %s", got, want)
		}
	}
	if a.Answered != 2 || a.Scope["kind"] != "R" || a.Scope["column"] != "SWE.3" {
		t.Errorf("answer %+v", a)
	}

	//	the kind and never a column: the reporter chooses the column off the
	//	head, the last requirement level - r5 in the head of tools
	for _, kind := range []string{"TC", "SC"} {
		if _, failed := call(t, session, "components", map[string]any{"rproject": "rproject-1.1", "release": "release-1.1.4", "kind": kind}); failed != "" {
			t.Fatal(failed)
		}
		if got := asked[len(asked)-1]; !strings.Contains(got, "kind="+kind) || !strings.Contains(got, "release=release-1.1.4") ||
			strings.Contains(got, "level=") {
			t.Errorf("asked %s", got)
		}
	}
	if _, failed := call(t, session, "components", map[string]any{"rproject": "rproject-1.1", "kind": "XY"}); !strings.Contains(failed, "none of R, SC, TP, TC and TR") {
		t.Errorf("error = %q", failed)
	}
}

// above asks the reporter for the levels above each row, in the tables of the
// requirements and the tests tab, and is the table's alone.
//
// @implements TC_39@1.2.1, TC_40@1.2.1, TC_41@2.1.1
func Test_requirementsAndTests_aboveOnlyWhereNamed(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	for _, tool := range []string{"requirements", "tests"} {
		if _, failed := call(t, session, tool, map[string]any{"rproject": "rproject-1.1"}); failed != "" {
			t.Fatal(failed)
		}
		if got := asked[len(asked)-1]; strings.Contains(got, "above=") {
			t.Errorf("%s without above asked %s", tool, got)
		}
		a, failed := call(t, session, tool, map[string]any{"rproject": "rproject-1.1", "above": true})
		if failed != "" {
			t.Fatal(failed)
		}
		if got := asked[len(asked)-1]; !strings.Contains(got, "above=true") || a.Scope["above"] != "true" {
			t.Errorf("%s with above asked %s, scope %v", tool, got, a.Scope)
		}
		if _, failed := call(t, session, tool, map[string]any{"rproject": "rproject-1.1", "view": "chart", "above": true}); !strings.Contains(failed, "above is the table's") {
			t.Errorf("%s chart with above: error = %q", tool, failed)
		}
	}
}

// keys is sent only where named, by the three tables, and the chart refuses
// it - as the viewer's switch, since 2026-11-18
//
// @implements TC_42@1.2.1, TC_43@1.2.1, TC_44@2.1.1
func Test_requirementsTestsAndCode_keysOnlyWhereNamed(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	for _, tool := range []string{"requirements", "tests", "code"} {
		if _, failed := call(t, session, tool, map[string]any{"rproject": "rproject-1.1"}); failed != "" {
			t.Fatal(failed)
		}
		if got := asked[len(asked)-1]; strings.Contains(got, "keys=") {
			t.Errorf("%s without keys asked %s", tool, got)
		}
		a, failed := call(t, session, tool, map[string]any{"rproject": "rproject-1.1", "keys": true})
		if failed != "" {
			t.Fatal(failed)
		}
		if got := asked[len(asked)-1]; !strings.Contains(got, "keys=true") || a.Scope["keys"] != "true" {
			t.Errorf("%s with keys asked %s, scope %v", tool, got, a.Scope)
		}
		if _, failed := call(t, session, tool, map[string]any{"rproject": "rproject-1.1", "view": "chart", "keys": true}); !strings.Contains(failed, "keys is the table's") {
			t.Errorf("%s chart with keys: error = %q", tool, failed)
		}
	}
}
