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
| SR_1@2.1.1, SR_9@1.3.1 | TC_1@1.1.1 | a size the configuration file holds, e.g. tiny, small or medium: a data set of the organizations, rprojects, releases and components the file gives that size, carrying those sizes | approved |
| SR_1@2.1.1 | TC_2@1.1.1 | the size big, the largest of the file: a data set of the organizations, rprojects, releases and components it gives | approved |
| SR_1@2.1.1 | TC_3@2.1.1 | negative case: a size the configuration file does not hold: the data set of tiny, and that the name is unknown said | approved |
| SR_2@1.2.1 | TC_4@1.1.1 | a size generated alone and again after another size: both data sets alike in every value and every date | approved |
| SR_10@1.1.1 | TC_5@1.1.1 | a start of 2024-01-08 and releases of 30 days in the file: the first release from 2024-01-08 to 2024-02-06, the next from the day after | approved |
| SR_10@1.1.1 | TC_6@1.1.1 | six libraries of 14 days in a release of 90 days: the libraries follow each other from its first day, the last ending inside the release | approved |
| SR_10@1.1.1 | TC_7@1.1.1 | more libraries of the days the file gives than fit into their release: each library the days of the release divided by its libraries, the last ending inside the release | approved |
| SR_11@1.1.1 | TC_8@1.1.1 | a size of three lprojects: the first rproject of an organization one lproject, every later rproject three | approved |
| SR_12@1.1.1 | TC_9@1.1.1 | a size with libraries per release, e.g. two and three: the first lproject of the first rproject delivers that many in each release, the last entry in every release past the list | approved |
| SR_12@1.1.1 | TC_10@1.1.1 | every other lproject: in each release the libraries the configuration file gives, e.g. six | approved |
| SR_13@1.1.1 | TC_11@1.1.1 | the weights 1.5, 1.0 and 0.5 and a size of two features: function 1 three features, function 2 two, function 3 one, a function past the list two | approved |
| SR_13@1.1.1 | TC_12@1.1.1 | a weight whose product with the features rounds to zero: the function one feature | approved |
| SR_14@1.1.1 | TC_13@1.1.1 | a feature the file adds to function 1 from release 3 on with launches 2 and 3: no SYS.1 of it before release 3, and from release 3 on its SYS.1 in function 1 | approved |
| SR_3@3.2.1 | TC_14@1.1.1 | every release of a size: one SYS.3 below a SYS.2 with a parent, outside the tree of SR_6, names in its source ids the key of its parent with the id 0, e.g. R2:0; no other object names a source id | approved |
| SR_4@2.2.1, SR_27@3.1.1 | TC_15@1.1.1 | every release: the requirements without a parent the file gives per level, e.g. three SYS.2 of each rproject and five SWE.1 of each lproject, each without function, feature, priority and safety | approved |
| SR_5@2.1.1 | TC_16@1.1.1 | every release that holds results: its first test result has the verdict unknown, mapped to unknown, in every library it stands in; no other result | approved |
| SR_5@2.1.1, SR_8@2.2.1 | TC_17@1.1.1 | a release that holds no result, e.g. release 1: its test cases without a result, and no verdict unknown | approved |
| SR_6@2.2.1 | TC_18@1.1.1 | every release: the SYS.2 with exactly one parent and the highest running number writes the priority of its parent with a capital first letter, e.g. Priority = High and High, and everything below it takes that spelling; no object outside that tree | approved |
| SR_7@3.1.1 | TC_19@1.1.1 | each lproject and release: one SWE.3 implemented by no source code, in every library it stands in, and the function it would share implementing the other SWE.3 alone | approved |
| SR_53@1.2.1 | TC_20@1.1.1 | every release: the last SYS.1 of function-2 carries the key of the first SYS.1 of function-1, e.g. R1F1:1, in its own module and with its own id | approved |
| SR_49@1.2.1, SR_51@1.2.1 | TC_21@1.1.1 | every release and library: one baseline, a release under its rproject and a library under its lproject, the release naming its libraries | approved |
| SR_50@2.2.1 | TC_22@1.1.1 | the artifacts of a module: no baseline names two revisions of one module, and a revision no release labels in no baseline | approved |
| SR_50@2.2.1 | TC_23@1.1.1 | the objects of a module in one baseline: all at the same revision, one per library where the module is delivered per library | approved |
| SR_50@2.2.1 | TC_24@1.1.1 | a level delivered per library: each library a revision on, its objects at the revision its artifact names | approved |
| SR_50@2.2.1 | TC_25@2.1.1 | a SYS.1 module of seven revisions over five releases: the releases reaching 0.1, 0.3, 0.4, 0.6 and 0.7, their baselines holding 0.1, 0.2, 0.4, 0.5 and 0.7, release 2 holding 0.3 in none | approved |
| SR_50@2.2.1 | TC_26@1.1.1 | a hazard and a clause of release r: revision-r | approved |
| SR_51@1.2.1 | TC_27@1.1.1 | the same organization, project, store, baseline and artifact added twice: one of each | approved |
| SR_51@1.2.1, SR_37@1.2.1 | TC_28@1.1.1 | the runs of a test case: never two in the same artifact at the same revision in the same store | approved |
| SR_54@1.2.1 | TC_29@1.1.1 | a requirement and a test case: the links to their children, test cases and results handed; the links back from a result to its test case and from a requirement to its parents empty | approved |
| SR_54@1.2.1, SR_31@4.1.1 | TC_30@1.1.1 | a component: the link to its units handed, none from a unit back to it | approved |
| SR_15@1.2.1 | TC_31@1.1.1 | the second rproject of the first organization: rproject-1.2, its third lproject lproject-1.2.3, a library counted over all releases of its lproject, e.g. library-1.1.1.20 | approved |
| SR_16@1.2.1 | TC_32@1.1.1 | function 2 with three features: function-2 and feature-2.1 to feature-2.3 | approved |
| SR_17@1.2.1 | TC_33@1.1.1 | a size of two streams: platform-1, platform-2, stream-1 and stream-2 | approved |
| SR_18@3.2.1 | TC_34@1.1.1 | each level: in the store the file assigns it, of the category of that store, e.g. SYS.1 in s-1 of the category DOORS, the text of the store naming its levels, e.g. SYS.1, SYS.2, SYS.3 | approved |
| SR_18@3.2.1, SR_47@2.2.1 | TC_35@1.1.1 | the standards and the hazard log: each in a store of its own, the standards in s-8 and the hazard log in s-9 | approved |
| SR_18@3.2.1 | TC_36@1.1.1 | a size whose data holds nothing of a store: that store left out | approved |
| SR_19@5.1.1 | TC_37@1.3.1 | every artifact: the module and the path the file gives its level, every placeholder filled with where the object stands | approved |
| SR_19@5.1.1 | TC_38@2.2.1 | every artifact: the category the file gives its level and the name of that category in the plural with the key of the level, e.g. Requirements r1 | approved |
| SR_19@5.1.1 | TC_39@1.3.1 | a SWE.3: the module of its unit, and the artifact the path of the unit | approved |
| SR_19@5.1.1, SR_22@4.1.1 | TC_40@1.3.1 | a test case of unit-1-1-1-1.c on stream-1: the path unit-1-1-1-1_stream-1.cpp; a test case of a unit of the second language: the extension of its tests, e.g. .tpt | approved |
| SR_19@5.1.1 | TC_41@2.2.1 | a test result: its file naming its stream once, a result of a SYS level its platform, e.g. unit-1-1-1-1_stream-1.xml and module-r1tr:platform-2 | approved |
| SR_19@5.1.1 | TC_42@1.3.1 | five functions, more than the three SYS.1 modules of the file: every function its SYS.1 in a module of its own, e.g. module-r1:function-4 | approved |
| SR_20@2.2.1 | TC_43@1.1.1 | the objects of a module: ids 1 to n without a gap, the key unique in its project and kept in every library and release; the three SYS.1 modules and every unit counting from 1 | approved |
| SR_20@2.2.1 | TC_44@1.1.1 | an artifact: the prefix of the objects in its module | approved |
| SR_20@2.2.1 | TC_45@1.1.1 | a hazard, a measure and clause c of standard s: HL:n counted in the hazard log of its release, and N1Ss:c | approved |
| SR_21@3.1.1 | TC_46@3.1.1 | the test cases of one level under one requirement: numbered 1 to n over every stream, platform and library, the i-th of each stream before the (i+1)-th, e.g. TC.1 on platform-2 where platform-1 runs none, no two with the same text | approved |
| SR_21@3.1.1 | TC_47@1.1.1 | the roots of one level in two lprojects of a release: numbered over both, e.g. SWE 1.6 for the first of the second when the first holds five | approved |
| SR_21@3.1.1 | TC_48@1.1.1 | a hazard, a measure, a clause and source code: the texts Hazard Ff.h, Measure Ff.h.m, Standard s clause c and SC.file.n | approved |
| SR_22@4.1.1 | TC_49@1.1.1 | a unit: its name names its component, e.g. unit-1-1-1-1.c of component-1-1-1 | approved |
| SR_22@4.1.1 | TC_50@1.1.1 | a subsystem of five components and the languages .c and .m: two components in .c and three in .m | approved |
| SR_23@3.2.1 | TC_51@1.1.1 | the five releases of small: the SYS.1 one launch in releases 1 and 2, two in 3 and 4, three in 5, one line per platform, e.g. platform-1=1_branch-1,2_branch-1, the original empty | approved |
| SR_23@3.2.1, SR_14@1.1.1 | TC_52@1.1.1 | the SYS.1 of a feature added from a later release on: the launches of that feature, e.g. 2 and 3 | approved |
| SR_23@3.2.1 | TC_53@1.1.1 | a size of one stream: the SYS.1 still one line for platform-1 and one for platform-2 | approved |
| SR_24@1.2.1 | TC_54@1.1.1 | releases 1 and 2 with one launch, 3 and 4 with two, 5 with three: version-1, version-2 and version-3, on the requirements and on their tests alike | approved |
| SR_25@2.2.1 | TC_55@1.1.1 | every requirement below a SYS.1 down to SWE.1: the feature of its tree | approved |
| SR_25@2.2.1, SR_34@2.2.1 | TC_56@1.1.1 | every requirement below a SYS.1: the launches of its parents, the union where it has several | approved |
| SR_25@2.2.1, SR_26@2.2.1 | TC_57@1.1.1 | every test case of the six test levels: the function, the feature and the priority of the requirement it tests | approved |
| SR_26@2.2.1 | TC_58@1.1.1 | the SYS.1 of a release: high, medium and low at three, five and two in ten, in the order generated | approved |
| SR_26@2.2.1 | TC_59@1.1.1 | every requirement and test case below a SYS.1: the priority of its parent, as Priority = high and high | approved |
| SR_26@2.2.1 | TC_60@1.1.1 | a test result: the mapped priority of its test case alone | approved |
| SR_26@2.2.1, SR_34@2.2.1 | TC_61@1.1.1 | two priorities, each high, medium, low, none or unknown: the higher of the two, high before medium before low, none where neither is known | approved |
| SR_56@1.1.1 | TC_62@1.1.1 | the file giving the verification method test and the design technique equivalence partitioning: every requirement the method, every test case the technique, a test procedure, a test result and a hazard none | approved |
| SR_27@3.1.1 | TC_63@1.1.1 | the levels of the file: every level with a count per parent above zero built, as many as the count times its parents, a level with zero none | approved |
| SR_27@3.1.1, SR_36@2.1.1 | TC_64@2.1.1 | a test level: per requirement the test cases the revision of its release gives, all of them in the last library of the release; per test case the results that revision gives, one count per library | approved |
| SR_27@3.1.1 | TC_65@1.1.1 | the levels below SWE.3 and SWE.2: more unit tests than integration tests | approved |
| SR_27@3.1.1 | TC_66@1.1.1 | a release: the trees generated first by function and feature, then the requirements without a parent, then the later features, each depth first | approved |
| SR_28@1.2.1 | TC_67@1.1.1 | a revision giving n SYS.1 per feature: every feature n SYS.1 in its release; a release past the list of revisions the last revision | approved |
| SR_29@1.2.1 | TC_68@1.1.1 | an rproject of three lprojects: SYS.3 and the levels below in each lproject, each carrying it as its project, the levels above in the rproject | approved |
| SR_30@4.1.1 | TC_69@1.1.1 | an object the release before holds: in every library of this release; one it does not hold: from the library it enters on | approved |
| SR_30@4.1.1, SR_21@3.1.1 | TC_70@1.1.1 | a test case under a requirement of a level per library: one object with one key and one text in every library its requirement stands in | approved |
| SR_30@4.1.1 | TC_71@1.1.1 | a test case and its results: in the library of the requirement it tests | approved |
| SR_30@4.1.1, SR_39@2.2.1 | TC_72@1.1.1 | a new test procedure: from the first library a test case it carries enters, so in every library each SWE.6 test case has its procedure and each procedure a test case | approved |
| SR_31@4.1.1 | TC_73@1.1.1 | a subsystem: cut into the components the file gives, each into its units, built anew in each release, each component under a subsystem that exists | approved |
| SR_31@4.1.1 | TC_74@1.1.1 | every component and unit: level SWE.3, category component or unit, no stream, a unit with the text component/unit | approved |
| SR_31@4.1.1 | TC_75@1.1.1 | a component and a unit: linked to no requirement | approved |
| SR_31@4.1.1 | TC_76@1.1.1 | a size of one component per subsystem: every SWE.3 in that component | approved |
| SR_32@3.1.1 | TC_77@1.1.1 | the SWE.3 of a subsystem of C components: component n holding n of C(C+1)/2, within one turn of the pattern | approved |
| SR_32@3.1.1 | TC_78@1.1.1 | a SWE.3 over libraries and releases: the same component and unit in every one | approved |
| SR_32@3.1.1 | TC_79@1.1.1 | every unit of every component: at least one SWE.3 | approved |
| SR_32@3.1.1 | TC_80@1.1.1 | every component a requirement names: one the data holds | approved |
| SR_32@3.1.1 | TC_81@1.1.1 | the levels: every SWE.3 and the first C SWE.2 of a subsystem name a component, the other SWE.2 and every other level none | approved |
| SR_32@3.1.1, SR_52@1.2.1 | TC_82@1.1.1 | the SWE.2 of a subsystem and release: C describing a component and tested by integration tests, 20 describing none and tested by none | approved |
| SR_33@4.1.1 | TC_83@1.1.1 | the SWE.1 of a subsystem: two SWE.3 each while the share of its tree lasts, then one, every SWE.1 at least one | approved |
| SR_34@2.2.1 | TC_84@1.1.1 | the SYS.2 with a parent: three in ten hang under two to four SYS.1 | approved |
| SR_34@2.2.1 | TC_85@1.1.1 | a shared SYS.2: the feature of each of its parents, at most one per parent | approved |
| SR_34@2.2.1 | TC_86@1.1.1 | the parents of a shared SYS.2: from more than one function | approved |
| SR_34@2.2.1 | TC_87@1.1.1 | a shared SYS.2 whose parents ask for different priorities: the highest of them, handed down | approved |
| SR_52@1.2.1 | TC_88@1.1.1 | an lproject of C components in a release: 20 + C SWE.2, one each under the first 20 + C SWE.1 with a parent; the other SWE.1 and the SWE.1 without a parent none | approved |
| SR_55@1.2.1 | TC_89@1.1.1 | every SYS.1, also one a clause names or a measure controls, and every requirement without a parent: marked as a root; a requirement with a parent not | approved |
| SR_35@4.1.1 | TC_90@1.1.1 | a test level of two streams: on the full stream every test case, on the other those whose requirement has an even running number, the same in every library and release | approved |
| SR_35@4.1.1 | TC_91@2.1.1 | the MiL results: on both streams, the second about half of the first | approved |
| SR_35@4.1.1, SR_17@1.2.1 | TC_92@2.1.1 | every test level: test cases and results on both of its streams, platform-1 and platform-2 for a SYS level, stream-1 and stream-2 for a SWE level | approved |
| SR_35@4.1.1 | TC_93@1.1.1 | a size of one stream: every test case run on it | approved |
| SR_36@2.1.1 | TC_94@1.1.1 | the runs of the revisions, e.g. none in release 1, one in 2 and two from 3 on, repeated runs off: one result per test case, the last run, as run 1 | approved |
| SR_37@1.2.1 | TC_95@1.1.1 | repeated runs on: as many results per test case as the revision gives, each one revision on from the run before | approved |
| SR_37@1.2.1 | TC_96@1.1.1 | repeated runs on: only the last run in the library of its test case, the earlier in none | approved |
| SR_38@5.1.1 | TC_97@1.1.1 | a test result: the verdict pass or fail as the original, mapped to passed or failed | approved |
| SR_38@5.1.1 | TC_98@1.1.1 | the delivered runs of the libraries of a release: failed at the share of the library, from that of its revision in the first library towards that of the next in the last | approved |
| SR_38@5.1.1, SR_40@4.1.1 | TC_99@1.1.1 | the last library of a release at a share of 0.1: exactly every tenth result failed, n times the share reaching the whole number | approved |
| SR_38@5.1.1 | TC_100@1.1.1 | two runs of a test case: not the same verdicts on the same test cases | approved |
| SR_39@2.2.1 | TC_101@1.1.1 | a SWE.6 test procedure: carries the test cases of every stream, holds their results, each test case taking back those of its own stream | approved |
| SR_40@4.1.1 | TC_102@1.1.1 | every revision of the file: its shares of draft, review and approved adding to one | approved |
| SR_40@4.1.1 | TC_103@1.1.1 | the items of a revision at the shares of its states, e.g. 0.4, 0.3 and 0.3: each state at its share, within one | approved |
| SR_40@4.1.1 | TC_104@1.1.1 | the libraries of a release: the states move from those of its revision towards those of the next, library by library | approved |
| SR_40@4.1.1, SR_38@5.1.1 | TC_105@1.1.1 | tiny, the smallest size: a settled state among its test cases, and passed and failed results | approved |
| SR_41@1.2.1 | TC_106@1.1.1 | the last release: every SYS.1, SYS.2 and SYS.3 approved, whatever share its revision gives | approved |
| SR_42@6.1.1, SR_48@3.1.1 | TC_107@1.1.1 | source code: new where the library before does not hold its function, also after it was deleted, changed where it implements other requirements than there, unchanged else | approved |
| SR_42@6.1.1 | TC_108@1.1.1 | test procedures in a library: new where the library before does not hold them, of the others changed at the share of the revision, e.g. 0.1, unchanged the rest | approved |
| SR_42@6.1.1, SR_46@1.2.1 | TC_109@1.1.1 | a clause: its own state as the original Status = applicable or tailored and the mapped state | approved |
| SR_43@1.2.1 | TC_110@1.1.1 | function 1 of a release: two hazards, hazard 1 one measure and hazard 2 two, each measure its SYS.1 of function 1, each SYS.1 controlled by one measure at most and staying a root | approved |
| SR_44@1.2.1 | TC_111@1.1.1 | the classes B, QM, D, A and C and the ranking QM, A, B, C, D: the hazards those classes in turn, a measure that of its hazard, every SYS.1 a measure controls and everything below at least that class | approved |
| SR_44@1.2.1 | TC_112@1.1.1 | a SYS.1 no measure controls: no class | approved |
| SR_45@2.2.1 | TC_113@1.1.1 | the standards of small: three of five clauses each, built in every release, each clause addressed by one or two requirements, every level from r1 to r7 among them | approved |
| SR_46@1.2.1 | TC_114@1.1.1 | a standard of five clauses: clause 5 tailored, clauses 1 to 4 applicable | approved |
| SR_47@2.2.1 | TC_115@1.1.1 | a standard: one artifact, in the first release, at revision 0.1; the hazard log: one artifact of h1 in every release, at 0.r, the measures without an artifact of their own | approved |
| SR_48@3.1.1 | TC_116@1.1.1 | a unit with the SWE.3 of ids 1 to 4: function 1 implements 1 and 2, function 2 implements 3 and 4, in the file of source code the file gives | approved |
| SR_48@3.1.1, SR_7@3.1.1 | TC_117@1.1.1 | a SWE.3 that does not stand in a library: the function it shares implements the other one alone there | approved |
| SR_19@5.1.1 | TC_118@1.1.1 | every artifact: as its level the key of the level that made it, e.g. r2 for SYS.2 | approved |
| SR_19@5.1.1 | TC_119@1.1.1 | an artifact of a SYS level run per platform: its platform and no stream; of a SWE level run per stream: its stream and no platform; of a level of neither, e.g. a requirement level: neither | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_48@3.1.1 | TC_116@1.1.1 | Test_AFunctionImplementsTwoSwe3OfItsUnit | generator/code_test.go |
| SR_48@3.1.1, SR_7@3.1.1 | TC_117@1.1.1 | Test_AFunctionImplementsOneAloneWhereTheOtherIsMissing | generator/code_test.go |
| SR_32@3.1.1 | TC_81@1.1.1 | Test_OnlyTheDesignAndTheArchitectureNameAComponent | generator/components_test.go |
| SR_32@3.1.1 | TC_77@1.1.1 | Test_TheComponentsCarryTheirShare | generator/components_test.go |
| SR_32@3.1.1 | TC_78@1.1.1 | Test_ARequirementKeepsItsComponent | generator/components_test.go |
| SR_32@3.1.1 | TC_80@1.1.1 | Test_EveryComponentNamedExists | generator/components_test.go |
| SR_31@4.1.1 | TC_74@1.1.1 | Test_AComponentCarriesItsAttributes | generator/components_test.go |
| SR_31@4.1.1 | TC_73@1.1.1 | Test_AComponentIsCutIntoUnits | generator/components_test.go |
| SR_19@5.1.1 | TC_39@1.3.1 | Test_TheDesignIsWrittenPerUnit | generator/components_test.go |
| SR_22@4.1.1 | TC_49@1.1.1 | Test_AUnitNamesItsComponent | generator/components_test.go |
| SR_22@4.1.1 | TC_50@1.1.1 | Test_HalfTheComponentsAreWrittenInC | generator/components_test.go |
| SR_19@5.1.1, SR_22@4.1.1 | TC_40@1.3.1 | Test_TheTestsSitInTheUnitTheyTest | generator/components_test.go |
| SR_19@5.1.1 | TC_38@2.2.1 | Test_EveryArtifactIsNamedAfterItsLevel | generator/components_test.go |
| SR_19@5.1.1 | TC_37@1.3.1 | Test_TheUnitPlaceholders | generator/components_test.go |
| SR_19@5.1.1, SR_22@4.1.1 | TC_40@1.3.1 | Test_TheUnitPlaceholders | generator/components_test.go |
| SR_35@4.1.1 | TC_90@1.1.1 | Test_EachStreamRunsHalfOfTheOneBefore | generator/components_test.go |
| SR_35@4.1.1 | TC_90@1.1.1 | Test_AStreamRunsTheSameInEveryLibrary | generator/components_test.go |
| SR_35@4.1.1 | TC_91@2.1.1 | Test_TheMilResultsRunOnBothStreams | generator/components_test.go |
| SR_19@5.1.1 | TC_37@1.3.1 | Test_EachLevelSitsWhereTheArchitecturePutsIt | generator/components_test.go |
| SR_32@3.1.1 | TC_81@1.1.1 | Test_TheArchitectureDescribesTheComponents | generator/components_test.go |
| SR_32@3.1.1, SR_52@1.2.1 | TC_82@1.1.1 | Test_TheArchitectureDescribesTheComponents | generator/components_test.go |
| SR_19@5.1.1 | TC_118@1.1.1 | Test_AnArtifactSaysItsLevel | generator/components_test.go |
| SR_19@5.1.1 | TC_38@2.2.1 | Test_AnArtifactSaysItsCategory | generator/components_test.go |
| SR_49@1.2.1, SR_51@1.2.1 | TC_21@1.1.1 | Test_ABaselineExistsOnce | generator/components_test.go |
| SR_10@1.1.1 | TC_6@1.1.1 | Test_ALibraryEndsInsideItsRelease | generator/components_test.go |
| SR_49@1.2.1, SR_51@1.2.1 | TC_21@1.1.1 | Test_ALibraryEndsInsideItsRelease | generator/components_test.go |
| SR_19@5.1.1 | TC_37@1.3.1 | Test_TheVehicleSideSitsUnderTheSystem | generator/components_test.go |
| SR_31@4.1.1 | TC_73@1.1.1 | Test_AComponentBelongsToASubsystemThatExists | generator/components_test.go |
| SR_32@3.1.1 | TC_79@1.1.1 | Test_EveryUnitIsWrittenFor | generator/components_test.go |
| SR_54@1.2.1, SR_31@4.1.1 | TC_30@1.1.1 | Test_AComponentHoldsItsUnits | generator/components_test.go |
| SR_31@4.1.1 | TC_73@1.1.1 | Test_AComponentHoldsItsUnits | generator/components_test.go |
| SR_27@3.1.1 | TC_65@1.1.1 | Test_TheUnitTestsOutnumberTheIntegrationTests | generator/components_test.go |
| SR_19@5.1.1 | TC_41@2.2.1 | Test_AResultFileNamesItsStreamOnce | generator/components_test.go |
| SR_40@4.1.1 | TC_102@1.1.1 | Test_Read | generator/configuration/configuration_test.go |
| SR_3@3.2.1 | TC_14@1.1.1 | Test_AMissingObject | generator/faults_test.go |
| SR_6@2.2.1 | TC_18@1.1.1 | Test_ASpellingThatDiffers | generator/faults_test.go |
| SR_53@1.2.1 | TC_20@1.1.1 | Test_AKeyGivenTwice | generator/faults_test.go |
| SR_7@3.1.1 | TC_19@1.1.1 | Test_AMissingImplementation | generator/faults_test.go |
| SR_5@2.1.1 | TC_16@1.1.1 | Test_AnUnknownVerdict | generator/faults_test.go |
| SR_5@2.1.1, SR_8@2.2.1 | TC_17@1.1.1 | Test_AReleaseThatHoldsNoResult | generator/faults_test.go |
| SR_43@1.2.1 | TC_110@1.1.1 | Test_AFunctionHasItsHazardsMeasuresAndControlledSys1 | generator/hazards_test.go |
| SR_44@1.2.1 | TC_111@1.1.1 | Test_TheHazardsTakeTheClassesInTurn | generator/hazards_test.go |
| SR_44@1.2.1 | TC_112@1.1.1 | Test_ASys1NoMeasureControlsHasNoClass | generator/hazards_test.go |
| SR_10@1.1.1 | TC_7@1.1.1 | Test_LibrariesThatDoNotFitShareTheirRelease | generator/hierarchy_test.go |
| SR_11@1.1.1 | TC_8@1.1.1 | Test_OnlyTheFirstRprojectHasOneLproject | generator/hierarchy_test.go |
| SR_12@1.1.1 | TC_10@1.1.1 | Test_EveryOtherLprojectDeliversTheFilesLibraries | generator/hierarchy_test.go |
| SR_29@1.2.1 | TC_68@1.1.1 | Test_FromSys3DownTheLevelsStandInEachLproject | generator/hierarchy_test.go |
| SR_54@1.2.1 | TC_29@1.1.1 | Test_TheLinksAreHandedFromAbove | generator/hierarchy_test.go |
| SR_52@1.2.1 | TC_88@1.1.1 | Test_TheFirstSwe1CarryTheSwe2 | generator/hierarchy_test.go |
| SR_33@4.1.1 | TC_83@1.1.1 | Test_TheSwe1HaveTwoSwe3WhileTheShareLasts | generator/hierarchy_test.go |
| SR_27@3.1.1 | TC_66@1.1.1 | Test_AReleaseIsGeneratedTreeByTree | generator/hierarchy_test.go |
| SR_14@1.1.1 | TC_13@1.1.1 | Test_TheSys1CarryTheLaunchesOfTheirRelease | generator/launch_test.go |
| SR_23@3.2.1 | TC_51@1.1.1 | Test_TheSys1CarryTheLaunchesOfTheirRelease | generator/launch_test.go |
| SR_23@3.2.1, SR_14@1.1.1 | TC_52@1.1.1 | Test_TheSys1CarryTheLaunchesOfTheirRelease | generator/launch_test.go |
| SR_25@2.2.1, SR_34@2.2.1 | TC_56@1.1.1 | Test_TheLaunchComesDownTheTree | generator/launch_test.go |
| SR_25@2.2.1, SR_34@2.2.1 | TC_56@1.1.1 | Test_MergedPlatformLaunch | generator/launch_test.go |
| SR_24@1.2.1 | TC_54@1.1.1 | Test_TheVersionChangesWithTheLaunches | generator/launch_test.go |
| SR_27@3.1.1 | TC_63@1.1.1 | Test_EveryParentCarriesTheCountOfItsLevel | generator/level_counts_test.go |
| SR_27@3.1.1 | TC_63@1.1.1 | Test_ALevelOfCountZeroIsNotBuilt | generator/level_counts_test.go |
| SR_27@3.1.1, SR_36@2.1.1 | TC_64@2.1.1 | Test_ARequirementHoldsAllItsTestCasesInTheLastLibrary | generator/level_counts_test.go |
| SR_50@2.2.1 | TC_25@2.1.1 | Test_ASys1ModuleRunsThroughItsRevisions | generator/module_revisions_test.go |
| SR_50@2.2.1 | TC_26@1.1.1 | Test_AHazardAndAClauseCarryTheirRelease | generator/module_revisions_test.go |
| SR_15@1.2.1 | TC_31@1.1.1 | Test_TheHierarchyIsNamedByItsNumbers | generator/names_test.go |
| SR_16@1.2.1 | TC_32@1.1.1 | Test_TheFunctionsAndFeaturesAreNamedByTheirNumbers | generator/names_test.go |
| SR_17@1.2.1 | TC_33@1.1.1 | Test_ThePlatformsAndStreamsAreNamedByTheirNumbers | generator/names_test.go |
| SR_20@2.2.1 | TC_45@1.1.1 | Test_TheHazardsAndClausesAreKeyedByTheirNumbers | generator/names_test.go |
| SR_21@3.1.1 | TC_48@1.1.1 | Test_TheHazardsClausesAndCodeReadTheirNumbers | generator/names_test.go |
| SR_55@1.2.1 | TC_89@1.1.1 | Test_TheClausesOfTheNormsAreAddressed | generator/normatives_test.go |
| SR_45@2.2.1 | TC_113@1.1.1 | Test_TheClausesOfTheNormsAreAddressed | generator/normatives_test.go |
| SR_18@3.2.1, SR_47@2.2.1 | TC_35@1.1.1 | Test_TheStandardsAndTheHazardLogAreArtifacts | generator/normatives_test.go |
| SR_47@2.2.1 | TC_115@1.1.1 | Test_TheStandardsAndTheHazardLogAreArtifacts | generator/normatives_test.go |
| SR_50@2.2.1 | TC_24@1.1.1 | Test_EveryLibraryBaselineIsARevisionOn | generator/normatives_test.go |
| SR_42@6.1.1, SR_46@1.2.1 | TC_109@1.1.1 | Test_AClauseHasItsOwnStatus | generator/normatives_test.go |
| SR_46@1.2.1 | TC_114@1.1.1 | Test_AClauseHasItsOwnStatus | generator/normatives_test.go |
| SR_35@4.1.1, SR_17@1.2.1 | TC_92@2.1.1 | Test_BothPlatformsHaveTestsOnEveryLevel | generator/platforms_test.go |
| SR_23@3.2.1 | TC_53@1.1.1 | Test_OneStreamStillLaunchesOnBothPlatforms | generator/platforms_test.go |
| SR_35@4.1.1 | TC_93@1.1.1 | Test_OneStreamRunsEveryTestcase | generator/platforms_test.go |
| SR_26@2.2.1, SR_34@2.2.1 | TC_61@1.1.1 | Test_Priorities | generator/priority_test.go |
| SR_26@2.2.1, SR_34@2.2.1 | TC_61@1.1.1 | Test_HigherPriority | generator/priority_test.go |
| SR_26@2.2.1 | TC_58@1.1.1 | Test_PriorityOf_Shares | generator/priority_test.go |
| SR_26@2.2.1 | TC_58@1.1.1 | Test_TheRootsCarryTheShares | generator/priority_test.go |
| SR_26@2.2.1 | TC_59@1.1.1 | Test_ThePriorityComesDownTheTree | generator/priority_test.go |
| SR_34@2.2.1 | TC_87@1.1.1 | Test_ASharedRequirementTakesTheHighestPriority | generator/priority_test.go |
| SR_26@2.2.1 | TC_60@1.1.1 | Test_AResultCarriesTheMappedPriorityOfItsTestcase | generator/priority_test.go |
| SR_40@4.1.1 | TC_102@1.1.1 | Test_TheSharesOfARevisionAddToOne | generator/revisions_test.go |
| SR_40@4.1.1 | TC_103@1.1.1 | Test_TheStatesComeOutAtTheirShare | generator/revisions_test.go |
| SR_38@5.1.1, SR_40@4.1.1 | TC_99@1.1.1 | Test_AShareBetweenRevisionsIsExact | generator/revisions_test.go |
| SR_25@2.2.1 | TC_55@1.1.1 | Test_TheFeatureReachesSWE1 | generator/sharing_test.go |
| SR_34@2.2.1 | TC_84@1.1.1 | Test_SomeSys2HangFromSeveralSys1 | generator/sharing_test.go |
| SR_34@2.2.1 | TC_85@1.1.1 | Test_ASharedSys2CarriesItsParentsFeatures | generator/sharing_test.go |
| SR_34@2.2.1 | TC_86@1.1.1 | Test_ASharedSys2SpreadsAcrossFunctions | generator/sharing_test.go |
| SR_18@3.2.1 | TC_34@1.1.1 | Test_EachLevelIsKeptInItsStore | generator/stores_test.go |
| SR_18@3.2.1 | TC_36@1.1.1 | Test_AStoreThatHoldsNothingIsLeftOut | generator/stores_test.go |
| SR_1@2.1.1, SR_9@1.3.1 | TC_1@1.1.1 | Test_PresetSizes | generator/synthetic_configuration_test.go |
| SR_1@2.1.1 | TC_2@1.1.1 | Test_PresetSizes | generator/synthetic_configuration_test.go |
| SR_1@2.1.1 | TC_3@2.1.1 | Test_PresetSizes | generator/synthetic_configuration_test.go |
| SR_12@1.1.1 | TC_9@1.1.1 | Test_PresetSizes_LibrariesPerReleaseReachTheData | generator/synthetic_configuration_test.go |
| SR_2@1.2.1 | TC_4@1.1.1 | Test_APresetIsTheSameWhateverRanBefore | generator/synthetic_configuration_test.go |
| SR_10@1.1.1 | TC_5@1.1.1 | Test_UseConfigurationFile | generator/synthetic_configuration_test.go |
| SR_2@1.2.1 | TC_4@1.1.1 | Test_PresetSizes_HandsOutACopy | generator/synthetic_configuration_test.go |
| SR_13@1.1.1 | TC_11@1.1.1 | Test_TheFunctionsCarryTheirShareOfTheFeatures | generator/synthetic_configuration_test.go |
| SR_13@1.1.1 | TC_12@1.1.1 | Test_TheFunctionsCarryTheirShareOfTheFeatures | generator/synthetic_configuration_test.go |
| SR_19@5.1.1 | TC_37@1.3.1 | Test_EveryArtifactSitsWhereTheFileSays | generator/synthetic_configuration_test.go |
| SR_28@1.2.1 | TC_67@1.1.1 | Test_RevisionAt | generator/synthetic_configuration_test.go |
| SR_1@2.1.1, SR_9@1.3.1 | TC_1@1.1.1 | Test_CreateSyntheticData_Formats | generator/synthetic_formats_test.go |
| SR_1@2.1.1 | TC_3@2.1.1 | Test_CreateSyntheticData_Formats | generator/synthetic_formats_test.go |
| SR_1@2.1.1 | TC_2@1.1.1 | Test_CreateSyntheticData_FormatBig | generator/synthetic_formats_test.go |
| SR_31@4.1.1 | TC_73@1.1.1 | Test_CreateSyntheticData_ComponentCounterWrapsAround | generator/synthetic_formats_test.go |
| SR_31@4.1.1 | TC_76@1.1.1 | Test_CreateSyntheticData_ComponentCounterWrapsAround | generator/synthetic_formats_test.go |
| SR_51@1.2.1 | TC_27@1.1.1 | Test_addProjectSystemBaselineArtifactFromObjects | generator/synthetic_formats_test.go |
| SR_20@2.2.1 | TC_43@1.1.1 | Test_EveryModuleCountsFromOne | generator/synthetic_keys_test.go |
| SR_20@2.2.1 | TC_44@1.1.1 | Test_TheArtifactCarriesThePrefix | generator/synthetic_keys_test.go |
| SR_19@5.1.1 | TC_119@1.1.1 | Test_AnArtifactSaysItsPlatformOrItsStream | generator/synthetic_keys_test.go |
| SR_27@3.1.1 | TC_63@1.1.1 | Test_BuildFromLevelsFollowsTheTable | generator/synthetic_levels_test.go |
| SR_27@3.1.1 | TC_63@1.1.1 | Test_BuildFromLevelsBuildsSWE5 | generator/synthetic_levels_test.go |
| SR_50@2.2.1 | TC_22@1.1.1 | Test_ABaselineIsHandedOutOnce | generator/synthetic_levels_test.go |
| SR_50@2.2.1 | TC_23@1.1.1 | Test_AModuleHasOneRevisionPerBaseline | generator/synthetic_levels_test.go |
| SR_41@1.2.1 | TC_106@1.1.1 | Test_TheSysRequirementsAreApprovedInTheLastRelease | generator/synthetic_levels_test.go |
| SR_4@2.2.1, SR_27@3.1.1 | TC_15@1.1.1 | Test_TheOrphansHangFromNothing | generator/synthetic_levels_test.go |
| SR_38@5.1.1 | TC_98@1.1.1 | Test_TheStatusMovesFromLibraryToLibrary | generator/synthetic_levels_test.go |
| SR_40@4.1.1 | TC_104@1.1.1 | Test_TheStatusMovesFromLibraryToLibrary | generator/synthetic_levels_test.go |
| SR_30@4.1.1 | TC_71@1.1.1 | Test_ATestGoesWhereItsRequirementWent | generator/synthetic_levels_test.go |
| SR_27@3.1.1, SR_36@2.1.1 | TC_64@2.1.1 | Test_TheDataFollowsTheRevisionShape | generator/synthetic_levels_test.go |
| SR_37@1.2.1 | TC_95@1.1.1 | Test_TheDataFollowsTheRevisionShape | generator/synthetic_levels_test.go |
| SR_36@2.1.1 | TC_94@1.1.1 | Test_RepeatRunsDecidesTheNumberOfRuns | generator/synthetic_levels_test.go |
| SR_37@1.2.1 | TC_95@1.1.1 | Test_RepeatRunsDecidesTheNumberOfRuns | generator/synthetic_levels_test.go |
| SR_51@1.2.1, SR_37@1.2.1 | TC_28@1.1.1 | Test_AnArtifactHoldsOneResultPerRevision | generator/synthetic_levels_test.go |
| SR_37@1.2.1 | TC_95@1.1.1 | Test_AnArtifactHoldsOneResultPerRevision | generator/synthetic_levels_test.go |
| SR_37@1.2.1 | TC_96@1.1.1 | Test_OnlyTheLastRunIsInABaseline | generator/synthetic_levels_test.go |
| SR_37@1.2.1 | TC_96@1.1.1 | Test_InNoBaseline | generator/synthetic_levels_test.go |
| SR_38@5.1.1 | TC_98@1.1.1 | Test_TheDeliveredRunsCarryTheFailureShare | generator/synthetic_levels_test.go |
| SR_38@5.1.1 | TC_100@1.1.1 | Test_TheTwoRunsAreNotCopies | generator/synthetic_levels_test.go |
| SR_25@2.2.1, SR_26@2.2.1 | TC_57@1.1.1 | Test_TestcasesCarryFeatureFunctionAndPriority | generator/synthetic_levels_test.go |
| SR_40@4.1.1, SR_38@5.1.1 | TC_105@1.1.1 | Test_TinyCarriesASettledStateAndBothVerdicts | generator/synthetic_levels_test.go |
| SR_19@5.1.1 | TC_42@1.3.1 | Test_EveryFunctionHasASys1ModuleOfItsOwn | generator/synthetic_levels_test.go |
| SR_30@4.1.1 | TC_69@1.1.1 | Test_AnOldObjectStandsInEveryLibrary | generator/synthetic_levels_test.go |
| SR_30@4.1.1, SR_21@3.1.1 | TC_70@1.1.1 | Test_ATestcaseIsTheSameInEveryLibrary | generator/synthetic_levels_test.go |
| SR_21@3.1.1 | TC_46@3.1.1 | Test_TheTestcasesOfARequirementAreNumberedOverEveryStream | generator/synthetic_levels_test.go |
| SR_21@3.1.1 | TC_47@1.1.1 | Test_ARootIsNumberedOverEveryLprojectOfItsRelease | generator/synthetic_levels_test.go |
| SR_31@4.1.1 | TC_75@1.1.1 | Test_AComponentIsLinkedToNoRequirement | generator/synthetic_levels_test.go |
| SR_42@6.1.1, SR_48@3.1.1 | TC_107@1.1.1 | Test_TheChangeIsAgainstTheLastRevision | generator/synthetic_levels_test.go |
| SR_42@6.1.1 | TC_108@1.1.1 | Test_ATestProcedureChangesAtTheShareOfItsRevision | generator/synthetic_levels_test.go |
| SR_30@4.1.1, SR_39@2.2.1 | TC_72@1.1.1 | Test_ATestProcedureStandsWithTheCasesItCarries | generator/synthetic_levels_test.go |
| SR_56@1.1.1 | TC_62@1.1.1 | Test_TheMethodsComeFromTheFile | generator/synthetic_levels_test.go |
| SR_30@4.1.1, SR_39@2.2.1 | TC_72@1.1.1 | Test_ImplementCases_EveryProcedureCarriesItsCases | generator/synthetic_procedures_test.go |
| SR_39@2.2.1 | TC_101@1.1.1 | Test_ImplementCases_EveryProcedureCarriesItsCases | generator/synthetic_procedures_test.go |
| SR_38@5.1.1 | TC_97@1.1.1 | Test_ATestresultHasItsOwnVerdict | generator/testresult_status_test.go |
| SR_40@4.1.1, SR_38@5.1.1 | TC_105@1.1.1 | Test_ATestresultHasItsOwnVerdict | generator/testresult_status_test.go |
| SR_38@5.1.1 | TC_97@1.1.1 | Test_MappedVerdict | generator/testresult_status_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|

## Deviations

`<empty>`

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_48@3.1.1 | TC_116@1.1.1 | approved | Test_AFunctionImplementsTwoSwe3OfItsUnit | no test result |
| SR_48@3.1.1, SR_7@3.1.1 | TC_117@1.1.1 | approved | Test_AFunctionImplementsOneAloneWhereTheOtherIsMissing | no test result |
| SR_32@3.1.1 | TC_81@1.1.1 | approved | Test_OnlyTheDesignAndTheArchitectureNameAComponent | no test result |
| SR_32@3.1.1 | TC_77@1.1.1 | approved | Test_TheComponentsCarryTheirShare | no test result |
| SR_32@3.1.1 | TC_78@1.1.1 | approved | Test_ARequirementKeepsItsComponent | no test result |
| SR_32@3.1.1 | TC_80@1.1.1 | approved | Test_EveryComponentNamedExists | no test result |
| SR_31@4.1.1 | TC_74@1.1.1 | approved | Test_AComponentCarriesItsAttributes | no test result |
| SR_31@4.1.1 | TC_73@1.1.1 | approved | Test_AComponentIsCutIntoUnits | no test result |
| SR_19@5.1.1 | TC_39@1.3.1 | approved | Test_TheDesignIsWrittenPerUnit | no test result |
| SR_22@4.1.1 | TC_49@1.1.1 | approved | Test_AUnitNamesItsComponent | no test result |
| SR_22@4.1.1 | TC_50@1.1.1 | approved | Test_HalfTheComponentsAreWrittenInC | no test result |
| SR_19@5.1.1, SR_22@4.1.1 | TC_40@1.3.1 | approved | Test_TheTestsSitInTheUnitTheyTest | no test result |
| SR_19@5.1.1 | TC_38@2.2.1 | approved | Test_EveryArtifactIsNamedAfterItsLevel | no test result |
| SR_19@5.1.1 | TC_37@1.3.1 | approved | Test_TheUnitPlaceholders | no test result |
| SR_19@5.1.1, SR_22@4.1.1 | TC_40@1.3.1 | approved | Test_TheUnitPlaceholders | no test result |
| SR_35@4.1.1 | TC_90@1.1.1 | approved | Test_EachStreamRunsHalfOfTheOneBefore | no test result |
| SR_35@4.1.1 | TC_90@1.1.1 | approved | Test_AStreamRunsTheSameInEveryLibrary | no test result |
| SR_35@4.1.1 | TC_91@2.1.1 | approved | Test_TheMilResultsRunOnBothStreams | no test result |
| SR_19@5.1.1 | TC_37@1.3.1 | approved | Test_EachLevelSitsWhereTheArchitecturePutsIt | no test result |
| SR_32@3.1.1 | TC_81@1.1.1 | approved | Test_TheArchitectureDescribesTheComponents | no test result |
| SR_32@3.1.1, SR_52@1.2.1 | TC_82@1.1.1 | approved | Test_TheArchitectureDescribesTheComponents | no test result |
| SR_19@5.1.1 | TC_118@1.1.1 | approved | Test_AnArtifactSaysItsLevel | no test result |
| SR_19@5.1.1 | TC_38@2.2.1 | approved | Test_AnArtifactSaysItsCategory | no test result |
| SR_49@1.2.1, SR_51@1.2.1 | TC_21@1.1.1 | approved | Test_ABaselineExistsOnce | no test result |
| SR_10@1.1.1 | TC_6@1.1.1 | approved | Test_ALibraryEndsInsideItsRelease | no test result |
| SR_49@1.2.1, SR_51@1.2.1 | TC_21@1.1.1 | approved | Test_ALibraryEndsInsideItsRelease | no test result |
| SR_19@5.1.1 | TC_37@1.3.1 | approved | Test_TheVehicleSideSitsUnderTheSystem | no test result |
| SR_31@4.1.1 | TC_73@1.1.1 | approved | Test_AComponentBelongsToASubsystemThatExists | no test result |
| SR_32@3.1.1 | TC_79@1.1.1 | approved | Test_EveryUnitIsWrittenFor | no test result |
| SR_54@1.2.1, SR_31@4.1.1 | TC_30@1.1.1 | approved | Test_AComponentHoldsItsUnits | no test result |
| SR_31@4.1.1 | TC_73@1.1.1 | approved | Test_AComponentHoldsItsUnits | no test result |
| SR_27@3.1.1 | TC_65@1.1.1 | approved | Test_TheUnitTestsOutnumberTheIntegrationTests | no test result |
| SR_19@5.1.1 | TC_41@2.2.1 | approved | Test_AResultFileNamesItsStreamOnce | no test result |
| SR_40@4.1.1 | TC_102@1.1.1 | approved | Test_Read | no test result |
| SR_3@3.2.1 | TC_14@1.1.1 | approved | Test_AMissingObject | no test result |
| SR_6@2.2.1 | TC_18@1.1.1 | approved | Test_ASpellingThatDiffers | no test result |
| SR_53@1.2.1 | TC_20@1.1.1 | approved | Test_AKeyGivenTwice | no test result |
| SR_7@3.1.1 | TC_19@1.1.1 | approved | Test_AMissingImplementation | no test result |
| SR_5@2.1.1 | TC_16@1.1.1 | approved | Test_AnUnknownVerdict | no test result |
| SR_5@2.1.1, SR_8@2.2.1 | TC_17@1.1.1 | approved | Test_AReleaseThatHoldsNoResult | no test result |
| SR_43@1.2.1 | TC_110@1.1.1 | approved | Test_AFunctionHasItsHazardsMeasuresAndControlledSys1 | no test result |
| SR_44@1.2.1 | TC_111@1.1.1 | approved | Test_TheHazardsTakeTheClassesInTurn | no test result |
| SR_44@1.2.1 | TC_112@1.1.1 | approved | Test_ASys1NoMeasureControlsHasNoClass | no test result |
| SR_10@1.1.1 | TC_7@1.1.1 | approved | Test_LibrariesThatDoNotFitShareTheirRelease | no test result |
| SR_11@1.1.1 | TC_8@1.1.1 | approved | Test_OnlyTheFirstRprojectHasOneLproject | no test result |
| SR_12@1.1.1 | TC_10@1.1.1 | approved | Test_EveryOtherLprojectDeliversTheFilesLibraries | no test result |
| SR_29@1.2.1 | TC_68@1.1.1 | approved | Test_FromSys3DownTheLevelsStandInEachLproject | no test result |
| SR_54@1.2.1 | TC_29@1.1.1 | approved | Test_TheLinksAreHandedFromAbove | no test result |
| SR_52@1.2.1 | TC_88@1.1.1 | approved | Test_TheFirstSwe1CarryTheSwe2 | no test result |
| SR_33@4.1.1 | TC_83@1.1.1 | approved | Test_TheSwe1HaveTwoSwe3WhileTheShareLasts | no test result |
| SR_27@3.1.1 | TC_66@1.1.1 | approved | Test_AReleaseIsGeneratedTreeByTree | no test result |
| SR_14@1.1.1 | TC_13@1.1.1 | approved | Test_TheSys1CarryTheLaunchesOfTheirRelease | no test result |
| SR_23@3.2.1 | TC_51@1.1.1 | approved | Test_TheSys1CarryTheLaunchesOfTheirRelease | no test result |
| SR_23@3.2.1, SR_14@1.1.1 | TC_52@1.1.1 | approved | Test_TheSys1CarryTheLaunchesOfTheirRelease | no test result |
| SR_25@2.2.1, SR_34@2.2.1 | TC_56@1.1.1 | approved | Test_TheLaunchComesDownTheTree | no test result |
| SR_25@2.2.1, SR_34@2.2.1 | TC_56@1.1.1 | approved | Test_MergedPlatformLaunch | no test result |
| SR_24@1.2.1 | TC_54@1.1.1 | approved | Test_TheVersionChangesWithTheLaunches | no test result |
| SR_27@3.1.1 | TC_63@1.1.1 | approved | Test_EveryParentCarriesTheCountOfItsLevel | no test result |
| SR_27@3.1.1 | TC_63@1.1.1 | approved | Test_ALevelOfCountZeroIsNotBuilt | no test result |
| SR_27@3.1.1, SR_36@2.1.1 | TC_64@2.1.1 | approved | Test_ARequirementHoldsAllItsTestCasesInTheLastLibrary | no test result |
| SR_50@2.2.1 | TC_25@2.1.1 | approved | Test_ASys1ModuleRunsThroughItsRevisions | no test result |
| SR_50@2.2.1 | TC_26@1.1.1 | approved | Test_AHazardAndAClauseCarryTheirRelease | no test result |
| SR_15@1.2.1 | TC_31@1.1.1 | approved | Test_TheHierarchyIsNamedByItsNumbers | no test result |
| SR_16@1.2.1 | TC_32@1.1.1 | approved | Test_TheFunctionsAndFeaturesAreNamedByTheirNumbers | no test result |
| SR_17@1.2.1 | TC_33@1.1.1 | approved | Test_ThePlatformsAndStreamsAreNamedByTheirNumbers | no test result |
| SR_20@2.2.1 | TC_45@1.1.1 | approved | Test_TheHazardsAndClausesAreKeyedByTheirNumbers | no test result |
| SR_21@3.1.1 | TC_48@1.1.1 | approved | Test_TheHazardsClausesAndCodeReadTheirNumbers | no test result |
| SR_55@1.2.1 | TC_89@1.1.1 | approved | Test_TheClausesOfTheNormsAreAddressed | no test result |
| SR_45@2.2.1 | TC_113@1.1.1 | approved | Test_TheClausesOfTheNormsAreAddressed | no test result |
| SR_18@3.2.1, SR_47@2.2.1 | TC_35@1.1.1 | approved | Test_TheStandardsAndTheHazardLogAreArtifacts | no test result |
| SR_47@2.2.1 | TC_115@1.1.1 | approved | Test_TheStandardsAndTheHazardLogAreArtifacts | no test result |
| SR_50@2.2.1 | TC_24@1.1.1 | approved | Test_EveryLibraryBaselineIsARevisionOn | no test result |
| SR_42@6.1.1, SR_46@1.2.1 | TC_109@1.1.1 | approved | Test_AClauseHasItsOwnStatus | no test result |
| SR_46@1.2.1 | TC_114@1.1.1 | approved | Test_AClauseHasItsOwnStatus | no test result |
| SR_35@4.1.1, SR_17@1.2.1 | TC_92@2.1.1 | approved | Test_BothPlatformsHaveTestsOnEveryLevel | no test result |
| SR_23@3.2.1 | TC_53@1.1.1 | approved | Test_OneStreamStillLaunchesOnBothPlatforms | no test result |
| SR_35@4.1.1 | TC_93@1.1.1 | approved | Test_OneStreamRunsEveryTestcase | no test result |
| SR_26@2.2.1, SR_34@2.2.1 | TC_61@1.1.1 | approved | Test_Priorities | no test result |
| SR_26@2.2.1, SR_34@2.2.1 | TC_61@1.1.1 | approved | Test_HigherPriority | no test result |
| SR_26@2.2.1 | TC_58@1.1.1 | approved | Test_PriorityOf_Shares | no test result |
| SR_26@2.2.1 | TC_58@1.1.1 | approved | Test_TheRootsCarryTheShares | no test result |
| SR_26@2.2.1 | TC_59@1.1.1 | approved | Test_ThePriorityComesDownTheTree | no test result |
| SR_34@2.2.1 | TC_87@1.1.1 | approved | Test_ASharedRequirementTakesTheHighestPriority | no test result |
| SR_26@2.2.1 | TC_60@1.1.1 | approved | Test_AResultCarriesTheMappedPriorityOfItsTestcase | no test result |
| SR_40@4.1.1 | TC_102@1.1.1 | approved | Test_TheSharesOfARevisionAddToOne | no test result |
| SR_40@4.1.1 | TC_103@1.1.1 | approved | Test_TheStatesComeOutAtTheirShare | no test result |
| SR_38@5.1.1, SR_40@4.1.1 | TC_99@1.1.1 | approved | Test_AShareBetweenRevisionsIsExact | no test result |
| SR_25@2.2.1 | TC_55@1.1.1 | approved | Test_TheFeatureReachesSWE1 | no test result |
| SR_34@2.2.1 | TC_84@1.1.1 | approved | Test_SomeSys2HangFromSeveralSys1 | no test result |
| SR_34@2.2.1 | TC_85@1.1.1 | approved | Test_ASharedSys2CarriesItsParentsFeatures | no test result |
| SR_34@2.2.1 | TC_86@1.1.1 | approved | Test_ASharedSys2SpreadsAcrossFunctions | no test result |
| SR_18@3.2.1 | TC_34@1.1.1 | approved | Test_EachLevelIsKeptInItsStore | no test result |
| SR_18@3.2.1 | TC_36@1.1.1 | approved | Test_AStoreThatHoldsNothingIsLeftOut | no test result |
| SR_1@2.1.1, SR_9@1.3.1 | TC_1@1.1.1 | approved | Test_PresetSizes | no test result |
| SR_1@2.1.1 | TC_2@1.1.1 | approved | Test_PresetSizes | no test result |
| SR_1@2.1.1 | TC_3@2.1.1 | approved | Test_PresetSizes | no test result |
| SR_12@1.1.1 | TC_9@1.1.1 | approved | Test_PresetSizes_LibrariesPerReleaseReachTheData | no test result |
| SR_2@1.2.1 | TC_4@1.1.1 | approved | Test_APresetIsTheSameWhateverRanBefore | no test result |
| SR_10@1.1.1 | TC_5@1.1.1 | approved | Test_UseConfigurationFile | no test result |
| SR_2@1.2.1 | TC_4@1.1.1 | approved | Test_PresetSizes_HandsOutACopy | no test result |
| SR_13@1.1.1 | TC_11@1.1.1 | approved | Test_TheFunctionsCarryTheirShareOfTheFeatures | no test result |
| SR_13@1.1.1 | TC_12@1.1.1 | approved | Test_TheFunctionsCarryTheirShareOfTheFeatures | no test result |
| SR_19@5.1.1 | TC_37@1.3.1 | approved | Test_EveryArtifactSitsWhereTheFileSays | no test result |
| SR_28@1.2.1 | TC_67@1.1.1 | approved | Test_RevisionAt | no test result |
| SR_1@2.1.1, SR_9@1.3.1 | TC_1@1.1.1 | approved | Test_CreateSyntheticData_Formats | no test result |
| SR_1@2.1.1 | TC_3@2.1.1 | approved | Test_CreateSyntheticData_Formats | no test result |
| SR_1@2.1.1 | TC_2@1.1.1 | approved | Test_CreateSyntheticData_FormatBig | no test result |
| SR_31@4.1.1 | TC_73@1.1.1 | approved | Test_CreateSyntheticData_ComponentCounterWrapsAround | no test result |
| SR_31@4.1.1 | TC_76@1.1.1 | approved | Test_CreateSyntheticData_ComponentCounterWrapsAround | no test result |
| SR_51@1.2.1 | TC_27@1.1.1 | approved | Test_addProjectSystemBaselineArtifactFromObjects | no test result |
| SR_20@2.2.1 | TC_43@1.1.1 | approved | Test_EveryModuleCountsFromOne | no test result |
| SR_20@2.2.1 | TC_44@1.1.1 | approved | Test_TheArtifactCarriesThePrefix | no test result |
| SR_19@5.1.1 | TC_119@1.1.1 | approved | Test_AnArtifactSaysItsPlatformOrItsStream | no test result |
| SR_27@3.1.1 | TC_63@1.1.1 | approved | Test_BuildFromLevelsFollowsTheTable | no test result |
| SR_27@3.1.1 | TC_63@1.1.1 | approved | Test_BuildFromLevelsBuildsSWE5 | no test result |
| SR_50@2.2.1 | TC_22@1.1.1 | approved | Test_ABaselineIsHandedOutOnce | no test result |
| SR_50@2.2.1 | TC_23@1.1.1 | approved | Test_AModuleHasOneRevisionPerBaseline | no test result |
| SR_41@1.2.1 | TC_106@1.1.1 | approved | Test_TheSysRequirementsAreApprovedInTheLastRelease | no test result |
| SR_4@2.2.1, SR_27@3.1.1 | TC_15@1.1.1 | approved | Test_TheOrphansHangFromNothing | no test result |
| SR_38@5.1.1 | TC_98@1.1.1 | approved | Test_TheStatusMovesFromLibraryToLibrary | no test result |
| SR_40@4.1.1 | TC_104@1.1.1 | approved | Test_TheStatusMovesFromLibraryToLibrary | no test result |
| SR_30@4.1.1 | TC_71@1.1.1 | approved | Test_ATestGoesWhereItsRequirementWent | no test result |
| SR_27@3.1.1, SR_36@2.1.1 | TC_64@2.1.1 | approved | Test_TheDataFollowsTheRevisionShape | no test result |
| SR_37@1.2.1 | TC_95@1.1.1 | approved | Test_TheDataFollowsTheRevisionShape | no test result |
| SR_36@2.1.1 | TC_94@1.1.1 | approved | Test_RepeatRunsDecidesTheNumberOfRuns | no test result |
| SR_37@1.2.1 | TC_95@1.1.1 | approved | Test_RepeatRunsDecidesTheNumberOfRuns | no test result |
| SR_51@1.2.1, SR_37@1.2.1 | TC_28@1.1.1 | approved | Test_AnArtifactHoldsOneResultPerRevision | no test result |
| SR_37@1.2.1 | TC_95@1.1.1 | approved | Test_AnArtifactHoldsOneResultPerRevision | no test result |
| SR_37@1.2.1 | TC_96@1.1.1 | approved | Test_OnlyTheLastRunIsInABaseline | no test result |
| SR_37@1.2.1 | TC_96@1.1.1 | approved | Test_InNoBaseline | no test result |
| SR_38@5.1.1 | TC_98@1.1.1 | approved | Test_TheDeliveredRunsCarryTheFailureShare | no test result |
| SR_38@5.1.1 | TC_100@1.1.1 | approved | Test_TheTwoRunsAreNotCopies | no test result |
| SR_25@2.2.1, SR_26@2.2.1 | TC_57@1.1.1 | approved | Test_TestcasesCarryFeatureFunctionAndPriority | no test result |
| SR_40@4.1.1, SR_38@5.1.1 | TC_105@1.1.1 | approved | Test_TinyCarriesASettledStateAndBothVerdicts | no test result |
| SR_19@5.1.1 | TC_42@1.3.1 | approved | Test_EveryFunctionHasASys1ModuleOfItsOwn | no test result |
| SR_30@4.1.1 | TC_69@1.1.1 | approved | Test_AnOldObjectStandsInEveryLibrary | no test result |
| SR_30@4.1.1, SR_21@3.1.1 | TC_70@1.1.1 | approved | Test_ATestcaseIsTheSameInEveryLibrary | no test result |
| SR_21@3.1.1 | TC_46@3.1.1 | approved | Test_TheTestcasesOfARequirementAreNumberedOverEveryStream | no test result |
| SR_21@3.1.1 | TC_47@1.1.1 | approved | Test_ARootIsNumberedOverEveryLprojectOfItsRelease | no test result |
| SR_31@4.1.1 | TC_75@1.1.1 | approved | Test_AComponentIsLinkedToNoRequirement | no test result |
| SR_42@6.1.1, SR_48@3.1.1 | TC_107@1.1.1 | approved | Test_TheChangeIsAgainstTheLastRevision | no test result |
| SR_42@6.1.1 | TC_108@1.1.1 | approved | Test_ATestProcedureChangesAtTheShareOfItsRevision | no test result |
| SR_30@4.1.1, SR_39@2.2.1 | TC_72@1.1.1 | approved | Test_ATestProcedureStandsWithTheCasesItCarries | no test result |
| SR_56@1.1.1 | TC_62@1.1.1 | approved | Test_TheMethodsComeFromTheFile | no test result |
| SR_30@4.1.1, SR_39@2.2.1 | TC_72@1.1.1 | approved | Test_ImplementCases_EveryProcedureCarriesItsCases | no test result |
| SR_39@2.2.1 | TC_101@1.1.1 | approved | Test_ImplementCases_EveryProcedureCarriesItsCases | no test result |
| SR_38@5.1.1 | TC_97@1.1.1 | approved | Test_ATestresultHasItsOwnVerdict | no test result |
| SR_40@4.1.1, SR_38@5.1.1 | TC_105@1.1.1 | approved | Test_ATestresultHasItsOwnVerdict | no test result |
| SR_38@5.1.1 | TC_97@1.1.1 | approved | Test_MappedVerdict | no test result |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #252 | testreport 43c5439 |
