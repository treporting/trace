package model

import (
	"errors"

	model "github.com/treporting/trace/storage"
)

//
// The layer between the generated data and what a request reads.
//
// The generated data carries keys since 2026-10-17 - its levels are r1, r7tc
// and so on - and exists once for every process. A request names the process
// it reads the data as, and this layer answers with that process's head and
// puts its names on what the answer shows: the columns, the levels of the
// artifacts and of the components. A key the process has no column for is a
// level it does not have; the trace walks through it and no column, no
// artifact and no level of an answer shows it. The user's design of the day.
//
// A branch carries its own head per project, written beside the data, so the
// process of a request is not asked there: Switchable says where it is.
//

// ErrUnknownProcess is a process no head belongs to.
var ErrUnknownProcess = errors.New("unknown process")

// Switchable says whether the source can be read as any process.
//
//	Memory holds generated data, which carries keys. A branch holds what was
//	written to it, under the head written with it.
//
// @implements SR_40@3.1.1, SR_61@3.1.1
func Switchable() bool {
	_, generated := model.Data.(model.Memory)
	return generated
}

// ProcessNames is the processes a request can name, where it can name one.
//
// @implements SR_61@3.1.1
func ProcessNames() []string {
	if !Switchable() {
		return nil
	}
	names := make([]string, 0, len(model.Processes))
	for _, process := range model.Processes {
		names = append(names, process.Name)
	}
	return names
}

// ProcessOfHead is the process whose head this is, column for column, or ""
// where it is none of them.
//
//	What a branch is read as: its projects carry the head written beside the
//	data, and generateTestData -process wrote one of the processes' heads -
//	the columns of it the generated data carries, see HeaderOver. A converted
//	project's head is its own and names no process.
func ProcessOfHead(columns []model.EdgedbHeader) string {

	carried := make([]string, len(columns))
	for i, column := range columns {
		carried[i] = column.Key
	}
	for _, process := range model.Processes {
		of, err := model.ColumnsOfHeader(model.HeaderOver(process.Header, carried))
		if err != nil || len(of) != len(columns) {
			continue
		}
		same := true
		for i := range of {
			if of[i].Key != columns[i].Key || of[i].Name != columns[i].Name {
				same = false
				break
			}
		}
		if same {
			return process.Name
		}
	}
	return ""
}

// ProcessKnown says whether a request may name this process: none, or one of
// Processes where the source can be read as one. A branch ignores the name.
//
// @implements SR_40@3.1.1, SR_63@2.1.1
func ProcessKnown(name string) bool {
	if name == "" || !Switchable() {
		return true
	}
	_, known := model.ProcessHeader(name)
	return known
}

// HeadOf is the head a request reads its project through.
//
//	The project's own where the request names no process or the source holds
//	no generated data; the named process's head where it does.
//
// @implements SR_38@2.1.1
func HeadOf(filterTrace model.FilterTrace) (model.Head, error) {
	return headsOf(filterTrace)(filterTrace.Organization, filterTrace.RProject)
}

// headsOf is HeadOf for every project of an answer - the artifacts of a
// rproject and of its subsystem are read through one head each.
//
// @implements SR_38@2.1.1, SR_61@3.1.1
func headsOf(filterTrace model.FilterTrace) func(organization, project string) ([]model.EdgedbHeader, error) {

	if filterTrace.Process == "" || !Switchable() {
		return model.Data.Header
	}

	header, known := model.ProcessHeader(filterTrace.Process)
	if !known {
		return func(string, string) ([]model.EdgedbHeader, error) {
			return nil, ErrUnknownProcess
		}
	}
	//	the process's names for the levels the project's data carries, and
	//	not a column more: the head of the data says which those are
	return func(organization, project string) ([]model.EdgedbHeader, error) {
		own, err := model.Data.Header(organization, project)
		if err != nil {
			return nil, err
		}
		carried := make([]string, len(own))
		for i, column := range own {
			carried[i] = column.Key
		}
		return model.ColumnsOfHeader(model.HeaderOver(header, carried))
	}
}

// levelAs is what a head calls a level an answer shows, and whether the head
// shows it at all.
//
//	A key is the generated data's level: the head's name for it, or nothing
//	where the process has no such column. Anything else is a name a converted
//	project wrote and stays as it is.
func levelAs(head model.Head, level string) (string, bool) {

	if model.KindOfColumn(level) == model.LevelUnknown {
		return level, true
	}
	for _, column := range head {
		if column.Key == level {
			return column.Name, true
		}
	}
	return "", false
}
