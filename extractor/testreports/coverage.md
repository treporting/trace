# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.0
- Commit: 8ecc302
- Date: 2026-12-28

## Go

| Function | Called by tests | Statements |
|---|---|---|
| extractor/cmd/extractor-trace/main.go@accessOf | no | 0/1 |
| extractor/cmd/extractor-trace/main.go@connectorOf | yes | 6/6 |
| extractor/cmd/extractor-trace/main.go@extract | no | 0/24 |
| extractor/cmd/extractor-trace/main.go@isObjectCodeReport | yes | 1/1 |
| extractor/cmd/extractor-trace/main.go@librariesOf | yes | 7/15 |
| extractor/cmd/extractor-trace/main.go@main | no | 0/20 |
| extractor/cmd/extractor-trace/main.go@plugins.Set | no | 0/2 |
| extractor/cmd/extractor-trace/main.go@plugins.String | no | 0/1 |
| extractor/cmd/extractor-trace/main.go@prepare | yes | 27/27 |
| extractor/cmd/extractor-trace/main.go@releasesNamed | yes | 8/9 |
| extractor/cmd/extractor-trace/messages.go@sayError | yes | 1/1 |
| extractor/cmd/extractor-trace/messages.go@stamp | yes | 1/1 |
| extractor/cmd/extractor-trace/packages.go@program.Close | no | 0/1 |
| extractor/cmd/extractor-trace/packages.go@program.Name | no | 0/1 |
| extractor/cmd/extractor-trace/packages.go@program.Open | no | 0/3 |
| extractor/cmd/extractor-trace/packages.go@program.Read | no | 0/3 |
| extractor/cmd/extractor-trace/packages.go@program.Wants | no | 0/1 |
| extractor/cmd/extractor-trace/run.go@chooseLabels | yes | 6/6 |
| extractor/cmd/extractor-trace/run.go@kindOf | yes | 1/1 |
| extractor/cmd/extractor-trace/run.go@onceRevision | yes | 7/7 |
| extractor/cmd/extractor-trace/run.go@run | yes | 44/51 |
| extractor/cmd/extractyaml/code.go@added | yes | 7/7 |
| extractor/cmd/extractyaml/code.go@bracesOf | yes | 12/15 |
| extractor/cmd/extractyaml/code.go@code.titled | yes | 2/2 |
| extractor/cmd/extractyaml/code.go@codesOf | yes | 55/56 |
| extractor/cmd/extractyaml/code.go@declarationsOf | yes | 11/11 |
| extractor/cmd/extractyaml/code.go@isCodeFile | yes | 5/6 |
| extractor/cmd/extractyaml/code.go@nameOfCode | yes | 2/3 |
| extractor/cmd/extractyaml/code.go@receiverType | yes | 5/6 |
| extractor/cmd/extractyaml/code.go@scriptClasses.declaration | yes | 19/19 |
| extractor/cmd/extractyaml/code.go@titleOfComment | yes | 8/8 |
| extractor/cmd/extractyaml/code.go@unitsOfRequirements | yes | 9/9 |
| extractor/cmd/extractyaml/design.go@componentOfUnit | yes | 7/7 |
| extractor/cmd/extractyaml/design.go@designTreeOf | yes | 14/14 |
| extractor/cmd/extractyaml/design.go@unitsAdded | yes | 9/9 |
| extractor/cmd/extractyaml/design.go@writeDesignTree | yes | 4/12 |
| extractor/cmd/extractyaml/filters.go@extractor.summarize | yes | 13/17 |
| extractor/cmd/extractyaml/filters.go@extractor.summarizeOver | yes | 7/8 |
| extractor/cmd/extractyaml/library.go@extractor.removeLibrary | yes | 6/7 |
| extractor/cmd/extractyaml/library.go@libraryNamed | yes | 4/4 |
| extractor/cmd/extractyaml/library.go@namedLibrary.String | yes | 1/1 |
| extractor/cmd/extractyaml/library.go@namedLibrary.is | yes | 1/1 |
| extractor/cmd/extractyaml/main.go@baselineOf | yes | 3/3 |
| extractor/cmd/extractyaml/main.go@bodyOf | yes | 5/5 |
| extractor/cmd/extractyaml/main.go@changeOf | yes | 5/5 |
| extractor/cmd/extractyaml/main.go@clear | no | 0/11 |
| extractor/cmd/extractyaml/main.go@columnsOfHead | yes | 11/12 |
| extractor/cmd/extractyaml/main.go@counts.String | yes | 1/1 |
| extractor/cmd/extractyaml/main.go@counts.add | yes | 9/9 |
| extractor/cmd/extractyaml/main.go@digestOf | yes | 3/3 |
| extractor/cmd/extractyaml/main.go@extractor.architectureOf | yes | 2/2 |
| extractor/cmd/extractyaml/main.go@extractor.baselinesOf | yes | 28/42 |
| extractor/cmd/extractyaml/main.go@extractor.carryMapped | yes | 35/38 |
| extractor/cmd/extractyaml/main.go@extractor.codeBefore | yes | 9/9 |
| extractor/cmd/extractyaml/main.go@extractor.codeOf | yes | 6/7 |
| extractor/cmd/extractyaml/main.go@extractor.columnOf | yes | 1/1 |
| extractor/cmd/extractyaml/main.go@extractor.extract | yes | 48/58 |
| extractor/cmd/extractyaml/main.go@extractor.finish | yes | 10/16 |
| extractor/cmd/extractyaml/main.go@extractor.handle | yes | 53/56 |
| extractor/cmd/extractyaml/main.go@extractor.hazardsOf | yes | 20/22 |
| extractor/cmd/extractyaml/main.go@extractor.keepTheRepositorysLevels | yes | 29/33 |
| extractor/cmd/extractyaml/main.go@extractor.keptAlready | yes | 20/20 |
| extractor/cmd/extractyaml/main.go@extractor.moduleIDOf | yes | 2/2 |
| extractor/cmd/extractyaml/main.go@extractor.numberOf | yes | 3/3 |
| extractor/cmd/extractyaml/main.go@extractor.open | yes | 6/6 |
| extractor/cmd/extractyaml/main.go@extractor.projectNamed | yes | 2/2 |
| extractor/cmd/extractyaml/main.go@extractor.rankings | yes | 1/1 |
| extractor/cmd/extractyaml/main.go@extractor.ready | yes | 4/5 |
| extractor/cmd/extractyaml/main.go@extractor.removeRelease | yes | 6/7 |
| extractor/cmd/extractyaml/main.go@extractor.requirementOf | yes | 15/17 |
| extractor/cmd/extractyaml/main.go@extractor.requirementsOf | yes | 17/17 |
| extractor/cmd/extractyaml/main.go@extractor.storage | yes | 6/6 |
| extractor/cmd/extractyaml/main.go@extractor.testsBefore | yes | 9/9 |
| extractor/cmd/extractyaml/main.go@extractor.write | yes | 35/44 |
| extractor/cmd/extractyaml/main.go@extractor.writeBaseline | yes | 177/260 |
| extractor/cmd/extractyaml/main.go@extractor.writeHead | yes | 17/21 |
| extractor/cmd/extractyaml/main.go@fail | no | 0/2 |
| extractor/cmd/extractyaml/main.go@findOrWrite | yes | 4/4 |
| extractor/cmd/extractyaml/main.go@inheritFromRequirements | yes | 4/4 |
| extractor/cmd/extractyaml/main.go@inheritFromTests | yes | 4/4 |
| extractor/cmd/extractyaml/main.go@keysOf | yes | 4/4 |
| extractor/cmd/extractyaml/main.go@labelOf | yes | 3/3 |
| extractor/cmd/extractyaml/main.go@labelled | yes | 3/3 |
| extractor/cmd/extractyaml/main.go@main | no | 0/40 |
| extractor/cmd/extractyaml/main.go@mapped.add | yes | 6/6 |
| extractor/cmd/extractyaml/main.go@modulePathOf | yes | 3/4 |
| extractor/cmd/extractyaml/main.go@numberTaken | yes | 5/5 |
| extractor/cmd/extractyaml/main.go@numbers.of | yes | 8/8 |
| extractor/cmd/extractyaml/main.go@objectID | yes | 3/3 |
| extractor/cmd/extractyaml/main.go@ofFirstPlace | yes | 10/10 |
| extractor/cmd/extractyaml/main.go@open | yes | 13/20 |
| extractor/cmd/extractyaml/main.go@prefix | yes | 2/3 |
| extractor/cmd/extractyaml/main.go@rankingsOf | yes | 6/6 |
| extractor/cmd/extractyaml/main.go@removable | yes | 9/10 |
| extractor/cmd/extractyaml/main.go@takenNumber.Error | yes | 1/1 |
| extractor/cmd/extractyaml/main.go@trimmed | yes | 4/4 |
| extractor/cmd/extractyaml/main.go@wanted | yes | 3/3 |
| extractor/cmd/extractyaml/messages.go@sayError | no | 0/1 |
| extractor/cmd/extractyaml/messages.go@sayWarning | yes | 1/1 |
| extractor/cmd/extractyaml/messages.go@stamp | yes | 1/1 |
| extractor/cmd/extractyaml/missing.go@extractor.readAs | yes | 12/15 |
| extractor/cmd/extractyaml/missing.go@ofObject | yes | 3/3 |
| extractor/cmd/extractyaml/missing.go@ofRequirement | yes | 2/3 |
| extractor/cmd/extractyaml/missing.go@readWith | yes | 1/1 |
| extractor/cmd/extractyaml/missing.go@sayMissing | yes | 1/1 |
| extractor/cmd/extractyaml/objectcode.go@coverage.on | yes | 1/1 |
| extractor/cmd/extractyaml/objectcode.go@coverageOf | yes | 8/8 |
| extractor/cmd/extractyaml/objectcode.go@coverageReportOf | yes | 8/8 |
| extractor/cmd/extractyaml/objectcode.go@coverageText | yes | 7/8 |
| extractor/cmd/extractyaml/objectcode.go@extractor.objectCodeOf | yes | 17/17 |
| extractor/cmd/extractyaml/objectcode.go@functionRowsOf | yes | 37/38 |
| extractor/cmd/extractyaml/objectcode.go@linkObjectCode | yes | 3/4 |
| extractor/cmd/extractyaml/objectcode.go@objectReportOf | yes | 7/7 |
| extractor/cmd/extractyaml/tests.go@extractor.testcasesOf | yes | 13/14 |
| extractor/cmd/extractyaml/tests.go@idsOf | yes | 3/3 |
| extractor/cmd/extractyaml/tests.go@isTestFile | yes | 4/4 |
| extractor/cmd/extractyaml/tests.go@procedureOf | yes | 11/11 |
| extractor/cmd/extractyaml/tests.go@proceduresOf | yes | 33/34 |
| extractor/cmd/extractyaml/tests.go@sharesAKey | yes | 5/5 |
| extractor/cmd/extractyaml/tests.go@verdictsOf | yes | 24/24 |
| extractor/cmd/extractyaml/title.go@titleOf | yes | 6/6 |
| Total | 107/121 | 1211/1522 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-24 | P0521.0 | #445 | objectcode c0f21d6 |
| 2.1.1 | 2026-12-28 | P053.0 | #546 | objectcode c0f21d6 |
