package storage

import (
	"strconv"
	"strings"
)

// the separator between the module prefix and the object id in an ObjectKey
//
// A colon, because it is the one character that cannot appear in either half:
// no module prefix carries one, and in the link lists of a requirements tool
// it occurs only inside entries that are not links at all, such as
// "Identifier:".
const objectKeySeparator = ":"

// ObjectKeyPrefix is one module prefix in the single spelling an ObjectKey uses.
//
//	A requirements tool writes the same prefix several ways: with a hyphen or
//	an underscore, with a leading or a trailing separator, in another case.
//	Dropping both separators and folding the case maps every one of those
//	onto a single prefix and merges nothing that is not a spelling of the
//	same thing.
func ObjectKeyPrefix(prefix string) string {
	var b strings.Builder
	b.Grow(len(prefix))

	for i := 0; i < len(prefix); i++ {
		if c := prefix[i]; c != '-' && c != '_' {
			b.WriteByte(c)
		}
	}

	return strings.ToUpper(b.String())
}

// ObjectKeyOf is the key of one object, from its module prefix and its object id.
func ObjectKeyOf(prefix string, objectID int64) string {
	return ObjectKeyPrefix(prefix) + objectKeySeparator + strconv.FormatInt(objectID, 10)
}
