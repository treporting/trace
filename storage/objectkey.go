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

// ObjectKeyOfLink is the key one entry of a list of links of a requirements
// tool refers to.
//
//	The second return is false when the entry is not a reference to an object:
//	an entry that ends in digits with no separator before them is a module
//	name, and one that carries no number at all is left over by a script.
//	splitObjectReference reads the entry; what is left here is the spelling
//	of the prefix.
func ObjectKeyOfLink(entry string) (string, bool) {

	prefix, objectID, ok := splitObjectReference(entry)
	if !ok {
		return "", false
	}

	return ObjectKeyOf(prefix, objectID), true
}

// splitObjectReference reads an object reference into its module prefix and
// its object id.
//
//	An object is referred to as a module prefix, a '-' or '_', and a number.
//	The prefix carries separators of its own, so the split is at the LAST
//	separator before the closing run of digits, never at the first, and never
//	at a fixed number of parts.
//
//	ok is false when the entry is not a reference to an object. Some entries
//	name an attribute before an '=' sign, and some decorate the number with
//	asterisks. Both are read here so that no caller has to know about them.
func splitObjectReference(entry string) (prefix string, objectID int64, ok bool) {

	entry = strings.TrimSpace(entry)

	if i := strings.LastIndex(entry, "="); i >= 0 {
		entry = strings.TrimSpace(entry[i+1:])
	}

	end := len(entry)
	for end > 0 && entry[end-1] == '*' {
		end--
	}

	digits := end
	for digits > 0 && entry[digits-1] >= '0' && entry[digits-1] <= '9' {
		digits--
	}
	if digits == end {
		return "", 0, false
	}

	head := digits
	for head > 0 && entry[head-1] == '*' {
		head--
	}
	if head == 0 || (entry[head-1] != '-' && entry[head-1] != '_') {
		return "", 0, false
	}

	prefix = entry[:head-1]
	if prefix == "" {
		return "", 0, false
	}

	//	the run is digits only, so the one error it can raise is a range one
	objectID, err := strconv.ParseInt(entry[digits:end], 10, 64)
	if err != nil {
		return "", 0, false
	}

	return prefix, objectID, true
}
