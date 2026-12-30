// Command extractyaml is the package of the extractor for the requirements,
// the test cases, the hazards and the measures of the yaml files, started by
// extractor-trace through -plugin and spoken to over the protocol of
// connector/process; see the package extract.
package main

import "github.com/treporting/trace/extractor/extract"

func main() {
	extract.Main("extractYaml v0.6", extract.YAML)
}
