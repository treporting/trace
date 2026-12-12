# Software requirements of storage-trace (r5)

What the storage has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink one requirement of the architecture (r3) on the storage (ARC_3), most of them over
`StorageSource` (ARC_12) towards the reporter. These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests the
storage.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them. The field `component` groups them by the part of the storage that
realizes them, such as `gaps`, `states` or `maturity`.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-24 | - | #24 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-11-24 | Section Open removed | #39 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-12 | SR_20 to SR_52: the software requirements of the reporter the storage meets | #208 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
