# Software architecture of reporter-trace (r6)

The components of the reporter, the interfaces between them, and how they work together. A software
requirement of the reporter names in `component` the component that meets it; the requirements are
in [software-requirements.yaml](../requirements/software-requirements.yaml). The document is
written for whoever builds and tests the reporter.

## Components

| Component | What it does | Software requirements |
|---|---|---|
| source | reads the data set over `StorageSource` from the one mode named at its start, or from a database run with it | SR_56 to SR_61 |
| import | takes the information an extractor hands over the REST API and keeps it in the storage the reporter answers from | SR_112 |
| filters | takes the scope and the narrowings of a request and hands them to the storage, and answers what to choose from and what the narrowing left out, and each project with where it is stored and what it holds | SR_19 to SR_31, SR_108, SR_111, SR_115 |
| trace | chooses the objects the trace starts from, answers the trace the storage hands with a summary row, and the requirements without a passed test result, an implementation or a test case | SR_1 to SR_5, SR_11, SR_15, SR_117 |
| states | answers the states of the objects the trace answers, each from its mapped value | SR_18, SR_99, SR_100 |
| features | answers the rows per feature the storage groups | SR_12 |
| maturity | answers the maturity grouped by feature, with the chain it used and the steps it left out | SR_85, SR_87 to SR_89 |
| process | puts the head of the process reference model asked for over the data, and offers the models on generated data only | SR_38 to SR_41 |
| compliance | answers per clause of a standard the requirements that address it and its state | SR_35 to SR_37 |
| verification | answers the reviews of a work product and the findings of the customer | SR_103 to SR_106, SR_110 |
| baselines | answers the work products, the releases and libraries with what each baseline holds, the stores, and what changed between two baselines | SR_42 to SR_45, SR_114, SR_116 |
| structure | answers the subsystems, components and units of a project with their states | SR_46, SR_47, SR_113 |
| plausibility | analyses a data set against the rules of plausibility | SR_101, SR_102 |
| provenance | answers its revision, its data set and its completeness, a value unknown as unknown, and every list in an order of its own | SR_48 to SR_55 |
| export | answers tables as JSON or CSV, and makes reports | SR_69 to SR_73 |
| refusals | refuses a request it cannot answer, with the reason, and reads exactly the keys the REST API names | SR_62 to SR_65, SR_109 |
| access | answers a request only for an identified user and only what their role grants | SR_74 to SR_77 |
| audit | records reports and what users did | SR_78 to SR_80 |
| licence | checks the licence of a feature and answers which are licensed | SR_95, SR_96 |
| server | answers a data set of size large within the time, memory and users given | SR_90 to SR_94 |
| operation | answers that it runs, records errors and warnings, and starts with the options it takes, and with no other | SR_66 to SR_68 |
| delivery | answers its version of treporting and carries the licence texts and notices of its components | SR_97, SR_98 |

## Interfaces

- the REST API (ARC_11 in [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product)) towards the viewer and the MCP server: every component that answers
  answers over it.
- `StorageSource` (ARC_12) towards the storage: source reads the data set over it, and the storage
  hands the trace, the states, the groups per feature and the maturity under the narrowing of
  filters and the levels of process.
- the REST API store (ARC_323) towards the extractor: import takes over it what the extractor hands.
- the identity of a user (ARC_17): access takes it with every request.
- refusals, access and licence check a request before the other components answer it; filters
  hands trace, states, features, maturity, compliance and baselines the scope and the narrowing;
  process hands trace and maturity the levels; states, features and maturity count the rows of
  trace.

## How they work together

A request passes refusals, access and licence first. filters sets its scope and narrowing, process
its levels, and source reads the data set, which the storage narrows, traces and counts. trace
answers the rows; states, features and maturity answer what the storage counted; provenance says what the answer rests on, and export hands it out as a table or a
report. audit records what was reported and by whom.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-24 | - | #34 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-03 | refusals: the keys of the REST API, SR_109 | treporting/specs-and-deploy-product#107 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-09 | filters: the attributes the data carry, SR_111; verification: SR_110 | #148 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-10 | import: the information an extractor hands over the REST API, SR_112 | #167 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 5.1.1 | 2026-12-11 | operation: started with the options it takes, no release | #193 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 6.1.1 | 2026-12-12 | structure, baselines, filters and trace: the states per component, the stores, the projects, the baselines and the summary row, SR_113 to SR_117 | #203 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 7.1.1 | 2026-12-12 | source, filters, trace, states, features, maturity, process, verification, structure, provenance: what the storage does for them is the storage's | #208 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
