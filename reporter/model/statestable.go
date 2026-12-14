package model

// The states of a bar, as the answer names them: StatesOf of the storage
// counts the objects per state, add puts each into its field.

import (
	model "github.com/treporting/trace/storage"
)

// add counts one object of this state.
//
// @implements SR_50@2.1.1, SR_99@2.1.1
func (e *StatesPerLibrary) add(mstate string) {

	e.Total++
	switch mstate {
	case "draft":
		e.Draft++
	case "review":
		e.Review++
	case "approved":
		e.Approved++
	case "passed":
		e.Passed++
	case "failed":
		e.Failed++
	case model.ChangeNew:
		e.New++
	case model.ChangeChanged:
		e.Changed++
	case model.ChangeUnchanged:
		e.Unchanged++
	case "obsolete":
		e.Obsolete++
	}
}
