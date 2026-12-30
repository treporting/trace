//go:build unit

package extract

import "testing"

// The object_text of a test procedure or a piece of code is its function,
// up to the brace that closes it, and not the comment of the next one
func Test_BodyOf(t *testing.T) {

	for _, c := range []struct{ text, want string }{
		{"func A() {\n\treturn\n}\n\n// B does\n", "func A() {\n\treturn\n}"},
		{"func A() { return }\n", "func A() { return }"},
		{"build() {\n  go build\n}\n# next\n", "build() {\n  go build\n}"},
		{"name: build\non: push\n", "name: build\non: push"},
	} {
		if got := bodyOf(c.text); got != c.want {
			t.Errorf("bodyOf(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
