package generator

// The higher of two values a requirement is reached with from several
// parents - what the generated data carries down.

import "github.com/treporting/trace/storage"

// HigherPriority is the higher of two priorities, or empty where neither has one.
//
//	A requirement can be reached from several SYS.1 - three in ten SYS.2 hang
//	from two to four of them - and those may ask for different priorities. The
//	highest of them is the one that counts: work that is urgent for one
//	function does not become less urgent because another function can wait.
func HigherPriority(a, b string) string {
	for _, p := range storage.Priorities {
		if a == p || b == p {
			return p
		}
	}
	return ""
}

// HigherSafety is the higher of two safety classes in this ranking, lowest
// first, or empty where neither has one.
//
//	The same rule as HigherPriority, for the same reason: a requirement that
//	serves a function asking for more safety does not ask for less because
//	another function would settle for less. A value the ranking does not name
//	stands below every one it does.
func HigherSafety(a, b string, ranking []string) string {
	return storage.HigherIn(a, b, ranking)
}
