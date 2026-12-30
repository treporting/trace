// Command extractmd is the package of the extractor for the test results, the
// object code and the coverage of the markdown files, started by extractor-
// trace through -plugin and spoken to over the protocol of connector/process;
// see the package extract.
package main

import "github.com/treporting/trace/extractor/extract"

func main() {
	extract.Main("extractMd v0.6", extract.Markdown)
}
