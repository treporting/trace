package storage

// The insert statements are generated, not written.
//
//	default.gel says which properties a type has and the gel tags say which
//	field carries each one. Writing the statement by hand means repeating both,
//	and both have drifted: on 2026-09-13 name left three types and the
//	hand-written insert went on sending it. Generated, that is not possible.
//
//	The values go as arguments rather than into the string, which is the other
//	half - see the command's own documentation for what the concatenation cost.
//
//go:generate go run ./cmd/gelinserts default.gel model.go inserts_generated.go
