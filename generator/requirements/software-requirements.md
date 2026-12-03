# Software requirements of generator-trace (r5)

What the generator has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink one requirement of the architecture (r3) on the generator: the subsystem itself
(ARC_291) for the sizes, and the data set of known content (ARC_129) for the faults and the
hand-over to the storage. These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests the
generator.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them. The field `component` groups them by the part of the generator that
realizes them: `sizes`, `faults` and `hand-over`.

## Sizes

The sizes come from a configuration file, so that a size of one's own needs no change of the code
(SR_1). The generator reads the file named on its command line, and `generator/sizes.yaml` where
none is named; it is delivered with the generator and holds tiny, small, medium, large and big. Its
form is given by [sizes.schema.json](../schemas/sizes.schema.json): per size the organizations,
rprojects, lprojects, releases, libraries per release, functions, features, streams, components,
units per component and requirements per unit.

## Faults

The generator builds faults into the data on purpose, so that the report has something to find and
a test knows what it must find (SYS_27). Each fault is one requirement, so that a test names which
fault it looks for.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-02 | - | #53 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-04 | Sizes: the configuration file of the sizes and its schema | #63 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
