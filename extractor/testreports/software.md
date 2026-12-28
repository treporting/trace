# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.0
- Commit: 8ecc302
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021274
- Go go1.25.0

## Original data

| File | Made by | Stored At |
|---|---|---|
| root-integration.xml | `gotestsum --junitfile root-integration.xml -- -race -timeout 90m -tags integration -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-integration.out ./...` | - |
| root-unit.xml | `gotestsum --junitfile root-unit.xml -- -race -timeout 90m -tags unit -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-unit.out ./...` | - |
| viewer-vitest.xml | `cd viewer && npm test -- --reporter=default --reporter=junit --outputFile.junit=viewer-vitest.xml --coverage --coverage.reporter=json --coverage.reportsDirectory=/home/runner/work/_temp/coverage/viewer` | - |

## Test specification

| Requirement | Test case | Text | Status |
|---|---|---|---|
| SR_26@2.1.1 | TC_1@1.2.1 | a requirement whose parent has safety class B and which carries none: its mapped value is safety class B | approved |
| SR_26@2.1.1 | TC_2@1.2.1 | a requirement with two parents of safety class A and C: its mapped value is safety class C | approved |
| SR_26@2.1.1 | TC_3@1.2.1 | a requirement whose own safety class is set: its mapped value is its own | approved |
| SR_27@2.1.1 | TC_4@1.2.1 | a requirement that carries no function, feature or priority, below one that does: its mapped values are those of its parent | approved |
| SR_27@2.1.1 | TC_5@1.2.1 | a test result two levels below a requirement with a feature: its mapped value is that feature | approved |
| SR_28@1.2.1 | TC_6@1.2.1 | a requirement with two parents of platform 1 and platform 2: its mapped value is both platforms | approved |
| SR_28@1.2.1 | TC_7@1.2.1 | a requirement with one parent of launch L1: its mapped value is launch L1 | approved |
| SR_29@1.1.1 | TC_8@1.1.1 | a configuration that names no priorities and no safety classes: the priorities low, medium, high and the safety classes EMPTY, QM, A, B, C, D handed for the project, in that order | approved |
| SR_29@1.1.1 | TC_9@1.1.1 | a configuration that names the safety classes QM, ASIL A and ASIL B: those handed for the project, in that order | approved |
| SR_27@2.1.1 | TC_10@1.1.1 | a requirement with two parents of priority low and high and none of its own: its mapped value is priority high | approved |
| SR_30@1.1.1 | TC_11@1.1.1 | the same files extracted once with gel and once with sql with sqlite configured: the same information kept in both | approved |
| SR_33@2.1.1 | TC_12@1.2.1 | three libraries in the configuration, the name `*`: all three read, oldest first by their date | approved |
| SR_33@2.1.1 | TC_13@1.2.1 | three libraries in the configuration, one named: only that one read | approved |
| SR_34@2.1.1 | TC_14@2.2.1 | a repository of two subsystems, one named, the folder of the other holding a file of requirements and an object code report: of that folder only the object code report read | approved |
| SR_35@2.1.1 | TC_15@2.2.1 | negative case: a repository the configuration names no project for: an error before any file is read | approved |
| SR_35@2.1.1 | TC_16@2.2.1 | negative case: a subsystem the configuration does not name in its repository: an error before any file is read | approved |
| SR_36@2.1.1 | TC_17@1.2.1 | a library delivered into a release: its name, its identity and its date and the release named before its first file | approved |
| SR_37@1.1.1 | TC_18@1.1.1 | a file `requirements.yaml`: handed with its path, the kind `yaml`, its content and its revision | approved |
| SR_38@1.1.1 | TC_19@1.1.1 | a file two packages want: its content fetched once, and both get it | approved |
| SR_38@1.1.1 | TC_20@1.1.1 | a file no package wants: its content not fetched | approved |
| SR_39@1.1.1 | TC_21@2.1.1 | negative case: three libraries, the second fails: the third still read, then the run ends with an error | approved |
| SR_39@1.1.1 | TC_22@1.1.1 | three libraries, none fails: the run ends with no error | approved |
| SR_40@1.1.1 | TC_23@2.1.1 | a repository in GITHUB with its url: its libraries, their files and their content asked of the connector of GITHUB, at that url | approved |
| SR_40@1.1.1 | TC_24@1.1.1 | negative case: a repository whose system the extractor has no connector for: an error before any file is read | approved |
| SR_30@1.2.1 | TC_25@1.1.1 | negative case: a mode the extractor does not know, named in the configuration: an error before any file is read | approved |
| SR_33@2.1.1 | TC_26@1.2.1 | negative case: a library named that the repository does not hold: an error naming the library, and no file of it read | approved |
| SR_34@2.1.1 | TC_27@1.2.1 | negative case: a subsystem whose folder the repository does not hold: an error naming the folder, and no file read | approved |
| SR_33@2.1.1 | TC_28@1.1.1 | a library named with `trunk@1234` on the command line: the folder trunk below the url of the repository read, at revision 1234 | approved |
| SR_35@2.1.1 | TC_29@1.1.1 | negative case: a library of a subsystem neither the configuration nor the command line names a release for: an error before any file is read | approved |
| SR_36@2.1.1 | TC_30@1.1.1 | a library the configuration names in no release, the command line naming the release T050: the library and the release T050 named before its first file | approved |
| SR_12@3.1.1 | TC_31@1.1.2 | a requirement whose uplink names a requirement read: the link is handed with its type and its two ends | approved |
| SR_12@3.1.1 | TC_32@2.1.1 | negative case: a requirement whose uplink names a requirement in no file read: the link is not handed, and it is said with the key, the version and the status of the requirement, and the id it names as not read | approved |
| SR_8@1.6.1 | TC_33@1.1.1 | the two ends of a link in two files of one baseline, handed in either order: the link is made once the last file of the baseline is handed over | approved |
| SR_1@3.1.1 | TC_34@1.1.1 | the repository named on the command line and in the file: the run reads the one of the command line | approved |
| SR_1@3.1.1 | TC_35@1.1.1 | the access to a system in its environment variables: the run reads the system with it | approved |
| SR_1@3.1.1 | TC_36@1.1.1 | negative case: no file of the configuration named: the run does not start, and says what is missing | approved |
| SR_2@1.5.1 | TC_37@1.1.1 | a library the configuration names under a release: it is delivered into that release | approved |
| SR_3@1.5.1 | TC_38@1.1.1 | negative case: a library the configuration names in no release, and none on the command line: an error naming the library, and none of its files read | approved |
| SR_4@1.5.1 | TC_39@1.1.1 | a field of a kind of file that the mapping of the configuration names for an attribute of the model: its value is handed under that attribute | approved |
| SR_6@1.3.1 | TC_40@1.1.1 | a file of a kind one package reads and another does not: it is handed to the first and not to the second | approved |
| SR_7@1.5.1 | TC_41@1.1.1 | a baseline and the files that follow it: every file is put into that baseline | approved |
| SR_7@1.5.1 | TC_42@1.1.1 | negative case: a file before any baseline: it is put into no baseline, and the run says so | approved |
| SR_13@1.3.1 | TC_43@1.1.1 | a file read as a work product: it is handed with its baseline, its revision, its level, its kind and its store | approved |
| SR_21@1.3.1 | TC_44@1.1.1 | the same files read twice: both runs hand the same objects, values and links, in whatever order | approved |
| SR_22@1.3.1 | TC_45@1.1.1 | a file that cannot be read: an error with the time it happened and its cause | approved |
| SR_23@1.3.1 | TC_46@1.1.1 | a data set of size large: extracted within the time given to its import | obsolete |
| SR_24@1.3.1 | TC_47@1.1.1 | a value the mapping of the configuration maps: its mapped value is handed beside it | approved |
| SR_24@1.3.1 | TC_48@1.1.1 | an empty value whose parent has one: its mapped value is the parent's | approved |
| SR_25@1.3.1 | TC_49@1.1.1 | a status the mapping of the configuration maps to an intermediate form: the form is handed beside the status | approved |
| SR_31@1.2.1 | TC_50@1.1.1 | the mode sqlite with a place named: the file is written at that place | approved |
| SR_31@1.2.1 | TC_51@1.1.1 | negative case: the mode sqlite with no place named: the run does not start, and says that the place is missing | approved |
| SR_32@1.1.1 | TC_52@1.1.1 | a storage named: the information is handed to the storage | approved |
| SR_32@1.1.1 | TC_53@1.1.1 | a running reporter named by its address: the information is handed to it over its REST | approved |
| SR_43@1.1.1 | TC_54@1.1.1 | a release named on the command line whose data the storage holds already: its data is removed before the first library is handed, and after the run the release is held once | approved |
| SR_43@1.1.1 | TC_55@1.1.1 | no release named on the command line: nothing is removed from the storage | approved |
| SR_44@2.1.1 | TC_56@2.1.1 | an architecture file with a rationale and decisions: each is handed as a requirement of the level of the file, with its key, its text and its state, beside the requirements of the file | approved |
| SR_44@2.1.1 | TC_57@2.1.1 | an architecture file with requirements and elements - a subsystem, an interface, a model -, no rationale and no decision: its requirements are handed, and nothing beside them | approved |
| SR_12@3.1.1 | TC_58@1.1.1 | negative case: a requirement whose uplink names a requirement read with another first number of its version: the link is not handed, and it is said with the key, the version and the status of the requirement, the id it names, and the version and the status read | approved |
| SR_45@1.1.1 | TC_59@1.1.1 | a release written by two runs, of an rproject and of an lproject, its requirements with platforms and launches and a hazard with a safety class: after the second run the release carries the platforms, launches and safety classes of its objects | approved |
| SR_45@1.1.1 | TC_60@1.1.1 | a release whose first run wrote no platform, and whose second run writes requirements with one: after the first run the release carries none, after the second the platform of the second | approved |
| SR_45@1.1.1 | TC_61@1.1.1 | negative case: a store holding two releases, a run writing into the second: the baselines of the first keep the values they carried | approved |
| SR_45@1.1.1 | TC_62@1.1.1 | a run handing to a running reporter, its requirements with platforms and launches and a hazard with a safety class: after the run the baselines of the release carry the platforms, launches and safety classes of its objects | approved |
| SR_46@1.1.1 | TC_63@1.1.1 | a Go file with a function and with a method Lines on two types, one with a pointer receiver and one with type parameters: keyed file@function, file@Binary.Lines and file@Bundle.Lines, three pieces of code | approved |
| SR_46@1.1.1 | TC_64@1.1.1 | a JavaScript and a TypeScript file, each with a function and a class with a method: keyed file@function and file@Class.method | approved |
| SR_46@1.1.1 | TC_65@1.1.1 | negative case: a method of a class without a name, e.g. export default class: keyed file@method, the class left out | approved |
| SR_47@5.1.1 | TC_66@2.2.2 | a baseline whose object code report lists a function of the source code in two build outputs: two pieces of object code, one per build output, each with the build output as its module, the key of the function and the hash of its code there | approved |
| SR_47@5.1.1 | TC_67@1.3.2 | negative case: a function the report lists as not in its build output, and one whose source code the run does not hand: no object code for either | approved |
| SR_47@5.1.1 | TC_68@1.3.2 | a function whose hash equals that of the label before, one whose hash differs and one the label before does not have: its object code unchanged, changed and new | approved |
| SR_47@5.1.1 | TC_69@1.3.2 | negative case: a baseline whose label holds no object code report: the run hands no object code, and the rest as without it | approved |
| SR_48@3.1.1 | TC_70@3.1.1 | a coverage report that lists a function the tests call that runs 7 of its 15 statements, and one they do not call with 3: their source code has the coverage called; 7/15 and not called; 0/3 | approved |
| SR_49@2.1.2 | TC_71@2.1.2 | a function of the source code that implements a requirement, in a build output: its object code is built from that function of the source code and implements no requirement itself | approved |
| SR_50@2.1.1 | TC_72@1.2.1 | a requirement whose file holds a title, and one whose file holds none: the first is handed with that title, the second with the first 100 characters of its text | approved |
| SR_50@2.1.1 | TC_73@1.2.1 | a test case, a test procedure and a test result whose files hold no title: each is handed with the first 100 characters of its text as its title | approved |
| SR_50@2.1.1 | TC_74@1.2.1 | requirements with no title and texts of 100 and of 101 characters, the second with umlauts: the first is handed with its whole text as its title, the second with its first 100 characters, no character cut in two | approved |
| SR_51@1.1.1 | TC_75@1.1.1 | two libraries of one lproject delivered into one release, the first kept in the storage already: the first is not read and is named as skipped with its lproject and its release, the second is read and named as skipped nowhere | approved |
| SR_51@1.1.1 | TC_76@1.1.1 | a library the storage keeps of the same name, but of another lproject, or delivered into another release: it is read | approved |
| SR_52@1.1.1 | TC_77@1.1.1 | two releases of one rproject, the first kept in the storage already: the first is not read and is named as skipped with its rproject, the second is read and named as skipped nowhere | approved |
| SR_52@1.1.1 | TC_78@1.1.1 | a release the storage keeps of the same name, but of another rproject: it is read | approved |
| SR_47@5.1.1 | TC_229@1.2.1 | an object code report whose row of a function holds yes and 7/15 in its columns of the coverage, and one whose row holds - and -: the first piece of object code has the coverage called; 7/15, the second none | approved |
| SR_53@1.1.1 | TC_230@1.1.1 | a coverage report that lists a function the tests call that runs 7 of its 15 statements, one they do not call with 3, and a function it does not list: the first has called, 15 statements and 7 run beside the text of its coverage, the second not called, 3 and 0, the third none | approved |
| SR_54@1.1.1 | TC_231@1.1.1 | a library named on the command line by its lproject and its name whose data the storage holds already: its data is removed before the first library is handed, and after the run the library is held once | approved |
| SR_54@1.1.1 | TC_232@1.1.1 | no library named on the command line: nothing is removed from the storage | approved |
| SR_47@5.1.1 | TC_233@1.1.1 | object code reports in two folders of the repository, one listing a function of the source code the run hands in one build output and the other listing it in another: two pieces of object code, one per build output, each with the hash of its code in its report | approved |
| SR_55@1.1.1 | TC_234@1.1.1 | a repository with an object code report testreports/object-code.md at its root, in the folder of the subsystem named and in the folder of another: all three read | approved |
| SR_55@1.1.1 | TC_235@1.1.1 | negative case: a file object-code.md in the folder of another subsystem outside testreports: not read | approved |
| SR_50@2.1.1 | TC_236@1.1.1 | a hazard and a measure whose file holds no title: each is handed with the first 100 characters of its text as its title | approved |
| SR_50@2.1.1 | TC_237@1.1.1 | a function of the code with a comment above it, and one without: the first is handed with the first 100 characters of its comment, without the comment marks and annotations, as its title, the second with its name | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_33@2.1.1 | TC_12@1.2.1 | Test_Run_EveryLibraryOldestFirst | extractor/cmd/extractor-trace/run_test.go |
| SR_33@2.1.1 | TC_13@1.2.1 | Test_Run_TheLibraryNamed | extractor/cmd/extractor-trace/run_test.go |
| SR_33@2.1.1 | TC_26@1.2.1 | Test_Run_TheLibraryNamed | extractor/cmd/extractor-trace/run_test.go |
| SR_34@2.1.1 | TC_14@2.2.1 | Test_Run_TheFolderOfTheSubsystemNamed | extractor/cmd/extractor-trace/run_test.go |
| SR_36@2.1.1 | TC_17@1.2.1 | Test_Run_TheFolderOfTheSubsystemNamed | extractor/cmd/extractor-trace/run_test.go |
| SR_55@1.1.1 | TC_234@1.1.1 | Test_Run_EveryObjectCodeReportOfTheRepository | extractor/cmd/extractor-trace/run_test.go |
| SR_55@1.1.1 | TC_235@1.1.1 | Test_Run_NoObjectCodeReportOutsideTestreports | extractor/cmd/extractor-trace/run_test.go |
| SR_35@2.1.1 | TC_15@2.2.1 | Test_Prepare_WhatTheConfigurationDoesNotName | extractor/cmd/extractor-trace/run_test.go |
| SR_35@2.1.1 | TC_16@2.2.1 | Test_Prepare_WhatTheConfigurationDoesNotName | extractor/cmd/extractor-trace/run_test.go |
| SR_37@1.1.1 | TC_18@1.1.1 | Test_Run_AFileHandedWithItsPathKindContentAndRevision | extractor/cmd/extractor-trace/run_test.go |
| SR_38@1.1.1 | TC_19@1.1.1 | Test_Run_ContentFetchedOnceAndOnlyWhereWanted | extractor/cmd/extractor-trace/run_test.go |
| SR_38@1.1.1 | TC_20@1.1.1 | Test_Run_ContentFetchedOnceAndOnlyWhereWanted | extractor/cmd/extractor-trace/run_test.go |
| SR_39@1.1.1 | TC_21@2.1.1 | Test_Run_ALibraryThatFails | extractor/cmd/extractor-trace/run_test.go |
| SR_39@1.1.1 | TC_22@1.1.1 | Test_Run_ALibraryThatFails | extractor/cmd/extractor-trace/run_test.go |
| SR_40@1.1.1 | TC_23@2.1.1 | Test_Prepare_TheConnectorOfGithubAtItsUrl | extractor/cmd/extractor-trace/run_test.go |
| SR_40@1.1.1 | TC_24@1.1.1 | Test_Prepare_ASystemWithNoConnector | extractor/cmd/extractor-trace/run_test.go |
| SR_33@2.1.1 | TC_28@1.1.1 | Test_LibrariesOf_TheFolderAndRevisionNamed | extractor/cmd/extractor-trace/run_test.go |
| SR_35@2.1.1 | TC_29@1.1.1 | Test_Extract_ALibraryWithNoReleaseNamed | extractor/cmd/extractor-trace/run_test.go |
| SR_36@2.1.1 | TC_30@1.1.1 | Test_Extract_TheReleaseOfTheCommandLine | extractor/cmd/extractor-trace/run_test.go |
| SR_22@1.3.1 | TC_45@1.1.1 | Test_Run_AFileNotReadIsSaidWithItsTimeAndCause | extractor/cmd/extractor-trace/run_test.go |
| SR_45@1.1.1 | TC_59@1.1.1 | Test_Filters_TheReleaseCarriesTheValuesOfItsObjects | extractor/cmd/extractyaml/filters_test.go |
| SR_45@1.1.1 | TC_60@1.1.1 | Test_Filters_TheSecondRunGivesThePlatform | extractor/cmd/extractyaml/filters_test.go |
| SR_45@1.1.1 | TC_61@1.1.1 | Test_Filters_ARunLeavesTheOtherRelease | extractor/cmd/extractyaml/filters_test.go |
| SR_45@1.1.1 | TC_62@1.1.1 | Test_Filters_ARunningReporterWritesThem | extractor/cmd/extractyaml/filters_test.go |
| SR_42@1.1.1 |  | Test_HazardsOf_HazardsAndTheirMeasures | extractor/cmd/extractyaml/hazards_test.go |
| SR_44@2.1.1 | TC_56@2.1.1 | Test_ArchitectureFile_HoldsItsRationaleAndDecisions | extractor/cmd/extractyaml/hazards_test.go |
| SR_44@2.1.1 | TC_57@2.1.1 | Test_ArchitectureFile_LeavesItsElements | extractor/cmd/extractyaml/hazards_test.go |
| SR_41@1.1.1 |  | Test_ColumnsOfHeadTakeTheViewsOfTheConfiguration | extractor/cmd/extractyaml/head_test.go |
| SR_41@1.1.1 |  | Test_ColumnOfPrefix_EveryPrefixOfAColumn | extractor/cmd/extractyaml/head_test.go |
| SR_51@1.1.1 | TC_75@1.1.1 | Test_KeptAlready_ALibraryIsNotReadAgain | extractor/cmd/extractyaml/kept_test.go |
| SR_51@1.1.1 | TC_75@1.1.1 | Test_KeptAlready_NoFileOfItIsWanted | extractor/cmd/extractyaml/kept_test.go |
| SR_51@1.1.1 | TC_76@1.1.1 | Test_KeptAlready_ALibraryOfAnotherLprojectOrRelease | extractor/cmd/extractyaml/kept_test.go |
| SR_52@1.1.1 | TC_77@1.1.1 | Test_KeptAlready_AReleaseIsNotReadAgain | extractor/cmd/extractyaml/kept_test.go |
| SR_52@1.1.1 | TC_78@1.1.1 | Test_KeptAlready_AReleaseOfAnotherRproject | extractor/cmd/extractyaml/kept_test.go |
| SR_28@1.2.1 | TC_6@1.2.1 | Test_CarryPlatformLaunch | extractor/cmd/extractyaml/launch_test.go |
| SR_28@1.2.1 | TC_7@1.2.1 | Test_CarryPlatformLaunch | extractor/cmd/extractyaml/launch_test.go |
| SR_27@2.1.1 | TC_4@1.2.1 | Test_CarryFeatureFunctionPrioritySafety | extractor/cmd/extractyaml/launch_test.go |
| SR_24@1.3.1 | TC_48@1.1.1 | Test_CarryFeatureFunctionPrioritySafety | extractor/cmd/extractyaml/launch_test.go |
| SR_54@1.1.1 | TC_231@1.1.1 | Test_Library_ImportedAgainIsHeldOnce | extractor/cmd/extractyaml/library_test.go |
| SR_54@1.1.1 | TC_232@1.1.1 | Test_Library_NoneNamedRemovesNothing | extractor/cmd/extractyaml/library_test.go |
| SR_12@3.1.1 | TC_31@1.1.2 | Test_Links_AnUplinkReadIsHanded | extractor/cmd/extractyaml/missing_test.go |
| SR_12@3.1.1 | TC_32@2.1.1 | Test_Links_AnUplinkNotReadIsSaid | extractor/cmd/extractyaml/missing_test.go |
| SR_12@3.1.1 | TC_58@1.1.1 | Test_Links_AnUplinkReadWithAnotherXIsSaid | extractor/cmd/extractyaml/missing_test.go |
| SR_47@5.1.1 | TC_66@2.2.2 | Test_ObjectCodeOf_PerBuildOutputAndLevel | extractor/cmd/extractyaml/objectcode_test.go |
| SR_47@5.1.1 | TC_67@1.3.2 | Test_ObjectCodeOf_NotInTheOutputOrNotHanded | extractor/cmd/extractyaml/objectcode_test.go |
| SR_47@5.1.1 | TC_68@1.3.2 | Test_ObjectCodeOf_TheChangeAgainstTheLabelBefore | extractor/cmd/extractyaml/objectcode_test.go |
| SR_48@3.1.1 | TC_70@3.1.1 | Test_CoverageReportOf_OnTheSourceCode | extractor/cmd/extractyaml/objectcode_test.go |
| SR_47@5.1.1 | TC_229@1.2.1 | Test_ObjectCodeOf_TheCoverageOfItsRow | extractor/cmd/extractyaml/objectcode_test.go |
| SR_53@1.1.1 | TC_230@1.1.1 | Test_CoverageReportOf_TheCoverageAsNumbers | extractor/cmd/extractyaml/objectcode_test.go |
| SR_49@2.1.2 | TC_71@2.1.2 | Test_Write_TheObjectCodeIsBuiltFromItsSourceCode | extractor/cmd/extractyaml/objectcode_test.go |
| SR_47@5.1.1 | TC_69@1.3.2 | Test_Write_NoObjectCodeWithoutTheReport | extractor/cmd/extractyaml/objectcode_test.go |
| SR_47@5.1.1 | TC_233@1.1.1 | Test_Write_TheObjectCodeOfTheReportsOfEveryFolder | extractor/cmd/extractyaml/objectcode_test.go |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_AProjectTakesTheDefaultRankings | extractor/cmd/extractyaml/rankings_test.go |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_AProjectTakesTheRankingsOfItsConfiguration | extractor/cmd/extractyaml/rankings_test.go |
| SR_26@2.1.1 | TC_1@1.2.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | extractor/cmd/extractyaml/rankings_test.go |
| SR_26@2.1.1 | TC_2@1.2.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | extractor/cmd/extractyaml/rankings_test.go |
| SR_26@2.1.1 | TC_3@1.2.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | extractor/cmd/extractyaml/rankings_test.go |
| SR_27@2.1.1 | TC_10@1.1.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | extractor/cmd/extractyaml/rankings_test.go |
| SR_43@1.1.1 | TC_54@1.1.1 | Test_Release_ImportedAgainIsHeldOnce | extractor/cmd/extractyaml/release_test.go |
| SR_43@1.1.1 | TC_55@1.1.1 | Test_Release_NoneNamedRemovesNothing | extractor/cmd/extractyaml/release_test.go |
| SR_30@1.1.1 | TC_11@1.1.1 | Test_Storage_GelAndSqliteKeepTheSame | extractor/cmd/extractyaml/storage_gel_test.go |
| SR_49@2.1.2 | TC_71@2.1.2 | Test_Storage_ObjectCodeInGelAsInSqlite | extractor/cmd/extractyaml/storage_gel_test.go |
| SR_31@1.2.1 | TC_50@1.1.1 | Test_Storage_TheSqliteFileTheConfigurationNames | extractor/cmd/extractyaml/storage_test.go |
| SR_32@1.1.1 | TC_52@1.1.1 | Test_Storage_TheSqliteFileTheConfigurationNames | extractor/cmd/extractyaml/storage_test.go |
| SR_32@1.1.1 | TC_53@1.1.1 | Test_Storage_ARunningReporterTheConfigurationNames | extractor/cmd/extractyaml/storage_test.go |
| SR_30@1.2.1 | TC_25@1.1.1 | Test_Storage_AModeNotKnownIsRefused | extractor/cmd/extractyaml/storage_test.go |
| SR_31@1.2.1 | TC_51@1.1.1 | Test_Storage_AModeNotKnownIsRefused | extractor/cmd/extractyaml/storage_test.go |
| SR_46@1.1.1 | TC_63@1.1.1 | Test_CodesOf_AMethodOfGoByTheTypeOfItsReceiver | extractor/cmd/extractyaml/tests_test.go |
| SR_46@1.1.1 | TC_64@1.1.1 | Test_CodesOf_AMethodOfAScriptByItsClass | extractor/cmd/extractyaml/tests_test.go |
| SR_46@1.1.1 | TC_65@1.1.1 | Test_CodesOf_AMethodOfAClassWithoutAName | extractor/cmd/extractyaml/tests_test.go |
| SR_50@2.1.1 | TC_72@1.2.1 | Test_RequirementsOf_TheTitleAsHeldOrFromTheText | extractor/cmd/extractyaml/title_test.go |
| SR_50@2.1.1 | TC_73@1.2.1 | Test_TestcasesOf_TheTitleFromTheText | extractor/cmd/extractyaml/title_test.go |
| SR_50@2.1.1 | TC_73@1.2.1 | Test_Storage_TheTitleOfAProcedureAndAResult | extractor/cmd/extractyaml/title_test.go |
| SR_50@2.1.1 | TC_74@1.2.1 | Test_TitleOf_HundredCharactersNotBytes | extractor/cmd/extractyaml/title_test.go |
| SR_50@2.1.1 | TC_236@1.1.1 | Test_HazardsOf_TheTitleFromTheText | extractor/cmd/extractyaml/title_test.go |
| SR_50@2.1.1 | TC_237@1.1.1 | Test_CodesOf_TheTitleFromTheCommentAbove | extractor/cmd/extractyaml/title_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_33@2.1.1 | TC_12@1.2.1 | Test_Run_EveryLibraryOldestFirst | passed |
| SR_33@2.1.1 | TC_13@1.2.1 | Test_Run_TheLibraryNamed | passed |
| SR_33@2.1.1 | TC_26@1.2.1 | Test_Run_TheLibraryNamed | passed |
| SR_34@2.1.1 | TC_14@2.2.1 | Test_Run_TheFolderOfTheSubsystemNamed | passed |
| SR_36@2.1.1 | TC_17@1.2.1 | Test_Run_TheFolderOfTheSubsystemNamed | passed |
| SR_55@1.1.1 | TC_234@1.1.1 | Test_Run_EveryObjectCodeReportOfTheRepository | passed |
| SR_55@1.1.1 | TC_235@1.1.1 | Test_Run_NoObjectCodeReportOutsideTestreports | passed |
| SR_35@2.1.1 | TC_15@2.2.1 | Test_Prepare_WhatTheConfigurationDoesNotName | passed |
| SR_35@2.1.1 | TC_16@2.2.1 | Test_Prepare_WhatTheConfigurationDoesNotName | passed |
| SR_37@1.1.1 | TC_18@1.1.1 | Test_Run_AFileHandedWithItsPathKindContentAndRevision | passed |
| SR_38@1.1.1 | TC_19@1.1.1 | Test_Run_ContentFetchedOnceAndOnlyWhereWanted | passed |
| SR_38@1.1.1 | TC_20@1.1.1 | Test_Run_ContentFetchedOnceAndOnlyWhereWanted | passed |
| SR_39@1.1.1 | TC_21@2.1.1 | Test_Run_ALibraryThatFails | passed |
| SR_39@1.1.1 | TC_22@1.1.1 | Test_Run_ALibraryThatFails | passed |
| SR_40@1.1.1 | TC_23@2.1.1 | Test_Prepare_TheConnectorOfGithubAtItsUrl | passed |
| SR_40@1.1.1 | TC_24@1.1.1 | Test_Prepare_ASystemWithNoConnector | passed |
| SR_33@2.1.1 | TC_28@1.1.1 | Test_LibrariesOf_TheFolderAndRevisionNamed | passed |
| SR_35@2.1.1 | TC_29@1.1.1 | Test_Extract_ALibraryWithNoReleaseNamed | passed |
| SR_36@2.1.1 | TC_30@1.1.1 | Test_Extract_TheReleaseOfTheCommandLine | passed |
| SR_22@1.3.1 | TC_45@1.1.1 | Test_Run_AFileNotReadIsSaidWithItsTimeAndCause | passed |
| SR_45@1.1.1 | TC_59@1.1.1 | Test_Filters_TheReleaseCarriesTheValuesOfItsObjects | passed |
| SR_45@1.1.1 | TC_60@1.1.1 | Test_Filters_TheSecondRunGivesThePlatform | passed |
| SR_45@1.1.1 | TC_61@1.1.1 | Test_Filters_ARunLeavesTheOtherRelease | passed |
| SR_45@1.1.1 | TC_62@1.1.1 | Test_Filters_ARunningReporterWritesThem | passed |
| SR_42@1.1.1 |  | Test_HazardsOf_HazardsAndTheirMeasures | passed |
| SR_44@2.1.1 | TC_56@2.1.1 | Test_ArchitectureFile_HoldsItsRationaleAndDecisions | passed |
| SR_44@2.1.1 | TC_57@2.1.1 | Test_ArchitectureFile_LeavesItsElements | passed |
| SR_41@1.1.1 |  | Test_ColumnsOfHeadTakeTheViewsOfTheConfiguration | passed |
| SR_41@1.1.1 |  | Test_ColumnOfPrefix_EveryPrefixOfAColumn | passed |
| SR_51@1.1.1 | TC_75@1.1.1 | Test_KeptAlready_ALibraryIsNotReadAgain | passed |
| SR_51@1.1.1 | TC_75@1.1.1 | Test_KeptAlready_NoFileOfItIsWanted | passed |
| SR_51@1.1.1 | TC_76@1.1.1 | Test_KeptAlready_ALibraryOfAnotherLprojectOrRelease | passed |
| SR_52@1.1.1 | TC_77@1.1.1 | Test_KeptAlready_AReleaseIsNotReadAgain | passed |
| SR_52@1.1.1 | TC_78@1.1.1 | Test_KeptAlready_AReleaseOfAnotherRproject | passed |
| SR_28@1.2.1 | TC_6@1.2.1 | Test_CarryPlatformLaunch | passed |
| SR_28@1.2.1 | TC_7@1.2.1 | Test_CarryPlatformLaunch | passed |
| SR_27@2.1.1 | TC_4@1.2.1 | Test_CarryFeatureFunctionPrioritySafety | passed |
| SR_24@1.3.1 | TC_48@1.1.1 | Test_CarryFeatureFunctionPrioritySafety | passed |
| SR_54@1.1.1 | TC_231@1.1.1 | Test_Library_ImportedAgainIsHeldOnce | passed |
| SR_54@1.1.1 | TC_232@1.1.1 | Test_Library_NoneNamedRemovesNothing | passed |
| SR_12@3.1.1 | TC_31@1.1.2 | Test_Links_AnUplinkReadIsHanded | passed |
| SR_12@3.1.1 | TC_32@2.1.1 | Test_Links_AnUplinkNotReadIsSaid | passed |
| SR_12@3.1.1 | TC_58@1.1.1 | Test_Links_AnUplinkReadWithAnotherXIsSaid | passed |
| SR_47@5.1.1 | TC_66@2.2.2 | Test_ObjectCodeOf_PerBuildOutputAndLevel | passed |
| SR_47@5.1.1 | TC_67@1.3.2 | Test_ObjectCodeOf_NotInTheOutputOrNotHanded | passed |
| SR_47@5.1.1 | TC_68@1.3.2 | Test_ObjectCodeOf_TheChangeAgainstTheLabelBefore | passed |
| SR_48@3.1.1 | TC_70@3.1.1 | Test_CoverageReportOf_OnTheSourceCode | passed |
| SR_47@5.1.1 | TC_229@1.2.1 | Test_ObjectCodeOf_TheCoverageOfItsRow | passed |
| SR_53@1.1.1 | TC_230@1.1.1 | Test_CoverageReportOf_TheCoverageAsNumbers | passed |
| SR_49@2.1.2 | TC_71@2.1.2 | Test_Write_TheObjectCodeIsBuiltFromItsSourceCode | passed |
| SR_47@5.1.1 | TC_69@1.3.2 | Test_Write_NoObjectCodeWithoutTheReport | passed |
| SR_47@5.1.1 | TC_233@1.1.1 | Test_Write_TheObjectCodeOfTheReportsOfEveryFolder | passed |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_AProjectTakesTheDefaultRankings | passed |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_AProjectTakesTheRankingsOfItsConfiguration | passed |
| SR_26@2.1.1 | TC_1@1.2.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | passed |
| SR_26@2.1.1 | TC_2@1.2.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | passed |
| SR_26@2.1.1 | TC_3@1.2.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | passed |
| SR_27@2.1.1 | TC_10@1.1.1 | Test_TheHighestComesDownInTheOrderOfTheConfiguration | passed |
| SR_43@1.1.1 | TC_54@1.1.1 | Test_Release_ImportedAgainIsHeldOnce | passed |
| SR_43@1.1.1 | TC_55@1.1.1 | Test_Release_NoneNamedRemovesNothing | passed |
| SR_31@1.2.1 | TC_50@1.1.1 | Test_Storage_TheSqliteFileTheConfigurationNames | passed |
| SR_32@1.1.1 | TC_52@1.1.1 | Test_Storage_TheSqliteFileTheConfigurationNames | passed |
| SR_32@1.1.1 | TC_53@1.1.1 | Test_Storage_ARunningReporterTheConfigurationNames | passed |
| SR_30@1.2.1 | TC_25@1.1.1 | Test_Storage_AModeNotKnownIsRefused | passed |
| SR_31@1.2.1 | TC_51@1.1.1 | Test_Storage_AModeNotKnownIsRefused | passed |
| SR_46@1.1.1 | TC_63@1.1.1 | Test_CodesOf_AMethodOfGoByTheTypeOfItsReceiver | passed |
| SR_46@1.1.1 | TC_64@1.1.1 | Test_CodesOf_AMethodOfAScriptByItsClass | passed |
| SR_46@1.1.1 | TC_65@1.1.1 | Test_CodesOf_AMethodOfAClassWithoutAName | passed |
| SR_50@2.1.1 | TC_72@1.2.1 | Test_RequirementsOf_TheTitleAsHeldOrFromTheText | passed |
| SR_50@2.1.1 | TC_73@1.2.1 | Test_TestcasesOf_TheTitleFromTheText | passed |
| SR_50@2.1.1 | TC_73@1.2.1 | Test_Storage_TheTitleOfAProcedureAndAResult | passed |
| SR_50@2.1.1 | TC_74@1.2.1 | Test_TitleOf_HundredCharactersNotBytes | passed |
| SR_50@2.1.1 | TC_236@1.1.1 | Test_HazardsOf_TheTitleFromTheText | passed |
| SR_50@2.1.1 | TC_237@1.1.1 | Test_CodesOf_TheTitleFromTheCommentAbove | passed |

## Deviations

`<empty>`

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_27@2.1.1 | TC_5@1.2.1 | approved | - | - |
| SR_34@2.1.1 | TC_27@1.2.1 | approved | - | - |
| SR_8@1.6.1 | TC_33@1.1.1 | approved | - | - |
| SR_1@3.1.1 | TC_34@1.1.1 | approved | - | - |
| SR_1@3.1.1 | TC_35@1.1.1 | approved | - | - |
| SR_1@3.1.1 | TC_36@1.1.1 | approved | - | - |
| SR_2@1.5.1 | TC_37@1.1.1 | approved | - | - |
| SR_3@1.5.1 | TC_38@1.1.1 | approved | - | - |
| SR_4@1.5.1 | TC_39@1.1.1 | approved | - | - |
| SR_6@1.3.1 | TC_40@1.1.1 | approved | - | - |
| SR_7@1.5.1 | TC_41@1.1.1 | approved | - | - |
| SR_7@1.5.1 | TC_42@1.1.1 | approved | - | - |
| SR_13@1.3.1 | TC_43@1.1.1 | approved | - | - |
| SR_21@1.3.1 | TC_44@1.1.1 | approved | - | - |
| SR_23@1.3.1 | TC_46@1.1.1 | obsolete | - | - |
| SR_24@1.3.1 | TC_47@1.1.1 | approved | - | - |
| SR_25@1.3.1 | TC_49@1.1.1 | approved | - | - |
| SR_30@1.1.1 | TC_11@1.1.1 | approved | Test_Storage_GelAndSqliteKeepTheSame | no test result |
| SR_49@2.1.2 | TC_71@2.1.2 | approved | Test_Storage_ObjectCodeInGelAsInSqlite | no test result |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #252 | testreport 43c5439 |
| 2.1.1 | 2026-12-16 | P051.1 | #286 | testreport 5495d6f |
| 3.1.1 | 2026-12-19 | P0511.0 | #336 | testreport 0a6ca7c |
| 4.1.1 | 2026-12-21 | P052.0 | #380 | testreport f7d0f1c |
| 5.1.1 | 2026-12-24 | P0521.0 | #445 | testreport c0f21d6 |
| 6.1.1 | 2026-12-28 | P053.0 | #546 | testreport c0f21d6 |
