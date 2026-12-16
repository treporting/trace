# Software architecture of storage-trace (r6)

The components of the storage, the interfaces between them, and how they work together. A software
requirement of the storage names in `component` the component that meets it; the requirements are
in [software-requirements.yaml](../requirements/software-requirements.yaml). The document is
written for whoever builds and tests the storage.

## Components

| Component | What it does | Software requirements |
|---|---|---|
| trace | hands the trace from the level asked for, each row with the objects above it and those below it down to the test results, the keys and the states counted in each cell; the trace by test case; and with each requirement the measures that control it and their hazard or threat | SR_7, SR_12, SR_20, SR_22 to SR_24 |
| gaps | marks the places of the trace where a link, a test case, an implementation or a test result is missing, and the hazards and threats without a measure or without a passed test result | SR_1 to SR_5, SR_10, SR_11 |
| verification | counts a passed inspection of the realization of a requirement as its verification | SR_18 |
| maturity | gives the maturity of a requirement, of a group, and of a level, a feature or a release | SR_13 to SR_17 |
| import | keeps the information the extractor hands in the storage of the mode configured, the same way for every mode, and removes on request the data of one release | SR_19, SR_53, SR_54 |
| states | counts the states of the requirements, of the tests and of the code, per release and per library, under the narrowing the trace answers under | SR_6, SR_8, SR_9, SR_26 |
| narrowing | narrows requirements, tests and code by function, feature, priority, safety class, platform, launch and stream, an entry found exactly, by the values an object carries from its parents; and the code by component and unit | SR_27 to SR_32, SR_37 |
| features | groups the data by feature, one group per feature or combination of features, with the states of each level below it per release | SR_25, SR_49 |
| process | holds the heads of the process reference models and the head of each project, ASPICE where a project holds none; names the levels by them and traces through a level a model lacks; and hands the priorities and safety classes of a project in their order | SR_21, SR_33 to SR_36, SR_39, SR_48 |
| objects | hands every object with its key and its state, its mapped values beside the values as read, with each requirement its verification method and with each test case its design technique | SR_50 to SR_52 |
| modes | answers from the data set in the mode configured - a database server, a data file, or data generated in memory - in the same form and order in each | SR_42 to SR_45 |
| provenance | hands the same answer for the same data set, revision and build, leaves the data set unchanged by every read, and counts the objects of each kind it holds | SR_38, SR_40, SR_41 |
| errors | tells a read that fails, with the error, from a read that found no data, and records its errors and warnings with time and cause | SR_46, SR_47 |

## Interfaces

- `StorageSource` (ARC_12 in
  [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product)) towards the
  reporter: every component hands its answer over it.
- import (ARC_13) from extractor-trace: import takes what the extractor hands, whichever mode keeps it.
- gaps reads the links of trace: a place is missing where trace has no link.
- maturity reads gaps and verification: a step is reached up to the first gap, and a requirement
  whose method is inspection is verified by its passed inspection.
- process gives trace, gaps, states and maturity the levels; narrowing narrows what trace, states,
  features and maturity hand.
- every component reads the data set through modes.

## How they work together

trace holds the links of the trace. gaps marks where a link is missing, and verification says
which requirements an inspection verifies. maturity counts from both how far each requirement has
come. states counts the states of the objects apart from the links.

modes reads the data set in the mode configured, objects hands its objects, and process names their
levels. narrowing narrows them before trace, states, features and maturity answer; provenance
says what an answer rests on, and errors records what went wrong.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-24 | - | #34 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-10 | import: the information of the extractor kept in the mode configured, SR_19 | #166 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-12 | narrowing, features, process, objects, modes, provenance and errors: what the storage does for the reporter; trace and states: the trace from any level, counted under its narrowing | #208 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-12 | The software requirements of the reporter the storage meets, SR_20 to SR_52 | #208 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 5.1.1 | 2026-12-16 | import: the data of one release removed on request, SR_54; SR_53 named in the table | #274 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
