# Software requirements of generator-trace (r5)

What the generator has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink one requirement of the architecture (r3) on the generator: the subsystem itself
(ARC_291) for the sizes, the data set of known content (ARC_129) for what the data holds and the
faults, and the interface to the storage (ARC_292) for the baselines, the revisions and what keeps
two objects apart. These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests the
generator.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them. The field `component` groups them by the part of the generator that
realizes them: `sizes`, `names`, `attributes`, `tree`, `tests`, `states`, `hazards`, `normatives`,
`code`, `faults` and `hand-over`.

## Configuration

What the generator builds comes from a configuration file, so that a size of one's own, a share or
a store needs no change of the code and no change of a requirement. A requirement names the rule; the
value is the file's, e.g. SR_1 for the sizes, SR_18 for the stores. The generator reads the file
named on its command line, and `generator/configuration.yaml` where none is named; it is delivered
with the generator and holds tiny, small, medium, large and big. Its form is given by
[configuration.schema.json](../schemas/configuration.schema.json): the sizes; the start, the days of
a release and of a library; the weights and the later features of the functions; the shares of the
priorities and of the shared SYS.2; the revisions, the launches and the cut of a subsystem; the
languages; the stores and the levels; the safety classes.

The file holds what the requirements take from it. What else the generator needs of a level, e.g.
the label `SYS 1.` that the text of SR_21 is built from, stays in the code and is matched to a level
of the file by its name.

## Known content

A test of the reporter has to know what the data holds before it asks for it: which names, how
many objects at which level, which states. So the content is fixed down to the name and the
count, and the same configuration and the same size give the same data on every run (SR_2).
Whoever writes a test takes the values from the configuration file, not from a run of the
generator.

The tables below show the values of the file as delivered, as an example. The file is what
holds; a table here may lag behind it.

**Table presets** - e.g. the sizes as delivered

| Size | Organizations | RProjects | LProjects | Releases | Libraries per release | Functions | Features | Streams | Components | Units per component | Requirements per unit | Standards |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| tiny | 1 | 1 | 1 | 2 | 2, 4, 6, 8, 10 | 2 | 2 | 1 | 2 | 1 | 1 | 3 |
| small | 1 | 1 | 1 | 5 | 2, 3, 4, 5, 6 | 3 | 5 | 2 | 10 | 12 | 8 | 3 |
| medium | 1 | 2 | 3 | 5 | 2, 4, 6, 8, 10 | 3 | 10 | 2 | 10 | 12 | 8 | 15 |
| large | 1 | 1 | 2 | 3 | 2, 4, 6, 8, 10 | 4 | 20 | 2 | 10 | 12 | 8 | 15 |
| big | 2 | 2 | 3 | 3 | 2, 4, 6, 8, 10 | 5 | 40 | 2 | 10 | 12 | 10 | 15 |

Every standard has five clauses, and repeated runs are off in every size.

**Table names** - e.g. the names of the hierarchy (SR_15)

| Kind | Name | e.g. |
|---|---|---|
| organization | organization-n | organization-1 |
| rproject | rproject-n.m | rproject-1.2 |
| lproject | lproject-n.m.o | lproject-1.2.3 |
| release | release-n.m.r | release-1.2.3, the third release of rproject-1.2 |
| library | library-n.m.o.l | library-1.1.1.20, the last library of lproject-1.1.1 in small |

A name carries the numbers of its parents, so it is unique where the storage asks for it: a
project, rprojects and lprojects alike, once in its organization; a baseline, releases and
libraries alike, once in its project. A library is counted over all releases of its lproject, so
its number also says the order it was delivered in.

**Table launches** - e.g. the launches of the SYS.1 of a release as delivered (SR_23, SR_24)

| Release | Launches | Version |
|---|---|---|
| 1 | 1 | version-1 |
| 2 | 1 | version-1 |
| 3 | 1, 2 | version-2 |
| 4 | 1, 2 | version-2 |
| 5 and later | 1, 2, 3 | version-3 |

Both platforms carry the same launches, each under its own branch: release 3 writes
`platform-1=1_branch-1,2_branch-1` and `platform-2=1_branch-2,2_branch-2`.

**Table revisions** - e.g. what each revision holds as delivered (SR_28, SR_36, SR_38, SR_40)

| Revision | SYS.1 per feature | Test cases per requirement | Runs per test case | Draft | Review | Approved | Failed |
|---|---|---|---|---|---|---|---|
| 1 | 3 | 1 | 0 | 1.0 | 0 | 0 | 0.5 |
| 2 | 4 | 1 | 1 | 0.8 | 0.2 | 0 | 0.5 |
| 3 | 5 | 2 | 2 | 0.4 | 0.3 | 0.3 | 0.5 |
| 4 | 6 | 2 | 2 | 0.2 | 0.2 | 0.6 | 0.1 |
| 5 | 7 | 2 | 2 | 0.1 | 0.1 | 0.8 | 0.05 |
| 6 | 8 | 2 | 2 | 0.02 | 0.03 | 0.95 | 0.02 |

A release follows the revision of its number: release 1 revision 1, and every release past the
table the last row.

**Table levels** - e.g. the levels as delivered (SR_18, SR_19, SR_27, SR_35)

The levels run from SYS.1 at the top to the source code at the bottom. A test case hangs under the
requirement it verifies, a result under its test case. In module and path a placeholder stands in braces: `{rp}` the number of the rproject, `{lp}` of
the lproject in it, `{p}` of the platform, `{s}` of the stream, `{f}` of the function, `{standard}` of
the standard; `{component}` the name of the component, `{unit}` that of the unit without its
extension, and `{unit_ext}`, `{test_ext}` and `{source_ext}` the extensions of the unit, of its tests
and of its source code, e.g. `.m`, `.tpt` and `.c` (SR_19, SR_22).

| Level | Key | Under | Per parent | Per | Per library | Store | Module | Path of the artifact | Category |
|---|---|---|---|---|---|---|---|---|---|
| SYS.1 | r1 | - | the revision | - | no | s-1 | module-r1:function-{f} | system/system-{rp}/requirements/stakeholder-specification/KuFu-{f} | Requirement |
| VAL.1 TC | r1tc | SYS.1 | 1 | platform, full: platform-2 | no | s-4 | module-r1tc:platform-{p} | system/system-{rp}/testcases/vehicle/KuFu | Testprocedure |
| VAL.1 TR | r1tr | VAL.1 TC | the runs | platform | no | s-5, s-6 | module-r1tr:platform-{p} | system/system-{rp}/testresults/vehicle/KuFu_platform-{p} | Testreport |
| SYS.2 | r2 | SYS.1 | 2, and 3 without a parent | - | no | s-1 | module-r2 | system/system-{rp}/requirements/specification/Systempflichtenheft | Requirement |
| SYS.5 TC | r2tc | SYS.2 | 1 | platform, full: platform-2 | no | s-4 | module-r2tc:platform-{p} | system/system-{rp}/testcases/system/S-HiL | Testprocedure |
| SYS.5 TR | r2tr | SYS.5 TC | the runs | platform | no | s-5, s-6 | module-r2tr:platform-{p} | system/system-{rp}/testresults/system/S-HiL_platform-{p} | Testreport |
| SYS.3 | r3 | SYS.2 | 2 per lproject | - | no | s-1 | module-r3:project-{lp} | system/system-{rp}/requirements/subsystem/Lastenheft-{lp} | Requirement |
| SYS.4 TC | r3tc | SYS.3 | 1 | platform, full: platform-2 | no | s-4 | module-r3tc:platform-{p} | system/system-{rp}/testcases/integration/G-HiL | Testprocedure |
| SYS.4 TR HiL | r3tr | SYS.4 TC | the runs | platform | no | s-5, s-6 | module-r3tr:platform-{p} | system/system-{rp}/testresults/integration/G-HiL_platform-{p} | Testreport |
| SYS.3=SWE.1 | r4 | SYS.3 | 1 | - | no | s-2 | module-r4:project-{lp} | system/system-{rp}/subsystem/subsystem-{lp}/requirements/Lastenheft | Requirement |
| SWE.1 | r5 | SYS.3=SWE.1 | 2, and 5 without a parent | - | no | s-2 | module-r5:project-{lp} | system/system-{rp}/subsystem/subsystem-{lp}/requirements/Pflichtenheft | Requirement |
| SWE.6 TP | r5tp | SWE.1 | 1 | stream-1 | yes | s-4 | module-r5tp:project-{lp} | system/system-{rp}/subsystem/subsystem-{lp}/testprocedures/Software-Qualification | Testprocedure |
| SWE.6 TC | r5tc | SWE.1 | 1 | stream, full: stream-1 | yes | s-3 | subsystem-{lp}_stream-{s}.cpp | system/system-{rp}/subsystem/subsystem-{lp}/implementation/subsystem-{lp}_stream-{s}.cpp | Testspecification |
| SWE.6 TR PiL | r5tr | SWE.6 TC | the runs | stream | yes | s-7 | subsystem-{lp}_stream-{s}.xml | system/system-{rp}/subsystem/subsystem-{lp}/implementation/subsystem-{lp}_stream-{s}.xml | Testreport |
| SWE.2 | r6 | SWE.1 | 20 and one per component, per lproject and release | - | no | s-2 | module-r6:project-{lp} | system/system-{rp}/subsystem/subsystem-{lp}/architecture/Architecture | Requirement |
| SWE.3 | r7 | SWE.1 | SR_33 | - | yes | s-3 | {unit}{unit_ext} | .../implementation/components/{component}/units/{unit}{unit_ext} | Requirement |
| SC | sc1 | SWE.3 | one per two SWE.3 (SR_48) | - | yes | s-3 | src/{unit}{source_ext} | .../implementation/components/{component}/units/{unit}{unit_ext} | Sourcecode |
| SWE.4 TC | r7tc | SWE.3 | 1 | stream, full: stream-1 | yes | s-3 | {unit}_stream-{s}{test_ext} | .../components/{component}/units/{unit}_stream-{s}{test_ext} | Testprocedure |
| SWE.4 TR MiL | r7tr | SWE.4 TC | the runs | stream | yes | s-7 | {unit}_stream-{s}.xml | .../components/{component}/units/{unit}_stream-{s}.xml | Testreport |
| SWE.5 TC | r6tc | SWE.2 that describes a component | 5 | stream, full: stream-1 | yes | s-3 | {component}_stream-{s}.cpp | .../components/{component}/{component}_stream-{s}.cpp | Testprocedure |
| SWE.5 TR SiL | r6tr | SWE.5 TC | the runs | stream | yes | s-7 | {component}_stream-{s}.xml | .../components/{component}/{component}_stream-{s}.xml | Testreport |
| HARA | h1 | - | SR_43 | - | no | s-9 | module-hazard-log | risks/hazard-log | Hazard |
| Safety Goal | h2 | HARA | SR_43 | - | no | s-9 | module-hazard-log | risks/hazard-log | Hazard |
| Standards | n1 | - | the clauses of a standard | - | no | s-8 | module-n1:standard-{standard} | standards/standard-{standard} | Normative |

On a test level the count per parent is that of the table times the test cases per requirement of
the revision. A SWE.6 result hangs under its test case and is carried by the test procedure that
carries that test case (SR_39). The SYS.2 and SWE.1 without a parent are the fault of SR_4.

The name of an artifact is its category in the plural and the key of its level, e.g.
`Requirements r1`, `Testreports r7tr`, `Hazards h1`. Test cases are written per stream: the full
stream runs all of them, each further stream half of those of the stream before (SR_35). On a
level per platform a result is kept in s-5 on platform-1 and in s-6 on platform-2.

The prefix of a key (SR_20) is the level key with the tag of the module: `F<f>` for a function,
`P<lp>` for a project, `U<rp>.<lp>.<c>.<u>` for a unit, `C<rp>.<lp>.<c>` for a component,
`S<lp>` for a subsystem file, `PL<p>` for a platform - e.g. `R1F1:1`, `R5P1:7`,
`R7TCU1.1.1.1STREAM1:2`. A hazard and a measure are keyed `HL:n`, a clause `N1S<s>:<c>`.

**Table stores** - e.g. the stores as delivered (SR_18)

| Store | Category | Holds |
|---|---|---|
| s-1 | DOORS | SYS.1, SYS.2, SYS.3 |
| s-2 | DOORS | SYS.3=SWE.1, SWE.1, SWE.2 |
| s-3 | GIT | SWE.3, SC, SWE.4 TC, SWE.5 TC, SWE.6 TC |
| s-4 | DOORS | SWE.6 TP, VAL.1 TC, SYS.5 TC, SYS.4 TC |
| s-5 | SVN | VAL.1 TR, SYS.5 TR, SYS.4 TR on platform-1 |
| s-6 | DMS | VAL.1 TR, SYS.5 TR, SYS.4 TR on platform-2 |
| s-7 | JFROG | SWE.4 TR, SWE.5 TR, SWE.6 TR |
| s-8 | NORM | the standards |
| s-9 | CODEBEAMER | the hazard log |

**Table components** - e.g. how a subsystem is cut as delivered (SR_31)

| Subsystem | Components | Units per component |
|---|---|---|
| 1 | 5 | 6 to 8 |
| 2 | 3 | 4 to 6 |
| 3 and later | 2 | 2 to 4 |

Component n of a subsystem has min + (n-1) mod (max-min+1) units, so subsystem 1 has components of
6, 7, 8, 6 and 7 units. A size smaller than the table caps both counts: tiny has two components of
one unit each.

## Changes

Source code and a test procedure are not reviewed and approved the way a requirement is; what a
reader of them asks is what moved since the delivery before. So their state is their change against
the library before, which for the first library of a release is the last of the release before
(SR_42).

New is what that library does not hold, also where an earlier library held it; changed is what it
holds otherwise - for source code a function that differs from the one in the revision before, for a
test procedure a requirement it tests with another text; unchanged is the rest.

A function or test procedure lives from library to library: new where it first stands, then changed
or unchanged; missing from a library it is deleted there, and where it stands again it is new again.
Deleted is no state in the data - an object that is missing carries none; it says why the object is
new again.

## Faults

The generator builds faults into the data on purpose, so that the report has something to find and
a test knows what it must find (SYS_27). Each fault is one requirement, so that a test names which
fault it looks for.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-02 | - | #53 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-04 | Sizes: the configuration file of the sizes and its schema | #63 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-04 | SR_10 to SR_51: the content of the data set; Configuration: one file for all the generator builds; tables as an example of it | #62 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-04 | Configuration: placeholders in braces, what of a level stays in the code | #67 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 5.1.1 | 2026-12-04 | Configuration: the languages; table levels: the file names of a unit from placeholders | #69 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 6.1.1 | 2026-12-04 | Table levels: SWE.6 TP on stream-1 | #73 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 7.1.1 | 2026-12-05 | Table levels: h1, h2 and n1 named as the head of the process names them, HARA, Safety Goal and Standards | #93 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 8.1.1 | 2026-12-06 | Changes: what new, changed and unchanged of source code and test procedures tell, against which library | #119 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
