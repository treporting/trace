package extract

// titleLength is the most characters a title taken from the text holds.
const titleLength = 100

// titleOf is the title of an object: the one its file holds, or else the
// first 100 characters of its text.
//
//	Characters and not bytes, so an umlaut at the hundredth place is taken
//	whole and never cut in two. The title is written here once, and the
//	storage, the reporter and the viewer hand it on as it is.
//
// @implements SR_50@2.1.1
func titleOf(title, text string) string {

	if title != "" {
		return title
	}
	characters := []rune(text)
	if len(characters) > titleLength {
		characters = characters[:titleLength]
	}
	return string(characters)
}
