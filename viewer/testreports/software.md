# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.0
- Commit: 8ecc302
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021274
- Node v24.24.0
- Vitest 5.0.3

## Original data

| File | Made by | Stored At |
|---|---|---|
| root-integration.xml | `gotestsum --junitfile root-integration.xml -- -race -timeout 90m -tags integration -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-integration.out ./...` | - |
| root-unit.xml | `gotestsum --junitfile root-unit.xml -- -race -timeout 90m -tags unit -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-unit.out ./...` | - |
| viewer-vitest.xml | `cd viewer && npm test -- --reporter=default --reporter=junit --outputFile.junit=viewer-vitest.xml --coverage --coverage.reporter=json --coverage.reportsDirectory=/home/runner/work/_temp/coverage/viewer` | - |

## Test specification

| Requirement | Test case | Text | Status |
|---|---|---|---|
| SR_1@1.2.1 | TC_1@1.1.1 | a trace the reporter answers: the table has one column per level of the head, in the order of the head, each headed with the name the reporter gives it | draft |
| SR_1@1.2.1 | TC_2@1.1.1 | a head whose names a customer configured, such as "Kundenanforderung" for a level: the column is headed with that name | draft |
| SR_1@1.2.1 | TC_3@1.1.1 | a head the viewer has never seen, with a level it has no name for: the column is shown, headed with the name the reporter gives it | draft |
| SR_2@1.2.1 | TC_4@2.1.1 | the levels offered to start the trace at: each requirement level and each hazard level of the head, by its name, and a test level as the requirement level it verifies with the kind TC, TP or TR | approved |
| SR_2@1.2.1 | TC_5@1.1.1 | a level chosen to start at: the rows are the objects of that level | approved |
| SR_2@1.2.1 | TC_6@1.1.1 | no level chosen: the trace starts at the first requirement level of the head, and the viewer shows which | approved |
| SR_3@1.2.1 | TC_7@1.1.1 | a level chosen by its name, such as SYS.1: the request carries the key of its column, such as r2 | approved |
| SR_3@1.2.1 | TC_8@1.1.1 | a test level chosen: the request carries the key of the test column, not of the level it verifies | approved |
| SR_4@1.2.1 | TC_9@1.1.1 | the levels above switched on: the request asks for them, and each row shows the objects above it up to the roots | approved |
| SR_4@1.2.1 | TC_10@1.1.1 | the levels above switched off: the request does not ask for them, and no row shows an object above it | approved |
| SR_4@1.2.1 | TC_11@1.1.1 | a view that has no levels above, such as a chart: the choice is not offered there | obsolete |
| SR_5@1.2.1 | TC_12@1.1.1 | the keys switched on: the request asks for the keys, and each cell shows the keys of its objects, each with its state | approved |
| SR_5@1.2.1 | TC_13@1.1.1 | the keys switched off: the request asks for the count, and each cell shows the count per state | approved |
| SR_6@2.1.1 | TC_14@1.2.1 | a cell with a missing link: shown in the colour of a missing link, not in the colour of passed or approved | approved |
| SR_6@2.1.1 | TC_15@1.2.1 | a cell with a missing test case, a missing implementation or a missing test result: each shown in the colour of a missing object | approved |
| SR_6@2.1.1 | TC_16@1.2.1 | a cell that holds passed objects and a missing one, such as passed=3, missingTestresult=1: shown in the colour of a missing object, not of passed | approved |
| SR_7@1.2.1 | TC_17@1.1.1 | a release with requirements of which some have a passed test result and some not: the view shows the ones without, none of the others | approved |
| SR_7@1.2.1 | TC_18@1.1.1 | a requirement verified by a passed test result in another release only: shown in this release | approved |
| SR_8@1.2.1 | TC_19@1.1.1 | a release with two features: one row per feature, with the counted states of each level below it | approved |
| SR_8@1.2.1 | TC_20@1.1.1 | another release chosen: the rows count the states of that release | approved |
| SR_9@1.2.1 | TC_21@2.1.1 | the view maturity with data of three features: shown in three groups, one per feature | approved |
| SR_10@2.1.1 | TC_22@2.1.1 | a level with requirements in three releases: the chart has one point per release, with its counted states stacked | approved |
| SR_10@2.1.1 | TC_23@1.2.1 | a level whose requirements carry no state: the chart says that nothing of that level carries a state | approved |
| SR_11@1.2.1 | TC_24@1.1.1 | test cases chosen: the states of the test cases are shown | approved |
| SR_11@1.2.1 | TC_25@1.1.1 | test procedures chosen, then test results: the states of the one chosen each time | approved |
| SR_12@2.1.1 | TC_26@2.1.1 | a release with source code: its counted states shown per release and library | approved |
| SR_13@1.2.1 | TC_27@1.1.1 | the trace by test case: one row per test case, with its result and the requirements it verifies | approved |
| SR_13@1.2.1 | TC_28@1.1.1 | a test case with no result: its row shows the missing result | approved |
| SR_14@1.2.1 | TC_29@1.1.1 | a person with a requirement without implementation and one without test case: both shown under that person | draft |
| SR_14@1.2.1 | TC_30@1.1.1 | a requirement with implementation and test case: shown under no person | draft |
| SR_15@1.2.1 | TC_31@1.1.1 | the lists of organization, project, subsystem, release and library: exactly the ones the reporter answers | approved |
| SR_15@1.2.1 | TC_32@1.1.1 | another project chosen: the lists of subsystem, release and library are the ones the reporter answers for it | approved |
| SR_16@2.1.1 | TC_33@2.1.1 | every request of every view: it carries those of the organization, the project, the subsystem and the baseline chosen that its route narrows by | approved |
| SR_16@2.1.1 | TC_34@1.2.1 | no subsystem chosen yet: no request carries every subsystem (`*`) | approved |
| SR_17@1.2.1 | TC_35@1.1.1 | a span from the first to the third of five baselines: the view over time shows those three, and none of the other two | approved |
| SR_17@1.2.1 | TC_36@1.1.1 | a span of one baseline: the view over time shows that one | approved |
| SR_18@3.1.1 | TC_37@3.1.1 | the lists of platform, launch and stream: the ones the reporter answers, the platform with the choice of every one, the launches those of the platform chosen, and every one alone where every platform is chosen | approved |
| SR_18@3.1.1 | TC_38@3.1.1 | another platform chosen: the launch is one of its launches, or every one where every platform is chosen | approved |
| SR_78@3.1.1 | TC_39@3.2.1 | the lists of function, feature, priority and safety class: the ones the reporter answers, each with the choice of every one | approved |
| SR_19@2.1.1 | TC_40@2.1.1 | a feature, a priority and a safety class chosen: the requirements, the tests and the code shown are those of that feature, priority and safety class | approved |
| SR_20@2.2.1 | TC_41@1.1.1 | a function, a feature, a priority and a safety class chosen: every request whose answer the reporter narrows by them carries each | approved |
| SR_20@2.2.1 | TC_42@1.1.1 | none of them chosen: every request carries each as `*` or not at all, never as an empty value | approved |
| SR_20@2.2.1 | TC_43@1.1.1 | a narrowing chosen: a request the reporter does not narrow by it, such as the one for the lists, does not carry it | approved |
| SR_21@1.2.1 | TC_44@1.1.1 | a narrowing that leaves objects out: the table says how many, as the reporter answers it | approved |
| SR_21@1.2.1 | TC_45@1.1.1 | no narrowing: the table says that none were left out | approved |
| SR_22@3.1.1 | TC_46@1.3.1 | a choice whose list is answered again and still holds it: the choice is kept | approved |
| SR_22@3.1.1 | TC_47@2.2.1 | a choice whose list offers every one, answered again without it: every one is chosen | approved |
| SR_23@1.2.1 | TC_48@1.1.1 | any view: every filter in effect is shown with its value, also those of the selects of the tab | approved |
| SR_23@1.2.1 | TC_49@1.1.1 | a filter with no value chosen: shown as every one, not left out | approved |
| SR_24@1.2.1 | TC_50@1.1.1 | a view on screen: the filters it applies are marked, those it does not apply are not | approved |
| SR_24@1.2.1 | TC_51@1.1.1 | another view on screen: the marks follow what that view applies | approved |
| SR_25@1.2.1 | TC_52@1.1.1 | a chart beside a table, both with a function and a feature chosen: the chart narrowed exactly as the table | approved |
| SR_25@1.2.1 | TC_53@1.1.1 | a narrowing changed: the chart and the table change alike | approved |
| SR_26@1.2.1 | TC_54@1.1.1 | a chart and the table beside it in the same narrowing: the chart counts exactly the objects the table shows | approved |
| SR_27@1.2.1 | TC_55@1.1.1 | a component chosen: the unit list holds its units, and the request carries the component | approved |
| SR_27@1.2.1 | TC_56@1.1.1 | a component and a unit chosen: the request carries both, and the code shown is of that unit | approved |
| SR_28@2.1.1 | TC_57@2.1.1 | hazards asked for: their columns and those of their measures stand before the system side of the trace | approved |
| SR_28@2.1.1 | TC_58@2.1.1 | hazards not asked for: no column of them is shown | approved |
| SR_29@2.1.1 | TC_59@2.1.1 | a hazard with no measure: shown as a missing link in its column | approved |
| SR_29@2.1.1 | TC_60@2.1.1 | a measure that controls no requirement: shown as a missing link in its column | approved |
| SR_29@2.1.1 | TC_61@2.1.1 | a hazard whose measures each control a requirement: no missing link in their columns | approved |
| SR_81@1.1.1 | TC_62@2.1.1 | a text typed into the filter of the standard column: only the clauses whose standard holds that text are shown | approved |
| SR_30@2.1.1 | TC_63@2.1.1 | no filter typed: the clauses of every standard are shown, each with its standard | approved |
| SR_31@1.2.1 | TC_64@1.1.1 | the compliance of a release: one row per clause, with its key, the requirements that address it with their levels, and open, addressed or verified | approved |
| SR_32@1.2.1 | TC_65@1.1.1 | three releases: per release the clauses open, addressed and verified, stacked | approved |
| SR_33@1.2.1 | TC_66@1.1.1 | a process reference model chosen: every request carries it, and the viewer shows it at all times | approved |
| SR_33@1.2.1 | TC_67@1.1.1 | no process reference model chosen: the viewer shows the one in use | approved |
| SR_34@2.1.1 | TC_68@2.1.1 | the process reference models offered: automotive, airborne, railway, medical, industrial and software, no other | approved |
| SR_35@2.1.1 | TC_69@2.1.1 | the work products of the projects chosen: each with its revision, its baseline, its level, its kind and its store | approved |
| SR_35@2.1.1 | TC_70@2.1.1 | a work product no baseline holds: shown, without a baseline | approved |
| SR_36@2.1.1 | TC_71@2.1.1 | work products counted per level and per store: each counted once | approved |
| SR_37@1.2.1 | TC_72@1.1.1 | two baselines chosen: the objects and documents added, removed and changed between them shown, each as such | approved |
| SR_37@1.2.1 | TC_73@1.1.1 | the same baseline chosen twice: nothing shown as added, removed or changed | approved |
| SR_38@1.2.1 | TC_74@1.1.1 | the releases and libraries of a project: each with its start and its end, and each library with the release it was delivered into | approved |
| SR_39@1.2.1 | TC_75@1.1.1 | the libraries of two subsystems: shown as spans on a time axis, the releases as lines | approved |
| SR_40@1.2.1 | TC_76@1.1.1 | a project: how it is split into its subsystems, and their components with their units | approved |
| SR_41@2.1.1 | TC_77@2.1.1 | any view: it shows the version of the viewer and the revision of the reporter, when the reporter was built, and the data set it answers from | approved |
| SR_42@3.2.1 | TC_78@1.3.1 | a viewer whose build stamped no version: its version shown as unknown | approved |
| SR_42@3.2.1 | TC_79@3.2.1 | a reporter that answers no revision: the version shown with the revision as unknown | approved |
| SR_42@3.2.1 | TC_80@3.2.1 | a reporter that answers no time it was built: the time shown as unknown, not left out | approved |
| SR_43@1.2.1 | TC_81@1.1.1 | a complete data set, an incomplete one and an unverified one: every view says which | draft |
| SR_44@1.2.1 | TC_82@1.1.1 | any view: it shows how many objects of each kind it answers from | approved |
| SR_45@1.2.1 | TC_83@1.1.1 | the values as read and the values derived: every view says which it shows | approved |
| SR_46@3.1.1 | TC_84@1.3.1 | the table of each view handed out as CSV: the file holds the rows and columns of the table | approved |
| SR_47@1.2.1 | TC_85@1.1.1 | each chart handed out as a picture: the picture shows the chart | approved |
| SR_48@1.2.1 | TC_86@1.1.1 | two views chosen, each with its table and chart: one document holds them, readable without treporting | approved |
| SR_49@1.2.1 | TC_87@1.1.1 | a report: it names the data set, the revision and the build it was made from | draft |
| SR_50@1.2.1 | TC_88@1.1.1 | a report: it names how many objects of each kind it was made from | approved |
| SR_51@1.2.1 | TC_89@1.1.1 | a report from a data set without some levels: it names the chain used and the steps left out | approved |
| SR_52@2.1.1 | TC_90@2.1.1 | the first screen: a picture shows what treporting does, and it says where to start | approved |
| SR_53@1.2.1 | TC_91@1.1.1 | every view: it leads back to the first screen | approved |
| SR_54@1.2.1 | TC_92@1.1.1 | a view while it is loading: the viewer shows that it is | approved |
| SR_55@1.2.1 | TC_93@2.1.1 | negative case: the reporter says its data are not there yet: the viewer asks again by itself, and fills the view on screen when they arrive, without a reload | approved |
| SR_55@1.2.1 | TC_94@2.1.1 | negative case: a view whose own request is answered that the data are not there yet: the viewer asks again for that one too | approved |
| SR_56@1.2.1 | TC_95@2.1.1 | negative case: the reporter not reachable: every view shows that it is not available, and why | approved |
| SR_56@1.2.1 | TC_96@2.1.1 | negative case: the reporter answers that it cannot read its data source: every view shows that it is not available, with the reason the reporter gives | approved |
| SR_57@1.2.1 | TC_97@2.1.1 | negative case: a request the reporter refuses with a reason: the view shows the reason, not an empty view and not the view before | approved |
| SR_58@1.2.1 | TC_98@1.1.1 | the link of a view with a narrowing, opened by another user: the same view with the same narrowing | approved |
| SR_59@1.2.1 | TC_99@1.1.1 | every chart: its title names the objects it counts | approved |
| SR_60@1.2.1 | TC_100@1.1.1 | a part of a chart opened: the table of the objects it counts, with the filters set to them | approved |
| SR_61@2.1.1 | TC_101@2.1.1 | a view of a data set of each size, e.g. small, medium, large: shown within the share of the time given for its size that falls to the viewer | approved |
| SR_62@3.1.1 | TC_102@3.1.1 | a web server in front of the viewer configured with the reporter's address: the viewer asks the reporter through it, at the host its page came from | approved |
| SR_63@2.1.1 | TC_103@2.1.1 | an error and a warning: each written to the console of the browser with its time and its cause | approved |
| SR_64@2.1.1 | TC_104@3.1.1 | negative case: a user and a password configured, a user not authenticated: no view shown | approved |
| SR_82@1.1.1 | TC_105@1.2.1 | a user with a role: only the views the role grants shown | approved |
| SR_65@1.2.1 | TC_106@1.1.1 | the record of what users did: shown to a role allowed to see it, not to another | draft |
| SR_66@1.2.1 | TC_107@2.1.1 | negative case: a request refused for a missing licence: the reason the reporter gives shown | approved |
| SR_67@1.2.1 | TC_108@1.1.1 | an installation licensed for some features: the viewer shows which | approved |
| SR_68@1.2.1 | TC_109@1.1.1 | the demo: it names where a vulnerability is reported and how it is handled | approved |
| SR_69@1.2.1 | TC_110@1.1.1 | any view: it shows the version of treporting in use | approved |
| SR_70@1.2.1 | TC_111@1.1.1 | the container of the viewer: it carries the licence text and the notices of every component it contains | approved |
| SR_71@1.2.1 | TC_112@1.1.1 | findings of plausibility: each shown with its rule and its objects, in a view of its own | approved |
| SR_72@1.2.1 | TC_113@1.1.1 | findings of the customer in a baseline: each shown with its evaluation - evaluated or open, by whom, and where it is written | draft |
| SR_73@1.2.1 | TC_114@1.1.1 | every requirement shown: with its verification method | approved |
| SR_74@1.2.1 | TC_115@1.1.1 | a work product: its status, who approved it and when, and its reviews in their order with criteria, result per criterion, reviewer, time, revision reviewed and change since the review before | draft |
| SR_76@1.1.1 | TC_116@1.1.1 | a release with object code: its counted states shown per release and library | approved |
| SR_77@1.1.1 | TC_117@1.1.1 | a function, a feature, a priority and a safety class chosen on the features view: the features shown are those of all four | approved |
| SR_79@1.1.1 | TC_118@1.1.1 | threats asked for: their columns and those of their measures stand before the system side of the trace | approved |
| SR_79@1.1.1 | TC_119@1.1.1 | threats not asked for: no column of them is shown | approved |
| SR_80@1.1.1 | TC_120@1.1.1 | a threat with no measure: shown as a missing link in its column | approved |
| SR_6@2.1.1 | TC_121@1.1.1 | a cell that holds a draft object and a missing one, such as draft=1, missingTestresult=1: shown in red, not in the colour of a missing object | approved |
| SR_16@2.1.1 | TC_122@1.1.1 | a release delivering two subsystems, every subsystem (`*`) chosen: the requests carry `*` as the subsystem | approved |
| SR_22@3.1.1 | TC_123@2.1.1 | a choice of stream or level whose list is answered again without it: the first entry of the new list is chosen | approved |
| SR_83@2.1.1 | TC_124@2.1.1 | level SYS.3 chosen in the requirements: the column SYS.3 and the columns the head names as verifying SYS.3 marked, no other | approved |
| SR_83@2.1.1 | TC_125@1.2.1 | level SYS.3 chosen in the tests: the column SYS.3 and the columns the head names as verifying SYS.3 marked, no other | approved |
| SR_65@1.2.1 | TC_126@1.1.1 | negative case: a role not allowed to see the record of what users did, opening it by its link: not shown | draft |
| SR_82@1.1.1 | TC_127@1.1.1 | negative case: a view the role of the user does not grant, opened by its link: not shown | approved |
| SR_62@2.1.1 | TC_128@1.1.1 | negative case: a start without `REPORTER_URL`: the viewer does not start, and says why | obsolete |
| SR_84@1.1.1 | TC_129@1.1.1 | a project with two stores holding artifacts of three levels: each store is shown with its category and its count per level | approved |
| SR_84@1.1.1 | TC_130@1.1.1 | a store that holds artifacts of one level only: it is shown with that level and no other | approved |
| SR_85@2.1.1 | TC_131@1.2.1 | a feature chosen whose requirements reach down three levels: they are shown as a tree down those levels, each in the colour of its state | approved |
| SR_85@2.1.1 | TC_132@2.1.1 | a requirement of the tree that does not carry the feature chosen: the features it carries are named beside it | approved |
| SR_85@2.1.1 | TC_133@1.2.1 | negative case: no feature chosen: no tree is asked for, and the chart says to choose a feature | approved |
| SR_86@1.1.1 | TC_134@1.1.1 | the kind test cases chosen: each component and unit is shown with the counted states of its test cases, and each component in the state the reporter answers, with its rule | approved |
| SR_86@1.1.1 | TC_135@1.1.1 | negative case: a kind the head has no level for: it cannot be chosen | approved |
| SR_87@1.1.1 | TC_136@1.1.1 | SYS, SWE and SYS+SWE chosen in turn: the trace tables show the levels the head gives SYS, those it gives SWE, and both, a level of both in each | approved |
| SR_87@1.1.1 | TC_137@1.1.1 | a choice with the hazards: their columns are shown; the same choice without them: they are not | approved |
| SR_88@1.1.1 | TC_138@1.1.1 | SYS chosen on a trace with a row that holds something only on levels of SWE: the row is not shown | approved |
| SR_88@1.1.1 | TC_139@1.1.1 | a row that holds something on a level shown: it is shown | approved |
| SR_89@1.1.1 | TC_140@1.1.1 | the trace from the code: one row per function, each with the chain the reporter answers around it | approved |
| SR_89@1.1.1 | TC_141@2.1.1 | negative case: a head with no level of source code: no trace from the code is shown, and the code tab shows the reporter's reason in its place | approved |
| SR_90@1.1.1 | TC_142@1.1.1 | a trace table: the summary row the reporter answers is shown above and below its rows | approved |
| SR_90@1.1.1 | TC_143@1.1.1 | a trace table narrowed by a text in a column: the summary row is the one the reporter answers, unchanged | approved |
| SR_91@1.1.1 | TC_144@1.1.1 | a text in the filter of two columns: the table shows only the rows whose cells hold each text, whatever its case | approved |
| SR_91@1.1.1 | TC_145@1.1.1 | the table of the baselines sorted by a column: its rows in the order of that column; a trace table: no column sorts | approved |
| SR_92@1.1.1 | TC_146@1.1.1 | a tab chosen for the first time: its view is loaded; chosen again with the same filters: it is not loaded again | approved |
| SR_92@1.1.1 | TC_147@1.1.1 | negative case: a filter changed: nothing is loaded, and the view says that the filters changed and how to load it with them | approved |
| SR_93@1.1.1 | TC_148@1.1.1 | a chart over the libraries of two releases: a line marks where the second release begins, and none stands before the first | approved |
| SR_94@3.1.1 | TC_149@2.2.1 | a table handed out: the file is named after the view it shows | approved |
| SR_94@3.1.1 | TC_150@2.2.1 | a chart handed out: the file is named after the view it shows | approved |
| SR_95@4.1.1 | TC_151@4.4.1 | the tables of the requirements, of the tests and of the code with one lproject chosen, with rows whose title the reporter answers and a function without one: a column headed key shows the key of each object, a column headed title its title, empty for the function | approved |
| SR_96@1.1.1 | TC_152@1.1.1 | a key entered that the baseline holds at r3: the requirements tab shows r3 with only the row of that key | approved |
| SR_96@1.1.1 | TC_153@1.1.1 | negative case: a key entered that the baseline holds at no level: the viewer says that the baseline holds no requirement of that key | approved |
| SR_97@3.1.1 | TC_154@3.4.1 | the table of the code, with rows whose coverage the reporter answers and one without: a column headed coverage shows the coverage of each function, and is empty for the one without | approved |
| SR_98@2.1.1 | TC_155@2.1.1 | the chart of the code tab over three libraries, two answered with the counts of their coverage and one without: it draws the function coverage, coverage_functions_called of coverage_functions, and the statement coverage, coverage_statements_run of coverage_statements, as two lines in percent on an axis to the right, with no point for the library without | approved |
| SR_94@3.1.1 | TC_156@2.1.1 | each file handed out, the table of a tab as CSV and its chart as a picture: its name begins with trace- and the label of the tab, e.g. trace-requirements.csv, trace-maturity.csv, trace-tests-SwVal.csv, trace-code-SC.csv, trace-maturity-feature-1.1.png | approved |
| SR_95@4.1.1 | TC_157@2.2.1 | LProject `*`, the requirements tab at SR and the tests tab at TC, with rows of two lprojects that carry the same key: there are columns project, key and title, project shows the lproject of each row, and the two rows of the same key are told apart by it | approved |
| SR_95@4.1.1 | TC_158@2.2.1 | negative case: LProject `*` with the requirements tab at SYS, and one lproject chosen with the requirements tab at SR: no column project | approved |
| SR_99@1.1.1 | TC_159@1.1.1 | the table of the code at the object code, with two rows of one function in two build outputs: a column headed output shows the build output of each row, and the two rows of the function are told apart by it | approved |
| SR_99@1.1.1 | TC_160@1.1.1 | negative case: the table of the code at the source code: no column output | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_16@2.1.1 | TC_33@2.1.1 | hands componentsUrl the chosen library, wherever it calls it | viewer/src/app-trace.test.js |
| SR_16@2.1.1 | TC_34@1.2.1 | resets the library to empty, not to a star | viewer/src/app-trace.test.js |
| SR_4@1.2.1 | TC_9@1.1.1 | hands requirementsUrl the switch of the levels above, wherever it lists the keys | viewer/src/app-trace.test.js |
| SR_56@1.2.1 | TC_95@2.1.1 | asks the reporter for the priorities and offers them in its order | viewer/src/app-trace.test.js |
| SR_56@1.2.1 | TC_96@2.1.1 | asks the reporter for the priorities and offers them in its order | viewer/src/app-trace.test.js |
| SR_78@3.1.1 | TC_39@3.2.1 | asks the reporter for the priorities and offers them in its order | viewer/src/app-trace.test.js |
| SR_5@1.2.1 | TC_12@1.1.1 | hands requirementsUrl the switch of the keys, the code tab too | viewer/src/app-trace.test.js |
| SR_33@1.2.1 | TC_66@1.1.1 | hands every url that carries the process the chosen one, wherever it calls it | viewer/src/app-trace.test.js |
| SR_57@1.2.1 | TC_97@2.1.1 | shows the reason of a refusal in place of the view | viewer/src/app-trace.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | names every csv it hands out by fileName | viewer/src/app-trace.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | names every picture a chart hands out by fileName | viewer/src/app-trace.test.js |
| SR_15@1.2.1 | TC_31@1.1.1 | offers in each list exactly what the reporter answers | viewer/src/app.test.js |
| SR_33@1.2.1 | TC_67@1.1.1 | shows the model the reporter reads with when none was chosen | viewer/src/app.test.js |
| SR_2@1.2.1 | TC_5@1.1.1 | asks for the level chosen and draws the rows answered for it | viewer/src/app.test.js |
| SR_2@1.2.1 | TC_6@1.1.1 | starts at the first requirement level of the head and shows it | viewer/src/app.test.js |
| SR_3@1.2.1 | TC_7@1.1.1 | sends the key of the column whose name was chosen | viewer/src/app.test.js |
| SR_2@1.2.1 | TC_4@2.1.1 | offers the requirement and hazard levels by name, and a test level as the level it verifies with a kind | viewer/src/app.test.js |
| SR_96@1.1.1 | TC_152@1.1.1 | shows the level that holds the key, with only its row | viewer/src/app.test.js |
| SR_96@1.1.1 | TC_153@1.1.1 | says that the baseline holds no requirement of a key it does not hold | viewer/src/app.test.js |
| SR_8@1.2.1 | TC_20@1.1.1 | counts the states of the release chosen | viewer/src/app.test.js |
| SR_11@1.2.1 | TC_24@1.1.1 | charts the states of the test cases | viewer/src/app.test.js |
| SR_11@1.2.1 | TC_25@1.1.1 | charts the states of the kind chosen, each time it is loaded | viewer/src/app.test.js |
| SR_15@1.2.1 | TC_32@1.1.1 | offers the subsystems, releases and libraries answered for the project | viewer/src/app.test.js |
| SR_23@1.2.1 | TC_48@1.1.1 | shows every filter the table and the chart of the requirements are loaded with | viewer/src/app.test.js |
| SR_25@1.2.1 | TC_53@1.1.1 | loads the table and the chart with the same narrowing after it changed | viewer/src/app.test.js |
| SR_54@1.2.1 | TC_92@1.1.1 | spins the magnifier until the answer is there | viewer/src/app.test.js |
| SR_92@1.1.1 | TC_147@1.1.1 | loads nothing on a change of a filter and says how to load | viewer/src/app.test.js |
| SR_85@2.1.1 | TC_133@1.2.1 | asks for no tree without a feature and says to choose one | viewer/src/app.test.js |
| SR_86@1.1.1 | TC_135@1.1.1 | offers no kind the head has no column for | viewer/src/app.test.js |
| SR_55@1.2.1 | TC_93@2.1.1 | asks again by itself and fills the screen once the data are there | viewer/src/app.test.js |
| SR_55@1.2.1 | TC_94@2.1.1 | asks again for the view whose answer was not there yet | viewer/src/app.test.js |
| SR_89@1.1.1 | TC_141@2.1.1 | shows the reporter | viewer/src/app.test.js |
| SR_62@3.1.1 | TC_102@3.1.1 | asks every question at the host its page came from | viewer/src/app.test.js |
| SR_94@3.1.1 | TC_149@2.2.1 | names the csv of the tests tab after the tests | viewer/src/app.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | names the csv of the tests tab after the tests | viewer/src/app.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | holds the columns of the view and the rows the requirements tab draws | viewer/src/app.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | holds only the rows the filter boxes leave | viewer/src/app.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | names the columns of the baselines tab as the table does | viewer/src/app.test.js |
| SR_26@1.2.1 | TC_54@1.1.1 | draws the rows of its table as rings, by baselines or by artifacts | viewer/src/app.test.js |
| SR_41@2.1.1 | TC_77@2.1.1 | shows every entry it was given, with its name | viewer/src/components/BuildMark.test.js |
| SR_41@2.1.1 | TC_77@2.1.1 | drops a row with no value | viewer/src/components/BuildMark.test.js |
| SR_56@1.2.1 | TC_95@2.1.1 | is red, with the glyph white against it | viewer/src/components/BuildMark.test.js |
| SR_56@1.2.1 | TC_95@2.1.1 | says what is wrong | viewer/src/components/BuildMark.test.js |
| SR_44@1.2.1 | TC_82@1.1.1 | shows each item on a line of its own, and leaves an empty list out | viewer/src/components/BuildMark.test.js |
| SR_36@2.1.1 | TC_71@2.1.1 | makes a row for every level the answer has | viewer/src/components/ChartArtifacts.test.js |
| SR_36@2.1.1 | TC_71@2.1.1 | counts every artifact once | viewer/src/components/ChartArtifacts.test.js |
| SR_36@2.1.1 | TC_71@2.1.1 | keeps the levels of one artifact | viewer/src/components/ChartArtifacts.test.js |
| SR_39@1.2.1 | TC_75@1.1.1 | draws the libraries as spans in time and the releases as lines | viewer/src/components/ChartBaselines.test.js |
| SR_17@1.2.1 | TC_35@1.1.1 | shows the time of the three releases of the span chosen and not the other two | viewer/src/components/ChartBaselines.test.js |
| SR_17@1.2.1 | TC_35@1.1.1 | keeps the bar on the span chosen when the chart is drawn anew | viewer/src/components/ChartBaselines.test.js |
| SR_32@1.2.1 | TC_65@1.1.1 | stacks the open, addressed and verified clauses per release | viewer/src/components/ChartCompliance.test.js |
| SR_17@1.2.1 | TC_35@1.1.1 | shows the three releases of the span chosen and not the other two | viewer/src/components/ChartCompliance.test.js |
| SR_40@1.2.1 | TC_76@1.1.1 | draws subsystems, their components and their units as rings | viewer/src/components/ChartComponents.test.js |
| SR_86@1.1.1 | TC_134@1.1.1 | shows the counted test case states and colours a component by its state with the rule | viewer/src/components/ChartComponents.test.js |
| SR_85@2.1.1 | TC_131@1.2.1 | draws the requirements of a feature as a tree coloured by state | viewer/src/components/ChartFeatureTree.test.js |
| SR_85@2.1.1 | TC_132@2.1.1 | names the features beside a requirement that does not carry the one chosen | viewer/src/components/ChartFeatureTree.test.js |
| SR_40@1.2.1 | TC_76@1.1.1 | draws each rproject inside and its lprojects around it | viewer/src/components/ChartProjects.test.js |
| SR_26@1.2.1 | TC_54@1.1.1 | counts the baselines or the artifacts of the table, an rproject with its own | viewer/src/components/ChartProjects.test.js |
| SR_10@2.1.1 | TC_22@2.1.1 | draws a point per release with the states stacked | viewer/src/components/ChartStates.test.js |
| SR_10@2.1.1 | TC_23@1.2.1 | says that nothing of the level carries a state | viewer/src/components/ChartStates.test.js |
| SR_12@2.1.1 | TC_26@2.1.1 | shows the code states per library with its release | viewer/src/components/ChartStates.test.js |
| SR_98@2.1.1 | TC_155@2.1.1 | draws the coverage as two lines in percent on the right | viewer/src/components/ChartStates.test.js |
| SR_98@2.1.1 | TC_155@2.1.1 | draws no coverage where none is measured | viewer/src/components/ChartStates.test.js |
| SR_93@1.1.1 | TC_148@1.1.1 | marks where the second release begins and not the first | viewer/src/components/ChartStates.test.js |
| SR_94@3.1.1 | TC_150@2.2.1 | names the png of the tests tab after the tests | viewer/src/components/ChartStates.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | names the png of the tests tab after the tests | viewer/src/components/ChartStates.test.js |
| SR_17@1.2.1 | TC_35@1.1.1 | shows the three baselines of the span chosen and not the other two | viewer/src/components/ChartStates.test.js |
| SR_17@1.2.1 | TC_36@1.1.1 | shows the one baseline of a span of one | viewer/src/components/ChartStates.test.js |
| SR_84@1.1.1 | TC_129@1.1.1 | shows each store with its category and a count per level | viewer/src/components/ChartSystems.test.js |
| SR_84@1.1.1 | TC_130@1.1.1 | shows a store of one level with that level alone | viewer/src/components/ChartSystems.test.js |
| SR_53@1.2.1 | TC_91@1.1.1 | takes the head back home when it is pressed | viewer/src/components/Rail.test.js |
| SR_24@1.2.1 | TC_50@1.1.1 | marks the filters the tab applies, and only those | viewer/src/components/StatusBar.test.js |
| SR_34@2.1.1 | TC_68@2.1.1 | offers the six the reporter answers, no other | viewer/src/components/StatusBar.test.js |
| SR_35@2.1.1 | TC_69@2.1.1 | shows each work product with its store, level, kind, revision and baseline | viewer/src/components/TableArtifacts.test.js |
| SR_35@2.1.1 | TC_70@2.1.1 | shows a work product no baseline holds, with the baseline empty | viewer/src/components/TableArtifacts.test.js |
| SR_38@1.2.1 | TC_74@1.1.1 | shows each release and library with its start and end, a library with its release | viewer/src/components/TableBaselines.test.js |
| SR_91@1.1.1 | TC_145@1.1.1 | puts its rows in the order of the column whose header is clicked | viewer/src/components/TableBaselines.test.js |
| SR_91@1.1.1 | TC_145@1.1.1 | keeps its rows in their order whichever header is clicked | viewer/src/components/TableBaselines.test.js |
| SR_31@1.2.1 | TC_64@1.1.1 | heads the first columns standard and key | viewer/src/components/TableCompliance.test.js |
| SR_81@1.1.1 | TC_62@2.1.1 | filters a row by a part of a column, numbers among them | viewer/src/components/TableCompliance.test.js |
| SR_30@2.1.1 | TC_63@2.1.1 | shows the clauses of both standards, each with its standard, when no filter is typed | viewer/src/components/TableCompliance.test.js |
| SR_91@1.1.1 | TC_144@1.1.1 | shows only the rows holding the text of both filters, whatever its case | viewer/src/components/TableCompliance.test.js |
| SR_73@1.2.1 | TC_114@1.1.1 | puts the verification method beside the key and the title on the requirements tab | viewer/src/components/TableMaturity.test.js |
| SR_95@4.1.1 | TC_151@4.4.1 | shows a feature by its name alone | viewer/src/components/TableMaturity.test.js |
| SR_95@4.1.1 | TC_151@4.4.1 | shows a feature by its name alone | viewer/src/components/TableMaturity.test.js |
| SR_95@4.1.1 | TC_157@2.2.1 | shows the build output of each row at the object code | viewer/src/components/TableMaturity.test.js |
| SR_95@4.1.1 | TC_158@2.2.1 | shows the build output of each row at the object code | viewer/src/components/TableMaturity.test.js |
| SR_97@3.1.1 | TC_154@3.4.1 | shows the build output of each row at the object code | viewer/src/components/TableMaturity.test.js |
| SR_99@1.1.1 | TC_159@1.1.1 | shows the build output of each row at the object code | viewer/src/components/TableMaturity.test.js |
| SR_99@1.1.1 | TC_160@1.1.1 | shows no output at the source code | viewer/src/components/TableMaturity.test.js |
| SR_28@2.1.1 | TC_57@2.1.1 | shows the hazards and the system side when asked for RISK+SYS | viewer/src/components/TableMaturity.test.js |
| SR_28@2.1.1 | TC_58@2.1.1 | leaves the hazards out of SYS+SWE | viewer/src/components/TableMaturity.test.js |
| SR_87@1.1.1 | TC_137@1.1.1 | shows the hazard columns with RISK+SYS and not with SYS | viewer/src/components/TableMaturity.test.js |
| SR_88@1.1.1 | TC_139@1.1.1 | draws the first row the reporter sent | viewer/src/components/TableMaturity.test.js |
| SR_6@2.1.1 | TC_14@1.2.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | viewer/src/components/TableMaturity.test.js |
| SR_6@2.1.1 | TC_15@1.2.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | viewer/src/components/TableMaturity.test.js |
| SR_6@2.1.1 | TC_16@1.2.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | viewer/src/components/TableMaturity.test.js |
| SR_6@2.1.1 | TC_121@1.1.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | viewer/src/components/TableMaturity.test.js |
| SR_83@2.1.1 | TC_124@2.1.1 | frames the level and the columns that verify it, no other | viewer/src/components/TableMaturity.test.js |
| SR_83@2.1.1 | TC_125@1.2.1 | frames the level and the columns that verify it, no other | viewer/src/components/TableMaturity.test.js |
| SR_83@2.1.1 | TC_124@2.1.1 | draws the frame on the header and the cells of the column | viewer/src/components/TableMaturity.test.js |
| SR_8@1.2.1 | TC_19@1.1.1 | draws one row per feature with the counted states of each level | viewer/src/components/TableMaturity.test.js |
| SR_9@1.2.1 | TC_21@2.1.1 | draws the maturity of three features as three groups, one per feature | viewer/src/components/TableMaturity.test.js |
| SR_13@1.2.1 | TC_27@1.1.1 | draws one row per test case with its result and the requirement it verifies | viewer/src/components/TableMaturity.test.js |
| SR_13@1.2.1 | TC_28@1.1.1 | shows the missing result in the row of a test case that has none | viewer/src/components/TableMaturity.test.js |
| SR_87@1.1.1 | TC_136@1.1.1 | shows the levels the head gives the view chosen | viewer/src/components/TableMaturity.test.js |
| SR_88@1.1.1 | TC_138@1.1.1 | leaves out a row with content on SWE levels only when SYS is chosen | viewer/src/components/TableMaturity.test.js |
| SR_89@1.1.1 | TC_140@1.1.1 | draws one row per function with the chain the reporter answers | viewer/src/components/TableMaturity.test.js |
| SR_90@1.1.1 | TC_142@1.1.1 | draws the summary row above and below the rows | viewer/src/components/TableMaturity.test.js |
| SR_90@1.1.1 | TC_143@1.1.1 | keeps the summary row the reporter answers when a column filter narrows the rows | viewer/src/components/TableMaturity.test.js |
| SR_29@2.1.1 | TC_59@2.1.1 | shows a hazard with no measure as a missing link in its column | viewer/src/components/TableMaturity.test.js |
| SR_29@2.1.1 | TC_60@2.1.1 | shows a measure that controls no requirement as a missing link in its column | viewer/src/components/TableMaturity.test.js |
| SR_29@2.1.1 | TC_61@2.1.1 | shows no missing link where each measure controls a requirement | viewer/src/components/TableMaturity.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the requirements on the states chart of a requirement level | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the test cases on the states chart of a test case level | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the code on the states chart of the code | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the libraries on the baselines chart | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the artifacts on the artifacts chart | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the artifacts on the systems chart | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names what the components chart counts | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the requirements on the feature tree | viewer/src/components/charts.test.js |
| SR_59@1.2.1 | TC_99@1.1.1 | names the clauses on the compliance chart | viewer/src/components/charts.test.js |
| SR_56@1.2.1 | TC_96@2.1.1 | says the reporter | viewer/src/configuration.test.js |
| SR_56@1.2.1 | TC_95@2.1.1 | says the reporter cannot be reached for a 502 and a 504 | viewer/src/configuration.test.js |
| SR_57@1.2.1 | TC_97@2.1.1 | is the reporter | viewer/src/configuration.test.js |
| SR_44@1.2.1 | TC_82@1.1.1 | says each type on a line of its own, the trace types first | viewer/src/counts.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | writes the columns under their names and in their order, a line per row | viewer/src/csv.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | quotes a cell holding the separator, a quote or a line break | viewer/src/csv.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | writes the head alone for a table without rows | viewer/src/csv.test.js |
| SR_22@3.1.1 | TC_46@1.3.1 | keeps a selection the new list still has | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_47@2.2.1 | falls back to all, not to the first entry | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_47@2.2.1 | keeps all even though it is not in the list | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_46@1.3.1 | keeps EMPTY, which is not all | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_47@2.2.1 | answers all for a list that is not one | viewer/src/filters.test.js |
| SR_23@1.2.1 | TC_49@1.1.1 | sends a star and shows a star | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_46@1.3.1 | keeps the choice the new list still has | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_123@2.1.1 | takes the first when the choice is gone | viewer/src/filters.test.js |
| SR_28@2.1.1 | TC_58@2.1.1 | leaves the hazards out of SYS+SWE | viewer/src/filters.test.js |
| SR_28@2.1.1 | TC_57@2.1.1 | shows the hazards and the system side for RISK+SYS, not the software side | viewer/src/filters.test.js |
| SR_18@3.1.1 | TC_37@3.1.1 | offers every platform, then those the reporter answers, and the launches of the one chosen | viewer/src/filters.test.js |
| SR_18@3.1.1 | TC_37@3.1.1 | offers every launch alone where every platform is chosen | viewer/src/filters.test.js |
| SR_18@3.1.1 | TC_38@3.1.1 | holds one of the launches of another platform chosen, or every one with every platform | viewer/src/filters.test.js |
| SR_22@3.1.1 | TC_123@2.1.1 | keeps a platform the new answer has, and every one otherwise | viewer/src/filters.test.js |
| SR_78@3.1.1 | TC_39@3.2.1 | offers every one, then the ones the reporter answers in its order | viewer/src/filters.test.js |
| SR_63@2.1.1 | TC_103@2.1.1 | writes an error and a warning each with its time and its cause | viewer/src/log.test.js |
| SR_63@2.1.1 | TC_103@2.1.1 | write to the console through log.js alone | viewer/src/log.test.js |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out a picture on every tab that draws a chart | viewer/src/tabs.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out a csv in the table view of every tab that has one | viewer/src/tabs.test.js |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out their picture in the chart view | viewer/src/tabs.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out the csv of projects in the table view and its picture in the chart view | viewer/src/tabs.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out both on testcases | viewer/src/tabs.test.js |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out both on testcases | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | in the requirements and tests tables, every one and the view | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | in their charts, no release and no library, and no view | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | in the maturity table every one and the view, in its chart no view | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | on the components tab, the subsystem and the library | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | on the organization | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | on the baselines tab, the organization and the two projects | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | on the artifacts tab, the organization and the two projects | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | on the brand screen, none | viewer/src/tabs.test.js |
| SR_3@1.2.1 | TC_8@1.1.1 | finds the column of each kind for a requirement column | viewer/src/tabs.test.js |
| SR_24@1.2.1 | TC_51@1.1.1 | marks the release for the table and not for the chart | viewer/src/tabs.test.js |
| SR_92@1.1.1 | TC_146@1.1.1 | loads a tab | viewer/src/tabs.test.js |
| SR_92@1.1.1 | TC_146@1.1.1 | does not load again with the same filters, and does with others | viewer/src/tabs.test.js |
| SR_96@1.1.1 | TC_152@1.1.1 | counts the key as a filter, and not the level a key arrives at | viewer/src/tabs.test.js |
| SR_52@2.1.1 | TC_90@2.1.1 | hints at the tabs on the brand screen, and at the magnifier when the filters changed | viewer/src/tabs.test.js |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out a csv and a picture | viewer/src/tabs.test.js |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out a csv and a picture | viewer/src/tabs.test.js |
| SR_76@1.1.1 | TC_116@1.1.1 | asks for the counted states of the object code per release and library | viewer/src/tabs.test.js |
| SR_27@1.2.1 | TC_55@1.1.1 | offers the units of the chosen component, of every one for the star | viewer/src/tabs.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | names a file of a tab trace and the label of the tab | viewer/src/tabs.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | puts what the tab shows one of in the name | viewer/src/tabs.test.js |
| SR_94@3.1.1 | TC_156@2.1.1 | names every tab with a csv after its label | viewer/src/tabs.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | carries every key the route reads | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_41@1.1.1 | sends function and feature | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_42@1.1.1 | sends no key for a value not chosen | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | carries every key the requirements route reads | viewer/src/urls.test.js |
| SR_96@1.1.1 | TC_152@1.1.1 | is sent where one is named, and only then | viewer/src/urls.test.js |
| SR_4@1.2.1 | TC_9@1.1.1 | are sent only when switched on | viewer/src/urls.test.js |
| SR_4@1.2.1 | TC_10@1.1.1 | are sent only when switched on | viewer/src/urls.test.js |
| SR_5@1.2.1 | TC_12@1.1.1 | are sent only when the keys are switched on | viewer/src/urls.test.js |
| SR_5@1.2.1 | TC_13@1.1.1 | are sent only when the keys are switched on | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_42@1.1.1 | sends the star through untouched | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_41@1.1.1 | sends the chosen priority where the band offers one | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_42@1.1.1 | sends every function and every feature as a star | viewer/src/urls.test.js |
| SR_77@1.1.1 | TC_117@1.1.1 | sends function, feature, priority and safety from the two urls of the feature tab | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_42@1.1.1 | sends no priority where none is chosen | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | sends neither release nor library | viewer/src/urls.test.js |
| SR_25@1.2.1 | TC_52@1.1.1 | carries the launch, the platform and the stream of the band | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_41@1.1.1 | carries the feature and the priority of the band | viewer/src/urls.test.js |
| SR_25@1.2.1 | TC_52@1.1.1 | carries the feature and the priority of the band | viewer/src/urls.test.js |
| SR_19@2.1.1 | TC_40@2.1.1 | carries the feature and the priority of the band | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_42@1.1.1 | sends the star through untouched to the states route | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_41@1.1.1 | is sent | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_42@1.1.1 | is not sent when nothing is chosen | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | carries every key the feature tree route reads | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | sends the organization and the two projects, and no release or library | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | sends for the baselines the organization and the two projects, and no release or library | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | sends the release, the subsystem, the library, and the kind | viewer/src/urls.test.js |
| SR_26@1.2.1 | TC_54@1.1.1 | counts the delivery the code tab shows | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_41@1.1.1 | goes with the requirements table and the chart of states | viewer/src/urls.test.js |
| SR_25@1.2.1 | TC_52@1.1.1 | goes with the requirements table and the chart of states | viewer/src/urls.test.js |
| SR_19@2.1.1 | TC_40@2.1.1 | goes with the requirements table and the chart of states | viewer/src/urls.test.js |
| SR_33@1.2.1 | TC_66@1.1.1 | goes with every url whose route reads a head | viewer/src/urls.test.js |
| SR_27@1.2.1 | TC_55@1.1.1 | travel with the table and the chart where they are handed over | viewer/src/urls.test.js |
| SR_27@1.2.1 | TC_56@1.1.1 | travel with the table and the chart where they are handed over | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_33@2.1.1 | are the roots | viewer/src/urls.test.js |
| SR_20@2.2.1 | TC_43@1.1.1 | carry none of the narrowings they are not narrowed by | viewer/src/urls.test.js |
| SR_16@2.1.1 | TC_122@1.1.1 | goes as the star on every url that carries the subsystem | viewer/src/urls.test.js |
| SR_42@3.2.1 | TC_78@1.3.1 | shows a build that stamped none as unknown, not as vunknown | viewer/src/version.test.js |
| SR_42@3.2.1 | TC_79@3.2.1 | shows a stamped build as its counter, with the api | viewer/src/version.test.js |
| SR_42@3.2.1 | TC_80@3.2.1 | shows a time of build the reporter does not answer as unknown, not left out | viewer/src/version.test.js |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_16@2.1.1 | TC_33@2.1.1 | hands componentsUrl the chosen library, wherever it calls it | passed |
| SR_16@2.1.1 | TC_34@1.2.1 | resets the library to empty, not to a star | passed |
| SR_4@1.2.1 | TC_9@1.1.1 | hands requirementsUrl the switch of the levels above, wherever it lists the keys | passed |
| SR_56@1.2.1 | TC_95@2.1.1 | asks the reporter for the priorities and offers them in its order | passed |
| SR_56@1.2.1 | TC_96@2.1.1 | asks the reporter for the priorities and offers them in its order | passed |
| SR_78@3.1.1 | TC_39@3.2.1 | asks the reporter for the priorities and offers them in its order | passed |
| SR_5@1.2.1 | TC_12@1.1.1 | hands requirementsUrl the switch of the keys, the code tab too | passed |
| SR_33@1.2.1 | TC_66@1.1.1 | hands every url that carries the process the chosen one, wherever it calls it | passed |
| SR_57@1.2.1 | TC_97@2.1.1 | shows the reason of a refusal in place of the view | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | names every csv it hands out by fileName | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | names every picture a chart hands out by fileName | passed |
| SR_15@1.2.1 | TC_31@1.1.1 | offers in each list exactly what the reporter answers | passed |
| SR_33@1.2.1 | TC_67@1.1.1 | shows the model the reporter reads with when none was chosen | passed |
| SR_2@1.2.1 | TC_5@1.1.1 | asks for the level chosen and draws the rows answered for it | passed |
| SR_2@1.2.1 | TC_6@1.1.1 | starts at the first requirement level of the head and shows it | passed |
| SR_3@1.2.1 | TC_7@1.1.1 | sends the key of the column whose name was chosen | passed |
| SR_2@1.2.1 | TC_4@2.1.1 | offers the requirement and hazard levels by name, and a test level as the level it verifies with a kind | passed |
| SR_96@1.1.1 | TC_152@1.1.1 | shows the level that holds the key, with only its row | passed |
| SR_96@1.1.1 | TC_153@1.1.1 | says that the baseline holds no requirement of a key it does not hold | passed |
| SR_8@1.2.1 | TC_20@1.1.1 | counts the states of the release chosen | passed |
| SR_11@1.2.1 | TC_24@1.1.1 | charts the states of the test cases | passed |
| SR_11@1.2.1 | TC_25@1.1.1 | charts the states of the kind chosen, each time it is loaded | passed |
| SR_15@1.2.1 | TC_32@1.1.1 | offers the subsystems, releases and libraries answered for the project | passed |
| SR_23@1.2.1 | TC_48@1.1.1 | shows every filter the table and the chart of the requirements are loaded with | passed |
| SR_25@1.2.1 | TC_53@1.1.1 | loads the table and the chart with the same narrowing after it changed | passed |
| SR_54@1.2.1 | TC_92@1.1.1 | spins the magnifier until the answer is there | passed |
| SR_92@1.1.1 | TC_147@1.1.1 | loads nothing on a change of a filter and says how to load | passed |
| SR_85@2.1.1 | TC_133@1.2.1 | asks for no tree without a feature and says to choose one | passed |
| SR_86@1.1.1 | TC_135@1.1.1 | offers no kind the head has no column for | passed |
| SR_55@1.2.1 | TC_93@2.1.1 | asks again by itself and fills the screen once the data are there | passed |
| SR_55@1.2.1 | TC_94@2.1.1 | asks again for the view whose answer was not there yet | passed |
| SR_62@3.1.1 | TC_102@3.1.1 | asks every question at the host its page came from | passed |
| SR_94@3.1.1 | TC_149@2.2.1 | names the csv of the tests tab after the tests | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | names the csv of the tests tab after the tests | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | holds the columns of the view and the rows the requirements tab draws | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | holds only the rows the filter boxes leave | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | names the columns of the baselines tab as the table does | passed |
| SR_26@1.2.1 | TC_54@1.1.1 | draws the rows of its table as rings, by baselines or by artifacts | passed |
| SR_41@2.1.1 | TC_77@2.1.1 | shows every entry it was given, with its name | passed |
| SR_41@2.1.1 | TC_77@2.1.1 | drops a row with no value | passed |
| SR_56@1.2.1 | TC_95@2.1.1 | is red, with the glyph white against it | passed |
| SR_56@1.2.1 | TC_95@2.1.1 | says what is wrong | passed |
| SR_44@1.2.1 | TC_82@1.1.1 | shows each item on a line of its own, and leaves an empty list out | passed |
| SR_36@2.1.1 | TC_71@2.1.1 | makes a row for every level the answer has | passed |
| SR_36@2.1.1 | TC_71@2.1.1 | counts every artifact once | passed |
| SR_36@2.1.1 | TC_71@2.1.1 | keeps the levels of one artifact | passed |
| SR_39@1.2.1 | TC_75@1.1.1 | draws the libraries as spans in time and the releases as lines | passed |
| SR_17@1.2.1 | TC_35@1.1.1 | shows the time of the three releases of the span chosen and not the other two | passed |
| SR_17@1.2.1 | TC_35@1.1.1 | keeps the bar on the span chosen when the chart is drawn anew | passed |
| SR_32@1.2.1 | TC_65@1.1.1 | stacks the open, addressed and verified clauses per release | passed |
| SR_17@1.2.1 | TC_35@1.1.1 | shows the three releases of the span chosen and not the other two | passed |
| SR_40@1.2.1 | TC_76@1.1.1 | draws subsystems, their components and their units as rings | passed |
| SR_86@1.1.1 | TC_134@1.1.1 | shows the counted test case states and colours a component by its state with the rule | passed |
| SR_85@2.1.1 | TC_131@1.2.1 | draws the requirements of a feature as a tree coloured by state | passed |
| SR_85@2.1.1 | TC_132@2.1.1 | names the features beside a requirement that does not carry the one chosen | passed |
| SR_40@1.2.1 | TC_76@1.1.1 | draws each rproject inside and its lprojects around it | passed |
| SR_26@1.2.1 | TC_54@1.1.1 | counts the baselines or the artifacts of the table, an rproject with its own | passed |
| SR_10@2.1.1 | TC_22@2.1.1 | draws a point per release with the states stacked | passed |
| SR_10@2.1.1 | TC_23@1.2.1 | says that nothing of the level carries a state | passed |
| SR_12@2.1.1 | TC_26@2.1.1 | shows the code states per library with its release | passed |
| SR_98@2.1.1 | TC_155@2.1.1 | draws the coverage as two lines in percent on the right | passed |
| SR_98@2.1.1 | TC_155@2.1.1 | draws no coverage where none is measured | passed |
| SR_93@1.1.1 | TC_148@1.1.1 | marks where the second release begins and not the first | passed |
| SR_94@3.1.1 | TC_150@2.2.1 | names the png of the tests tab after the tests | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | names the png of the tests tab after the tests | passed |
| SR_17@1.2.1 | TC_35@1.1.1 | shows the three baselines of the span chosen and not the other two | passed |
| SR_17@1.2.1 | TC_36@1.1.1 | shows the one baseline of a span of one | passed |
| SR_84@1.1.1 | TC_129@1.1.1 | shows each store with its category and a count per level | passed |
| SR_84@1.1.1 | TC_130@1.1.1 | shows a store of one level with that level alone | passed |
| SR_53@1.2.1 | TC_91@1.1.1 | takes the head back home when it is pressed | passed |
| SR_24@1.2.1 | TC_50@1.1.1 | marks the filters the tab applies, and only those | passed |
| SR_34@2.1.1 | TC_68@2.1.1 | offers the six the reporter answers, no other | passed |
| SR_35@2.1.1 | TC_69@2.1.1 | shows each work product with its store, level, kind, revision and baseline | passed |
| SR_35@2.1.1 | TC_70@2.1.1 | shows a work product no baseline holds, with the baseline empty | passed |
| SR_38@1.2.1 | TC_74@1.1.1 | shows each release and library with its start and end, a library with its release | passed |
| SR_91@1.1.1 | TC_145@1.1.1 | puts its rows in the order of the column whose header is clicked | passed |
| SR_91@1.1.1 | TC_145@1.1.1 | keeps its rows in their order whichever header is clicked | passed |
| SR_31@1.2.1 | TC_64@1.1.1 | heads the first columns standard and key | passed |
| SR_81@1.1.1 | TC_62@2.1.1 | filters a row by a part of a column, numbers among them | passed |
| SR_30@2.1.1 | TC_63@2.1.1 | shows the clauses of both standards, each with its standard, when no filter is typed | passed |
| SR_91@1.1.1 | TC_144@1.1.1 | shows only the rows holding the text of both filters, whatever its case | passed |
| SR_73@1.2.1 | TC_114@1.1.1 | puts the verification method beside the key and the title on the requirements tab | passed |
| SR_95@4.1.1 | TC_151@4.4.1 | shows a feature by its name alone | passed |
| SR_95@4.1.1 | TC_151@4.4.1 | shows a feature by its name alone | passed |
| SR_95@4.1.1 | TC_157@2.2.1 | shows the build output of each row at the object code | passed |
| SR_95@4.1.1 | TC_158@2.2.1 | shows the build output of each row at the object code | passed |
| SR_97@3.1.1 | TC_154@3.4.1 | shows the build output of each row at the object code | passed |
| SR_99@1.1.1 | TC_159@1.1.1 | shows the build output of each row at the object code | passed |
| SR_99@1.1.1 | TC_160@1.1.1 | shows no output at the source code | passed |
| SR_28@2.1.1 | TC_57@2.1.1 | shows the hazards and the system side when asked for RISK+SYS | passed |
| SR_28@2.1.1 | TC_58@2.1.1 | leaves the hazards out of SYS+SWE | passed |
| SR_87@1.1.1 | TC_137@1.1.1 | shows the hazard columns with RISK+SYS and not with SYS | passed |
| SR_88@1.1.1 | TC_139@1.1.1 | draws the first row the reporter sent | passed |
| SR_6@2.1.1 | TC_14@1.2.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | passed |
| SR_6@2.1.1 | TC_15@1.2.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | passed |
| SR_6@2.1.1 | TC_16@1.2.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | passed |
| SR_6@2.1.1 | TC_121@1.1.1 | takes the first group a cell holds: red, missing, yellow, passed, approved | passed |
| SR_83@2.1.1 | TC_124@2.1.1 | frames the level and the columns that verify it, no other | passed |
| SR_83@2.1.1 | TC_125@1.2.1 | frames the level and the columns that verify it, no other | passed |
| SR_83@2.1.1 | TC_124@2.1.1 | draws the frame on the header and the cells of the column | passed |
| SR_8@1.2.1 | TC_19@1.1.1 | draws one row per feature with the counted states of each level | passed |
| SR_9@1.2.1 | TC_21@2.1.1 | draws the maturity of three features as three groups, one per feature | passed |
| SR_13@1.2.1 | TC_27@1.1.1 | draws one row per test case with its result and the requirement it verifies | passed |
| SR_13@1.2.1 | TC_28@1.1.1 | shows the missing result in the row of a test case that has none | passed |
| SR_87@1.1.1 | TC_136@1.1.1 | shows the levels the head gives the view chosen | passed |
| SR_88@1.1.1 | TC_138@1.1.1 | leaves out a row with content on SWE levels only when SYS is chosen | passed |
| SR_89@1.1.1 | TC_140@1.1.1 | draws one row per function with the chain the reporter answers | passed |
| SR_90@1.1.1 | TC_142@1.1.1 | draws the summary row above and below the rows | passed |
| SR_90@1.1.1 | TC_143@1.1.1 | keeps the summary row the reporter answers when a column filter narrows the rows | passed |
| SR_29@2.1.1 | TC_59@2.1.1 | shows a hazard with no measure as a missing link in its column | passed |
| SR_29@2.1.1 | TC_60@2.1.1 | shows a measure that controls no requirement as a missing link in its column | passed |
| SR_29@2.1.1 | TC_61@2.1.1 | shows no missing link where each measure controls a requirement | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the requirements on the states chart of a requirement level | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the test cases on the states chart of a test case level | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the code on the states chart of the code | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the libraries on the baselines chart | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the artifacts on the artifacts chart | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the artifacts on the systems chart | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names what the components chart counts | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the requirements on the feature tree | passed |
| SR_59@1.2.1 | TC_99@1.1.1 | names the clauses on the compliance chart | passed |
| SR_56@1.2.1 | TC_95@2.1.1 | says the reporter cannot be reached for a 502 and a 504 | passed |
| SR_44@1.2.1 | TC_82@1.1.1 | says each type on a line of its own, the trace types first | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | writes the columns under their names and in their order, a line per row | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | quotes a cell holding the separator, a quote or a line break | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | writes the head alone for a table without rows | passed |
| SR_22@3.1.1 | TC_46@1.3.1 | keeps a selection the new list still has | passed |
| SR_22@3.1.1 | TC_47@2.2.1 | falls back to all, not to the first entry | passed |
| SR_22@3.1.1 | TC_47@2.2.1 | keeps all even though it is not in the list | passed |
| SR_22@3.1.1 | TC_46@1.3.1 | keeps EMPTY, which is not all | passed |
| SR_22@3.1.1 | TC_47@2.2.1 | answers all for a list that is not one | passed |
| SR_23@1.2.1 | TC_49@1.1.1 | sends a star and shows a star | passed |
| SR_22@3.1.1 | TC_46@1.3.1 | keeps the choice the new list still has | passed |
| SR_22@3.1.1 | TC_123@2.1.1 | takes the first when the choice is gone | passed |
| SR_28@2.1.1 | TC_58@2.1.1 | leaves the hazards out of SYS+SWE | passed |
| SR_28@2.1.1 | TC_57@2.1.1 | shows the hazards and the system side for RISK+SYS, not the software side | passed |
| SR_18@3.1.1 | TC_37@3.1.1 | offers every platform, then those the reporter answers, and the launches of the one chosen | passed |
| SR_18@3.1.1 | TC_37@3.1.1 | offers every launch alone where every platform is chosen | passed |
| SR_18@3.1.1 | TC_38@3.1.1 | holds one of the launches of another platform chosen, or every one with every platform | passed |
| SR_22@3.1.1 | TC_123@2.1.1 | keeps a platform the new answer has, and every one otherwise | passed |
| SR_78@3.1.1 | TC_39@3.2.1 | offers every one, then the ones the reporter answers in its order | passed |
| SR_63@2.1.1 | TC_103@2.1.1 | writes an error and a warning each with its time and its cause | passed |
| SR_63@2.1.1 | TC_103@2.1.1 | write to the console through log.js alone | passed |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out a picture on every tab that draws a chart | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out a csv in the table view of every tab that has one | passed |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out their picture in the chart view | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out the csv of projects in the table view and its picture in the chart view | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out both on testcases | passed |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out both on testcases | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | in the requirements and tests tables, every one and the view | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | in their charts, no release and no library, and no view | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | in the maturity table every one and the view, in its chart no view | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | on the components tab, the subsystem and the library | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | on the baselines tab, the organization and the two projects | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | on the artifacts tab, the organization and the two projects | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | on the brand screen, none | passed |
| SR_3@1.2.1 | TC_8@1.1.1 | finds the column of each kind for a requirement column | passed |
| SR_24@1.2.1 | TC_51@1.1.1 | marks the release for the table and not for the chart | passed |
| SR_92@1.1.1 | TC_146@1.1.1 | does not load again with the same filters, and does with others | passed |
| SR_96@1.1.1 | TC_152@1.1.1 | counts the key as a filter, and not the level a key arrives at | passed |
| SR_52@2.1.1 | TC_90@2.1.1 | hints at the tabs on the brand screen, and at the magnifier when the filters changed | passed |
| SR_46@3.1.1 | TC_84@1.3.1 | hands out a csv and a picture | passed |
| SR_47@1.2.1 | TC_85@1.1.1 | hands out a csv and a picture | passed |
| SR_76@1.1.1 | TC_116@1.1.1 | asks for the counted states of the object code per release and library | passed |
| SR_27@1.2.1 | TC_55@1.1.1 | offers the units of the chosen component, of every one for the star | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | names a file of a tab trace and the label of the tab | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | puts what the tab shows one of in the name | passed |
| SR_94@3.1.1 | TC_156@2.1.1 | names every tab with a csv after its label | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | carries every key the route reads | passed |
| SR_20@2.2.1 | TC_41@1.1.1 | sends function and feature | passed |
| SR_20@2.2.1 | TC_42@1.1.1 | sends no key for a value not chosen | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | carries every key the requirements route reads | passed |
| SR_96@1.1.1 | TC_152@1.1.1 | is sent where one is named, and only then | passed |
| SR_4@1.2.1 | TC_9@1.1.1 | are sent only when switched on | passed |
| SR_4@1.2.1 | TC_10@1.1.1 | are sent only when switched on | passed |
| SR_5@1.2.1 | TC_12@1.1.1 | are sent only when the keys are switched on | passed |
| SR_5@1.2.1 | TC_13@1.1.1 | are sent only when the keys are switched on | passed |
| SR_20@2.2.1 | TC_42@1.1.1 | sends the star through untouched | passed |
| SR_20@2.2.1 | TC_41@1.1.1 | sends the chosen priority where the band offers one | passed |
| SR_20@2.2.1 | TC_42@1.1.1 | sends every function and every feature as a star | passed |
| SR_77@1.1.1 | TC_117@1.1.1 | sends function, feature, priority and safety from the two urls of the feature tab | passed |
| SR_20@2.2.1 | TC_42@1.1.1 | sends no priority where none is chosen | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | sends neither release nor library | passed |
| SR_25@1.2.1 | TC_52@1.1.1 | carries the launch, the platform and the stream of the band | passed |
| SR_20@2.2.1 | TC_41@1.1.1 | carries the feature and the priority of the band | passed |
| SR_25@1.2.1 | TC_52@1.1.1 | carries the feature and the priority of the band | passed |
| SR_19@2.1.1 | TC_40@2.1.1 | carries the feature and the priority of the band | passed |
| SR_20@2.2.1 | TC_42@1.1.1 | sends the star through untouched to the states route | passed |
| SR_20@2.2.1 | TC_41@1.1.1 | is sent | passed |
| SR_20@2.2.1 | TC_42@1.1.1 | is not sent when nothing is chosen | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | carries every key the feature tree route reads | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | sends the organization and the two projects, and no release or library | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | sends for the baselines the organization and the two projects, and no release or library | passed |
| SR_16@2.1.1 | TC_33@2.1.1 | sends the release, the subsystem, the library, and the kind | passed |
| SR_26@1.2.1 | TC_54@1.1.1 | counts the delivery the code tab shows | passed |
| SR_20@2.2.1 | TC_41@1.1.1 | goes with the requirements table and the chart of states | passed |
| SR_25@1.2.1 | TC_52@1.1.1 | goes with the requirements table and the chart of states | passed |
| SR_19@2.1.1 | TC_40@2.1.1 | goes with the requirements table and the chart of states | passed |
| SR_33@1.2.1 | TC_66@1.1.1 | goes with every url whose route reads a head | passed |
| SR_27@1.2.1 | TC_55@1.1.1 | travel with the table and the chart where they are handed over | passed |
| SR_27@1.2.1 | TC_56@1.1.1 | travel with the table and the chart where they are handed over | passed |
| SR_20@2.2.1 | TC_43@1.1.1 | carry none of the narrowings they are not narrowed by | passed |
| SR_16@2.1.1 | TC_122@1.1.1 | goes as the star on every url that carries the subsystem | passed |
| SR_42@3.2.1 | TC_78@1.3.1 | shows a build that stamped none as unknown, not as vunknown | passed |
| SR_42@3.2.1 | TC_80@3.2.1 | shows a time of build the reporter does not answer as unknown, not left out | passed |

## Deviations

`<empty>`

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_1@1.2.1 | TC_1@1.1.1 | draft | - | - |
| SR_1@1.2.1 | TC_2@1.1.1 | draft | - | - |
| SR_1@1.2.1 | TC_3@1.1.1 | draft | - | - |
| SR_4@1.2.1 | TC_11@1.1.1 | obsolete | - | - |
| SR_7@1.2.1 | TC_17@1.1.1 | approved | - | - |
| SR_7@1.2.1 | TC_18@1.1.1 | approved | - | - |
| SR_14@1.2.1 | TC_29@1.1.1 | draft | - | - |
| SR_14@1.2.1 | TC_30@1.1.1 | draft | - | - |
| SR_21@1.2.1 | TC_44@1.1.1 | approved | - | - |
| SR_21@1.2.1 | TC_45@1.1.1 | approved | - | - |
| SR_37@1.2.1 | TC_72@1.1.1 | approved | - | - |
| SR_37@1.2.1 | TC_73@1.1.1 | approved | - | - |
| SR_43@1.2.1 | TC_81@1.1.1 | draft | - | - |
| SR_45@1.2.1 | TC_83@1.1.1 | approved | - | - |
| SR_48@1.2.1 | TC_86@1.1.1 | approved | - | - |
| SR_49@1.2.1 | TC_87@1.1.1 | draft | - | - |
| SR_50@1.2.1 | TC_88@1.1.1 | approved | - | - |
| SR_51@1.2.1 | TC_89@1.1.1 | approved | - | - |
| SR_58@1.2.1 | TC_98@1.1.1 | approved | - | - |
| SR_60@1.2.1 | TC_100@1.1.1 | approved | - | - |
| SR_61@2.1.1 | TC_101@2.1.1 | approved | - | - |
| SR_64@2.1.1 | TC_104@3.1.1 | approved | - | - |
| SR_82@1.1.1 | TC_105@1.2.1 | approved | - | - |
| SR_65@1.2.1 | TC_106@1.1.1 | draft | - | - |
| SR_66@1.2.1 | TC_107@2.1.1 | approved | - | - |
| SR_67@1.2.1 | TC_108@1.1.1 | approved | - | - |
| SR_68@1.2.1 | TC_109@1.1.1 | approved | - | - |
| SR_69@1.2.1 | TC_110@1.1.1 | approved | - | - |
| SR_70@1.2.1 | TC_111@1.1.1 | approved | - | - |
| SR_71@1.2.1 | TC_112@1.1.1 | approved | - | - |
| SR_72@1.2.1 | TC_113@1.1.1 | draft | - | - |
| SR_74@1.2.1 | TC_115@1.1.1 | draft | - | - |
| SR_79@1.1.1 | TC_118@1.1.1 | approved | - | - |
| SR_79@1.1.1 | TC_119@1.1.1 | approved | - | - |
| SR_80@1.1.1 | TC_120@1.1.1 | approved | - | - |
| SR_65@1.2.1 | TC_126@1.1.1 | draft | - | - |
| SR_82@1.1.1 | TC_127@1.1.1 | approved | - | - |
| SR_62@2.1.1 | TC_128@1.1.1 | obsolete | - | - |
| SR_89@1.1.1 | TC_141@2.1.1 | approved | shows the reporter | no test result |
| SR_56@1.2.1 | TC_96@2.1.1 | approved | says the reporter | no test result |
| SR_57@1.2.1 | TC_97@2.1.1 | approved | is the reporter | no test result |
| SR_24@1.2.1 | TC_51@1.1.1 | approved | on the organization | no test result |
| SR_92@1.1.1 | TC_146@1.1.1 | approved | loads a tab | no test result |
| SR_16@2.1.1 | TC_33@2.1.1 | approved | are the roots | no test result |
| SR_42@3.2.1 | TC_79@3.2.1 | approved | shows a stamped build as its counter, with the api | no test result |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #252 | testreport 43c5439 |
| 2.1.1 | 2026-12-16 | P051.1 | #286 | testreport 5495d6f |
| 3.1.1 | 2026-12-19 | P0511.0 | #336 | testreport 0a6ca7c |
| 4.1.1 | 2026-12-21 | P052.0 | #380 | testreport f7d0f1c |
| 5.1.1 | 2026-12-24 | P0521.0 | #445 | testreport c0f21d6 |
| 6.1.1 | 2026-12-28 | P053.0 | #546 | testreport c0f21d6 |
