# Software requirements of extractor-trace (r5)

What extractor-trace has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink one requirement of the architecture (r3) on extractor-trace (ARC_5),
most of them over the information towards the storage (ARC_16) or the configuration of the
customer (ARC_20). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
extractor-trace.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## Where a library lies

In GITHUB a library is a tag, found by its name. In SVN it is a folder at a revision, and where
it lies is the customer's choice - `trunk@1234` one time, `tags/lib-1.2.3@1240` the next; nothing
in the repository says which folder is which library. So a run names it, and its release, on the
command line, beside the configuration that holds for every run.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-22 | - | #16 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-11-24 | Uplinks: the requirements of the architecture on extractor-content; sections on allocation removed | #34 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-05 | extractor-content becomes extractor-trace, in the folder extractor | #91 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-11 | Where a library lies: in SVN named by a run | #194 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
