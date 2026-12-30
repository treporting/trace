// Command extractcode is the package of the extractor for the source code and
// the test procedures of the files of code, started by extractor-trace through
// -plugin and spoken to over the protocol of connector/process; see the
// package extract.
package main

import "github.com/treporting/trace/extractor/extract"

func main() {
	extract.Main("extractCode v0.6", extract.Code)
}
