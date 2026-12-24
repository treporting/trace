# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P0521.0
- Commit: 3e24608
- Date: 2026-12-24
- Operating system: linux/amd64
- Runner: GitHub Actions 1000019831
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
| SR_1@3.1.1 | TC_1@1.3.1 | a request for the trace from a requirement level: one row per requirement of that level, each with the objects linked below it on every level of the head down to the test results | obsolete |
| SR_1@3.1.1 | TC_2@1.3.1 | a request for the trace from a hazard: one row per hazard, with its measures and the requirements and test results below them | obsolete |
| SR_1@3.1.1 | TC_3@2.2.1 | a request for the trace from a test case level: one row per test case of that level, with its test results and the requirement it was written for with what is linked below that | obsolete |
| SR_1@4.1.1 | TC_4@1.4.1 | an object linked to no object of the level asked for: the trace has no row for it | approved |
| SR_2@1.1.2 | TC_5@1.1.1 | a request that names a level by its key as the head of the project names it: the trace starts at that level | obsolete |
| SR_2@1.1.2 | TC_6@2.1.1 | negative case: a request that names a level by its name instead of its key: the reporter refuses it with the reason | obsolete |
| SR_2@1.1.2 | TC_7@2.1.1 | negative case: a request that names a key the head of the project does not hold: the reporter refuses it with the reason | obsolete |
| SR_3@3.1.1 | TC_8@2.2.1 | a request that asks for the levels above: each row names the objects above its object on each level up to the roots, each with its state and its tests and test results | obsolete |
| SR_3@3.1.1 | TC_9@2.2.1 | a request that does not ask for the levels above: no row names a requirement above its object | obsolete |
| SR_4@1.1.2 | TC_10@1.1.1 | a request that asks for the keys: each cell names the keys of its objects, each with its state | obsolete |
| SR_4@1.1.2 | TC_11@1.1.1 | a request that does not ask for the keys: no cell names a key | obsolete |
| SR_5@3.1.1 | TC_12@2.1.1 | a request that does not ask for the keys: each cell gives the count per state the storage hands, unchanged, and the count of each gap the storage marks there | obsolete |
| SR_5@3.1.1 | TC_13@1.2.1 | a request that asks for the keys: no cell gives a count per state | obsolete |
| SR_11@1.2.1 | TC_14@1.1.1 | a requirement of the release whose test case has a passed test result: it is not in the answer | approved |
| SR_11@1.2.1 | TC_15@1.1.1 | a requirement of the release whose test cases have only failed test results: it is in the answer | approved |
| SR_11@1.2.1 | TC_16@1.1.1 | a requirement of the release with no test result at all: it is in the answer | approved |
| SR_11@1.2.1 | TC_17@1.1.1 | a requirement verified by a passed test result in another release only: it is in the answer of this release | approved |
| SR_12@2.1.1 | TC_18@1.2.1 | a release with two features: the answer has one row per feature, with the states of the objects below it counted on each level | obsolete |
| SR_12@2.1.1 | TC_19@2.1.1 | an object below two features: it is counted once, in the row named after both | obsolete |
| SR_12@2.1.1 | TC_20@1.2.1 | a feature with no object below it on a level: its count on that level is zero, not missing | obsolete |
| SR_15@1.2.1 | TC_21@1.1.1 | a requirement assigned to a person that has no implementation: it is answered under that person | draft |
| SR_15@1.2.1 | TC_22@1.1.1 | a requirement assigned to a person that has no test case: it is answered under that person | draft |
| SR_15@1.2.1 | TC_23@1.1.1 | a requirement assigned to a person that has an implementation and a test case: it is not answered | draft |
| SR_18@1.2.1 | TC_24@1.1.1 | a release and a narrowing: the states count exactly the objects the trace of that release answers under the same narrowing | obsolete |
| SR_18@1.2.1 | TC_25@1.1.1 | an object the narrowing leaves out of the trace: the states do not count it | obsolete |
| SR_19@1.1.2 | TC_26@1.1.1 | a request that names an organization, a project, one subsystem and a baseline: every object answered belongs to that scope | approved |
| SR_19@1.1.2 | TC_27@1.1.1 | two projects with a requirement of the same key: a request for one project answers only its own | approved |
| SR_20@2.1.1 | TC_28@2.1.1 | a request that names every subsystem (`*`): answered with every subsystem in the newest library it delivered in the release | approved |
| SR_20@2.1.1 | TC_29@1.2.1 | a request that names one subsystem: the reporter answers it | approved |
| SR_21@1.1.2 | TC_30@1.1.1 | a narrowing by a feature: the answer holds the objects that carry that feature | obsolete |
| SR_21@1.1.2 | TC_31@1.1.1 | a narrowing by a feature that is the prefix of another feature: the answer holds no object that carries only the longer one | obsolete |
| SR_21@1.1.2 | TC_32@1.1.1 | an object that carries two functions: a narrowing by either finds it | obsolete |
| SR_21@1.1.2 | TC_33@1.1.1 | a narrowing by a safety class no object carries: the answer is empty | obsolete |
| SR_22@1.1.2 | TC_34@1.1.1 | a narrowing by a platform and a launch: the requirements answered carry that platform and launch, on the level the trace starts at and on every level below | obsolete |
| SR_22@1.1.2 | TC_35@1.1.1 | a narrowing by a platform and a stream: the test cases and test results answered carry that platform and stream | obsolete |
| SR_22@1.1.2 | TC_36@1.1.1 | a requirement of another platform below one of the platform asked for: it is not answered | obsolete |
| SR_23@2.1.1 | TC_37@1.2.1 | a narrowing `*` for every narrowing: the answer is the same as for a request with no narrowing | obsolete |
| SR_23@1.1.2 | TC_38@1.1.1 | a narrowing with no value for every narrowing: the answer is the same as for a request with no narrowing | obsolete |
| SR_24@1.2.1 | TC_39@1.1.1 | a request narrowed by a feature: its counted states count only the objects its table holds | approved |
| SR_24@1.2.1 | TC_40@1.1.1 | the same request without the narrowing: its counted states count the objects of the whole scope | approved |
| SR_25@1.2.1 | TC_41@1.1.1 | a scope: the answer lists its organizations, projects, subsystems, releases and libraries, each once | draft |
| SR_25@1.2.1 | TC_42@1.1.1 | a scope whose objects carry a function twice: the function is listed once | draft |
| SR_25@1.2.1 | TC_43@1.1.1 | a scope: the functions, features, priorities, safety classes, platforms, launches and streams listed are those its objects carry, and no other | draft |
| SR_26@2.1.1 | TC_44@2.1.1 | a project of three releases: the view over time answers all three, each with its start, its end and its release, in the order they started | approved |
| SR_26@2.1.1 | TC_45@2.1.1 | a level delivered per library: the view over time answers one entry per library of the project | approved |
| SR_27@1.3.1 | TC_46@1.1.1 | a narrowing that leaves out objects of the scope: the table says how many it left out | approved |
| SR_27@1.3.1 | TC_47@1.1.1 | a request with no narrowing: the table says it left out none | approved |
| SR_28@2.1.1 | TC_48@2.1.1 | a configuration asked for with a scope: the answer names that scope | approved |
| SR_28@2.1.1 | TC_49@1.2.1 | a request that names no release (`*`): the answer names the release it answered from | approved |
| SR_29@2.1.1 | TC_50@1.2.1 | a requirement whose parent has safety class B and which carries none: it is answered with safety class B | obsolete |
| SR_29@2.1.1 | TC_51@1.2.1 | a requirement with two parents of safety class A and C: it is answered with safety class C | obsolete |
| SR_29@2.1.1 | TC_52@1.2.1 | a requirement whose own safety class is set: it is answered with its own | obsolete |
| SR_30@3.1.1 | TC_53@1.3.1 | a requirement that carries no function, feature or priority, below one that does: it is answered with those of its parent | approved |
| SR_30@3.1.1 | TC_54@1.3.1 | a test result two levels below a requirement with a feature: it is answered with that feature | approved |
| SR_31@2.1.1 | TC_55@1.2.1 | a requirement with two parents of platform 1 and platform 2: it is answered with both platforms | obsolete |
| SR_31@2.1.1 | TC_56@1.2.1 | a requirement with one parent of launch L1: it is answered with launch L1 | obsolete |
| SR_35@1.2.1 | TC_57@1.1.1 | a clause addressed by two requirements of different levels: the answer names both, each with its level | approved |
| SR_35@1.2.1 | TC_58@1.1.1 | a clause no requirement addresses: the answer names no requirement for it | approved |
| SR_36@1.2.1 | TC_59@1.1.1 | a clause none of whose requirements is in the release: its state is open | approved |
| SR_36@1.2.1 | TC_60@1.1.1 | a clause whose requirements in the release all have a passed test result: its state is verified | approved |
| SR_36@1.2.1 | TC_61@1.1.1 | a clause one of whose requirements in the release has no passed test result: its state is addressed | approved |
| SR_36@1.2.1 | TC_62@1.1.1 | a clause one of whose requirements is in the release with a passed test result and another is not in the release: its state is verified | approved |
| SR_37@1.2.1 | TC_63@1.1.1 | a release with one clause of each state: the counts are one open, one addressed and one verified | approved |
| SR_37@1.2.1 | TC_64@1.1.1 | two releases: each counts its own clauses only | approved |
| SR_38@2.1.1 | TC_65@1.2.1 | the same data set asked for in ASPICE and in DO-178C: the levels are named as each model names them, the objects are the same | approved |
| SR_38@2.1.1 | TC_66@1.2.1 | a request in ASPICE: no level is named in the vocabulary of another model | approved |
| SR_39@1.2.1 | TC_67@1.1.1 | a model that has no level between two levels of the data set: that level is left out, and the trace still reaches the level below it | obsolete |
| SR_39@1.2.1 | TC_68@1.1.1 | a model that has every level of the data set: no level is left out | obsolete |
| SR_40@3.1.1 | TC_69@2.2.1 | a request for each of automotive, airborne, railway, medical, industrial and software: the reporter answers it | approved |
| SR_40@3.1.1 | TC_70@2.2.1 | negative case: a request for a model not in the list: the reporter refuses it with the reason | approved |
| SR_41@2.1.1 | TC_71@2.1.1 | a project whose data set holds a head of its own: the answer names the levels of that head | obsolete |
| SR_41@2.1.1 | TC_72@2.1.1 | a project whose data set holds no head: the answer names the levels of ASPICE | obsolete |
| SR_42@2.1.1 | TC_73@2.1.1 | a project with three work products: the list holds each once, with its revision, baseline, level, kind and store | approved |
| SR_42@2.1.1 | TC_74@1.2.1 | a work product kept in two places of the baseline: it is listed once | obsolete |
| SR_43@1.2.1 | TC_75@1.1.1 | two projects with a baseline of the same name: each counts only its own work products | approved |
| SR_43@1.2.1 | TC_76@1.1.1 | one project with one baseline: the count is that of its work products | approved |
| SR_44@1.2.1 | TC_77@1.1.1 | two baselines, the second with an object added, one removed and one changed: the answer names each as added, removed and changed | approved |
| SR_44@1.2.1 | TC_78@1.1.1 | two baselines with the same content: the answer names no object and no document | approved |
| SR_44@1.2.1 | TC_79@1.1.1 | a document changed between two baselines: it is named as changed | approved |
| SR_45@2.1.1 | TC_80@1.2.1 | a project with two releases and three libraries: each is listed with its start and end, each library with its release, in the order they were delivered | approved |
| SR_45@2.1.1 | TC_81@1.2.1 | a library delivered into no release: it is listed with no release, not dropped | approved |
| SR_46@1.2.1 | TC_82@1.1.1 | a project with two subsystems, each with components and units: the answer names each subsystem with its components and their units | approved |
| SR_46@1.2.1 | TC_83@1.1.1 | a subsystem with no component: the answer names it with none | approved |
| SR_47@1.1.2 | TC_84@1.1.1 | a request on the code narrowed to a component: the answer holds only the code of that component | obsolete |
| SR_47@1.1.2 | TC_85@1.1.1 | a request on the code narrowed to a unit: the answer holds only the code of that unit | obsolete |
| SR_47@1.1.2 | TC_86@2.1.1 | negative case: a request on the code narrowed to a component that does not exist: the answer is empty | obsolete |
| SR_48@1.2.1 | TC_87@1.1.1 | a reporter built with a revision and a time stamped: it answers that revision and that time | approved |
| SR_48@1.2.1 | TC_88@1.1.1 | a reporter built with no revision stamped: it answers unknown, not an empty value | approved |
| SR_49@1.2.1 | TC_89@1.1.1 | a reporter that answers from a data set: it answers the name of that data set | approved |
| SR_49@1.2.1 | TC_90@1.1.1 | the same reporter in another mode: it answers the name of the data set of that mode | approved |
| SR_50@2.1.1 | TC_91@2.1.1 | an object whose state the data set does not give: counted in no state, never as passed | approved |
| SR_50@1.2.1 | TC_92@1.1.1 | an object whose state is empty: it is answered as empty, not as unknown | obsolete |
| SR_50@2.1.1 | TC_93@2.1.1 | a count of objects of unknown state: none of them counted as passed | approved |
| SR_51@1.2.1 | TC_94@1.1.1 | the same request twice to the same data set, revision and build: both answers are equal byte for byte | obsolete |
| SR_51@1.2.1 | TC_95@1.1.1 | the same request to a data set of another revision: the answer names the other revision | obsolete |
| SR_52@3.1.1 | TC_96@1.3.1 | a storage that hands the rows in a different order on two reads: both answers list them in the same order | approved |
| SR_52@3.1.1 | TC_97@1.3.1 | a list answered: its order is the one the reporter defines for it, not the one of the storage | approved |
| SR_53@1.2.1 | TC_98@1.1.1 | every kind of request run against a data set: the data set is the same afterwards as before | obsolete |
| SR_53@1.2.1 | TC_99@2.1.1 | negative case: a request refused with a reason: the data set is the same afterwards as before | obsolete |
| SR_54@1.2.1 | TC_100@1.1.1 | a data set marked complete: every answer says complete | draft |
| SR_54@1.2.1 | TC_101@1.1.1 | a data set marked incomplete: every answer says incomplete | draft |
| SR_54@1.2.1 | TC_102@1.1.1 | a data set marked unverified: every answer says unverified | draft |
| SR_55@2.1.1 | TC_103@2.1.1 | a data set of known size: the version gives the number of requirements, test cases, test procedures, test results, hazards, normatives, code and artifacts it holds | obsolete |
| SR_55@2.1.1 | TC_104@1.2.1 | a data set with no hazards: the number of hazards is zero, not left out | obsolete |
| SR_56@3.1.1 | TC_105@1.3.1 | a reporter started with one mode: it answers from that mode | approved |
| SR_56@3.1.1 | TC_106@2.2.1 | negative case: a reporter started with two modes: it does not start, and says why | approved |
| SR_56@3.1.1 | TC_107@2.2.1 | a reporter started with no mode: it answers from generated data of the preset tiny | approved |
| SR_57@2.1.1 | TC_108@1.2.1 | a reporter in the mode database: it answers a request from the data set in the database server | obsolete |
| SR_57@2.1.1 | TC_109@2.2.1 | negative case: a reporter in the mode database whose server cannot be reached: it answers the request as not available | obsolete |
| SR_58@2.1.1 | TC_110@1.2.1 | a reporter in the mode database with the reporter: it answers a request from the data set in that database | approved |
| SR_59@2.1.1 | TC_111@1.2.1 | a reporter in the mode file: it answers a request from the data file | obsolete |
| SR_59@2.1.1 | TC_112@2.2.1 | negative case: a reporter in the mode file whose file cannot be read: it answers the request as not available | obsolete |
| SR_60@2.1.1 | TC_113@1.2.1 | a reporter in the mode memory started twice with the same size: both answer the same request the same | obsolete |
| SR_60@2.1.1 | TC_114@1.2.1 | a reporter in the mode memory started with two different sizes: the counts of the two data sets differ | obsolete |
| SR_61@2.1.1 | TC_115@1.2.1 | the same request to the reporter in each mode, on the same content: the answers have the same form | obsolete |
| SR_61@2.1.1 | TC_116@1.2.1 | the same request to the reporter in each mode, on the same content: the answers have the same rows | obsolete |
| SR_62@1.1.2 | TC_117@2.1.1 | negative case: a request that lacks the project: the reporter refuses it and names the parameter project | approved |
| SR_62@1.1.2 | TC_118@1.1.1 | a request with every parameter it needs: the reporter answers it | approved |
| SR_63@2.1.1 | TC_119@3.1.1 | negative case: a request with a parameter the reporter does not know: it refuses it with the reason, and reads no objects | approved |
| SR_63@2.1.1 | TC_120@3.1.1 | negative case: a request with a value the reporter cannot answer: it refuses it with the reason, and reads no objects | approved |
| SR_64@1.1.2 | TC_121@2.1.1 | negative case: a request while the data set is still being filled: the reporter answers not available and says that the data are not there yet | approved |
| SR_64@1.1.2 | TC_122@1.1.1 | the same request once the data set is filled: the reporter answers it | approved |
| SR_65@1.1.2 | TC_123@2.1.1 | negative case: a request whose data source cannot be read: the reporter answers not available with the reason, not an empty answer | approved |
| SR_65@1.1.2 | TC_124@1.1.1 | a request whose data source can be read and holds no matching data: the reporter answers an empty answer, not not available | approved |
| SR_66@1.2.1 | TC_125@1.1.1 | a running reporter whose data are there: it answers that it runs | approved |
| SR_66@1.2.1 | TC_126@1.1.1 | a running reporter whose data are not there yet: it answers that it runs | approved |
| SR_67@1.2.1 | TC_127@2.1.1 | negative case: a request whose read of the data fails: the record holds the time, the request and the error the source gave | approved |
| SR_67@1.2.1 | TC_128@1.1.1 | a warning at start: the record holds its time and its cause | approved |
| SR_68@2.1.1 | TC_129@2.1.1 | a reporter started with only the options it takes: it starts and answers | approved |
| SR_69@2.1.1 | TC_130@1.2.1 | a table asked for as JSON: the answer is JSON | approved |
| SR_69@2.1.1 | TC_131@2.1.1 | the same table asked for as CSV: the answer is CSV with the same content as the JSON | approved |
| SR_69@2.1.1 | TC_132@2.1.1 | negative case: a table asked for in a format other than JSON and CSV: the reporter refuses it with the reason | approved |
| SR_70@1.2.1 | TC_133@1.1.1 | the records of a scope asked for: every record of the scope is in the answer, each with its history | draft |
| SR_70@1.2.1 | TC_134@1.1.1 | a record changed twice: the answer holds both changes in its history | draft |
| SR_71@1.2.1 | TC_135@1.1.1 | two views chosen for a report: the document holds their tables and charts | approved |
| SR_71@1.2.1 | TC_136@1.1.1 | the document opened without treporting running: its tables and charts are readable | approved |
| SR_72@1.2.1 | TC_137@1.1.1 | a report: it names the data set, the revision and the build it was made from | draft |
| SR_72@1.2.1 | TC_138@1.1.1 | two reports from two revisions: each names its own | draft |
| SR_73@1.2.1 | TC_139@1.1.1 | a report: it names how many objects of each kind it was made from | approved |
| SR_73@1.2.1 | TC_140@1.1.1 | a report of a narrowed view: it names the counts of the narrowed objects, not of the whole data set | approved |
| SR_74@1.2.1 | TC_141@2.1.1 | negative case: a request that carries no identity of a user: the reporter refuses it | approved |
| SR_74@1.2.1 | TC_142@1.1.1 | a request that carries the identity of a user: the reporter does not refuse it for its identity | draft |
| SR_75@1.2.1 | TC_143@1.1.1 | a user whose role grants a request: the reporter answers it | draft |
| SR_75@1.2.1 | TC_144@2.1.1 | negative case: a user whose role does not grant a request: the reporter refuses it | approved |
| SR_76@1.2.1 | TC_145@1.1.1 | a user whose role grants one project: the reporter answers the data of that project | draft |
| SR_76@1.2.1 | TC_146@2.1.1 | negative case: the same user asking for another project: the reporter answers none of its data | approved |
| SR_77@1.2.1 | TC_147@1.1.1 | a role allowed to see the record of users: the reporter answers the record | draft |
| SR_77@1.2.1 | TC_148@2.1.1 | negative case: a role not allowed to see the record of users: the reporter refuses it | approved |
| SR_78@1.2.1 | TC_149@1.1.1 | a report produced: the record holds who produced it, when, from which data set and revision, and with which parameters | draft |
| SR_78@1.2.1 | TC_150@1.1.1 | two reports with different parameters: the record holds each with its own parameters | draft |
| SR_79@1.2.1 | TC_151@1.1.1 | two reports: each has an identity of its own | draft |
| SR_79@1.2.1 | TC_152@1.1.1 | two reports from the same data: their fingerprints are equal; from different data: they differ | draft |
| SR_80@1.2.1 | TC_153@1.1.1 | a user action that a purpose set needs: it is recorded | draft |
| SR_80@1.2.1 | TC_154@1.1.1 | a user action that no purpose set needs: it is not recorded | draft |
| SR_85@1.2.1 | TC_155@1.1.1 | a request with no process reference model: the chain is the one of ASPICE with 20 steps | obsolete |
| SR_85@1.2.1 | TC_156@1.1.1 | a request with a process reference model: the chain is the longest of that model, with a level each for source code and object code coverage | obsolete |
| SR_87@1.2.1 | TC_157@1.1.1 | a release with no object on a level of the chain: that step is left out of the chain | approved |
| SR_87@1.2.1 | TC_158@1.1.1 | a release with objects on every level of the chain: no step is left out | approved |
| SR_88@1.2.1 | TC_159@1.1.1 | a maturity answered: it names the chain it used and the steps it left out | approved |
| SR_88@1.2.1 | TC_160@1.1.1 | a report with a maturity: it names the chain it used and the steps it left out | approved |
| SR_89@2.1.1 | TC_161@1.2.1 | data of two features: the answer has one group per feature | obsolete |
| SR_89@2.1.1 | TC_162@2.1.1 | an object of two features: it is in the group named after both, in neither of the two alone | obsolete |
| SR_90@2.1.1 | TC_163@2.1.1 | a data set of each size, e.g. small, medium, large: the reporter answers every request | approved |
| SR_90@1.2.1 | TC_164@1.1.1 | a data set of size medium: the reporter answers every request | obsolete |
| SR_91@2.1.1 | TC_165@2.1.1 | each request of a view on a data set of each size, e.g. small, medium, large: it is answered within the share of the time given for its size that falls to the reporter | approved |
| SR_91@2.1.1 | TC_166@2.1.1 | the slowest request of a view on a data set of each size, e.g. small, medium, large: it is answered within that share | approved |
| SR_92@1.2.1 | TC_167@1.1.1 | a reporter started: it answers from its data within the time given | approved |
| SR_93@2.1.1 | TC_168@2.1.1 | a reporter answering from a data file of each size, e.g. small, medium, large: it stays within the memory and the processor time given for that size | approved |
| SR_93@2.1.1 | TC_169@2.1.1 | a reporter answering from data in memory of each size, e.g. small, medium, large: it stays within the memory and the processor time given for that size | approved |
| SR_94@1.2.1 | TC_170@1.1.1 | the number of users given, each sending a request at once: each request is answered within the share of the time given that falls to the reporter | approved |
| SR_94@1.2.1 | TC_171@1.1.1 | one user alone: the request is answered within the same share | approved |
| SR_95@1.2.1 | TC_172@1.1.1 | a request to a licensed feature on an installation with its licence: the reporter answers it | approved |
| SR_95@1.2.1 | TC_173@2.1.1 | negative case: a request to a licensed feature on an installation without its licence: the reporter refuses it with the reason | approved |
| SR_95@1.2.1 | TC_174@1.1.1 | a request to a feature that needs no licence on an installation without a licence: the reporter answers it | approved |
| SR_96@1.2.1 | TC_175@1.1.1 | an installation licensed for two features: the reporter answers those two | approved |
| SR_96@1.2.1 | TC_176@2.1.1 | negative case: an installation licensed for no feature: the reporter answers none | approved |
| SR_97@2.1.1 | TC_177@2.1.1 | a reporter built from a library of trace: its revision answers that library | approved |
| SR_98@1.2.1 | TC_178@1.1.1 | the container of the reporter: it holds the licence text and the notice of every component it contains | approved |
| SR_99@2.1.1 | TC_179@1.2.1 | an object whose value as read is `im Review` and whose mapped value is `review`: it is answered and counted as review | approved |
| SR_99@2.1.1 | TC_180@2.1.1 | an object with no mapped value: counted in no state, not by its value as read | approved |
| SR_100@2.1.1 | TC_181@2.1.1 | an object answered whole: its value as read stands under its own name, e.g. status | obsolete |
| SR_100@2.1.1 | TC_182@2.1.1 | an object answered whole: its mapped value stands beside it under the name with an m in front, e.g. mstatus | obsolete |
| SR_101@1.2.1 | TC_183@1.1.1 | a data set with a child of a lower safety class than its parent and no decomposition: the report names it as a finding | draft |
| SR_101@1.2.1 | TC_184@1.1.1 | a data set that breaks no rule: the report names no finding | draft |
| SR_101@1.2.1 | TC_185@1.1.1 | a data set analysed: it is the same afterwards as before | draft |
| SR_102@1.2.1 | TC_186@1.1.1 | a finding of plausibility: it is answered with its rule and its objects | approved |
| SR_102@1.2.1 | TC_187@1.1.1 | two findings of the same rule: each is answered with its own objects | approved |
| SR_103@1.2.1 | TC_188@1.1.1 | an evaluated finding of the customer: it is answered as evaluated, with by whom and where it is written | draft |
| SR_103@1.2.1 | TC_189@1.1.1 | a finding of the customer not evaluated: it is answered as open | draft |
| SR_104@1.2.1 | TC_190@1.1.1 | a requirement with the verification method test: it is answered with test | obsolete |
| SR_104@1.2.1 | TC_191@1.1.1 | a requirement with no verification method: it is answered with none, as unknown | obsolete |
| SR_105@1.2.1 | TC_192@1.1.1 | a work product with two reviews: it is answered with its status, who approved it and when, and both reviews in their order, each with its criteria, result per criterion, reviewer, time, revision reviewed and change since the review before | draft |
| SR_105@1.2.1 | TC_193@1.1.1 | a work product with no review: it is answered with its status and no review | draft |
| SR_106@1.2.1 | TC_194@1.1.1 | a review of revision 1 of a work product whose revision is now 2: it is not counted for revision 2 | approved |
| SR_106@1.2.1 | TC_195@1.1.1 | a review of revision 2 of a work product whose revision is 2: it is counted | approved |
| SR_108@2.1.1 | TC_196@2.1.1 | PUT /configuration with release `*`: the reporter answers with the newest release of the project; a request with library `*`: from the newest library each lproject delivered in that release | approved |
| SR_108@2.1.1 | TC_197@1.2.1 | a request that names a release: the reporter answers from that release | approved |
| SR_111@1.1.1 | TC_198@2.1.1 | negative case: a request with release `*` on a route that answers one release: refused with the reason | approved |
| SR_1@3.1.1 | TC_199@1.2.1 | a request for the trace from the code: one row per function, with the requirement it implements and the levels above it up to the top, each with its tests and test results | obsolete |
| SR_3@3.1.1 | TC_200@2.1.1 | a requirement controlled by a measure: its row names the measure and its hazard where the request asks for the levels above, and neither where it does not | obsolete |
| SR_42@2.1.1 | TC_201@1.1.1 | a work product no baseline holds: listed, without a baseline | approved |
| SR_50@2.1.1 | TC_202@1.1.1 | a reporter built without its revision: its version answers the revision as unknown | approved |
| SR_56@3.1.1 | TC_203@1.2.1 | a reporter started with generated data and a file: it writes the data into the file and answers from the generated data | approved |
| SR_61@3.1.1 | TC_204@1.2.1 | a reporter reading a database: its configuration offers no processes, and a request that names a process is answered with the head of the project, as one that names none | approved |
| SR_97@2.1.1 | TC_205@1.1.1 | a reporter built from a commit no library holds: its revision answers that commit | approved |
| SR_109@2.1.1 | TC_206@3.1.1 | negative case: a request to an operation rest-api-trace.json does not name, e.g. GET /favicon.ico: the reporter offers none | approved |
| SR_109@2.1.1 | TC_207@2.1.1 | each operation of rest-api-trace.json: it reads exactly the query keys rest-api-trace.json names for it | approved |
| SR_3@3.1.1 | TC_208@1.1.1 | a table entered at a measure, asking for the levels above: each row names the hazard above its measure | obsolete |
| SR_1@3.1.1 | TC_209@1.1.1 | a request for the trace from a test procedure level: one row per test procedure of that level, with the test cases it carries out, its test results and the requirement it was written for with what is linked below that | obsolete |
| SR_1@3.1.1 | TC_210@1.1.1 | a request for the trace from a test result level: one row per test result of that level, with the test it is a result of and the requirement it was written for with what is linked below that | obsolete |
| SR_52@2.1.1 | TC_211@1.1.1 | a project whose configuration gives the safety classes QM, A and B: the safety classes answered in that order | obsolete |
| SR_112@1.1.1 | TC_212@1.1.1 | information handed to a reporter with gel and to one with sql with sqlite: the same information kept in both | approved |
| SR_112@1.1.1 | TC_213@2.1.1 | negative case: information handed over the REST API that does not match rest-api-trace.json: refused with the reason, and the storage unchanged | approved |
| SR_68@2.1.1 | TC_214@1.1.1 | negative case: a reporter started with an option it does not take, e.g. `-port`: it does not start, and says why | approved |
| SR_113@1.1.1 | TC_215@1.1.1 | the states per component of a baseline whose code is assigned to components and units: for each component and each unit the states of its requirements, source code, test procedures, test cases and test results, and the state of each component | approved |
| SR_114@1.1.1 | TC_216@1.1.1 | the stores of a baseline: each store with how many artifacts of each level it holds | approved |
| SR_115@1.1.1 | TC_217@1.1.1 | the projects of an organization: each with where it is stored and how many baselines and artifacts it holds | approved |
| SR_116@1.1.1 | TC_218@1.1.1 | the baselines of a project: each with what it is assigned to, how many artifacts it holds, and its platforms, safety classes and streams | approved |
| SR_117@1.1.1 | TC_219@1.1.1 | a trace with several rows: a summary row whose every column is the total of that column over the rows | approved |
| SR_45@2.1.1 | TC_220@1.1.1 | a project with two subsystems, one of them chosen: the releases of the project are listed, and the libraries of that subsystem alone | approved |
| SR_45@2.1.1 | TC_221@1.1.1 | every subsystem chosen (`*`): the libraries of all subsystems are listed | approved |
| SR_24@1.3.1 | TC_222@1.1.1 | a request narrowed to one subsystem, where another subsystem delivers a library of the same name: its counted states count only the objects its table holds | approved |
| SR_118@1.1.1 | TC_223@1.1.1 | a release handed over the REST API, its requirements with platforms and launches and a hazard with a safety class, then PUT /import/baselines/filters for it: its baselines carry the platforms, launches and safety classes of its objects, as after a run into sqlite | approved |
| SR_118@1.1.1 | TC_224@1.1.1 | negative case: PUT /import/baselines/filters for a release the storage does not hold: refused with the reason, and no baseline changed | approved |
| SR_119@1.1.1 | TC_225@1.1.1 | key ARC_346 and no level, in a baseline that holds it at r3: one row, ARC_346, and the level r3 named | approved |
| SR_119@1.1.1 | TC_226@1.1.1 | key ARC_346 and level r3: only the row of ARC_346, at r3 | approved |
| SR_119@1.1.1 | TC_227@1.1.1 | key ARC_346 and level r5: no row, at r5 | approved |
| SR_119@1.1.1 | TC_228@1.1.1 | negative case: a key the baseline holds at no level, and no level: refused with the reason that the baseline holds no requirement of that key | approved |
| SR_120@1.1.1 | TC_229@1.1.1 | a request for the states of the source code over two libraries, one with its coverage measured and one without: the first is answered with measured, called, statements and run as the storage counts them, the second without them | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_97@2.1.1 | TC_177@2.1.1 | Test_TheRevisionIsTheLibraryOrTheCommit | reporter/cmd/reporter-trace/revision_test.go |
| SR_97@2.1.1 | TC_205@1.1.1 | Test_TheRevisionIsTheLibraryOrTheCommit | reporter/cmd/reporter-trace/revision_test.go |
| SR_56@3.1.1 | TC_106@2.2.1 | Test_parseOptions | reporter/cmd/reporter-trace/server_test.go |
| SR_56@3.1.1 | TC_107@2.2.1 | Test_parseOptions | reporter/cmd/reporter-trace/server_test.go |
| SR_67@1.2.1 | TC_128@1.1.1 | Test_applyDefaultLogLevel | reporter/cmd/reporter-trace/server_test.go |
| SR_56@3.1.1 | TC_105@1.3.1 | Test_prepareData | reporter/cmd/reporter-trace/server_test.go |
| SR_56@3.1.1 | TC_203@1.2.1 | Test_prepareData | reporter/cmd/reporter-trace/server_test.go |
| SR_109@2.1.1 | TC_206@3.1.1 | Test_newRouter_OffersExactlyTheOperations | reporter/cmd/reporter-trace/server_test.go |
| SR_109@2.1.1 | TC_207@2.1.1 | Test_EveryOperationReadsTheKeysItNames | reporter/cmd/reporter-trace/server_test.go |
| SR_68@2.1.1 | TC_129@2.1.1 | Test_AReporterStartedWithItsOptionsStartsAndAnswers | reporter/cmd/reporter-trace/start_test.go |
| SR_68@2.1.1 | TC_214@1.1.1 | Test_AReporterStartedWithAnOptionItDoesNotTakeRefusesToStart | reporter/cmd/reporter-trace/start_test.go |
| SR_43@1.2.1 | TC_76@1.1.1 | Test_ABaselineIsCountedUnderItsOwnProject | reporter/model/baselines_test.go |
| SR_43@1.2.1 | TC_75@1.1.1 | Test_ABaselineIsCountedUnderItsOwnProject | reporter/model/baselines_test.go |
| SR_45@2.1.1 | TC_80@1.2.1 | Test_GetBaselines_AreInTheOrderTheyWereDeliveredIn | reporter/model/baselines_test.go |
| SR_52@3.1.1 | TC_97@1.3.1 | Test_GetBaselines_AreInTheOrderTheyWereDeliveredIn | reporter/model/baselines_test.go |
| SR_52@3.1.1 | TC_97@1.3.1 | Test_GetArtifacts_AreInTheOrderTheTraceTableReads | reporter/model/baselines_test.go |
| SR_45@2.1.1 | TC_220@1.1.1 | Test_GetBaselines_OfOneLProjectListItsLibrariesAndTheReleases | reporter/model/baselines_test.go |
| SR_45@2.1.1 | TC_221@1.1.1 | Test_GetBaselines_OfEveryLProjectListAllTheirLibraries | reporter/model/baselines_test.go |
| SR_116@1.1.1 | TC_218@1.1.1 | Test_ABaselineSaysWhatItIsAssignedToAndWhatItHolds | reporter/model/baselinestate_test.go |
| SR_30@3.1.1 | TC_53@1.3.1 | Test_ARequirementIsAnsweredWithWhatItsParentCarries | reporter/model/carried_test.go |
| SR_30@3.1.1 | TC_54@1.3.1 | Test_ATestResultIsAnsweredWithTheFeatureOfItsRequirement | reporter/model/carried_test.go |
| SR_36@1.2.1 | TC_62@1.1.1 | Test_AClauseIsVerifiedByWhatTheReleaseHolds | reporter/model/compliance_clauses_test.go |
| SR_35@1.2.1 | TC_58@1.1.1 | Test_AClauseNothingAddressesNamesNoRequirement | reporter/model/compliance_clauses_test.go |
| SR_113@1.1.1 | TC_215@1.1.1 | Test_GetComponentStatesCountsWhatTheLevelAsksFor | reporter/model/componentstates_test.go |
| SR_50@2.1.1 | TC_91@2.1.1 | Test_CountedStates_ObsoleteIsShownNotJudged | reporter/model/componentstates_test.go |
| SR_50@2.1.1 | TC_93@2.1.1 | Test_CountedStates_ObsoleteIsShownNotJudged | reporter/model/componentstates_test.go |
| SR_28@2.1.1 | TC_48@2.1.1 | Test_GetConfiguration | reporter/model/definitions_test.go |
| SR_28@2.1.1 | TC_49@1.2.1 | Test_GetConfiguration | reporter/model/definitions_test.go |
| SR_108@2.1.1 | TC_196@2.1.1 | Test_GetConfiguration | reporter/model/definitions_test.go |
| SR_108@2.1.1 | TC_197@1.2.1 | Test_GetConfiguration | reporter/model/definitions_test.go |
| SR_65@1.1.2 | TC_124@1.1.1 | Test_GetRequirements_NoMatch | reporter/model/definitions_test.go |
| SR_1@4.1.1 | TC_4@1.4.1 | Test_GetRequirementsMeansExactlyThatLevel | reporter/model/definitions_test.go |
| SR_28@2.1.1 | TC_48@2.1.1 | Test_GetConfigurationKeepsTheChosenLibrary | reporter/model/definitions_test.go |
| SR_26@2.1.1 | TC_44@2.1.1 | Test_GetStatesWalksTheLibrariesInOrder | reporter/model/definitions_test.go |
| SR_26@2.1.1 | TC_45@2.1.1 | Test_GetStatesWalksTheLibrariesInOrder | reporter/model/definitions_test.go |
| SR_42@2.1.1 | TC_73@2.1.1 | Test_GetArtifactsAreThoseOfTheProjects | reporter/model/definitions_test.go |
| SR_42@2.1.1 | TC_201@1.1.1 | Test_GetArtifactsAreThoseOfTheProjects | reporter/model/definitions_test.go |
| SR_120@1.1.1 | TC_229@1.1.1 | Test_GetStatesAnswersTheCoverageWhereItIsMeasured | reporter/model/definitions_test.go |
| SR_26@2.1.1 | TC_44@2.1.1 | Test_GetStatesTakesTheSpanOfTheLProjectsOwnLibrary | reporter/model/definitions_test.go |
| SR_45@2.1.1 | TC_81@1.2.1 | Test_ALibraryOfNoReleaseIsListedWithoutOne | reporter/model/lists_test.go |
| SR_46@1.2.1 | TC_83@1.1.1 | Test_ASubsystemWithNoComponentIsNamedWithNone | reporter/model/lists_test.go |
| SR_20@2.1.1 | TC_29@1.2.1 | Test_KeptForLProject_AtAnyDepth | reporter/model/lproject_test.go |
| SR_20@2.1.1 | TC_28@2.1.1 | Test_GetConfiguration_AStarForEveryLProject | reporter/model/lproject_test.go |
| SR_108@2.1.1 | TC_196@2.1.1 | Test_GetConfiguration_AStarForEveryLProject | reporter/model/lproject_test.go |
| SR_99@2.1.1 | TC_179@1.2.1 | Test_AnObjectIsCountedByItsMappedState | reporter/model/mapped_test.go |
| SR_99@2.1.1 | TC_180@2.1.1 | Test_AnObjectWithNoMappedStateIsCountedInNone | reporter/model/mapped_test.go |
| SR_38@2.1.1 | TC_65@1.2.1 | Test_TheGeneratedSetReadsAsEachProcess | reporter/model/process_test.go |
| SR_38@2.1.1 | TC_66@1.2.1 | Test_TheGeneratedSetReadsAsEachProcess | reporter/model/process_test.go |
| SR_40@3.1.1 | TC_69@2.2.1 | Test_TheGeneratedSetReadsAsEachProcess | reporter/model/process_test.go |
| SR_40@3.1.1 | TC_70@2.2.1 | Test_TheProcessIsOneOfTheKnown | reporter/model/process_test.go |
| SR_115@1.1.1 | TC_217@1.1.1 | Test_GetProjectsAreTheOrganizationsOwn | reporter/model/projects_test.go |
| SR_19@1.1.2 | TC_26@1.1.1 | Test_EveryObjectAnsweredBelongsToTheScopeAsked | reporter/model/scope_test.go |
| SR_19@1.1.2 | TC_27@1.1.1 | Test_ARequestForOneProjectAnswersOnlyItsOwn | reporter/model/scope_test.go |
| SR_114@1.1.1 | TC_216@1.1.1 | Test_GetSystemsCountsTheArtifacts | reporter/model/systems_test.go |
| SR_24@1.2.1 | TC_39@1.1.1 | Test_TheChartCountsWhatTheTableShows | reporter/routers/chart_table_test.go |
| SR_24@1.3.1 | TC_222@1.1.1 | Test_TheChartOfOneSubsystemCountsWhatItsTableShows | reporter/routers/chart_table_test.go |
| SR_35@1.2.1 | TC_57@1.1.1 | Test_GetComplianceAnswersEachClause | reporter/routers/compliance_test.go |
| SR_36@1.2.1 | TC_59@1.1.1 | Test_GetComplianceAnswersEachClause | reporter/routers/compliance_test.go |
| SR_36@1.2.1 | TC_60@1.1.1 | Test_GetComplianceAnswersEachClause | reporter/routers/compliance_test.go |
| SR_36@1.2.1 | TC_61@1.1.1 | Test_GetComplianceAnswersEachClause | reporter/routers/compliance_test.go |
| SR_37@1.2.1 | TC_63@1.1.1 | Test_GetComplianceStatesCountsEachRelease | reporter/routers/compliance_test.go |
| SR_37@1.2.1 | TC_64@1.1.1 | Test_GetComplianceStatesCountsEachRelease | reporter/routers/compliance_test.go |
| SR_46@1.2.1 | TC_82@1.1.1 | Test_GetComponentList | reporter/routers/configuration_test.go |
| SR_69@2.1.1 | TC_132@2.1.1 | Test_GetConfiguration_CsvIsRejected | reporter/routers/configuration_test.go |
| SR_69@2.1.1 | TC_130@1.2.1 | Test_GetProjects_AnswersJsonAndCsv | reporter/routers/configuration_test.go |
| SR_69@2.1.1 | TC_131@2.1.1 | Test_TheCsvHoldsWhatTheJsonHolds | reporter/routers/csv_test.go |
| SR_61@3.1.1 | TC_204@1.2.1 | Test_ADatabaseOffersNoProcessAndAnswersWithItsHead | reporter/routers/database_process_test.go |
| SR_56@3.1.1 | TC_105@1.3.1 | Test_EveryRouteAnswersTheSameFromTheFile | reporter/routers/file_test.go |
| SR_66@1.2.1 | TC_125@1.1.1 | Test_GetHealth | reporter/routers/health_test.go |
| SR_112@1.1.1 | TC_212@1.1.1 | Test_Import_GelAndSqliteKeepTheSame | reporter/routers/import_gel_test.go |
| SR_112@1.1.1 |  | Test_Import_ThroughTheRoutesAsIntoTheStorage | reporter/routers/import_test.go |
| SR_112@1.1.1 | TC_213@2.1.1 | Test_Import_RefusedWithTheReason | reporter/routers/import_test.go |
| SR_118@1.1.1 | TC_223@1.1.1 | Test_Import_TheFilterValuesOfARelease | reporter/routers/import_test.go |
| SR_118@1.1.1 | TC_224@1.1.1 | Test_Import_TheFilterValuesOfNoRelease | reporter/routers/import_test.go |
| SR_119@1.1.1 | TC_225@1.1.1 | Test_GetRequirements_KeyWithoutLevel | reporter/routers/key_test.go |
| SR_119@1.1.1 | TC_226@1.1.1 | Test_GetRequirements_KeyAtItsLevel | reporter/routers/key_test.go |
| SR_119@1.1.1 | TC_227@1.1.1 | Test_GetRequirements_KeyAtAnotherLevel | reporter/routers/key_test.go |
| SR_119@1.1.1 | TC_228@1.1.1 | Test_GetRequirements_KeyHeldNowhere | reporter/routers/key_test.go |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_TheGuardRefusesAColumnTheHeadDoesNotHave | reporter/routers/level_test.go |
| SR_24@1.2.1 | TC_39@1.1.1 | Test_StatesNarrowOnFeatureAndPriority | reporter/routers/maturity_test.go |
| SR_24@1.2.1 | TC_40@1.1.1 | Test_StatesNarrowOnFeatureAndPriority | reporter/routers/maturity_test.go |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_StatesRefuseAKeyNoColumnHas | reporter/routers/maturity_test.go |
| SR_64@1.1.2 | TC_121@2.1.1 | Test_RefuseWhileDataIsPending | reporter/routers/pending_test.go |
| SR_64@1.1.2 | TC_122@1.1.1 | Test_RefuseWhileDataIsPending | reporter/routers/pending_test.go |
| SR_66@1.2.1 | TC_126@1.1.1 | Test_RefuseWhileDataIsPending | reporter/routers/pending_test.go |
| SR_38@2.1.1 | TC_65@1.2.1 | Test_TheChartsAnswerAsTheProcess | reporter/routers/process_test.go |
| SR_40@3.1.1 | TC_70@2.2.1 | Test_TheChartsAnswerAsTheProcess | reporter/routers/process_test.go |
| SR_62@1.1.2 | TC_117@2.1.1 | Test_AMissingRequiredKeyIs422 | reporter/routers/query_test.go |
| SR_62@1.1.2 | TC_118@1.1.1 | Test_AMissingRequiredKeyIs422 | reporter/routers/query_test.go |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_EveryRouteRefusesAnUnknownFormat | reporter/routers/refusals_test.go |
| SR_69@2.1.1 | TC_132@2.1.1 | Test_EveryRouteRefusesAnUnknownFormat | reporter/routers/refusals_test.go |
| SR_62@1.1.2 | TC_117@2.1.1 | Test_EveryRouteNamesTheKeyItIsMissing | reporter/routers/refusals_test.go |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_GetRequirementsRefusesALevelItCannotAnswer | reporter/routers/refusals_test.go |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_AValueItCannotAnswerIsRefusedBeforeAnyRead | reporter/routers/refusals_test.go |
| SR_65@1.1.2 | TC_123@2.1.1 | Test_AFailedReadIsRecordedWithTheRequest | reporter/routers/refused_test.go |
| SR_67@1.2.1 | TC_127@2.1.1 | Test_AFailedReadIsRecordedWithTheRequest | reporter/routers/refused_test.go |
| SR_67@1.2.1 |  | Test_ARefusalIsRecordedWithItsReason | reporter/routers/refused_test.go |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_RefuseAStarRelease | reporter/routers/release_test.go |
| SR_111@1.1.1 | TC_198@2.1.1 | Test_RefuseAStarRelease | reporter/routers/release_test.go |
| SR_90@2.1.1 | TC_163@2.1.1 | Test_EveryRouteAnswersOnEachSize | reporter/routers/sizes_test.go |
| SR_52@3.1.1 | TC_96@1.3.1 | Test_EveryRouteAnswersTheSameFromSqlite | reporter/routers/sqlite_test.go |
| SR_58@2.1.1 | TC_110@1.2.1 | Test_EveryRouteAnswersTheSameFromSqlite | reporter/routers/sqlite_test.go |
| SR_117@1.1.1 | TC_219@1.1.1 | Test_TheSummaryRowIsTheTotalOfEachColumn | reporter/routers/summary_test.go |
| SR_52@3.1.1 | TC_97@1.3.1 | Test_GetRequirements_TheCodeTabIsSortedByName | reporter/routers/unimplemented_test.go |
| SR_1@4.1.1 | TC_4@1.4.1 | Test_GetRequirements_TheCodeTabHasTheRowsOfItsColumn | reporter/routers/unimplemented_test.go |
| SR_63@2.1.1 | TC_119@3.1.1 | Test_RefuseAnUnknownKey | reporter/routers/unknownkeys_test.go |
| SR_48@1.2.1 | TC_87@1.1.1 | Test_GetVersion | reporter/routers/version_test.go |
| SR_50@2.1.1 | TC_202@1.1.1 | Test_AnEmptyStampIsAnsweredAsUnknown | reporter/routers/version_test.go |
| SR_48@1.2.1 | TC_88@1.1.1 | Test_AnEmptyStampIsAnsweredAsUnknown | reporter/routers/version_test.go |
| SR_49@1.2.1 | TC_89@1.1.1 | Test_GetVersion_SaysWhichDataItAnswersFrom | reporter/routers/version_test.go |
| SR_49@1.2.1 | TC_90@1.1.1 | Test_GetVersion_SaysWhichDataItAnswersFrom | reporter/routers/version_test.go |
| SR_112@1.1.1 |  | Test_Wire_EveryFieldAStoreKeeps | reporter/routers/wire_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_97@2.1.1 | TC_177@2.1.1 | Test_TheRevisionIsTheLibraryOrTheCommit | passed |
| SR_97@2.1.1 | TC_205@1.1.1 | Test_TheRevisionIsTheLibraryOrTheCommit | passed |
| SR_56@3.1.1 | TC_106@2.2.1 | Test_parseOptions | passed |
| SR_56@3.1.1 | TC_107@2.2.1 | Test_parseOptions | passed |
| SR_67@1.2.1 | TC_128@1.1.1 | Test_applyDefaultLogLevel | passed |
| SR_56@3.1.1 | TC_105@1.3.1 | Test_prepareData | passed |
| SR_56@3.1.1 | TC_203@1.2.1 | Test_prepareData | passed |
| SR_109@2.1.1 | TC_206@3.1.1 | Test_newRouter_OffersExactlyTheOperations | passed |
| SR_109@2.1.1 | TC_207@2.1.1 | Test_EveryOperationReadsTheKeysItNames | passed |
| SR_68@2.1.1 | TC_129@2.1.1 | Test_AReporterStartedWithItsOptionsStartsAndAnswers | passed |
| SR_68@2.1.1 | TC_214@1.1.1 | Test_AReporterStartedWithAnOptionItDoesNotTakeRefusesToStart | passed |
| SR_43@1.2.1 | TC_76@1.1.1 | Test_ABaselineIsCountedUnderItsOwnProject | skipped |
| SR_43@1.2.1 | TC_75@1.1.1 | Test_ABaselineIsCountedUnderItsOwnProject | skipped |
| SR_45@2.1.1 | TC_80@1.2.1 | Test_GetBaselines_AreInTheOrderTheyWereDeliveredIn | passed |
| SR_52@3.1.1 | TC_97@1.3.1 | Test_GetBaselines_AreInTheOrderTheyWereDeliveredIn | passed |
| SR_52@3.1.1 | TC_97@1.3.1 | Test_GetArtifacts_AreInTheOrderTheTraceTableReads | passed |
| SR_45@2.1.1 | TC_220@1.1.1 | Test_GetBaselines_OfOneLProjectListItsLibrariesAndTheReleases | passed |
| SR_45@2.1.1 | TC_221@1.1.1 | Test_GetBaselines_OfEveryLProjectListAllTheirLibraries | passed |
| SR_116@1.1.1 | TC_218@1.1.1 | Test_ABaselineSaysWhatItIsAssignedToAndWhatItHolds | passed |
| SR_30@3.1.1 | TC_53@1.3.1 | Test_ARequirementIsAnsweredWithWhatItsParentCarries | passed |
| SR_30@3.1.1 | TC_54@1.3.1 | Test_ATestResultIsAnsweredWithTheFeatureOfItsRequirement | passed |
| SR_36@1.2.1 | TC_62@1.1.1 | Test_AClauseIsVerifiedByWhatTheReleaseHolds | passed |
| SR_35@1.2.1 | TC_58@1.1.1 | Test_AClauseNothingAddressesNamesNoRequirement | passed |
| SR_113@1.1.1 | TC_215@1.1.1 | Test_GetComponentStatesCountsWhatTheLevelAsksFor | passed |
| SR_50@2.1.1 | TC_91@2.1.1 | Test_CountedStates_ObsoleteIsShownNotJudged | passed |
| SR_50@2.1.1 | TC_93@2.1.1 | Test_CountedStates_ObsoleteIsShownNotJudged | passed |
| SR_28@2.1.1 | TC_48@2.1.1 | Test_GetConfiguration | passed |
| SR_28@2.1.1 | TC_49@1.2.1 | Test_GetConfiguration | passed |
| SR_108@2.1.1 | TC_196@2.1.1 | Test_GetConfiguration | passed |
| SR_108@2.1.1 | TC_197@1.2.1 | Test_GetConfiguration | passed |
| SR_65@1.1.2 | TC_124@1.1.1 | Test_GetRequirements_NoMatch | passed |
| SR_1@4.1.1 | TC_4@1.4.1 | Test_GetRequirementsMeansExactlyThatLevel | passed |
| SR_28@2.1.1 | TC_48@2.1.1 | Test_GetConfigurationKeepsTheChosenLibrary | passed |
| SR_26@2.1.1 | TC_44@2.1.1 | Test_GetStatesWalksTheLibrariesInOrder | passed |
| SR_26@2.1.1 | TC_45@2.1.1 | Test_GetStatesWalksTheLibrariesInOrder | passed |
| SR_42@2.1.1 | TC_73@2.1.1 | Test_GetArtifactsAreThoseOfTheProjects | passed |
| SR_42@2.1.1 | TC_201@1.1.1 | Test_GetArtifactsAreThoseOfTheProjects | passed |
| SR_120@1.1.1 | TC_229@1.1.1 | Test_GetStatesAnswersTheCoverageWhereItIsMeasured | passed |
| SR_26@2.1.1 | TC_44@2.1.1 | Test_GetStatesTakesTheSpanOfTheLProjectsOwnLibrary | passed |
| SR_45@2.1.1 | TC_81@1.2.1 | Test_ALibraryOfNoReleaseIsListedWithoutOne | passed |
| SR_46@1.2.1 | TC_83@1.1.1 | Test_ASubsystemWithNoComponentIsNamedWithNone | passed |
| SR_20@2.1.1 | TC_29@1.2.1 | Test_KeptForLProject_AtAnyDepth | passed |
| SR_20@2.1.1 | TC_28@2.1.1 | Test_GetConfiguration_AStarForEveryLProject | passed |
| SR_108@2.1.1 | TC_196@2.1.1 | Test_GetConfiguration_AStarForEveryLProject | passed |
| SR_99@2.1.1 | TC_179@1.2.1 | Test_AnObjectIsCountedByItsMappedState | passed |
| SR_99@2.1.1 | TC_180@2.1.1 | Test_AnObjectWithNoMappedStateIsCountedInNone | passed |
| SR_38@2.1.1 | TC_65@1.2.1 | Test_TheGeneratedSetReadsAsEachProcess | passed |
| SR_38@2.1.1 | TC_66@1.2.1 | Test_TheGeneratedSetReadsAsEachProcess | passed |
| SR_40@3.1.1 | TC_69@2.2.1 | Test_TheGeneratedSetReadsAsEachProcess | passed |
| SR_40@3.1.1 | TC_70@2.2.1 | Test_TheProcessIsOneOfTheKnown | passed |
| SR_115@1.1.1 | TC_217@1.1.1 | Test_GetProjectsAreTheOrganizationsOwn | passed |
| SR_19@1.1.2 | TC_26@1.1.1 | Test_EveryObjectAnsweredBelongsToTheScopeAsked | passed |
| SR_19@1.1.2 | TC_27@1.1.1 | Test_ARequestForOneProjectAnswersOnlyItsOwn | passed |
| SR_114@1.1.1 | TC_216@1.1.1 | Test_GetSystemsCountsTheArtifacts | passed |
| SR_24@1.2.1 | TC_39@1.1.1 | Test_TheChartCountsWhatTheTableShows | passed |
| SR_24@1.3.1 | TC_222@1.1.1 | Test_TheChartOfOneSubsystemCountsWhatItsTableShows | passed |
| SR_35@1.2.1 | TC_57@1.1.1 | Test_GetComplianceAnswersEachClause | passed |
| SR_36@1.2.1 | TC_59@1.1.1 | Test_GetComplianceAnswersEachClause | passed |
| SR_36@1.2.1 | TC_60@1.1.1 | Test_GetComplianceAnswersEachClause | passed |
| SR_36@1.2.1 | TC_61@1.1.1 | Test_GetComplianceAnswersEachClause | passed |
| SR_37@1.2.1 | TC_63@1.1.1 | Test_GetComplianceStatesCountsEachRelease | passed |
| SR_37@1.2.1 | TC_64@1.1.1 | Test_GetComplianceStatesCountsEachRelease | passed |
| SR_46@1.2.1 | TC_82@1.1.1 | Test_GetComponentList | passed |
| SR_69@2.1.1 | TC_132@2.1.1 | Test_GetConfiguration_CsvIsRejected | passed |
| SR_69@2.1.1 | TC_130@1.2.1 | Test_GetProjects_AnswersJsonAndCsv | passed |
| SR_69@2.1.1 | TC_131@2.1.1 | Test_TheCsvHoldsWhatTheJsonHolds | passed |
| SR_61@3.1.1 | TC_204@1.2.1 | Test_ADatabaseOffersNoProcessAndAnswersWithItsHead | passed |
| SR_56@3.1.1 | TC_105@1.3.1 | Test_EveryRouteAnswersTheSameFromTheFile | passed |
| SR_66@1.2.1 | TC_125@1.1.1 | Test_GetHealth | passed |
| SR_112@1.1.1 |  | Test_Import_ThroughTheRoutesAsIntoTheStorage | passed |
| SR_112@1.1.1 | TC_213@2.1.1 | Test_Import_RefusedWithTheReason | passed |
| SR_118@1.1.1 | TC_223@1.1.1 | Test_Import_TheFilterValuesOfARelease | passed |
| SR_118@1.1.1 | TC_224@1.1.1 | Test_Import_TheFilterValuesOfNoRelease | passed |
| SR_119@1.1.1 | TC_225@1.1.1 | Test_GetRequirements_KeyWithoutLevel | passed |
| SR_119@1.1.1 | TC_226@1.1.1 | Test_GetRequirements_KeyAtItsLevel | passed |
| SR_119@1.1.1 | TC_227@1.1.1 | Test_GetRequirements_KeyAtAnotherLevel | passed |
| SR_119@1.1.1 | TC_228@1.1.1 | Test_GetRequirements_KeyHeldNowhere | passed |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_TheGuardRefusesAColumnTheHeadDoesNotHave | passed |
| SR_24@1.2.1 | TC_39@1.1.1 | Test_StatesNarrowOnFeatureAndPriority | passed |
| SR_24@1.2.1 | TC_40@1.1.1 | Test_StatesNarrowOnFeatureAndPriority | passed |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_StatesRefuseAKeyNoColumnHas | passed |
| SR_64@1.1.2 | TC_121@2.1.1 | Test_RefuseWhileDataIsPending | passed |
| SR_64@1.1.2 | TC_122@1.1.1 | Test_RefuseWhileDataIsPending | passed |
| SR_66@1.2.1 | TC_126@1.1.1 | Test_RefuseWhileDataIsPending | passed |
| SR_38@2.1.1 | TC_65@1.2.1 | Test_TheChartsAnswerAsTheProcess | passed |
| SR_40@3.1.1 | TC_70@2.2.1 | Test_TheChartsAnswerAsTheProcess | passed |
| SR_62@1.1.2 | TC_117@2.1.1 | Test_AMissingRequiredKeyIs422 | passed |
| SR_62@1.1.2 | TC_118@1.1.1 | Test_AMissingRequiredKeyIs422 | passed |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_EveryRouteRefusesAnUnknownFormat | passed |
| SR_69@2.1.1 | TC_132@2.1.1 | Test_EveryRouteRefusesAnUnknownFormat | passed |
| SR_62@1.1.2 | TC_117@2.1.1 | Test_EveryRouteNamesTheKeyItIsMissing | passed |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_GetRequirementsRefusesALevelItCannotAnswer | passed |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_AValueItCannotAnswerIsRefusedBeforeAnyRead | passed |
| SR_65@1.1.2 | TC_123@2.1.1 | Test_AFailedReadIsRecordedWithTheRequest | passed |
| SR_67@1.2.1 | TC_127@2.1.1 | Test_AFailedReadIsRecordedWithTheRequest | passed |
| SR_67@1.2.1 |  | Test_ARefusalIsRecordedWithItsReason | passed |
| SR_63@2.1.1 | TC_120@3.1.1 | Test_RefuseAStarRelease | passed |
| SR_111@1.1.1 | TC_198@2.1.1 | Test_RefuseAStarRelease | passed |
| SR_52@3.1.1 | TC_96@1.3.1 | Test_EveryRouteAnswersTheSameFromSqlite | passed |
| SR_58@2.1.1 | TC_110@1.2.1 | Test_EveryRouteAnswersTheSameFromSqlite | passed |
| SR_117@1.1.1 | TC_219@1.1.1 | Test_TheSummaryRowIsTheTotalOfEachColumn | passed |
| SR_52@3.1.1 | TC_97@1.3.1 | Test_GetRequirements_TheCodeTabIsSortedByName | passed |
| SR_1@4.1.1 | TC_4@1.4.1 | Test_GetRequirements_TheCodeTabHasTheRowsOfItsColumn | passed |
| SR_63@2.1.1 | TC_119@3.1.1 | Test_RefuseAnUnknownKey | passed |
| SR_48@1.2.1 | TC_87@1.1.1 | Test_GetVersion | passed |
| SR_50@2.1.1 | TC_202@1.1.1 | Test_AnEmptyStampIsAnsweredAsUnknown | passed |
| SR_48@1.2.1 | TC_88@1.1.1 | Test_AnEmptyStampIsAnsweredAsUnknown | passed |
| SR_49@1.2.1 | TC_89@1.1.1 | Test_GetVersion_SaysWhichDataItAnswersFrom | passed |
| SR_49@1.2.1 | TC_90@1.1.1 | Test_GetVersion_SaysWhichDataItAnswersFrom | passed |
| SR_112@1.1.1 |  | Test_Wire_EveryFieldAStoreKeeps | passed |

## Deviations

- `Test_ABaselineIsCountedUnderItsOwnProject` (reporter/model/baselines_test.go) - skipped

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_1@3.1.1 | TC_1@1.3.1 | obsolete | - | - |
| SR_1@3.1.1 | TC_2@1.3.1 | obsolete | - | - |
| SR_1@3.1.1 | TC_3@2.2.1 | obsolete | - | - |
| SR_2@1.1.2 | TC_5@1.1.1 | obsolete | - | - |
| SR_2@1.1.2 | TC_6@2.1.1 | obsolete | - | - |
| SR_2@1.1.2 | TC_7@2.1.1 | obsolete | - | - |
| SR_3@3.1.1 | TC_8@2.2.1 | obsolete | - | - |
| SR_3@3.1.1 | TC_9@2.2.1 | obsolete | - | - |
| SR_4@1.1.2 | TC_10@1.1.1 | obsolete | - | - |
| SR_4@1.1.2 | TC_11@1.1.1 | obsolete | - | - |
| SR_5@3.1.1 | TC_12@2.1.1 | obsolete | - | - |
| SR_5@3.1.1 | TC_13@1.2.1 | obsolete | - | - |
| SR_11@1.2.1 | TC_14@1.1.1 | approved | - | - |
| SR_11@1.2.1 | TC_15@1.1.1 | approved | - | - |
| SR_11@1.2.1 | TC_16@1.1.1 | approved | - | - |
| SR_11@1.2.1 | TC_17@1.1.1 | approved | - | - |
| SR_12@2.1.1 | TC_18@1.2.1 | obsolete | - | - |
| SR_12@2.1.1 | TC_19@2.1.1 | obsolete | - | - |
| SR_12@2.1.1 | TC_20@1.2.1 | obsolete | - | - |
| SR_15@1.2.1 | TC_21@1.1.1 | draft | - | - |
| SR_15@1.2.1 | TC_22@1.1.1 | draft | - | - |
| SR_15@1.2.1 | TC_23@1.1.1 | draft | - | - |
| SR_18@1.2.1 | TC_24@1.1.1 | obsolete | - | - |
| SR_18@1.2.1 | TC_25@1.1.1 | obsolete | - | - |
| SR_21@1.1.2 | TC_30@1.1.1 | obsolete | - | - |
| SR_21@1.1.2 | TC_31@1.1.1 | obsolete | - | - |
| SR_21@1.1.2 | TC_32@1.1.1 | obsolete | - | - |
| SR_21@1.1.2 | TC_33@1.1.1 | obsolete | - | - |
| SR_22@1.1.2 | TC_34@1.1.1 | obsolete | - | - |
| SR_22@1.1.2 | TC_35@1.1.1 | obsolete | - | - |
| SR_22@1.1.2 | TC_36@1.1.1 | obsolete | - | - |
| SR_23@2.1.1 | TC_37@1.2.1 | obsolete | - | - |
| SR_23@1.1.2 | TC_38@1.1.1 | obsolete | - | - |
| SR_25@1.2.1 | TC_41@1.1.1 | draft | - | - |
| SR_25@1.2.1 | TC_42@1.1.1 | draft | - | - |
| SR_25@1.2.1 | TC_43@1.1.1 | draft | - | - |
| SR_27@1.3.1 | TC_46@1.1.1 | approved | - | - |
| SR_27@1.3.1 | TC_47@1.1.1 | approved | - | - |
| SR_29@2.1.1 | TC_50@1.2.1 | obsolete | - | - |
| SR_29@2.1.1 | TC_51@1.2.1 | obsolete | - | - |
| SR_29@2.1.1 | TC_52@1.2.1 | obsolete | - | - |
| SR_31@2.1.1 | TC_55@1.2.1 | obsolete | - | - |
| SR_31@2.1.1 | TC_56@1.2.1 | obsolete | - | - |
| SR_39@1.2.1 | TC_67@1.1.1 | obsolete | - | - |
| SR_39@1.2.1 | TC_68@1.1.1 | obsolete | - | - |
| SR_41@2.1.1 | TC_71@2.1.1 | obsolete | - | - |
| SR_41@2.1.1 | TC_72@2.1.1 | obsolete | - | - |
| SR_42@2.1.1 | TC_74@1.2.1 | obsolete | - | - |
| SR_44@1.2.1 | TC_77@1.1.1 | approved | - | - |
| SR_44@1.2.1 | TC_78@1.1.1 | approved | - | - |
| SR_44@1.2.1 | TC_79@1.1.1 | approved | - | - |
| SR_47@1.1.2 | TC_84@1.1.1 | obsolete | - | - |
| SR_47@1.1.2 | TC_85@1.1.1 | obsolete | - | - |
| SR_47@1.1.2 | TC_86@2.1.1 | obsolete | - | - |
| SR_50@1.2.1 | TC_92@1.1.1 | obsolete | - | - |
| SR_51@1.2.1 | TC_94@1.1.1 | obsolete | - | - |
| SR_51@1.2.1 | TC_95@1.1.1 | obsolete | - | - |
| SR_53@1.2.1 | TC_98@1.1.1 | obsolete | - | - |
| SR_53@1.2.1 | TC_99@2.1.1 | obsolete | - | - |
| SR_54@1.2.1 | TC_100@1.1.1 | draft | - | - |
| SR_54@1.2.1 | TC_101@1.1.1 | draft | - | - |
| SR_54@1.2.1 | TC_102@1.1.1 | draft | - | - |
| SR_55@2.1.1 | TC_103@2.1.1 | obsolete | - | - |
| SR_55@2.1.1 | TC_104@1.2.1 | obsolete | - | - |
| SR_57@2.1.1 | TC_108@1.2.1 | obsolete | - | - |
| SR_57@2.1.1 | TC_109@2.2.1 | obsolete | - | - |
| SR_59@2.1.1 | TC_111@1.2.1 | obsolete | - | - |
| SR_59@2.1.1 | TC_112@2.2.1 | obsolete | - | - |
| SR_60@2.1.1 | TC_113@1.2.1 | obsolete | - | - |
| SR_60@2.1.1 | TC_114@1.2.1 | obsolete | - | - |
| SR_61@2.1.1 | TC_115@1.2.1 | obsolete | - | - |
| SR_61@2.1.1 | TC_116@1.2.1 | obsolete | - | - |
| SR_70@1.2.1 | TC_133@1.1.1 | draft | - | - |
| SR_70@1.2.1 | TC_134@1.1.1 | draft | - | - |
| SR_71@1.2.1 | TC_135@1.1.1 | approved | - | - |
| SR_71@1.2.1 | TC_136@1.1.1 | approved | - | - |
| SR_72@1.2.1 | TC_137@1.1.1 | draft | - | - |
| SR_72@1.2.1 | TC_138@1.1.1 | draft | - | - |
| SR_73@1.2.1 | TC_139@1.1.1 | approved | - | - |
| SR_73@1.2.1 | TC_140@1.1.1 | approved | - | - |
| SR_74@1.2.1 | TC_141@2.1.1 | approved | - | - |
| SR_74@1.2.1 | TC_142@1.1.1 | draft | - | - |
| SR_75@1.2.1 | TC_143@1.1.1 | draft | - | - |
| SR_75@1.2.1 | TC_144@2.1.1 | approved | - | - |
| SR_76@1.2.1 | TC_145@1.1.1 | draft | - | - |
| SR_76@1.2.1 | TC_146@2.1.1 | approved | - | - |
| SR_77@1.2.1 | TC_147@1.1.1 | draft | - | - |
| SR_77@1.2.1 | TC_148@2.1.1 | approved | - | - |
| SR_78@1.2.1 | TC_149@1.1.1 | draft | - | - |
| SR_78@1.2.1 | TC_150@1.1.1 | draft | - | - |
| SR_79@1.2.1 | TC_151@1.1.1 | draft | - | - |
| SR_79@1.2.1 | TC_152@1.1.1 | draft | - | - |
| SR_80@1.2.1 | TC_153@1.1.1 | draft | - | - |
| SR_80@1.2.1 | TC_154@1.1.1 | draft | - | - |
| SR_85@1.2.1 | TC_155@1.1.1 | obsolete | - | - |
| SR_85@1.2.1 | TC_156@1.1.1 | obsolete | - | - |
| SR_87@1.2.1 | TC_157@1.1.1 | approved | - | - |
| SR_87@1.2.1 | TC_158@1.1.1 | approved | - | - |
| SR_88@1.2.1 | TC_159@1.1.1 | approved | - | - |
| SR_88@1.2.1 | TC_160@1.1.1 | approved | - | - |
| SR_89@2.1.1 | TC_161@1.2.1 | obsolete | - | - |
| SR_89@2.1.1 | TC_162@2.1.1 | obsolete | - | - |
| SR_90@1.2.1 | TC_164@1.1.1 | obsolete | - | - |
| SR_91@2.1.1 | TC_165@2.1.1 | approved | - | - |
| SR_91@2.1.1 | TC_166@2.1.1 | approved | - | - |
| SR_92@1.2.1 | TC_167@1.1.1 | approved | - | - |
| SR_93@2.1.1 | TC_168@2.1.1 | approved | - | - |
| SR_93@2.1.1 | TC_169@2.1.1 | approved | - | - |
| SR_94@1.2.1 | TC_170@1.1.1 | approved | - | - |
| SR_94@1.2.1 | TC_171@1.1.1 | approved | - | - |
| SR_95@1.2.1 | TC_172@1.1.1 | approved | - | - |
| SR_95@1.2.1 | TC_173@2.1.1 | approved | - | - |
| SR_95@1.2.1 | TC_174@1.1.1 | approved | - | - |
| SR_96@1.2.1 | TC_175@1.1.1 | approved | - | - |
| SR_96@1.2.1 | TC_176@2.1.1 | approved | - | - |
| SR_98@1.2.1 | TC_178@1.1.1 | approved | - | - |
| SR_100@2.1.1 | TC_181@2.1.1 | obsolete | - | - |
| SR_100@2.1.1 | TC_182@2.1.1 | obsolete | - | - |
| SR_101@1.2.1 | TC_183@1.1.1 | draft | - | - |
| SR_101@1.2.1 | TC_184@1.1.1 | draft | - | - |
| SR_101@1.2.1 | TC_185@1.1.1 | draft | - | - |
| SR_102@1.2.1 | TC_186@1.1.1 | approved | - | - |
| SR_102@1.2.1 | TC_187@1.1.1 | approved | - | - |
| SR_103@1.2.1 | TC_188@1.1.1 | draft | - | - |
| SR_103@1.2.1 | TC_189@1.1.1 | draft | - | - |
| SR_104@1.2.1 | TC_190@1.1.1 | obsolete | - | - |
| SR_104@1.2.1 | TC_191@1.1.1 | obsolete | - | - |
| SR_105@1.2.1 | TC_192@1.1.1 | draft | - | - |
| SR_105@1.2.1 | TC_193@1.1.1 | draft | - | - |
| SR_106@1.2.1 | TC_194@1.1.1 | approved | - | - |
| SR_106@1.2.1 | TC_195@1.1.1 | approved | - | - |
| SR_1@3.1.1 | TC_199@1.2.1 | obsolete | - | - |
| SR_3@3.1.1 | TC_200@2.1.1 | obsolete | - | - |
| SR_3@3.1.1 | TC_208@1.1.1 | obsolete | - | - |
| SR_1@3.1.1 | TC_209@1.1.1 | obsolete | - | - |
| SR_1@3.1.1 | TC_210@1.1.1 | obsolete | - | - |
| SR_52@2.1.1 | TC_211@1.1.1 | obsolete | - | - |
| SR_112@1.1.1 | TC_212@1.1.1 | approved | Test_Import_GelAndSqliteKeepTheSame | no test result |
| SR_90@2.1.1 | TC_163@2.1.1 | approved | Test_EveryRouteAnswersOnEachSize | no test result |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #252 | testreport 43c5439 |
| 2.1.1 | 2026-12-16 | P051.1 | #286 | testreport 5495d6f |
| 3.1.1 | 2026-12-19 | P0511.0 | #336 | testreport 0a6ca7c |
| 4.1.1 | 2026-12-21 | P052.0 | #380 | testreport f7d0f1c |
| 5.1.1 | 2026-12-24 | P0521.0 | #445 | testreport c0f21d6 |
