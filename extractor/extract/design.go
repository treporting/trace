package extract

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	storages "github.com/treporting/trace/storage"
)

// designOfSubsystem is what the code of a subsystem says of its design
// tree: how many functions of each file name each component, and the level
// of the requirement that names a component
type designOfSubsystem struct {
	functions map[string]map[string]int
	levels    map[string]string
}

// unitsAdded is units with one more function of this file under the
// component of a subsystem
//
//	The level is that of the requirement that names the component, the SR,
//	as a generated component carries the level of its design.
func unitsAdded(units map[string]*designOfSubsystem, project, component, level, file string) {

	of := units[project]
	if of == nil {
		of = &designOfSubsystem{functions: map[string]map[string]int{}, levels: map[string]string{}}
		units[project] = of
	}
	if of.functions[file] == nil {
		of.functions[file] = map[string]int{}
	}
	of.functions[file][component]++
	if of.levels[component] == "" {
		of.levels[component] = level
	}
}

// componentOfUnit is the component a file stands under: the one most of its
// functions name, the first by name among equals
//
//	A unit stands under one component. A file whose functions name two, as
//	.github/build/steps.sh of tools names ci and baseline, goes under the
//	larger; each function keeps its own component. The user's call
//	2026-11-13. others is the components it does not stand under.
func componentOfUnit(counts map[string]int) (component string, others []string) {

	for _, name := range slices.Sorted(maps.Keys(counts)) {
		if component == "" || counts[name] > counts[component] {
			component = name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		if name != component {
			others = append(others, name)
		}
	}
	return component, others
}

// designTreeOf is the components and units of a release, each component
// with its units below it, sorted by subsystem and name, and a line for
// every file whose functions name more than one component
//
//	The shape the generator gives them: one list told apart by category, a
//	unit linked from its component by parentOf, the release as baseline.
func designTreeOf(organization, release string, units map[string]*designOfSubsystem) (
	tree []*storages.EdgedbComponent, notes []string) {

	for _, project := range slices.Sorted(maps.Keys(units)) {
		of := units[project]
		files := map[string][]string{}
		for _, file := range slices.Sorted(maps.Keys(of.functions)) {
			component, others := componentOfUnit(of.functions[file])
			files[component] = append(files[component], file)
			if len(others) > 0 {
				notes = append(notes, fmt.Sprintf("unit %s of %s under %s, not under %s",
					file, project, component, strings.Join(others, ", ")))
			}
		}
		for _, name := range slices.Sorted(maps.Keys(of.levels)) {
			component := &storages.EdgedbComponent{
				Organization: organization,
				Project:      project,
				Release:      release,
				Name:         name,
				Level:        of.levels[name],
				Category:     "component",
				MStatus:      "in use",
			}
			for _, file := range files[name] {
				component.ParentOf = append(component.ParentOf, &storages.EdgedbComponent{
					Organization: organization,
					Project:      project,
					Release:      release,
					Name:         file,
					Level:        of.levels[name],
					Category:     "unit",
					Text:         name + "/" + file,
					MStatus:      "in use",
				})
			}
			tree = append(tree, component)
		}
	}
	return tree, notes
}

// writeDesignTree writes the components and units of a release, and links
// each unit under its component
//
//	One a run of another library of the release wrote is found, not written
//	again: a component has no library, so the tree of a release is the one
//	of all its libraries - as the components tab counts over them. Since
//	2026-11-15, when each library became a run of its own.
func writeDesignTree(storage storages.Import, organization, release string,
	units map[string]*designOfSubsystem) error {

	tree, notes := designTreeOf(organization, release, units)
	for _, note := range notes {
		fmt.Printf("%s: %s in %s\n", name, note, release)
	}
	for _, component := range tree {
		if err := findOrWrite(storage.FindComponent, storage.WriteComponent, component); err != nil {
			return fmt.Errorf("component %s in %s: %w", component.Name, release, err)
		}
		for _, unit := range component.ParentOf {
			if err := findOrWrite(storage.FindComponent, storage.WriteComponent, unit); err != nil {
				return fmt.Errorf("unit %s in %s: %w", unit.Name, release, err)
			}
			if err := storage.InsertLinkComponentComponent(*component, *unit); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeUnits sets the unit of each requirement written already: the files
// its code stands in, each once and sorted, one per line.
func writeUnits(storage storages.Import, filesOf map[*storages.EdgedbRequirement][]string) error {

	if len(filesOf) == 0 {
		return nil
	}
	requirements := slices.SortedFunc(maps.Keys(filesOf), func(a, b *storages.EdgedbRequirement) int {
		return strings.Compare(a.ObjectKey, b.ObjectKey)
	})
	for _, requirement := range requirements {
		files := slices.Sorted(slices.Values(filesOf[requirement]))
		requirement.Unit = strings.Join(files, "\n")
	}
	if err := storage.WriteRequirementUnits(requirements); err != nil {
		return fmt.Errorf("units of the requirements: %w", err)
	}
	return nil
}
