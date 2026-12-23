//go:build unit

package generator

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

//
// Tests for the generator of the synthetic data.
//
// Every preset is exercised once so the size variables it sets are covered and
// the generated shape is checked against those variables.
//

// create synthetic data
//
//	each preset must produce the number of organizations, rprojects,
//	releases and components its sizes ask for
//
// @implements TC_1@1.1.1, TC_3@2.1.1
func Test_CreateSyntheticData_Formats(t *testing.T) {

	tests := []struct {
		name   string
		format string
		slow   bool
	}{
		{name: "tiny", format: "tiny"},
		//	tiny, and not the sizes the run before left - see PresetSizes
		{name: "an unknown format is tiny", format: "does-not-exist"},
		{name: "small", format: "small"},
		{name: "medium", format: "medium"},
		{name: "large", format: "large", slow: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			if tt.slow && testing.Short() {
				t.Skip("skipped in short mode, the preset takes a long time to generate")
			}
			//	the quick gate generates nothing above its own preset
			if (tt.format == "medium" || tt.slow) && heavyPreset(t) != "medium" {
				t.Skip("the quick gate runs on " + heavyPreset(t) + ", see heavyPreset")
			}

			//	through CreateSyntheticData, which is what takes a format by
			//	name - freshData refuses one no preset has
			storage.SyntheticData = storage.SyntheticDataModel{}
			said := consoleOf(t, func() { CreateSyntheticData(tt.format, &storage.SyntheticData) })
			t.Cleanup(func() { storage.SyntheticData = storage.SyntheticDataModel{} })

			if tiny := sizesOf(t, "tiny"); tt.format == "does-not-exist" &&
				storage.SyntheticData.Sizes.Releases != tiny.Releases {
				t.Errorf("an unknown format built %d releases, tiny has %d",
					storage.SyntheticData.Sizes.Releases, tiny.Releases)
			}

			//	an unknown name is said, a known one not
			unknownSaid := strings.Contains(said, "no preset is called "+tt.format)
			if wantSaid := tt.format == "does-not-exist"; unknownSaid != wantSaid {
				t.Errorf("the console says the name %q is unknown: %v, want %v", tt.format, unknownSaid, wantSaid)
			}

			holdsItsSizes(t, tt.format)

			if len(storage.SyntheticData.Organizations) != storage.SyntheticData.Sizes.Organizations {
				t.Errorf("Organizations = %d, want %d", len(storage.SyntheticData.Organizations), storage.SyntheticData.Sizes.Organizations)
			}

			for o := 0; o < len(storage.SyntheticData.Organizations); o++ {

				organization := storage.SyntheticData.Organizations[o]
				if len(organization.RProjects) != storage.SyntheticData.Sizes.RProjects {
					t.Errorf("%s: RProjects = %d, want %d", organization.Name, len(organization.RProjects), storage.SyntheticData.Sizes.RProjects)
				}

				for p := 0; p < len(organization.RProjects); p++ {

					rproject := organization.RProjects[p]
					if len(rproject.Releases) != storage.SyntheticData.Sizes.Releases {
						t.Errorf("%s: Releases = %d, want %d", rproject.Name, len(rproject.Releases), storage.SyntheticData.Sizes.Releases)
					}
					if len(rproject.Header) == 0 {
						t.Errorf("%s: Header is empty", rproject.Name)
					}

					//	the subsystems belong to the rproject, not to one
					//	of its releases
					if len(rproject.LProjects) == 0 {
						t.Errorf("%s: no LProjects", rproject.Name)
					}
					for p := 0; p < len(rproject.LProjects); p++ {
						if len(rproject.LProjects[p].Libraries) == 0 {
							t.Errorf("%s: no Libraries", rproject.LProjects[p].Name)
						}
						for l := 0; l < len(rproject.LProjects[p].Libraries); l++ {
							//	a library is a span of time and says so
							if rproject.LProjects[p].Libraries[l].StartAt == "" ||
								rproject.LProjects[p].Libraries[l].EndAt == "" {
								t.Errorf("%s: library %q has no span",
									rproject.LProjects[p].Name,
									rproject.LProjects[p].Libraries[l].Name)
							}
						}
					}

					for r := 0; r < len(rproject.Releases); r++ {
						//	a release is a span of time and says so
						if rproject.Releases[r].StartAt == "" || rproject.Releases[r].EndAt == "" {
							t.Errorf("%s: release has no span", rproject.Releases[r].Name)
						}
						if len(rproject.Releases[r].Requirements) == 0 {
							t.Errorf("%s: no Requirements", rproject.Releases[r].Name)
						}
					}
				}
			}

			if len(storage.SyntheticData.Baselines) == 0 {
				t.Error("no Baselines generated")
			}
			if len(storage.SyntheticData.Artifacts) == 0 {
				t.Error("no Artifacts generated")
			}
			if len(storage.SyntheticData.Projects) == 0 {
				t.Error("no Projects generated")
			}
			if len(storage.SyntheticData.Systems) == 0 {
				t.Error("no Storages generated")
			}
			if len(storage.SyntheticData.Components) == 0 {
				t.Error("no Components generated")
			}
		})
	}
}

// create synthetic data
//
//	preset "big" is opt-in. addProjectSystemBaselineArtifactFromObjects
//	scans all previously created projects, systems, baselines and artifacts
//	on every call, so the runtime grows quadratically with the amount of
//	generated data. For this preset it did not finish within an hour, which
//	is too slow for the regular test loop.
//
//	enable it with: RE_SYNTHETIC_BIG=1 go test -run FormatBig -timeout 0
//
// @implements TC_2@1.1.1
func Test_CreateSyntheticData_FormatBig(t *testing.T) {

	if os.Getenv("RE_SYNTHETIC_BIG") == "" {
		t.Skip("skipped by default, set RE_SYNTHETIC_BIG=1 to generate preset big (takes more than an hour)")
	}

	freshData(t, "big")

	if len(storage.SyntheticData.Organizations) != storage.SyntheticData.Sizes.Organizations {
		t.Errorf("Organizations = %d, want %d", len(storage.SyntheticData.Organizations), storage.SyntheticData.Sizes.Organizations)
	}
	if len(storage.SyntheticData.Artifacts) == 0 {
		t.Error("no Artifacts generated")
	}
	holdsItsSizes(t, "big")
}

// holdsItsSizes checks the data set against the size it was generated as: the
// size carried whole, and as many organizations, rprojects, releases and
// components as it gives - an unknown name those of tiny.
func holdsItsSizes(t *testing.T, format string) {
	t.Helper()

	want, _ := PresetSizes(format)
	data := &storage.SyntheticData
	if !reflect.DeepEqual(data.Sizes, want) {
		t.Errorf("the data carries the sizes %+v, the file gives %q %+v", data.Sizes, format, want)
	}
	if len(data.Organizations) != want.Organizations {
		t.Errorf("%d organizations, want %d", len(data.Organizations), want.Organizations)
	}
	for _, o := range data.Organizations {
		if len(o.RProjects) != want.RProjects {
			t.Errorf("%s: %d rprojects, want %d", o.Name, len(o.RProjects), want.RProjects)
		}
		for _, p := range o.RProjects {
			if len(p.Releases) != want.Releases {
				t.Errorf("%s: %d releases, want %d", p.Name, len(p.Releases), want.Releases)
			}
		}
	}

	//	the components of every subsystem in every release: as many as the
	//	file gives for its number in the rproject, at most the size's
	type at struct{ lproject, release string }
	perSubsystem := map[at]int{}
	for _, c := range data.Components {
		if c.Category == "component" {
			perSubsystem[at{c.Project, c.Release}]++
		}
	}
	if len(perSubsystem) == 0 {
		t.Error("no component in the data")
	}
	cuts := configured().Components
	for k, n := range perSubsystem {
		number, _ := strconv.Atoi(k.lproject[strings.LastIndex(k.lproject, ".")+1:])
		expected := cuts[min(max(number, 1), len(cuts))-1].Components
		if want.ComponentsSwe3 > 0 {
			expected = min(expected, want.ComponentsSwe3)
		}
		if n != expected {
			t.Errorf("%s %s: %d components, want %d", k.lproject, k.release, n, expected)
		}
	}
}

// consoleOf is what run writes to the console.
func consoleOf(t *testing.T, run func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	read := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		read <- string(b)
	}()
	defer func() { os.Stdout = stdout }()

	run()
	_ = w.Close()
	os.Stdout = stdout
	said := <-read
	fmt.Print(said)
	return said
}

// create synthetic data
//
//	with a single component per project the component counter reaches its
//	maximum on the first requirement and wraps around. None of the presets
//	is narrow enough to trigger that.
//
// @implements TC_73@1.1.1, TC_76@1.1.1
func Test_CreateSyntheticData_ComponentCounterWrapsAround(t *testing.T) {

	freshDataWith(t, "tiny", func(s *storage.SyntheticSizeSet) { s.ComponentsSwe3 = 1 })

	//	counted by category: the list holds the units the components are cut
	//	into as well, since 2026-09-16
	counted := 0
	for _, c := range storage.SyntheticData.Components {
		if c.Category == "component" {
			counted++
		}
	}
	//	once per release, and the releases are what tiny has two of
	//
	//	A component is a snapshot of the design of its release: the two carry
	//	the same name and differ in their baseline, release-1.1.1 and release-1.1.2. So the
	//	count scales with the releases, and comparing it against
	//	maxCountComponentsSwe3 alone held only while tiny built one.
	want := storage.SyntheticData.Sizes.ComponentsSwe3 * storage.SyntheticData.Sizes.Releases
	if counted != want {
		t.Errorf("Components = %d, want %d - %d per release over %d releases",
			counted, want, storage.SyntheticData.Sizes.ComponentsSwe3, storage.SyntheticData.Sizes.Releases)
	}
	if len(storage.SyntheticData.Organizations) == 0 {
		t.Fatal("no Organizations generated")
	}
}

// add project, system, baseline and artifact
//
//	repeated calls with the same identifiers must not create duplicates
//
// @implements TC_27@1.1.1
func Test_addProjectSystemBaselineArtifactFromObjects(t *testing.T) {

	var syntheticData storage.SyntheticDataModel

	tests := []struct {
		name           string
		organizationID string
		projectID      string
		baselineID     string
		systemID       string
		moduleID       string
		revisionID     string
		artifactName   string
		wantProjects   int
		wantStorages   int
		wantBaselines  int
		wantArtifacts  int
	}{
		{
			name:           "first call creates everything",
			organizationID: "organization-1", projectID: "rproject-1.1", baselineID: "baseline-1",
			systemID: "system-1", moduleID: "module-1", revisionID: "1", artifactName: "Requirements SYS.1",
			wantProjects: 1, wantStorages: 1, wantBaselines: 1, wantArtifacts: 1,
		},
		{
			name:           "identical call creates nothing new",
			organizationID: "organization-1", projectID: "rproject-1.1", baselineID: "baseline-1",
			systemID: "system-1", moduleID: "module-1", revisionID: "1", artifactName: "Requirements SYS.1",
			wantProjects: 1, wantStorages: 1, wantBaselines: 1, wantArtifacts: 1,
		},
		{
			name:           "another artifact in the same baseline",
			organizationID: "organization-1", projectID: "rproject-1.1", baselineID: "baseline-1",
			systemID: "system-1", moduleID: "module-2", revisionID: "1", artifactName: "Requirements SYS.2",
			wantProjects: 1, wantStorages: 1, wantBaselines: 1, wantArtifacts: 2,
		},
		{
			name:           "another baseline in the same project",
			organizationID: "organization-1", projectID: "rproject-1.1", baselineID: "baseline-2",
			systemID: "system-1", moduleID: "module-1", revisionID: "2", artifactName: "Requirements SYS.1",
			wantProjects: 1, wantStorages: 1, wantBaselines: 2, wantArtifacts: 3,
		},
		{
			name:           "another project and another system",
			organizationID: "organization-1", projectID: "rproject-1.2", baselineID: "baseline-1",
			systemID: "system-2", moduleID: "module-1", revisionID: "1", artifactName: "Requirements SYS.1",
			wantProjects: 2, wantStorages: 2, wantBaselines: 3, wantArtifacts: 4,
		},
	}

	//	one for every case: the indexes it builds are what makes the second
	//	call find what the first one added
	data := &generated{SyntheticDataModel: &syntheticData}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			addProjectSystemBaselineArtifactFromObjects(data,
				tt.organizationID, tt.projectID, tt.projectID, tt.baselineID, "", "", "", "",
				tt.systemID, tt.moduleID, tt.revisionID, tt.artifactName, "", "", "", "", "", "")

			if len(syntheticData.Projects) != tt.wantProjects {
				t.Errorf("Projects = %d, want %d", len(syntheticData.Projects), tt.wantProjects)
			}
			if len(syntheticData.Systems) != tt.wantStorages {
				t.Errorf("Storages = %d, want %d", len(syntheticData.Systems), tt.wantStorages)
			}
			if len(syntheticData.Baselines) != tt.wantBaselines {
				t.Errorf("Baselines = %d, want %d", len(syntheticData.Baselines), tt.wantBaselines)
			}
			if len(syntheticData.Artifacts) != tt.wantArtifacts {
				t.Errorf("Artifacts = %d, want %d", len(syntheticData.Artifacts), tt.wantArtifacts)
			}
		})
	}
}
