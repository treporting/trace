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
| SR_20@3.1.1 | TC_1@1.2.1 | a request for the trace from a requirement level: one row per requirement of that level, each with the objects linked below it on every level of the head down to the test results | approved |
| SR_20@3.1.1 | TC_2@1.2.1 | a request for the trace from a hazard: one row per hazard, with its measures and the requirements and test results below them | approved |
| SR_20@3.1.1 | TC_3@1.2.1 | a request for the trace from a test case level: one row per test case of that level, with its test results and the requirement it was written for with what is linked below that | approved |
| SR_21@1.3.1 | TC_4@1.2.1 | a request that names a level by its key as the head of the project names it: the trace starts at that level | approved |
| SR_21@1.1.1 | TC_5@1.1.1 | negative case: a request that names a level by its name instead of its key: the storage refuses it with the reason | obsolete |
| SR_21@1.1.1 | TC_6@1.1.1 | negative case: a request that names a key the head of the project does not hold: the storage refuses it with the reason | obsolete |
| SR_22@1.1.1 | TC_7@1.1.1 | a request that asks for the levels above: each row names the objects above its object on each level up to the roots, each with its state and its tests and test results | approved |
| SR_22@1.1.1 | TC_8@1.1.1 | a request that does not ask for the levels above: no row names a requirement above its object | approved |
| SR_23@1.1.1 | TC_9@1.1.1 | a request that asks for the keys: each cell names the keys of its objects, each with its state | approved |
| SR_23@1.1.1 | TC_10@1.1.1 | a request that does not ask for the keys: no cell names a key | approved |
| SR_24@1.1.1 | TC_11@1.1.1 | a request that does not ask for the keys: each cell gives the count per state and the count of each gap marked there | approved |
| SR_24@1.1.1 | TC_12@1.1.1 | a request that asks for the keys: no cell gives a count per state | approved |
| SR_25@1.1.1 | TC_13@1.1.1 | a release with two features: the answer has one row per feature, with the states of the objects below it counted on each level | approved |
| SR_25@1.1.1 | TC_14@1.1.1 | an object below two features: it is counted once, in the row named after both | approved |
| SR_25@1.1.1 | TC_15@2.1.1 | a feature with no object below it on a level: no cell on that level, and no count of none | approved |
| SR_26@1.1.1 | TC_16@1.1.1 | a release and a narrowing: the states count exactly the objects the trace of that release answers under the same narrowing | approved |
| SR_26@1.1.1 | TC_17@1.1.1 | an object the narrowing leaves out of the trace: the states do not count it | approved |
| SR_27@1.1.1 | TC_18@1.1.1 | a narrowing by a feature: the answer holds the objects that carry that feature | approved |
| SR_27@1.1.1 | TC_19@1.1.1 | a narrowing by a feature that is the prefix of another feature: the answer holds no object that carries only the longer one | approved |
| SR_27@1.1.1 | TC_20@1.1.1 | an object that carries two functions: a narrowing by either finds it | approved |
| SR_27@1.1.1 | TC_21@1.1.1 | a narrowing by a safety class no object carries: the answer is empty | approved |
| SR_28@1.1.1 | TC_22@1.1.1 | a narrowing by a platform and a launch: the requirements answered carry that platform and launch, on the level the trace starts at and on every level below | approved |
| SR_28@1.1.1 | TC_23@1.1.1 | a narrowing by a platform and a stream: the test cases and test results answered carry that platform and stream | approved |
| SR_28@1.1.1 | TC_24@1.1.1 | a requirement of another platform below one of the platform asked for: it is not answered | approved |
| SR_29@1.1.1 | TC_25@1.1.1 | a narrowing `*` for every narrowing: the answer is the same as for a request with no narrowing | approved |
| SR_30@1.1.1 | TC_26@1.1.1 | a requirement whose parent has safety class B and which carries none: it is answered with safety class B | approved |
| SR_30@1.1.1 | TC_27@1.1.1 | a requirement with two parents of safety class A and C: it is answered with safety class C | approved |
| SR_30@1.1.1 | TC_28@1.1.1 | a requirement whose own safety class is set: it is answered with its own | approved |
| SR_32@1.1.1 | TC_29@1.1.1 | a requirement with two parents of platform 1 and platform 2: it is answered with both platforms | approved |
| SR_32@1.1.1 | TC_30@1.1.1 | a requirement with one parent of launch L1: it is answered with launch L1 | approved |
| SR_34@1.1.1 | TC_31@1.1.1 | a model that has no level between two levels of the data set: that level is left out, and the trace still reaches the level below it | approved |
| SR_34@1.1.1 | TC_32@1.1.1 | a model that has every level of the data set: no level is left out | approved |
| SR_36@1.3.1 | TC_33@1.2.1 | a project whose data set holds a head of its own: the answer names the levels of that head | approved |
| SR_36@1.3.1 | TC_34@1.2.1 | a project whose data set holds no head: the answer names the levels of ASPICE | approved |
| SR_37@1.1.1 | TC_35@1.1.1 | a request on the code narrowed to a component: the answer holds only the code of that component | approved |
| SR_37@1.1.1 | TC_36@1.1.1 | a request on the code narrowed to a unit: the answer holds only the code of that unit | approved |
| SR_37@1.1.1 | TC_37@1.1.1 | negative case: a request on the code narrowed to a component that does not exist: the answer is empty | approved |
| SR_38@1.1.1 | TC_38@1.1.1 | the same request twice to the same data set, revision and build: both answers are equal in content and order | approved |
| SR_38@1.1.1 | TC_39@1.1.1 | the same request to a data set of another revision: the answer names the other revision | obsolete |
| SR_40@1.1.1 | TC_40@1.1.1 | every kind of request run against a data set: the data set is the same afterwards as before | approved |
| SR_40@1.1.1 | TC_41@1.1.1 | negative case: a request refused with a reason: the data set is the same afterwards as before | approved |
| SR_41@1.1.1 | TC_42@1.1.1 | a data set of known size: the storage hands the number of requirements, test cases, test procedures, test results, hazards, normatives, code and artifacts it holds | approved |
| SR_41@1.1.1 | TC_43@1.1.1 | a data set with no hazards: the number of hazards is zero, not left out | approved |
| SR_42@1.1.1 | TC_44@1.1.1 | a storage in the mode database: it hands the data set in the database server | approved |
| SR_42@1.1.1 | TC_45@1.1.1 | negative case: a storage in the mode database whose server cannot be reached: the read fails with the error | approved |
| SR_43@1.1.1 | TC_46@1.1.1 | a storage in the mode file: it hands the data set of the data file | approved |
| SR_43@1.1.1 | TC_47@1.1.1 | negative case: a storage in the mode file whose file cannot be read: the read fails with the error | approved |
| SR_44@1.1.1 | TC_48@1.1.1 | a storage in the mode memory generated twice with the same size: both hand the same data set | approved |
| SR_44@1.1.1 | TC_49@1.1.1 | a storage in the mode memory generated with two different sizes: the counts of the two data sets differ | approved |
| SR_45@1.1.1 | TC_50@1.1.1 | the same request to the storage in each mode, on the same content: the answers have the same form | approved |
| SR_45@1.1.1 | TC_51@1.1.1 | the same request to the storage in each mode, on the same content: the answers have the same rows | approved |
| SR_48@3.1.1 | TC_52@2.2.1 | a request with no process reference model: the chain is the one of ASPICE with 27 steps of the V, 29 with the two of risk | approved |
| SR_48@3.1.1 | TC_53@2.1.1 | a request with a process reference model: the chain is the longest of that model, with a level each for source code and object code | approved |
| SR_49@1.1.1 | TC_54@1.1.1 | data of two features: the answer has one group per feature | approved |
| SR_49@1.1.1 | TC_55@1.1.1 | an object of two features: it is in the group named after both, in neither of the two alone | approved |
| SR_50@1.1.1 | TC_56@1.1.1 | an object handed whole: its value as read stands under its own name, e.g. status | approved |
| SR_50@1.1.1 | TC_57@1.1.1 | an object handed whole: its mapped value stands beside it under the name with an m in front, e.g. mstatus | approved |
| SR_51@1.1.1 | TC_58@1.1.1 | a requirement with the verification method test: it is answered with test | approved |
| SR_51@1.1.1 | TC_59@1.1.1 | a requirement with no verification method: it is answered with none, as unknown | approved |
| SR_20@3.1.1 | TC_60@2.1.1 | a request for the trace from the code: one row per function, with the requirement it implements - for object code that of the source code it is built from - and the levels above it up to the top, each with its tests and test results | approved |
| SR_22@1.1.1 | TC_61@1.1.1 | a requirement controlled by a measure: its row names the measure and its hazard where the request asks for the levels above, and neither where it does not | approved |
| SR_22@1.1.1 | TC_62@1.1.1 | a table entered at a measure, asking for the levels above: each row names the hazard above its measure | approved |
| SR_20@3.1.1 | TC_63@1.2.1 | a request for the trace from a test procedure level: one row per test procedure of that level, with the test cases it carries out, its test results and the requirement it was written for with what is linked below that | approved |
| SR_20@3.1.1 | TC_64@1.2.1 | a request for the trace from a test result level: one row per test result of that level, with the test it is a result of and the requirement it was written for with what is linked below that | approved |
| SR_39@1.1.1 | TC_65@1.1.1 | a project whose configuration gives the safety classes QM, A and B: the safety classes answered in that order | approved |
| SR_53@1.1.1 | TC_66@1.1.1 | negative case: a work product with the baseline and revision of one already kept in another store: it is refused | approved |
| SR_54@1.1.1 | TC_67@1.1.1 | a request to remove one release of a project: the release, the libraries it delivers and what they hold are gone, and every other release of that project and every other project are kept | approved |
| SR_54@1.1.1 | TC_68@1.1.1 | a library the removed release delivers that another release delivers too: the library and what it holds are kept | approved |
| SR_54@1.1.1 | TC_69@1.1.1 | negative case: a request to remove a release the storage does not hold: nothing is removed | approved |
| SR_9@1.2.1 | TC_70@1.1.1 | a library holding source code and object code: the states of the source code and the states of the object code are counted apart, each only from the pieces of that release and library | approved |
| SR_20@3.1.1 | TC_71@1.2.1 | a request for the trace from the code, at the source code or at the object code, of a function with both: its row carries the source code and the object code of that function, of the same release and library | approved |
| SR_20@3.1.1 | TC_72@1.2.1 | a request for the trace from the source code of a function with no object code in its release and library: its row carries no object code, also where another library holds some for it | approved |
| SR_55@1.1.1 | TC_73@1.1.1 | a request for the trace from a level of requirements and from a level of tests, of objects whose titles the extractor wrote, one of them longer than 100 characters: the row of each object carries its title unchanged | approved |
| SR_56@1.1.1 | TC_74@1.1.1 | a library delivered into two releases, and one delivered into one, each found in the storage of every mode - gel, sql with sqlite and a running reporter: each is handed with the names of the releases it is delivered into, the same in every mode | approved |
| SR_56@1.1.1 | TC_75@1.1.1 | a release found in the storage: it is handed with no release it is delivered into | approved |
| SR_57@1.2.1 | TC_76@1.2.1 | a request for the trace from the level of source code, of functions whose coverage the extractor wrote and of one without: the row of each function carries its coverage unchanged, the row of the one without carries none | approved |
| SR_58@1.1.1 | TC_77@1.1.1 | a function the tests call with 7 of its 15 statements run, and one without coverage, each found in the storage of every mode - gel, sql with sqlite and a running reporter: the first is handed with called, 15 and 7, the second with none, the same in every mode | approved |
| SR_59@1.1.1 | TC_78@2.1.1 | a library whose source code holds a function called with 12 of 15 statements run, one not called with 0 of 4, and one without coverage, and a library none of whose functions has its coverage measured: the first counts 2 functions measured, 1 called, 19 statements and 12 run, the second none | approved |
| SR_60@1.1.1 | TC_79@1.1.1 | a data set of each size, e.g. small, medium, large, written into an empty sqlite file: the file hands back every object and every link of it, the same as the data set in memory | approved |
| SR_60@1.1.1 | TC_80@1.1.1 | a data set written into a sqlite file that holds a data set already: the write is refused, and the file hands back the first data set unchanged | approved |
| SR_61@1.1.1 | TC_81@1.1.1 | a data set of each size, e.g. small, medium, large, written into an empty branch of gel: the branch hands back every object and every link of it, the same as the data set in memory | approved |
| SR_61@1.1.1 | TC_82@1.1.1 | a data set written into a branch of gel that holds a data set already: the write is refused, and the branch hands back the first data set unchanged | approved |
| SR_62@1.1.1 | TC_83@1.1.1 | a data set of each size, e.g. small, medium, large, handed to a running reporter-trace over the REST API: its storage hands back every object and every link of it, the same as the data set in memory | approved |
| SR_63@1.1.1 | TC_84@1.1.1 | the trace at SR with lproject `*` over two lprojects, and at SYS: each row at SR carries the lproject of its object, each row at SYS and each row of a feature carries none | approved |
| SR_20@3.1.1 | TC_85@1.1.1 | a request for the trace from the object code of a library with two build outputs, of a function in both that implements a requirement and of one in both that implements none: one row per piece of object code, two for each function; both rows of the first with the requirement and the levels above it, both of the second with none | approved |
| SR_64@1.1.1 | TC_86@1.1.1 | a request to remove one library of a subsystem: the library and what it holds, with their links, are gone, and the releases it is delivered into, every other library and every other project are kept | approved |
| SR_64@1.1.1 | TC_87@1.1.1 | a library of the same name in another subsystem of the same release: it and what it holds are kept | approved |
| SR_64@1.1.1 | TC_88@1.1.1 | negative case: a request to remove a library the storage does not hold: nothing is removed | approved |
| SR_65@1.1.1 | TC_89@1.1.1 | the trace from the object code of a function in two build outputs, and from the source code: each row from the object code carries the build output of its piece of object code, its module; each row from the source code and the summary carry none | approved |
| SR_55@1.1.1 | TC_90@1.1.1 | a request for the trace from the source code and from a level of hazards, of a function and a hazard whose titles the extractor wrote: the row of each carries its title unchanged | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_20@3.1.1 | TC_60@2.1.1 | Test_BuiltFrom_Gel | storage/builtfrom_roundtrip_test.go |
| SR_48@3.1.1 | TC_52@2.2.1 | Test_WithoutAProcessTheChainIsASPICEs | storage/chain_longest_test.go |
| SR_48@3.1.1 | TC_53@2.1.1 | Test_AProcessChainHasALevelForSourceAndObjectCode | storage/chain_longest_test.go |
| SR_40@1.1.1 | TC_40@1.1.1 | Test_CloneTree_NarrowingLeavesTheDataAlone | storage/clone_test.go |
| SR_40@1.1.1 | TC_41@1.1.1 | Test_CloneTree_ARefusedReadLeavesTheDataAlone | storage/clone_test.go |
| SR_61@1.1.1 | TC_81@1.1.1 | Test_WritesEachSizeIntoAnEmptyGelBranch | storage/cmd/writesynthetic/gel_perf_test.go |
| SR_61@1.1.1 | TC_82@1.1.1 | Test_RefusesAGelBranchThatHoldsData | storage/cmd/writesynthetic/gel_perf_test.go |
| SR_62@1.1.1 | TC_83@1.1.1 | Test_HandsEachSizeToARunningReporter | storage/cmd/writesynthetic/rest_perf_test.go |
| SR_60@1.1.1 | TC_79@1.1.1 | Test_WritesEachSizeIntoAnEmptySqliteFile | storage/cmd/writesynthetic/sqlite_perf_test.go |
| SR_60@1.1.1 | TC_80@1.1.1 | Test_RefusesASqliteFileThatHoldsData | storage/cmd/writesynthetic/sqlite_perf_test.go |
| SR_41@1.1.1 | TC_42@1.1.1 | Test_TheCountsAreTheObjectsEachOnce | storage/counts_test.go |
| SR_41@1.1.1 | TC_43@1.1.1 | Test_NoHazardsAreCountedAsZero | storage/counts_test.go |
| SR_58@1.1.1 | TC_77@1.1.1 | Test_CoverageAsNumbers_Gel | storage/coverage_roundtrip_test.go |
| SR_27@1.1.1 | TC_19@1.1.1 | Test_FilterWantedIsNotAPrefixTest | storage/features_test.go |
| SR_27@1.1.1 | TC_18@1.1.1 | Test_FilterWantedEntry_AChosenNameMeansThatName | storage/features_test.go |
| SR_27@1.1.1 | TC_20@1.1.1 | Test_FilterWantedEntry_AChosenNameMeansThatName | storage/features_test.go |
| SR_25@1.1.1 | TC_15@2.1.1 | Test_AFeatureWithNothingOnALevelHasNoCellThere | storage/features_test.go |
| SR_51@1.1.1 | TC_58@1.1.1 | Test_ARequirementRowCarriesItsVerificationMethod | storage/filterstate_test.go |
| SR_51@1.1.1 | TC_59@1.1.1 | Test_ARequirementRowCarriesItsVerificationMethod | storage/filterstate_test.go |
| SR_22@1.1.1 | TC_61@1.1.1 | Test_ARequirementsRowNamesWhatStandsAboveWhereAsked | storage/hazards_above_test.go |
| SR_22@1.1.1 | TC_62@1.1.1 | Test_AMeasuresRowNamesItsHazardWhereAsked | storage/hazards_above_test.go |
| SR_10@1.2.1 |  | Test_ProcessHazards_AMissingMeasureAndAMissingControlAreMissingLinks | storage/hazards_missing_test.go |
| SR_36@1.3.1 | TC_33@1.2.1 | Test_BranchAnswersTheHeadPerProject | storage/header_roundtrip_test.go |
| SR_36@1.3.1 | TC_34@1.2.1 | Test_BranchAnswersTheHeadPerProject | storage/header_roundtrip_test.go |
| SR_19@1.1.2 |  | Test_InsertsGenerated_TheValuesFitTheirStatement | storage/inserts_fit_test.go |
| SR_64@1.1.1 | TC_86@1.1.1 | Test_DeleteLibrary_Sqlite | storage/library_ext_test.go |
| SR_64@1.1.1 | TC_87@1.1.1 | Test_DeleteLibrary_Sqlite | storage/library_ext_test.go |
| SR_64@1.1.1 | TC_88@1.1.1 | Test_DeleteLibrary_Sqlite | storage/library_ext_test.go |
| SR_64@1.1.1 | TC_86@1.1.1 | Test_DeleteLibrary_Gel | storage/library_roundtrip_test.go |
| SR_64@1.1.1 | TC_87@1.1.1 | Test_DeleteLibrary_Gel | storage/library_roundtrip_test.go |
| SR_64@1.1.1 | TC_88@1.1.1 | Test_DeleteLibrary_Gel | storage/library_roundtrip_test.go |
| SR_50@1.1.1 | TC_56@1.1.1 | Test_AnObjectHandsItsValueAsReadUnderItsName | storage/mapped_values_ext_test.go |
| SR_50@1.1.1 | TC_57@1.1.1 | Test_AnObjectHandsItsMappedValueBesideIt | storage/mapped_values_ext_test.go |
| SR_44@1.1.1 | TC_48@1.1.1 | Test_MemoryGeneratedTwiceWithOneSizeHandsTheSameData | storage/memory_mode_ext_test.go |
| SR_44@1.1.1 | TC_49@1.1.1 | Test_MemoryGeneratedWithTwoSizesCountsDiffer | storage/memory_mode_ext_test.go |
| SR_45@1.1.1 | TC_50@1.1.1 | Test_EachModeAnswersInTheSameForm | storage/modes_same_ext_test.go |
| SR_45@1.1.1 | TC_51@1.1.1 | Test_EachModeAnswersTheSameRows | storage/modes_same_ext_test.go |
| SR_42@1.1.1 | TC_45@1.1.1 | Test_AnUnreachableServerFailsTheReadWithTheError | storage/modes_test.go |
| SR_43@1.1.1 | TC_46@1.1.1 | Test_TheFileModeHandsTheDataSetOfTheFile | storage/modes_test.go |
| SR_43@1.1.1 | TC_47@1.1.1 | Test_AFileThatCannotBeReadFailsWithTheError | storage/modes_test.go |
| SR_28@1.1.1 | TC_24@1.1.1 | Test_ARequirementOfAnotherPlatformBelowIsNotAnswered | storage/narrowing_below_test.go |
| SR_30@1.1.1 | TC_28@1.1.1 | Test_ARequirementIsAnsweredWithItsOwnSafetyClass | storage/narrowing_below_test.go |
| SR_32@1.1.1 | TC_29@1.1.1 | Test_ARequirementWithParentsOfTwoPlatformsIsAnsweredWithBoth | storage/narrowing_below_test.go |
| SR_32@1.1.1 | TC_30@1.1.1 | Test_ARequirementIsAnsweredWithTheLaunchOfItsParent | storage/narrowing_below_test.go |
| SR_21@1.3.1 | TC_4@1.2.1 | Test_OnLevel_TheTraceStartsAtTheLevelOfTheKey | storage/onlevel_test.go |
| SR_34@1.1.1 | TC_31@1.1.1 | Test_ALevelTheModelLacksIsLeftOutAndWalkedThrough | storage/process_levels_test.go |
| SR_34@1.1.1 | TC_32@1.1.1 | Test_AModelWithEveryLevelLeavesNoneOut | storage/process_levels_test.go |
| SR_39@1.1.1 | TC_65@1.1.1 | Test_TheRankingOfTheProjectOrdersItsLists | storage/rankings_test.go |
| SR_54@1.1.1 | TC_67@1.1.1 | Test_DeleteRelease_Sqlite | storage/release_ext_test.go |
| SR_54@1.1.1 | TC_68@1.1.1 | Test_DeleteRelease_Sqlite | storage/release_ext_test.go |
| SR_54@1.1.1 | TC_69@1.1.1 | Test_DeleteRelease_Sqlite | storage/release_ext_test.go |
| SR_54@1.1.1 | TC_67@1.1.1 | Test_DeleteRelease_Gel | storage/release_roundtrip_test.go |
| SR_54@1.1.1 | TC_68@1.1.1 | Test_DeleteRelease_Gel | storage/release_roundtrip_test.go |
| SR_54@1.1.1 | TC_69@1.1.1 | Test_DeleteRelease_Gel | storage/release_roundtrip_test.go |
| SR_56@1.1.1 | TC_74@1.1.1 | Test_FindBaseline_GelALibraryWithItsReleases | storage/releases_roundtrip_test.go |
| SR_56@1.1.1 | TC_75@1.1.1 | Test_FindBaseline_GelALibraryWithItsReleases | storage/releases_roundtrip_test.go |
| SR_58@1.1.1 | TC_77@1.1.1 | Test_WriteCodeBatch_TheCoverageAsNumbers | storage/rest/coverage_test.go |
| SR_19@1.1.2 |  | Test_Component_WrittenFoundAndItsUnitLinked | storage/rest/import_test.go |
| SR_19@1.1.2 |  | Test_ObjectCode_LinkedToItsSourceCode | storage/rest/import_test.go |
| SR_19@1.1.2 |  | Test_ClauseAndComponent_LinkedToTheirRequirement | storage/rest/import_test.go |
| SR_19@1.1.2 |  | Test_Delete_EachKindLeavesNothingOfIt | storage/rest/import_test.go |
| SR_19@1.1.2 |  | Test_DeleteRelease_ThroughAReporterRemovesNothing | storage/rest/import_test.go |
| SR_19@1.1.2 |  | Test_DeleteLibrary_ThroughAReporterRemovesNothing | storage/rest/import_test.go |
| SR_56@1.1.1 | TC_74@1.1.1 | Test_FindBaseline_ALibraryWithItsReleases | storage/rest/releases_test.go |
| SR_56@1.1.1 | TC_75@1.1.1 | Test_FindBaseline_AReleaseWithNone | storage/rest/releases_test.go |
| SR_42@1.1.1 | TC_44@1.1.1 | Test_RoundTrip | storage/roundtrip_test.go |
| SR_30@1.1.1 | TC_26@1.1.1 | Test_TheSafetyReachesEveryLevel | storage/safety_test.go |
| SR_30@1.1.1 | TC_27@1.1.1 | Test_TheSafetyReachesEveryLevel | storage/safety_test.go |
| SR_27@1.1.1 | TC_21@1.1.1 | Test_Filter_Requirements_Safety | storage/safety_test.go |
| SR_38@1.1.1 | TC_38@1.1.1 | Test_TheSameRequestGetsTheSameAnswer | storage/same_answer_ext_test.go |
| SR_46@1.1.1 |  | Test_Source_TreeOfAnUnknownScopeIsEmpty | storage/source_test.go |
| SR_20@3.1.1 | TC_60@2.1.1 | Test_ThroughSourceCode_ObjectCodeTakesTheRequirementsOfItsSourceCode | storage/sourcecode_test.go |
| SR_46@1.1.1 |  | Test_Source_AFailedReadIsAReadErrorNamingTheFile | storage/sqlstore/source_test.go |
| SR_19@1.1.1 |  | Test_ALinkWrittenTwiceIsKeptOnce | storage/sqlstore/sqlstore_test.go |
| SR_36@1.3.1 | TC_33@1.2.1 | Test_TheHeadIsAnsweredInItsOrder | storage/sqlstore/sqlstore_test.go |
| SR_9@1.2.1 | TC_70@1.1.1 | Test_SourceAndObjectCodeAreCountedApart | storage/states_code_test.go |
| SR_59@1.1.1 | TC_78@2.1.1 | Test_CoverageOf_CountsTheMeasuredFunctions | storage/states_code_test.go |
| SR_26@1.1.1 | TC_16@1.1.1 | Test_TheStatesCountWhatTheTraceAnswers | storage/states_trace_test.go |
| SR_26@1.1.1 | TC_17@1.1.1 | Test_TheStatesLeaveOutWhatTheNarrowingLeavesOut | storage/states_trace_test.go |
| SR_28@1.1.1 | TC_22@1.1.1 | Test_Filter_Requirements__VernetzungAndAnlaufMatch | storage/testFilter_test.go |
| SR_28@1.1.1 | TC_22@1.1.1 | Test_Filter_Requirements__VernetzungAndAnlauf_NoMatch | storage/testFilter_test.go |
| SR_29@1.1.1 | TC_25@1.1.1 | Test_Filter_Requirements_AStarIsEveryPlatformAndLaunch | storage/testFilter_test.go |
| SR_22@1.1.1 | TC_7@1.1.1 | Test_ARowEnteredAtSwe1NamesTheChainAboveIt | storage/trace_chain_test.go |
| SR_22@1.1.1 | TC_8@1.1.1 | Test_NoChainWritesNothingAbove | storage/trace_chain_test.go |
| SR_20@3.1.1 | TC_85@1.1.1 | Test_EachPieceOfObjectCodeIsARow | storage/trace_code_outputs_test.go |
| SR_65@1.1.1 | TC_89@1.1.1 | Test_ARowFromTheObjectCodeHandsItsBuildOutput | storage/trace_code_outputs_test.go |
| SR_20@3.1.1 | TC_60@2.1.1 | Test_ARowOfTheCodeTabIsAFunctionAndItsChain | storage/trace_code_test.go |
| SR_37@1.1.1 | TC_35@1.1.1 | Test_TheCodeTabFiltersOnTheFunction | storage/trace_code_test.go |
| SR_37@1.1.1 | TC_36@1.1.1 | Test_TheCodeTabFiltersOnTheFunction | storage/trace_code_test.go |
| SR_37@1.1.1 | TC_37@1.1.1 | Test_TheCodeTabFiltersOnTheFunction | storage/trace_code_test.go |
| SR_37@1.1.1 | TC_36@1.1.1 | Test_CodeInUnit_OwnFileOrTheDesignsModule | storage/trace_code_test.go |
| SR_20@3.1.1 | TC_71@1.2.1 | Test_ARowOfTheCodeTabCarriesBothLevelsOfCode | storage/trace_code_test.go |
| SR_20@3.1.1 | TC_72@1.2.1 | Test_ARowOfTheCodeTabCarriesBothLevelsOfCode | storage/trace_code_test.go |
| SR_57@1.2.1 | TC_76@1.2.1 | Test_TheRowOfAFunctionCarriesItsCoverage | storage/trace_coverage_test.go |
| SR_63@1.1.1 | TC_84@1.1.1 | Test_EachRowCarriesTheLProjectOfItsObject | storage/trace_lproject_test.go |
| SR_63@1.1.1 | TC_84@1.1.1 | Test_TheRowOfAFeatureCarriesNoLProject | storage/trace_lproject_test.go |
| SR_28@1.1.1 | TC_23@1.1.1 | Test_ATestcaseOfAnotherPlatformIsFilteredAway | storage/trace_test.go |
| SR_28@1.1.1 | TC_23@1.1.1 | Test_AResultIsOnItsTestcasesPlatform | storage/trace_test.go |
| SR_25@1.1.1 | TC_14@1.1.1 | Test_ARequirementWithTwoFeaturesIsFoundUnderBoth | storage/trace_test.go |
| SR_27@1.1.1 | TC_20@1.1.1 | Test_ARequirementWithTwoFeaturesIsFoundUnderBoth | storage/trace_test.go |
| SR_49@1.1.1 | TC_55@1.1.1 | Test_ARequirementWithTwoFeaturesIsFoundUnderBoth | storage/trace_test.go |
| SR_27@1.1.1 | TC_19@1.1.1 | Test_APrefixOfAFeatureFindsNothing | storage/trace_test.go |
| SR_28@1.1.1 | TC_23@1.1.1 | Test_ASweTestcaseOfAnotherStreamIsFilteredAtTheRoot | storage/trace_test.go |
| SR_24@1.1.1 | TC_11@1.1.1 | Test_SWE3MissesItsImplementationAndNeverALink | storage/trace_test.go |
| SR_55@1.1.1 | TC_73@1.1.1 | Test_TheRowOfAnObjectCarriesItsTitle | storage/trace_title_test.go |
| SR_55@1.1.1 | TC_73@1.1.1 | Test_TheRowOfAFeatureCarriesNoTitle | storage/trace_title_test.go |
| SR_55@1.1.1 | TC_90@1.1.1 | Test_TheRowOfAFunctionAndOfAHazardCarriesItsTitle | storage/trace_title_test.go |
| SR_20@3.1.1 | TC_3@1.2.1 | Test_ModeTestcases_OneRowPerTestcase | storage/tracemode_test.go |
| SR_20@3.1.1 | TC_3@1.2.1 | Test_ModeTestcases_TheOtherLevelsStay | storage/tracemode_test.go |
| SR_20@3.1.1 | TC_3@1.2.1 | Test_ModeTestcases_TheResultFollowsItsTestcase | storage/tracemode_test.go |
| SR_20@3.1.1 | TC_1@1.2.1 | Test_ModeRequirements_StaysOneRowPerRequirement | storage/tracemode_test.go |
| SR_25@1.1.1 | TC_13@1.1.1 | Test_ModeFeature_StaysOneRowPerFeature | storage/tracemode_test.go |
| SR_49@1.1.1 | TC_54@1.1.1 | Test_ModeFeature_StaysOneRowPerFeature | storage/tracemode_test.go |
| SR_20@3.1.1 | TC_63@1.2.1 | Test_TheTraceFromATestProcedureLevel | storage/tracestart_test.go |
| SR_20@3.1.1 | TC_64@1.2.1 | Test_TheTraceFromATestResultLevel | storage/tracestart_test.go |
| SR_20@3.1.1 | TC_2@1.2.1 | Test_TheTraceFromAHazard | storage/tracestart_test.go |
| SR_23@1.1.1 | TC_9@1.1.1 | Test_KeysOfSubject | storage/tracetable_keys_test.go |
| SR_23@1.1.1 | TC_10@1.1.1 | Test_WithoutTheKeysNoCellNamesAKey | storage/tracetable_keys_test.go |
| SR_24@1.1.1 | TC_12@1.1.1 | Test_WithTheKeysNoCellCountsPerState | storage/tracetable_keys_test.go |
| SR_20@3.1.1 | TC_1@1.2.1 | Test_PrintRequirement_WalksTheTree | storage/tracetree_test.go |
| SR_24@1.1.1 | TC_11@1.1.1 | Test_PrintRequirement_WalksTheTree | storage/tracetree_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_48@3.1.1 | TC_52@2.2.1 | Test_WithoutAProcessTheChainIsASPICEs | passed |
| SR_48@3.1.1 | TC_53@2.1.1 | Test_AProcessChainHasALevelForSourceAndObjectCode | passed |
| SR_40@1.1.1 | TC_40@1.1.1 | Test_CloneTree_NarrowingLeavesTheDataAlone | passed |
| SR_40@1.1.1 | TC_41@1.1.1 | Test_CloneTree_ARefusedReadLeavesTheDataAlone | passed |
| SR_41@1.1.1 | TC_42@1.1.1 | Test_TheCountsAreTheObjectsEachOnce | passed |
| SR_41@1.1.1 | TC_43@1.1.1 | Test_NoHazardsAreCountedAsZero | passed |
| SR_27@1.1.1 | TC_19@1.1.1 | Test_FilterWantedIsNotAPrefixTest | passed |
| SR_27@1.1.1 | TC_18@1.1.1 | Test_FilterWantedEntry_AChosenNameMeansThatName | passed |
| SR_27@1.1.1 | TC_20@1.1.1 | Test_FilterWantedEntry_AChosenNameMeansThatName | passed |
| SR_25@1.1.1 | TC_15@2.1.1 | Test_AFeatureWithNothingOnALevelHasNoCellThere | passed |
| SR_51@1.1.1 | TC_58@1.1.1 | Test_ARequirementRowCarriesItsVerificationMethod | passed |
| SR_51@1.1.1 | TC_59@1.1.1 | Test_ARequirementRowCarriesItsVerificationMethod | passed |
| SR_22@1.1.1 | TC_61@1.1.1 | Test_ARequirementsRowNamesWhatStandsAboveWhereAsked | passed |
| SR_22@1.1.1 | TC_62@1.1.1 | Test_AMeasuresRowNamesItsHazardWhereAsked | passed |
| SR_10@1.2.1 |  | Test_ProcessHazards_AMissingMeasureAndAMissingControlAreMissingLinks | passed |
| SR_19@1.1.2 |  | Test_InsertsGenerated_TheValuesFitTheirStatement | passed |
| SR_64@1.1.1 | TC_86@1.1.1 | Test_DeleteLibrary_Sqlite | passed |
| SR_64@1.1.1 | TC_87@1.1.1 | Test_DeleteLibrary_Sqlite | passed |
| SR_64@1.1.1 | TC_88@1.1.1 | Test_DeleteLibrary_Sqlite | passed |
| SR_50@1.1.1 | TC_56@1.1.1 | Test_AnObjectHandsItsValueAsReadUnderItsName | passed |
| SR_50@1.1.1 | TC_57@1.1.1 | Test_AnObjectHandsItsMappedValueBesideIt | passed |
| SR_44@1.1.1 | TC_48@1.1.1 | Test_MemoryGeneratedTwiceWithOneSizeHandsTheSameData | passed |
| SR_44@1.1.1 | TC_49@1.1.1 | Test_MemoryGeneratedWithTwoSizesCountsDiffer | passed |
| SR_45@1.1.1 | TC_50@1.1.1 | Test_EachModeAnswersInTheSameForm | passed |
| SR_45@1.1.1 | TC_51@1.1.1 | Test_EachModeAnswersTheSameRows | passed |
| SR_42@1.1.1 | TC_45@1.1.1 | Test_AnUnreachableServerFailsTheReadWithTheError | passed |
| SR_43@1.1.1 | TC_46@1.1.1 | Test_TheFileModeHandsTheDataSetOfTheFile | passed |
| SR_43@1.1.1 | TC_47@1.1.1 | Test_AFileThatCannotBeReadFailsWithTheError | passed |
| SR_28@1.1.1 | TC_24@1.1.1 | Test_ARequirementOfAnotherPlatformBelowIsNotAnswered | passed |
| SR_30@1.1.1 | TC_28@1.1.1 | Test_ARequirementIsAnsweredWithItsOwnSafetyClass | passed |
| SR_32@1.1.1 | TC_29@1.1.1 | Test_ARequirementWithParentsOfTwoPlatformsIsAnsweredWithBoth | passed |
| SR_32@1.1.1 | TC_30@1.1.1 | Test_ARequirementIsAnsweredWithTheLaunchOfItsParent | passed |
| SR_21@1.3.1 | TC_4@1.2.1 | Test_OnLevel_TheTraceStartsAtTheLevelOfTheKey | passed |
| SR_34@1.1.1 | TC_31@1.1.1 | Test_ALevelTheModelLacksIsLeftOutAndWalkedThrough | passed |
| SR_34@1.1.1 | TC_32@1.1.1 | Test_AModelWithEveryLevelLeavesNoneOut | passed |
| SR_39@1.1.1 | TC_65@1.1.1 | Test_TheRankingOfTheProjectOrdersItsLists | passed |
| SR_54@1.1.1 | TC_67@1.1.1 | Test_DeleteRelease_Sqlite | passed |
| SR_54@1.1.1 | TC_68@1.1.1 | Test_DeleteRelease_Sqlite | passed |
| SR_54@1.1.1 | TC_69@1.1.1 | Test_DeleteRelease_Sqlite | passed |
| SR_58@1.1.1 | TC_77@1.1.1 | Test_WriteCodeBatch_TheCoverageAsNumbers | passed |
| SR_19@1.1.2 |  | Test_Component_WrittenFoundAndItsUnitLinked | passed |
| SR_19@1.1.2 |  | Test_ObjectCode_LinkedToItsSourceCode | passed |
| SR_19@1.1.2 |  | Test_ClauseAndComponent_LinkedToTheirRequirement | passed |
| SR_19@1.1.2 |  | Test_Delete_EachKindLeavesNothingOfIt | passed |
| SR_19@1.1.2 |  | Test_DeleteRelease_ThroughAReporterRemovesNothing | passed |
| SR_19@1.1.2 |  | Test_DeleteLibrary_ThroughAReporterRemovesNothing | passed |
| SR_56@1.1.1 | TC_74@1.1.1 | Test_FindBaseline_ALibraryWithItsReleases | passed |
| SR_56@1.1.1 | TC_75@1.1.1 | Test_FindBaseline_AReleaseWithNone | passed |
| SR_30@1.1.1 | TC_26@1.1.1 | Test_TheSafetyReachesEveryLevel | passed |
| SR_30@1.1.1 | TC_27@1.1.1 | Test_TheSafetyReachesEveryLevel | passed |
| SR_27@1.1.1 | TC_21@1.1.1 | Test_Filter_Requirements_Safety | passed |
| SR_38@1.1.1 | TC_38@1.1.1 | Test_TheSameRequestGetsTheSameAnswer | passed |
| SR_46@1.1.1 |  | Test_Source_TreeOfAnUnknownScopeIsEmpty | passed |
| SR_20@3.1.1 | TC_60@2.1.1 | Test_ThroughSourceCode_ObjectCodeTakesTheRequirementsOfItsSourceCode | passed |
| SR_46@1.1.1 |  | Test_Source_AFailedReadIsAReadErrorNamingTheFile | passed |
| SR_19@1.1.1 |  | Test_ALinkWrittenTwiceIsKeptOnce | passed |
| SR_36@1.3.1 | TC_33@1.2.1 | Test_TheHeadIsAnsweredInItsOrder | passed |
| SR_9@1.2.1 | TC_70@1.1.1 | Test_SourceAndObjectCodeAreCountedApart | passed |
| SR_59@1.1.1 | TC_78@2.1.1 | Test_CoverageOf_CountsTheMeasuredFunctions | passed |
| SR_26@1.1.1 | TC_16@1.1.1 | Test_TheStatesCountWhatTheTraceAnswers | passed |
| SR_26@1.1.1 | TC_17@1.1.1 | Test_TheStatesLeaveOutWhatTheNarrowingLeavesOut | passed |
| SR_28@1.1.1 | TC_22@1.1.1 | Test_Filter_Requirements__VernetzungAndAnlaufMatch | passed |
| SR_28@1.1.1 | TC_22@1.1.1 | Test_Filter_Requirements__VernetzungAndAnlauf_NoMatch | passed |
| SR_29@1.1.1 | TC_25@1.1.1 | Test_Filter_Requirements_AStarIsEveryPlatformAndLaunch | passed |
| SR_22@1.1.1 | TC_7@1.1.1 | Test_ARowEnteredAtSwe1NamesTheChainAboveIt | passed |
| SR_22@1.1.1 | TC_8@1.1.1 | Test_NoChainWritesNothingAbove | passed |
| SR_20@3.1.1 | TC_85@1.1.1 | Test_EachPieceOfObjectCodeIsARow | passed |
| SR_65@1.1.1 | TC_89@1.1.1 | Test_ARowFromTheObjectCodeHandsItsBuildOutput | passed |
| SR_20@3.1.1 | TC_60@2.1.1 | Test_ARowOfTheCodeTabIsAFunctionAndItsChain | passed |
| SR_37@1.1.1 | TC_35@1.1.1 | Test_TheCodeTabFiltersOnTheFunction | passed |
| SR_37@1.1.1 | TC_36@1.1.1 | Test_TheCodeTabFiltersOnTheFunction | passed |
| SR_37@1.1.1 | TC_37@1.1.1 | Test_TheCodeTabFiltersOnTheFunction | passed |
| SR_37@1.1.1 | TC_36@1.1.1 | Test_CodeInUnit_OwnFileOrTheDesignsModule | passed |
| SR_20@3.1.1 | TC_71@1.2.1 | Test_ARowOfTheCodeTabCarriesBothLevelsOfCode | passed |
| SR_20@3.1.1 | TC_72@1.2.1 | Test_ARowOfTheCodeTabCarriesBothLevelsOfCode | passed |
| SR_57@1.2.1 | TC_76@1.2.1 | Test_TheRowOfAFunctionCarriesItsCoverage | passed |
| SR_63@1.1.1 | TC_84@1.1.1 | Test_EachRowCarriesTheLProjectOfItsObject | passed |
| SR_63@1.1.1 | TC_84@1.1.1 | Test_TheRowOfAFeatureCarriesNoLProject | passed |
| SR_28@1.1.1 | TC_23@1.1.1 | Test_ATestcaseOfAnotherPlatformIsFilteredAway | passed |
| SR_28@1.1.1 | TC_23@1.1.1 | Test_AResultIsOnItsTestcasesPlatform | passed |
| SR_25@1.1.1 | TC_14@1.1.1 | Test_ARequirementWithTwoFeaturesIsFoundUnderBoth | passed |
| SR_27@1.1.1 | TC_20@1.1.1 | Test_ARequirementWithTwoFeaturesIsFoundUnderBoth | passed |
| SR_49@1.1.1 | TC_55@1.1.1 | Test_ARequirementWithTwoFeaturesIsFoundUnderBoth | passed |
| SR_27@1.1.1 | TC_19@1.1.1 | Test_APrefixOfAFeatureFindsNothing | passed |
| SR_28@1.1.1 | TC_23@1.1.1 | Test_ASweTestcaseOfAnotherStreamIsFilteredAtTheRoot | passed |
| SR_24@1.1.1 | TC_11@1.1.1 | Test_SWE3MissesItsImplementationAndNeverALink | passed |
| SR_55@1.1.1 | TC_73@1.1.1 | Test_TheRowOfAnObjectCarriesItsTitle | passed |
| SR_55@1.1.1 | TC_73@1.1.1 | Test_TheRowOfAFeatureCarriesNoTitle | passed |
| SR_55@1.1.1 | TC_90@1.1.1 | Test_TheRowOfAFunctionAndOfAHazardCarriesItsTitle | passed |
| SR_20@3.1.1 | TC_3@1.2.1 | Test_ModeTestcases_OneRowPerTestcase | passed |
| SR_20@3.1.1 | TC_3@1.2.1 | Test_ModeTestcases_TheOtherLevelsStay | passed |
| SR_20@3.1.1 | TC_3@1.2.1 | Test_ModeTestcases_TheResultFollowsItsTestcase | passed |
| SR_20@3.1.1 | TC_1@1.2.1 | Test_ModeRequirements_StaysOneRowPerRequirement | passed |
| SR_25@1.1.1 | TC_13@1.1.1 | Test_ModeFeature_StaysOneRowPerFeature | passed |
| SR_49@1.1.1 | TC_54@1.1.1 | Test_ModeFeature_StaysOneRowPerFeature | passed |
| SR_20@3.1.1 | TC_63@1.2.1 | Test_TheTraceFromATestProcedureLevel | passed |
| SR_20@3.1.1 | TC_64@1.2.1 | Test_TheTraceFromATestResultLevel | passed |
| SR_20@3.1.1 | TC_2@1.2.1 | Test_TheTraceFromAHazard | passed |
| SR_23@1.1.1 | TC_9@1.1.1 | Test_KeysOfSubject | passed |
| SR_23@1.1.1 | TC_10@1.1.1 | Test_WithoutTheKeysNoCellNamesAKey | passed |
| SR_24@1.1.1 | TC_12@1.1.1 | Test_WithTheKeysNoCellCountsPerState | passed |
| SR_20@3.1.1 | TC_1@1.2.1 | Test_PrintRequirement_WalksTheTree | passed |
| SR_24@1.1.1 | TC_11@1.1.1 | Test_PrintRequirement_WalksTheTree | passed |

## Deviations

`<empty>`

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_21@1.1.1 | TC_5@1.1.1 | obsolete | - | - |
| SR_21@1.1.1 | TC_6@1.1.1 | obsolete | - | - |
| SR_38@1.1.1 | TC_39@1.1.1 | obsolete | - | - |
| SR_53@1.1.1 | TC_66@1.1.1 | approved | - | - |
| SR_20@3.1.1 | TC_60@2.1.1 | approved | Test_BuiltFrom_Gel | no test result |
| SR_61@1.1.1 | TC_81@1.1.1 | approved | Test_WritesEachSizeIntoAnEmptyGelBranch | no test result |
| SR_61@1.1.1 | TC_82@1.1.1 | approved | Test_RefusesAGelBranchThatHoldsData | no test result |
| SR_62@1.1.1 | TC_83@1.1.1 | approved | Test_HandsEachSizeToARunningReporter | no test result |
| SR_60@1.1.1 | TC_79@1.1.1 | approved | Test_WritesEachSizeIntoAnEmptySqliteFile | no test result |
| SR_60@1.1.1 | TC_80@1.1.1 | approved | Test_RefusesASqliteFileThatHoldsData | no test result |
| SR_58@1.1.1 | TC_77@1.1.1 | approved | Test_CoverageAsNumbers_Gel | no test result |
| SR_36@1.3.1 | TC_33@1.2.1 | approved | Test_BranchAnswersTheHeadPerProject | no test result |
| SR_36@1.3.1 | TC_34@1.2.1 | approved | Test_BranchAnswersTheHeadPerProject | no test result |
| SR_64@1.1.1 | TC_86@1.1.1 | approved | Test_DeleteLibrary_Gel | no test result |
| SR_64@1.1.1 | TC_87@1.1.1 | approved | Test_DeleteLibrary_Gel | no test result |
| SR_64@1.1.1 | TC_88@1.1.1 | approved | Test_DeleteLibrary_Gel | no test result |
| SR_54@1.1.1 | TC_67@1.1.1 | approved | Test_DeleteRelease_Gel | no test result |
| SR_54@1.1.1 | TC_68@1.1.1 | approved | Test_DeleteRelease_Gel | no test result |
| SR_54@1.1.1 | TC_69@1.1.1 | approved | Test_DeleteRelease_Gel | no test result |
| SR_56@1.1.1 | TC_74@1.1.1 | approved | Test_FindBaseline_GelALibraryWithItsReleases | no test result |
| SR_56@1.1.1 | TC_75@1.1.1 | approved | Test_FindBaseline_GelALibraryWithItsReleases | no test result |
| SR_42@1.1.1 | TC_44@1.1.1 | approved | Test_RoundTrip | no test result |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #252 | testreport 43c5439 |
| 2.1.1 | 2026-12-16 | P051.1 | #286 | testreport 5495d6f |
| 3.1.1 | 2026-12-19 | P0511.0 | #336 | testreport 0a6ca7c |
| 4.1.1 | 2026-12-21 | P052.0 | #380 | testreport f7d0f1c |
| 5.1.1 | 2026-12-24 | P0521.0 | #445 | testreport c0f21d6 |
| 6.1.1 | 2026-12-28 | P053.0 | #546 | testreport c0f21d6 |
