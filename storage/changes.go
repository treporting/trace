package storage

// the three marks of a function's change, in the mstatus of code
//
//	What the code tab counts and the generator writes. Here and not with the
//	generator since 2026-12-03: the reporter reads them, and a reporter does
//	not depend on the generator.
const (
	ChangeNew       = "new"
	ChangeChanged   = "changed"
	ChangeUnchanged = "unchanged"
)
