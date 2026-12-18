package storage

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// The filter values a baseline carries: what the band of the viewer can offer
// for it, worked out once where the data is written and not on every change of
// the filter.
//
//	Since 2026-11-26, the user's call: switching the release or the rproject
//	took 15 to 19 seconds on sqlite, and most of it was reading every testcase
//	of the release to find the streams of the few hundred roots. The values
//	only change when the data does, so they are written beside it.
//
//	  release baseline   Platforms, Safeties, Streams - of the roots of the
//	                     release and its hazards
//	  library baseline   Streams - of the testcases of that library the roots
//	                     of its release reach
//
//	Each field is a newline-separated list, as ListOf reads it: a platform is
//	"platform=launch,launch". Strings and not lists, because every store holds
//	them the same way - a gel str, a sqlite column, a field of the data file.

// SummarizeBaselines fills the filter values of every baseline out of the
// releases of the hierarchy.
//
//	The roots and the hazards of a release are what Memory.Roots and
//	Memory.Hazards answer, so the values are those the configuration worked
//	out per request until 2026-11-26.
//
//	A library delivered into more than one release takes the streams of all of
//	them. In the generated data none is - every library of small and medium
//	goes into exactly one, counted on 2026-11-26.
func SummarizeBaselines(data *SyntheticDataModel) {

	baselines := map[string]*EdgedbBaseline{}
	for _, b := range data.Baselines {
		b.Platforms, b.Safeties, b.Streams = "", "", ""
		baselines[b.Organization+"|"+b.Project+"|"+b.Name] = b
	}

	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			for _, release := range rproject.Releases {

				b := baselines[organization.Name+"|"+rproject.Name+"|"+release.Name]
				if b == nil {
					continue
				}
				summarizeRelease(b, release.Requirements, release.Hazards, func(library *EdgedbBaseline) *EdgedbBaseline {
					return library
				})
			}
		}
	}
}

// SummarizeSource fills the filter values of the baselines a source holds, and
// answers them.
//
//	For a branch that was written by something other than the generator - the
//	converters and the extractor, which write a baseline before the objects under
//	it and run once per repository. So it runs once after the last of them,
//	the user's call of 2026-11-26.
//
//	Per release, with what the configuration read per request until that day:
//	Roots, with their testcases, and Hazards. The values are the ones
//	SummarizeBaselines works out of the generated tree.
func SummarizeSource(source Source) ([]*EdgedbBaseline, error) {

	baselines, err := source.Baselines()
	if err != nil {
		return nil, err
	}
	//	a library a release delivered is the one of the list, found by what
	//	names it: the answer is a copy, and its links are copies too
	inList := map[string]*EdgedbBaseline{}
	for _, b := range baselines {
		b.Platforms, b.Safeties, b.Streams = "", "", ""
		inList[b.Organization+"|"+b.Project+"|"+b.Name] = b
	}
	libraryOf := func(delivered *EdgedbBaseline) *EdgedbBaseline {
		return inList[delivered.Organization+"|"+delivered.Project+"|"+delivered.Name]
	}

	for _, b := range baselines {
		if b.Category != "release" {
			continue
		}
		scope := FilterTrace{Organization: b.Organization, RProject: b.Project, Release: b.Name}

		roots, err := source.Roots(scope)
		if err != nil {
			return nil, fmt.Errorf("the roots of %s %s: %w", b.Project, b.Name, err)
		}
		hazards, err := source.Hazards(scope)
		if err != nil {
			return nil, fmt.Errorf("the hazards of %s %s: %w", b.Project, b.Name, err)
		}
		summarizeRelease(b, roots, hazards, libraryOf)
	}
	return baselines, nil
}

// SummarizeRelease fills the filter values of one release baseline and of the
// libraries delivered into it, and answers those baselines - none where the
// source holds no such release.
//
//	For the extractor at the end of a run: the release it wrote then holds
//	the objects of this run and of every run before it, so after the last run
//	the values are those of the whole release. A library takes the streams of
//	this release alone; one the extractor reads goes into one release.
func SummarizeRelease(source Source, organization, rproject, release string) ([]*EdgedbBaseline, error) {

	baselines, err := source.Baselines()
	if err != nil {
		return nil, err
	}
	inList := map[string]*EdgedbBaseline{}
	var the *EdgedbBaseline
	for _, b := range baselines {
		inList[b.Organization+"|"+b.Project+"|"+b.Name] = b
		if b.Category == "release" && b.Organization == organization && b.Project == rproject && b.Name == release {
			the = b
		}
	}
	if the == nil {
		return nil, nil
	}
	summarized := []*EdgedbBaseline{the}
	libraryOf := func(delivered *EdgedbBaseline) *EdgedbBaseline {
		return inList[delivered.Organization+"|"+delivered.Project+"|"+delivered.Name]
	}
	for _, delivered := range the.ParentOf {
		if library := libraryOf(delivered); library != nil {
			library.Platforms, library.Safeties, library.Streams = "", "", ""
			summarized = append(summarized, library)
		}
	}

	scope := FilterTrace{Organization: organization, RProject: rproject, Release: release}
	roots, err := source.Roots(scope)
	if err != nil {
		return nil, fmt.Errorf("the roots of %s %s: %w", rproject, release, err)
	}
	hazards, err := source.Hazards(scope)
	if err != nil {
		return nil, fmt.Errorf("the hazards of %s %s: %w", rproject, release, err)
	}
	summarizeRelease(the, roots, hazards, libraryOf)
	return summarized, nil
}

// summarizeRelease sets the values of one release baseline and adds to those of
// the libraries delivered into it - each the one libraryOf finds for it, or
// none where it finds none.
func summarizeRelease(b *EdgedbBaseline, roots []*EdgedbRequirement, hazards []*EdgedbHazard,
	libraryOf func(delivered *EdgedbBaseline) *EdgedbBaseline) {

	b.Platforms = PlatformsField(PlatformsOf(roots))
	b.Safeties = strings.Join(SafetiesOf(hazards, roots), "\n")
	b.Streams = strings.Join(StreamsOf(roots, nil), "\n")

	for _, delivered := range b.ParentOf {
		library := libraryOf(delivered)
		if library == nil {
			continue
		}
		streams := append(ListOf(library.Streams), StreamsOf(roots, []string{library.Name})...)
		sort.Strings(streams)
		library.Streams = strings.Join(slices.Compact(streams), "\n")
	}
}

// FilterWriter writes the filter values of a baseline that is there: gel's
// Storage and sqlstore's Store.
type FilterWriter interface {
	WriteBaselineFilters(b *EdgedbBaseline) error
}

// WriteReleaseFilters works out the filter values of the baselines of one
// release out of what source holds and writes each with writer. It answers
// how many baselines it wrote, and false where source holds no such release.
//
//	One function for the extractor writing into its storage and for the
//	reporter asked to by an extractor that hands to it, so the values are
//	the same either way.
func WriteReleaseFilters(source Source, writer FilterWriter, organization, rproject, release string) (int, bool, error) {

	baselines, err := SummarizeRelease(source, organization, rproject, release)
	if err != nil {
		return 0, false, err
	}
	if len(baselines) == 0 {
		return 0, false, nil
	}
	for _, b := range baselines {
		if err := writer.WriteBaselineFilters(b); err != nil {
			return 0, true, fmt.Errorf("the filter values of %s %s: %w", b.Project, b.Name, err)
		}
	}
	return len(baselines), true, nil
}

// WriteBaselineFilters writes the filter values of a baseline that is there.
func (s *Storage) WriteBaselineFilters(b *EdgedbBaseline) error {

	if s.client == nil {
		return fmt.Errorf("no connection; call InitDatabases first")
	}
	var updated []EdgedbResult
	if err := s.client.Query(s.ctx, updateBaselineFilters, &updated,
		b.ID, b.Platforms, b.Safeties, b.Streams); err != nil {
		return err
	}
	if len(updated) != 1 {
		return fmt.Errorf("baseline %s %s: %d rows updated, want 1", b.Project, b.Name, len(updated))
	}
	return nil
}

const updateBaselineFilters = "update Baseline filter .id = <uuid>$0" +
	" set { platforms := <str>$1, safeties := <str>$2, streams := <str>$3 }"

// PlatformsOf is the platform/launch pairs these requirements carry.
//
//	The field is MPlatformLaunch, written one platform per line as
//	"platform=launch,launch,launch" - platformLaunchOf in the generator writes
//	"platform-1=1_branch-1,2_branch-1\nplatform-2=...". A line with
//	no "=" is a platform on its own, which is what the one-part branch of
//	processFilterOnRequirements reads it as.
//
//	Platforms are deduplicated by equality and their launches merged, because
//	the same pair stands on every requirement that was reached from it.
//
//	Of the release and not of the library, unlike the streams: a platform
//	belongs to the SYS and vehicle levels, and those objects carry no library
//	at all - narrowing by one would answer with nothing.
//
//	Not EntriesOf: that answers EntryEmpty for an empty field, which is a
//	bucket a gui can pick. A requirement without a platform is not a platform
//	called EMPTY - the maturity routes refuse an empty platform with 422, so
//	such an entry would be a choice that cannot work.
//
// @implements SR_32@1.1.1
func PlatformsOf(requirements []*EdgedbRequirement) []*PlatformLaunches {

	var platforms []*PlatformLaunches
	for _, requirement := range requirements {
		for _, line := range ListOf(requirement.MPlatformLaunch) {

			name, launches := PlatformAndLaunches(line)
			if name == "" {
				continue
			}

			at := slices.IndexFunc(platforms, func(p *PlatformLaunches) bool {
				return p.Platform == name
			})
			if at < 0 {
				platforms = append(platforms, &PlatformLaunches{Platform: name})
				at = len(platforms) - 1
			}
			for _, launch := range launches {
				if !slices.Contains(platforms[at].Launches, launch) {
					platforms[at].Launches = append(platforms[at].Launches, launch)
				}
			}
		}
	}

	sort.Slice(platforms, func(i, j int) bool { return platforms[i].Platform < platforms[j].Platform })
	for i := range platforms {
		sort.Strings(platforms[i].Launches)
	}

	return platforms
}

// PlatformAndLaunches splits one line of MPlatformLaunch.
//
//	"platform-1=1_branch-1,2_branch-1" is a platform and its two launches,
//	"platform-1" alone is a platform with none. Both halves are trimmed: the
//	converted data writes the pair with spaces around the "=" in places, and a
//	launch named " 1_branch-1" is not one the gui can send.
func PlatformAndLaunches(line string) (platform string, launches []string) {

	name, right, found := strings.Cut(line, "=")
	platform = strings.TrimSpace(name)
	if !found {
		return platform, nil
	}

	for _, launch := range strings.Split(right, ",") {
		if launch = strings.TrimSpace(launch); launch != "" {
			launches = append(launches, launch)
		}
	}

	return platform, launches
}

// PlatformsField is the platforms as Baseline.Platforms holds them, one line
// each in the form MPlatformLaunch has.
func PlatformsField(platforms []*PlatformLaunches) string {

	lines := make([]string, 0, len(platforms))
	for _, p := range platforms {
		if len(p.Launches) == 0 {
			lines = append(lines, p.Platform)
			continue
		}
		lines = append(lines, p.Platform+"="+strings.Join(p.Launches, ","))
	}
	return strings.Join(lines, "\n")
}

// PlatformsOfField reads Baseline.Platforms back.
func PlatformsOfField(field string) []*PlatformLaunches {

	var platforms []*PlatformLaunches
	for _, line := range ListOf(field) {
		name, launches := PlatformAndLaunches(line)
		platforms = append(platforms, &PlatformLaunches{Platform: name, Launches: launches})
	}
	return platforms
}

// StreamsOf is the streams of the testcases these requirements are tested by,
// of these libraries - of every library where none is named.
//
//	Of the library and not of the release, and that is what makes the list
//	right rather than only narrower. Counted over the medium preset, under the
//	stream names of the time - a SWE stream was HW7 from 2026-10-11 to 2026-12-04:
//
//	  release-wide      platform-1: 665, platform-2: 2628, stream-1: 620
//	  with no library   3293 testcases - and they are the platform-* ones
//	  per library       stream-1, every one of them
//
//	A testcase's Stream holds the namespace it was written in: "platform-N" for
//	a SYS or vehicle test, a hardware generation for a SWE one, see
//	streamNameOf in the generator. The SYS and vehicle tests carry no library,
//	so asking the release offered platform-1 and platform-2 as streams - two
//	entries in the stream select that are platforms. The library is what tells
//	them apart.
//
//	From the testcases and not from the requirements: a stream is a property of
//	a test, and a requirement is named by the platform it was written against.
//	StreamFilterFor says the same thing from the other side.
//
//	The artifacts are not the source either, for the same reason: they carry
//	the namespace too, 60 and 27 rows of platform-* against 6316 and 2474 of
//	stream-*.
func StreamsOf(requirements []*EdgedbRequirement, libraries []string) []string {

	var streams []string
	for _, requirement := range requirements {
		for _, testcase := range requirement.TestedBy {

			if len(libraries) > 0 && !slices.Contains(libraries, testcase.Library) {
				continue
			}
			if name := strings.TrimSpace(testcase.Stream); name != "" {
				if !slices.Contains(streams, name) {
					streams = append(streams, name)
				}
			}
		}
	}

	sort.Strings(streams)

	return streams
}

// SafetiesOf is the safety classes of a release, for the select: those of its
// hazards in their order, and EntryEmpty first where a root carries none.
func SafetiesOf(hazards []*EdgedbHazard, roots []*EdgedbRequirement) []string {

	classes := []string{}
	for _, hazard := range hazards {
		if hazard.MSafety != "" && !slices.Contains(classes, hazard.MSafety) {
			classes = append(classes, hazard.MSafety)
		}
	}
	for _, root := range roots {
		if root.MSafety == "" {
			classes = append([]string{EntryEmpty}, classes...)
			break
		}
	}
	return classes
}
