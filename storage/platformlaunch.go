package storage

import (
	"slices"
	"sort"
	"strings"
)

// MergedPlatformLaunch is two platform/launch fields as one: every platform
// of either, with every launch either gives it.
//
//	What a requirement reached from several SYS.1 carries - three in ten SYS.2
//	are. It serves all of them, so it is launched wherever any of them is.
func MergedPlatformLaunch(a, b string) string {

	var platforms []string
	launches := map[string][]string{}
	for _, field := range []string{a, b} {
		for _, line := range ListOf(field) {
			name, right, _ := strings.Cut(line, "=")
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if _, seen := launches[name]; !seen {
				platforms = append(platforms, name)
				launches[name] = nil
			}
			for _, l := range strings.Split(right, ",") {
				if l = strings.TrimSpace(l); l != "" && !slices.Contains(launches[name], l) {
					launches[name] = append(launches[name], l)
				}
			}
		}
	}

	lines := make([]string, 0, len(platforms))
	for _, name := range platforms {
		sort.Strings(launches[name])
		lines = append(lines, name+"="+strings.Join(launches[name], ","))
	}
	return strings.Join(lines, "\n")
}
