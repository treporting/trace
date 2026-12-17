# Software architecture of extractor-trace (r6)

The components of extractor-trace, the interfaces between them, and how they work together. A
software requirement of extractor-trace names in `component` the component that meets it; the
requirements are in [software-requirements.yaml](../requirements/software-requirements.yaml). The
document is written for whoever builds and tests extractor-trace.

## Components

| Component | What it does | Software requirements |
|---|---|---|
| configuration | takes the configuration - the file through connector-configuration -, checks it before any file is read, chooses the libraries and the folder of a subsystem, takes the releases of the libraries, the mapping of the fields, the priorities and safety classes and the head of a project, removes first the data of a release the command line names, and writes to the storage of the mode it names or to a running reporter | SR_1 to SR_4, SR_29 to SR_35, SR_41, SR_43 |
| plug-ins | runs the extraction: starts a package for each kind of content through connector-process, names each library before its files, hands each package the files of its kind, fetched once, makes the links once a baseline is complete, and ends with an error where a library or a package failed | SR_6 to SR_8, SR_36 to SR_39 |
| requirements | hands every requirement read, and every rationale and decision of an architecture as a requirement of its level | SR_9, SR_44 |
| tests | hands every test case, test procedure and test result read | SR_10 |
| code | hands every piece of code that names the requirements it implements | SR_11 |
| links | hands every link read with its two ends | SR_12 |
| hazards | hands every hazard, threat and measure read with its links | SR_42 |
| work products | hands each file read as a work product | SR_13 |
| reviews | hands the status, the reviews and the findings of the customer per work product | SR_14 to SR_16 |
| as read | hands every value as the file holds it, with its mapped (`M`) and intermediate (`I`) value, and at the end of a run the platforms, launches, safety classes and streams of the baselines of its release | SR_17, SR_18, SR_24 to SR_28, SR_45 |
| integrity | names what it could not read, counts what it read and refused, and hands its errors and warnings; the same files give the same information | SR_19 to SR_22 |
| performance | extracts a data set of size large within the time given | SR_23 |

## Interfaces

- the configuration (ARC_20 in [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product)) from the customer: connector-configuration
  reads its file, for configuration and for every package.
- the packages: plug-ins starts each through connector-process and speaks with it there; both lie
  in the repo connector.
- the files (ARC_15) and the content (ARC_297) from connector-SYSTEM: plug-ins asks the connector
  of a system for the libraries, their files and their content; the connector gives access only.
- the information (ARC_16) towards the storage: requirements, tests, code, links, hazards, work products
  and reviews hand over it.
- configuration hands plug-ins the configuration and as read the mapping; plug-ins hands each
  package the files of its kind; as read derives the values every package hands; integrity counts
  what every package read and refused.

## How they work together

configuration takes the configuration, its file through connector-configuration, and checks it.
plug-ins asks the connector of the system for each library the configuration chooses, names it, and
hands the packages its files, library by library. Each package - requirements, tests, code, links,
hazards, work products and reviews - reads its kind of object; as read gives every value its mapped and
intermediate form, and integrity keeps count of what was read and what was not.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-24 | - | #34 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-05 | extractor-content becomes extractor-trace, in the folder extractor | #91 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-09 | as read: SR_26 to SR_28, the values carried down from the parents | #149 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-10 | configuration: the priorities and the safety classes of a project, SR_29 | #162 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 5.1.1 | 2026-12-10 | configuration: the storage of the mode the configuration names, SR_30 and SR_31 | #166 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 6.1.1 | 2026-12-10 | configuration: the storage or a running reporter, SR_32 | #167 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 7.1.1 | 2026-12-11 | the run of the extraction, after the connector gives access only: SR_33 to SR_39; the connector as an interface | #181 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 8.1.1 | 2026-12-12 | the file of the configuration through connector-configuration, the start of a package through connector-process; SR_5 obsolete | #198 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 9.1.1 | 2026-12-14 | configuration: the head of a project, SR_41; hazards, a component of its own, SR_42 | #243 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 10.1.1 | 2026-12-16 | configuration: the data of a release removed before it is imported again, SR_43 | #274 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 11.1.1 | 2026-12-17 | requirements: the elements and decisions of an architecture, SR_44 | #289 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 12.1.1 | 2026-12-17 | requirements: the rationale and decisions of an architecture only, not its elements, SR_44 | #289 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 13.1.1 | 2026-12-17 | as read: SR_45, the filter values of the baselines of a release at the end of a run | #306 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
