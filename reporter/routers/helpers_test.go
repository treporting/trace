//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package routers

import (
	"fmt"
	"github.com/geldata/gel-go/geltypes"
	"github.com/gofiber/fiber/v2"
	model "github.com/treporting/trace/storage"
	"net"
	"reflect"
	"slices"
	"testing"
)

// importOn is the address of the routes of an import, writing into store,
// for the length of the test; store nil is a reporter answering from memory.
func importOn(t *testing.T, store model.Import) string {
	t.Helper()

	SetImportStore(store)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(RefuseAnUnknownKey)
	RouteImport(app)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() {
		_ = app.Shutdown()
		SetImportStore(nil)
	})
	return "http://" + listener.Addr().String()
}

// handed is a small import, handed by the calls an extractor makes: a
// release of a project, a requirement of the project and one of a level
// below it, a test case with its result and a test procedure, a hazard and
// a measure that asks for the requirement, a clause the requirement
// addresses, a component it is allocated to, a piece of code with its
// coverage and the unit it gives the requirement, and the head.
func handed(t *testing.T, to model.Import) {
	t.Helper()

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	project := &model.EdgedbProject{Organization: "o", Name: "p", Category: "rproject"}
	must(to.WriteProject(project))
	system := &model.EdgedbSystem{Organization: "o", Name: "specs", Category: "GITHUB"}
	must(to.WriteSystem(system))
	must(to.InsertLinkSystemProject(*system, *project))
	release := &model.EdgedbBaseline{Organization: "o", Project: "p", Name: "R1", Category: "release",
		StartAt: "2026-12-01T00:00:00Z", EndAt: "2026-12-02T00:00:00Z"}
	must(to.WriteBaseline(release))
	must(to.InsertLinkBaselineProject(*release, *project))
	artifact := &model.EdgedbArtifact{Organization: "o", Project: "p", Baseline: "R1", ModuleID: "req.yaml"}
	must(to.WriteArtifact(artifact))
	must(to.InsertLinkArtifactBaseline(*artifact, *release))
	must(to.InsertLinkArtifactSystem(*artifact, *system))

	parent := &model.EdgedbRequirement{Organization: "o", Project: "p", Release: "R1", ObjectKey: "UN_1",
		ModuleID: "un.yaml", ObjectID: 1, Version: "1.1.1", Level: "r1", Priority: "high", MPlatformLaunch: "pl=1_a", IsRoot: true}
	must(to.WriteRequirement(parent))
	child := &model.EdgedbRequirement{Organization: "o", Project: "p", Release: "R1", ObjectKey: "SYS_1",
		ModuleID: "sys.yaml", ObjectID: 1, Version: "1.1.1", Level: "r2"}
	must(to.WriteRequirement(child))
	must(to.InsertLinkRequirement(*parent, *child))

	test := &model.EdgedbTest{Organization: "o", Project: "p", Release: "R1", ObjectKey: "TC_1", Version: "1.1.1",
		Level: "r2tc", Digest: "d1"}
	must(to.WriteTestcase(test))
	must(to.InsertLinkRequirementTestcase(*child, *test))
	result := &model.EdgedbTestresult{Organization: "o", Project: "p", Release: "R1", ObjectKey: "TC_1",
		Level: "r2tr", Status: "passed"}
	must(to.WriteTestresult(result))
	must(to.InsertLinkTestcaseTestresult(*test, *result))
	procedure := &model.EdgedbTest{Organization: "o", Project: "p", Release: "R1",
		ObjectKey: "check_test.go@TestCheck", ModuleID: "check_test.go", Version: "1.1.1", Level: "r2tp", Digest: "d3"}
	must(to.WriteTestcase(procedure))
	must(to.InsertLinkTestprocedureTestcase(*procedure, *test))

	hazard := &model.EdgedbHazard{Organization: "o", Project: "p", Release: "R1", ObjectKey: "HAZ_1",
		ModuleID: "hazards.yaml", ObjectID: 1, Version: "1.1.1", Level: "h1", MSafety: "B"}
	measure := &model.EdgedbHazard{Organization: "o", Project: "p", Release: "R1", ObjectKey: "MEAS_1",
		ModuleID: "hazards.yaml", ObjectID: 2, Version: "1.1.1", Level: "h2"}
	must(to.WriteHazardBatch([]*model.EdgedbHazard{hazard, measure}))
	must(to.InsertLinkHazardHazard(*hazard, *measure))
	must(to.InsertLinkHazardRequirement(*measure, *child))

	clause := &model.EdgedbNormative{Organization: "o", Project: "p", Release: "R1", ObjectKey: "6.4.1",
		ModuleID: "norm.yaml", ObjectID: 1, Version: "1.1.1", Level: "n1"}
	must(to.WriteNormativeBatch([]*model.EdgedbNormative{clause}))
	must(to.InsertLinkNormativeRequirement(*clause, *child))
	component := &model.EdgedbComponent{Organization: "o", Project: "p", Release: "R1", Name: "component-1"}
	must(to.WriteComponent(component))
	must(to.InsertLinkComponentRequirement(*component, *child))

	code := &model.EdgedbCode{Organization: "o", Project: "p", Release: "R1", ModuleID: "check.go",
		ObjectKey: "check.go@Check", Level: "sc1", Digest: "d2"}
	must(to.WriteCodeBatch([]*model.EdgedbCode{code}))
	must(to.InsertLinkRequirementCode(*child, *code))
	must(to.WriteRequirementUnits([]*model.EdgedbRequirement{{ID: child.ID, ObjectKey: "SYS_1", Unit: "check.go"}}))
	must(to.WriteCodeCoverage([]*model.EdgedbCode{{ID: code.ID, ObjectKey: "check.go@Check", Coverage: "called; 7/15",
		CoverageCalled: true, CoverageStatements: 15, CoverageStatementsRun: 7}}))

	must(to.WriteHeader("o", "p", []model.EdgedbHeader{
		{Organization: "o", Project: "p", At: 0, Key: "r1", Name: "UN", Prefix: "UN"},
		{Organization: "o", Project: "p", At: 1, Key: "r2", Name: "SYS", Prefix: "SYS"},
	}))
}

// kept is what a storage holds of handed, read back by the calls of an
// import, as lines to compare.
func kept(t *testing.T, from model.Import) []string {
	t.Helper()

	var lines []string
	for _, key := range []struct{ key, level string }{{"UN_1", "r1"}, {"SYS_1", "r2"}} {
		found, err := from.FindRequirements("o", []string{"p", "q"}, "R1", key.key, key.level)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range found {
			lines = append(lines, fmt.Sprintf("requirement %s@%s %s %s priority=%s unit=%s", r.ObjectKey, r.Version,
				r.Level, r.Project, r.Priority, r.Unit))
		}
	}
	for what, read := range map[string]func(o, p, r, l string) (map[string]string, error){
		"code": from.CodeDigests, "test": from.TestDigests} {
		digests, err := read("o", "p", "R1", "")
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprintf("%s digests %v", what, digests))
	}
	var code []model.EdgedbCode
	if err := from.Find("code", model.Narrowing{Organization: "o"}, &code); err != nil {
		t.Fatal(err)
	}
	for _, piece := range code {
		lines = append(lines, fmt.Sprintf("code %s coverage=%q called=%v statements=%d run=%d", piece.ObjectKey,
			piece.Coverage, piece.CoverageCalled, piece.CoverageStatements, piece.CoverageStatementsRun))
	}
	head, err := from.ReadHeader("o", "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, column := range head {
		lines = append(lines, fmt.Sprintf("head %d %s %s %s", column.At, column.Key, column.Name, column.Prefix))
	}
	//	every kind, by the narrowing of rest-api-trace.json
	none := ""
	for _, kind := range model.ImportKinds {
		narrowing := model.Narrowing{Organization: "o"}
		if slices.Contains(kind.Narrows(), "library") {
			narrowing.Library = &none
		}
		all := reflect.New(reflect.SliceOf(kind.Type))
		if err := from.Find(kind.Name, narrowing, all.Interface()); err != nil {
			t.Fatal(err)
		}
		var names []string
		for i := 0; i < all.Elem().Len(); i++ {
			object := all.Elem().Index(i)
			name := ""
			for _, field := range []string{"ObjectKey", "Name", "ModuleID", "Key"} {
				if f := object.FieldByName(field); f.IsValid() && f.String() != "" {
					name = f.String()
					break
				}
			}
			if object.FieldByName("ID").Interface() == (geltypes.UUID{}) {
				name += " without an id"
			}
			names = append(names, name)
		}
		slices.Sort(names)
		lines = append(lines, fmt.Sprintf("find %s %v", kind.Name, names))
	}
	release := model.EdgedbBaseline{Organization: "o", Project: "p", Name: "R1", Category: "release"}
	if found, err := from.FindBaseline(&release); err != nil || !found {
		t.Fatalf("FindBaseline = %v, %v", found, err)
	}
	lines = append(lines, "release "+release.StartAt+" "+release.EndAt)
	slices.Sort(lines)
	return lines
}
