package model

import (
	"slices"
	"sort"

	model "github.com/treporting/trace/storage"
)

// platformsOfScope is the platform/launch pairs of the release a scope names.
//
//	Off its release baseline, where model.PlatformsOf put them when the data
//	was written - the roots of the release, which this read per request until
//	2026-11-26.
//
// @implements SR_25@1.2.1
func platformsOfScope(baselines []*model.EdgedbBaseline, filterTrace model.FilterTrace) []*model.PlatformLaunches {

	release := releaseBaseline(baselines, filterTrace)
	if release == nil {
		return nil
	}
	return model.PlatformsOfField(release.Platforms)
}

// streamsOfScope is the streams of the chosen libraries of a release.
//
//	The release baseline's own where no library is chosen, the ones of the
//	library baselines it delivered where one is, or several under a star -
//	see model.StreamsOf for why the library is what tells them apart.
//
// @implements SR_25@1.2.1
func streamsOfScope(baselines []*model.EdgedbBaseline, filterTrace model.FilterTrace) []string {

	release := releaseBaseline(baselines, filterTrace)
	if release == nil {
		return nil
	}

	libraries := filterTrace.LibrariesOf()
	if len(libraries) == 0 {
		return model.ListOf(release.Streams)
	}

	var streams []string
	for _, library := range release.ParentOf {
		if !slices.Contains(libraries, library.Name) {
			continue
		}
		for _, stream := range model.ListOf(library.Streams) {
			if !slices.Contains(streams, stream) {
				streams = append(streams, stream)
			}
		}
	}
	sort.Strings(streams)
	return streams
}

// releaseBaseline is the baseline of the release a scope names, or nil.
func releaseBaseline(baselines []*model.EdgedbBaseline, filterTrace model.FilterTrace) *model.EdgedbBaseline {

	for _, b := range baselines {
		if b.Category == "release" && b.Organization == filterTrace.Organization &&
			b.Project == filterTrace.RProject && b.Name == filterTrace.Release {
			return b
		}
	}
	return nil
}
