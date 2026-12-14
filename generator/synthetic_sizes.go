package generator

//
// Size control for the synthetic data generator.
//
// The sizes are a value the generator is handed, and nothing else: there is
// no package variable they are kept in between two runs. They were nineteen
// such variables until 2026-10-15, set by a preset and read all through the
// generator, and "tiny" set none of them - so a run built whatever the run
// before it had left. See PresetSizes, and CreateSyntheticDataWith for a set
// of one's own.
//
