# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P051.0
- Commit: 60f4df1
- Date: 2026-12-15
- Operating system: linux/amd64
- Runner: GitHub Actions 1000015216
- Go go1.25.0

## Original data

| File | Made by | Stored At |
|---|---|---|
| root-integration.xml | `gotestsum --junitfile root-integration.xml -- -race -timeout 90m -tags integration -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-integration.out ./...` | - |
| root-unit.xml | `gotestsum --junitfile root-unit.xml -- -race -timeout 90m -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-unit.out ./...` | - |

## Test specification

| Requirement | Test case | Text | Status |
|---|---|---|---|
| SR_1@1.2.1 | TC_1@1.2.1 | the tools the server offers an assistant: one per view of the viewer - projects, systems, baselines, maturity, requirements, code, tests, compliance, components and artifacts - each named after its view | approved |
| SR_1@1.2.1 | TC_2@1.2.1 | a view with a table and a chart, such as requirements: one tool, which answers the table where the assistant names neither | approved |
| SR_1@1.2.1 | TC_3@2.1.1 | negative case: a call that names a view the tool does not have, neither table nor chart: refused with the reason | approved |
| SR_2@1.3.1 | TC_4@1.2.1 | a call in a scope: its rows are the rows the reporter answers on the route of the view, each figure unchanged | approved |
| SR_2@1.3.1 | TC_5@1.2.1 | a table with a summary row: the summary is the one the reporter answers, not one counted again from the rows handed | approved |
| SR_2@1.3.1 | TC_6@1.2.1 | a call the server narrows itself, such as one requirement or the artifacts of one baseline: the rows are rows the reporter answered, none changed, and the answer says that the server narrowed them | approved |
| SR_2@1.3.1 | TC_7@1.2.1 | a scope in which the reporter answers no row: the answer has no row and says so | approved |
| SR_3@1.2.1 | TC_8@1.2.1 | the reporter answers 250 rows and the limit is 100: the answer says that 150 of 250 rows were left out | approved |
| SR_3@1.2.1 | TC_9@1.2.1 | the reporter answers as many rows as the limit: the answer leaves none out and says nothing of a limit | approved |
| SR_3@1.2.1 | TC_10@1.2.1 | the reporter answers one row more than the limit: the answer says that one row was left out | approved |
| SR_15@1.2.1 | TC_11@1.2.1 | the assistant names no limit and the reporter answers 101 rows: the answer has 100 | approved |
| SR_15@1.2.1 | TC_12@1.2.1 | the assistant names no limit and the reporter answers 100 rows: the answer has all 100 | approved |
| SR_15@1.2.1 | TC_13@1.2.1 | the assistant names the limit 1: the answer has one row | approved |
| SR_15@1.2.1 | TC_14@2.1.1 | negative case: the assistant names the limit 0: the answer has 100 rows, as if none was named | approved |
| SR_4@1.2.1 | TC_15@1.1.1 | the answer of each tool: it names the view of the viewer that shows the same, and table or chart where the view has both | approved |
| SR_4@1.2.1 | TC_16@1.1.1 | the answer of version, which no view shows: it says that no view shows it | approved |
| SR_5@1.2.1 | TC_17@1.1.1 | a call that names project, subsystem, release and library: the answer names each as the filter of the view that shows the same | approved |
| SR_5@1.2.1 | TC_18@1.1.1 | a call that leaves the baseline, the subsystem, the level, the platform, the launch or the stream open: the answer names the value chosen for each, and that it was chosen | approved |
| SR_5@1.2.1 | TC_19@1.1.1 | a call that names a function, a feature, a priority or a safety class: the answer names it among its filters | approved |
| SR_6@1.3.1 | TC_20@1.2.1 | a call that names the project only: the request carries the organization, the project, no subsystem - the reporter's choice - and the newest release with the newest library it delivered | approved |
| SR_6@1.3.1 | TC_21@1.2.1 | a call that names project, subsystem, release and library: the request carries each as named | approved |
| SR_6@1.3.1 | TC_22@1.2.1 | a call of components, whose view counts over every library: the request carries the chosen subsystem, not every subsystem | approved |
| SR_6@1.3.1 | TC_23@2.1.1 | negative case: a call that names no project: refused, asking for the project | approved |
| SR_6@1.3.1 | TC_24@2.1.1 | negative case: a call that names a project, a subsystem, a release or a library the reporter does not know: refused, naming the ones there are | approved |
| SR_16@2.1.1 | TC_25@1.2.1 | any call of any tool: the request carries the organization the server was started with | draft |
| SR_16@2.1.1 | TC_26@1.2.1 | the parameters of every tool: none of them is the organization | draft |
| SR_7@1.3.1 | TC_27@1.2.1 | a call that names a process reference model, such as airborne: every request of the call carries it | approved |
| SR_7@1.3.1 | TC_28@1.2.1 | a call that names no process reference model: no request carries one, and the answer names the one the reporter answered in | approved |
| SR_8@1.3.1 | TC_29@1.2.1 | a call of a view whose route narrows by function, feature, priority and safety, naming each: every request on that route carries each as named | approved |
| SR_8@1.3.1 | TC_30@1.2.1 | a call of such a view naming none of them: no request carries any of them | approved |
| SR_8@1.3.1 | TC_31@1.2.1 | a call that names a narrowing: the request for the scope, which the reporter does not narrow by it, does not carry it | approved |
| SR_8@1.3.1 | TC_32@1.2.1 | a narrowing the assistant asks for as every value: the request carries it as `*` or not at all, never as an empty value | approved |
| SR_9@1.3.1 | TC_33@1.2.1 | a call that names a level by its name in the head, such as SYS.1: the request carries the key of that column | approved |
| SR_9@1.3.1 | TC_34@1.2.1 | a call that names a test level by its own name, such as SWE.6: the request carries the key of the test column that verifies its level | approved |
| SR_9@1.3.1 | TC_35@1.2.1 | a call that names no level: the request carries the key of the first requirement level of the head, and the answer says so | approved |
| SR_9@1.3.1 | TC_36@2.1.1 | negative case: a call that names a level the head does not hold: refused, naming the levels of the head | approved |
| SR_10@1.3.1 | TC_37@1.2.1 | a call of code that names a component and a unit: the request carries both | approved |
| SR_10@1.3.1 | TC_38@1.2.1 | a call of code that names neither: the request carries neither | approved |
| SR_11@1.3.1 | TC_39@1.2.1 | a call of a table that asks for the levels above: the request asks the reporter for them | approved |
| SR_11@1.3.1 | TC_40@1.2.1 | a call of a table that does not ask for the levels above: the request does not ask for them | approved |
| SR_11@1.3.1 | TC_41@2.1.1 | negative case: a call of a chart that asks for the levels above: refused, saying that only the table has them | approved |
| SR_12@1.3.1 | TC_42@1.2.1 | a call of a table that asks for the keys: the request asks the reporter for the keys in the cells | approved |
| SR_12@1.3.1 | TC_43@1.2.1 | a call of a table that does not ask for the keys: the request asks for their count | approved |
| SR_12@1.3.1 | TC_44@2.1.1 | negative case: a call of a chart that asks for the keys: refused, saying that only the table has them | approved |
| SR_13@1.3.1 | TC_45@2.1.1 | negative case: the reporter refuses a request with a status and a reason: the assistant is handed the status and the reason, not an empty answer | approved |
| SR_13@1.3.1 | TC_46@2.1.1 | negative case: the reporter answers that its data are not loaded yet: the assistant is told that the data are not there yet | approved |
| SR_13@1.3.1 | TC_47@2.1.1 | negative case: the reporter answers that it cannot read its data source: the assistant is told so, with the reason of the reporter | approved |
| SR_13@1.3.1 | TC_48@2.1.1 | negative case: the reporter cannot be reached: the assistant is told so, with the address asked | approved |
| SR_14@2.1.1 | TC_49@2.1.1 | a start with `-host` and `-organization`: the server starts and offers its tools | approved |
| SR_14@2.1.1 | TC_50@3.1.1 | negative case: a start with an option the server does not take, e.g. `-port`: the server does not start and says why | approved |
| SR_16@2.1.1 | TC_51@2.2.1 | negative case: a start without the organization: the server does not start and names the missing setting | draft |
| SR_14@1.2.1 | TC_52@1.1.1 | a start that serves HTTP instead of the standard streams, as the operator manual names it: a call is answered as over the standard streams | obsolete |
| SR_16@2.1.1 | TC_53@1.2.1 | negative case: a call that passes an organization among its arguments: the request carries the organization the server was started with, not the one passed | draft |
| SR_17@1.1.1 | TC_54@1.1.1 | a call of the tool version: the answer names the revision the reporter was built from and the data it answers from | approved |
| SR_18@1.1.1 | TC_55@1.1.1 | a start with `-http` and an address: a call over HTTP is answered as over the standard streams, with the same instructions | approved |
| SR_19@1.1.1 | TC_56@1.1.1 | a start with `-viewer` and a url: the instructions to the assistant name that url as where the viewer runs | approved |
| SR_19@1.1.1 | TC_57@1.1.1 | negative case: a start without `-viewer`: the instructions to the assistant say that the server was not told where the viewer runs | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_19@1.1.1 | TC_56@1.1.1 | Test_instructions_sayWhereTheViewerIs | mcp/cmd/mcp-trace/server_test.go |
| SR_19@1.1.1 | TC_57@1.1.1 | Test_instructions_sayWhereTheViewerIs | mcp/cmd/mcp-trace/server_test.go |
| SR_2@1.3.1 | TC_4@1.2.1 | Test_projects_needsNoProject | mcp/cmd/mcp-trace/server_test.go |
| SR_7@1.3.1 | TC_27@1.2.1 | Test_systems | mcp/cmd/mcp-trace/server_test.go |
| SR_17@1.1.1 | TC_54@1.1.1 | Test_version | mcp/cmd/mcp-trace/server_test.go |
| SR_6@1.3.1 | TC_24@2.1.1 | Test_baselines_refusesAnUnknownProject | mcp/cmd/mcp-trace/server_test.go |
| SR_2@1.3.1 | TC_6@1.2.1 | Test_artifacts_answersTheLatestBaselineByDefault | mcp/cmd/mcp-trace/server_test.go |
| SR_5@1.2.1 | TC_18@1.1.1 | Test_artifacts_answersTheLatestBaselineByDefault | mcp/cmd/mcp-trace/server_test.go |
| SR_7@1.3.1 | TC_27@1.2.1 | Test_artifacts_sendTheProcess | mcp/cmd/mcp-trace/server_test.go |
| SR_5@1.2.1 | TC_18@1.1.1 | Test_artifacts_namesTheSubsystemTheReporterChose | mcp/cmd/mcp-trace/server_test.go |
| SR_3@1.2.1 | TC_10@1.2.1 | Test_artifacts_namedBaselineAndLimit | mcp/cmd/mcp-trace/server_test.go |
| SR_15@1.2.1 | TC_13@1.2.1 | Test_artifacts_namedBaselineAndLimit | mcp/cmd/mcp-trace/server_test.go |
| SR_2@1.3.1 | TC_7@1.2.1 | Test_artifacts_saysWhenNoArtifactCarriesTheBaseline | mcp/cmd/mcp-trace/server_test.go |
| SR_13@1.3.1 | TC_45@2.1.1 | Test_reporterError_isHandedOn | mcp/cmd/mcp-trace/server_test.go |
| SR_13@1.3.1 | TC_47@2.1.1 | Test_reporterError_isHandedOn | mcp/cmd/mcp-trace/server_test.go |
| SR_14@2.1.1 | TC_49@2.1.1 | Test_parseOptions | mcp/cmd/mcp-trace/server_test.go |
| SR_14@2.1.1 | TC_50@3.1.1 | Test_parseOptions | mcp/cmd/mcp-trace/server_test.go |
| SR_18@1.1.1 | TC_55@1.1.1 | Test_http_answersLikeStdio | mcp/cmd/mcp-trace/server_test.go |
| SR_2@1.3.1 | TC_5@1.2.1 | Test_maturity_choosesAsTheViewerDoes | mcp/cmd/mcp-trace/server_test.go |
| SR_5@1.2.1 | TC_18@1.1.1 | Test_maturity_choosesAsTheViewerDoes | mcp/cmd/mcp-trace/server_test.go |
| SR_6@1.3.1 | TC_20@1.2.1 | Test_maturity_choosesAsTheViewerDoes | mcp/cmd/mcp-trace/server_test.go |
| SR_8@1.3.1 | TC_30@1.2.1 | Test_maturity_choosesAsTheViewerDoes | mcp/cmd/mcp-trace/server_test.go |
| SR_8@1.3.1 | TC_32@1.2.1 | Test_maturity_choosesAsTheViewerDoes | mcp/cmd/mcp-trace/server_test.go |
| SR_9@1.3.1 | TC_35@1.2.1 | Test_maturity_choosesAsTheViewerDoes | mcp/cmd/mcp-trace/server_test.go |
| SR_9@1.3.1 | TC_33@1.2.1 | Test_maturity_namedLevelPlatformAndFilters | mcp/cmd/mcp-trace/server_test.go |
| SR_6@1.3.1 | TC_24@2.1.1 | Test_maturity_refusesWhatTheProjectDoesNotHave | mcp/cmd/mcp-trace/server_test.go |
| SR_9@1.3.1 | TC_36@2.1.1 | Test_maturity_refusesWhatTheProjectDoesNotHave | mcp/cmd/mcp-trace/server_test.go |
| SR_1@1.2.1 | TC_2@1.2.1 | Test_requirements_tableIsOneBaseline | mcp/cmd/mcp-trace/server_test.go |
| SR_2@1.3.1 | TC_5@1.2.1 | Test_requirements_tableIsOneBaseline | mcp/cmd/mcp-trace/server_test.go |
| SR_9@1.3.1 | TC_33@1.2.1 | Test_requirements_tableIsOneBaseline | mcp/cmd/mcp-trace/server_test.go |
| SR_2@1.3.1 | TC_7@1.2.1 | Test_requirements_oneRequirement | mcp/cmd/mcp-trace/server_test.go |
| SR_1@1.2.1 | TC_3@2.1.1 | Test_requirements_chartIsOverTheReleases | mcp/cmd/mcp-trace/server_test.go |
| SR_9@1.3.1 | TC_34@1.2.1 | Test_tests_askTheTestColumnOfTheLevel | mcp/cmd/mcp-trace/server_test.go |
| SR_10@1.3.1 | TC_37@1.2.1 | Test_code_asksTheColumnOfTheKind | mcp/cmd/mcp-trace/server_test.go |
| SR_6@1.3.1 | TC_22@1.2.1 | Test_components_ofTheChosenSubsystemOfARelease | mcp/cmd/mcp-trace/server_test.go |
| SR_11@1.3.1 | TC_39@1.2.1 | Test_requirementsAndTests_aboveOnlyWhereNamed | mcp/cmd/mcp-trace/server_test.go |
| SR_11@1.3.1 | TC_40@1.2.1 | Test_requirementsAndTests_aboveOnlyWhereNamed | mcp/cmd/mcp-trace/server_test.go |
| SR_11@1.3.1 | TC_41@2.1.1 | Test_requirementsAndTests_aboveOnlyWhereNamed | mcp/cmd/mcp-trace/server_test.go |
| SR_12@1.3.1 | TC_42@1.2.1 | Test_requirementsTestsAndCode_keysOnlyWhereNamed | mcp/cmd/mcp-trace/server_test.go |
| SR_12@1.3.1 | TC_43@1.2.1 | Test_requirementsTestsAndCode_keysOnlyWhereNamed | mcp/cmd/mcp-trace/server_test.go |
| SR_12@1.3.1 | TC_44@2.1.1 | Test_requirementsTestsAndCode_keysOnlyWhereNamed | mcp/cmd/mcp-trace/server_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|

## Deviations

`<empty>`

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_1@1.2.1 | TC_1@1.2.1 | approved | - | - |
| SR_3@1.2.1 | TC_8@1.2.1 | approved | - | - |
| SR_3@1.2.1 | TC_9@1.2.1 | approved | - | - |
| SR_15@1.2.1 | TC_11@1.2.1 | approved | - | - |
| SR_15@1.2.1 | TC_12@1.2.1 | approved | - | - |
| SR_15@1.2.1 | TC_14@2.1.1 | approved | - | - |
| SR_4@1.2.1 | TC_15@1.1.1 | approved | - | - |
| SR_4@1.2.1 | TC_16@1.1.1 | approved | - | - |
| SR_5@1.2.1 | TC_17@1.1.1 | approved | - | - |
| SR_5@1.2.1 | TC_19@1.1.1 | approved | - | - |
| SR_6@1.3.1 | TC_21@1.2.1 | approved | - | - |
| SR_6@1.3.1 | TC_23@2.1.1 | approved | - | - |
| SR_16@2.1.1 | TC_25@1.2.1 | draft | - | - |
| SR_16@2.1.1 | TC_26@1.2.1 | draft | - | - |
| SR_7@1.3.1 | TC_28@1.2.1 | approved | - | - |
| SR_8@1.3.1 | TC_29@1.2.1 | approved | - | - |
| SR_8@1.3.1 | TC_31@1.2.1 | approved | - | - |
| SR_10@1.3.1 | TC_38@1.2.1 | approved | - | - |
| SR_13@1.3.1 | TC_46@2.1.1 | approved | - | - |
| SR_13@1.3.1 | TC_48@2.1.1 | approved | - | - |
| SR_16@2.1.1 | TC_51@2.2.1 | draft | - | - |
| SR_14@1.2.1 | TC_52@1.1.1 | obsolete | - | - |
| SR_16@2.1.1 | TC_53@1.2.1 | draft | - | - |
| SR_19@1.1.1 | TC_56@1.1.1 | approved | Test_instructions_sayWhereTheViewerIs | no test result |
| SR_19@1.1.1 | TC_57@1.1.1 | approved | Test_instructions_sayWhereTheViewerIs | no test result |
| SR_2@1.3.1 | TC_4@1.2.1 | approved | Test_projects_needsNoProject | no test result |
| SR_7@1.3.1 | TC_27@1.2.1 | approved | Test_systems | no test result |
| SR_17@1.1.1 | TC_54@1.1.1 | approved | Test_version | no test result |
| SR_6@1.3.1 | TC_24@2.1.1 | approved | Test_baselines_refusesAnUnknownProject | no test result |
| SR_2@1.3.1 | TC_6@1.2.1 | approved | Test_artifacts_answersTheLatestBaselineByDefault | no test result |
| SR_5@1.2.1 | TC_18@1.1.1 | approved | Test_artifacts_answersTheLatestBaselineByDefault | no test result |
| SR_7@1.3.1 | TC_27@1.2.1 | approved | Test_artifacts_sendTheProcess | no test result |
| SR_5@1.2.1 | TC_18@1.1.1 | approved | Test_artifacts_namesTheSubsystemTheReporterChose | no test result |
| SR_3@1.2.1 | TC_10@1.2.1 | approved | Test_artifacts_namedBaselineAndLimit | no test result |
| SR_15@1.2.1 | TC_13@1.2.1 | approved | Test_artifacts_namedBaselineAndLimit | no test result |
| SR_2@1.3.1 | TC_7@1.2.1 | approved | Test_artifacts_saysWhenNoArtifactCarriesTheBaseline | no test result |
| SR_13@1.3.1 | TC_45@2.1.1 | approved | Test_reporterError_isHandedOn | no test result |
| SR_13@1.3.1 | TC_47@2.1.1 | approved | Test_reporterError_isHandedOn | no test result |
| SR_14@2.1.1 | TC_49@2.1.1 | approved | Test_parseOptions | no test result |
| SR_14@2.1.1 | TC_50@3.1.1 | approved | Test_parseOptions | no test result |
| SR_18@1.1.1 | TC_55@1.1.1 | approved | Test_http_answersLikeStdio | no test result |
| SR_2@1.3.1 | TC_5@1.2.1 | approved | Test_maturity_choosesAsTheViewerDoes | no test result |
| SR_5@1.2.1 | TC_18@1.1.1 | approved | Test_maturity_choosesAsTheViewerDoes | no test result |
| SR_6@1.3.1 | TC_20@1.2.1 | approved | Test_maturity_choosesAsTheViewerDoes | no test result |
| SR_8@1.3.1 | TC_30@1.2.1 | approved | Test_maturity_choosesAsTheViewerDoes | no test result |
| SR_8@1.3.1 | TC_32@1.2.1 | approved | Test_maturity_choosesAsTheViewerDoes | no test result |
| SR_9@1.3.1 | TC_35@1.2.1 | approved | Test_maturity_choosesAsTheViewerDoes | no test result |
| SR_9@1.3.1 | TC_33@1.2.1 | approved | Test_maturity_namedLevelPlatformAndFilters | no test result |
| SR_6@1.3.1 | TC_24@2.1.1 | approved | Test_maturity_refusesWhatTheProjectDoesNotHave | no test result |
| SR_9@1.3.1 | TC_36@2.1.1 | approved | Test_maturity_refusesWhatTheProjectDoesNotHave | no test result |
| SR_1@1.2.1 | TC_2@1.2.1 | approved | Test_requirements_tableIsOneBaseline | no test result |
| SR_2@1.3.1 | TC_5@1.2.1 | approved | Test_requirements_tableIsOneBaseline | no test result |
| SR_9@1.3.1 | TC_33@1.2.1 | approved | Test_requirements_tableIsOneBaseline | no test result |
| SR_2@1.3.1 | TC_7@1.2.1 | approved | Test_requirements_oneRequirement | no test result |
| SR_1@1.2.1 | TC_3@2.1.1 | approved | Test_requirements_chartIsOverTheReleases | no test result |
| SR_9@1.3.1 | TC_34@1.2.1 | approved | Test_tests_askTheTestColumnOfTheLevel | no test result |
| SR_10@1.3.1 | TC_37@1.2.1 | approved | Test_code_asksTheColumnOfTheKind | no test result |
| SR_6@1.3.1 | TC_22@1.2.1 | approved | Test_components_ofTheChosenSubsystemOfARelease | no test result |
| SR_11@1.3.1 | TC_39@1.2.1 | approved | Test_requirementsAndTests_aboveOnlyWhereNamed | no test result |
| SR_11@1.3.1 | TC_40@1.2.1 | approved | Test_requirementsAndTests_aboveOnlyWhereNamed | no test result |
| SR_11@1.3.1 | TC_41@2.1.1 | approved | Test_requirementsAndTests_aboveOnlyWhereNamed | no test result |
| SR_12@1.3.1 | TC_42@1.2.1 | approved | Test_requirementsTestsAndCode_keysOnlyWhereNamed | no test result |
| SR_12@1.3.1 | TC_43@1.2.1 | approved | Test_requirementsTestsAndCode_keysOnlyWhereNamed | no test result |
| SR_12@1.3.1 | TC_44@2.1.1 | approved | Test_requirementsTestsAndCode_keysOnlyWhereNamed | no test result |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #252 | testreport 43c5439 |
