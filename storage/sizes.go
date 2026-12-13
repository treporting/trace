package storage

// SyntheticSizeSet holds the sizes the generator works with.
//
//	LibrariesPerRelease is how many libraries the first subsystem delivers in
//	each release, in order: a subsystem that gets into its stride, cutting the
//	work into smaller pieces as the project goes on. Past the end the last
//	entry holds, so a preset with more releases than entries keeps the highest
//	rate rather than dropping to none. It is the only thing that decides how
//	many libraries there are.
type SyntheticSizeSet struct {
	Organizations              int
	RProjects                  int
	Functions                  int
	Features                   int
	Releases                   int
	LProjects                  int
	LibrariesPerRelease        []int
	Streams                    int
	ComponentsSwe3             int
	UnitsPerComponentSwe3      int
	RequirementsPerUnitSwe3    int
	RequirementsSys1           int
	MulRequirementsSys2        int
	MulRequirementsSwe1        int
	DivRequirementsSwe2        int
	TestcasesPerRequirementSys int
	TestresultsForTestcaseSys  int
	TestcasesPerRequirementSwe int
	TestresultsForTestcaseSwe  int

	//	whether a testcase that was run gets run again - see Revision.RepeatRuns;
	//	off in every preset
	RepeatRuns bool

	//	the safety classes there are, lowest first
	//
	//	The rank the generator's HigherSafety reads when a shared requirement gains a parent.
	//	ISO 26262's QM to D in every preset - see configuration.yaml of
	//	generator-trace, safety_ranking.
	Safety []string

	//	the safety classes the hazards take in turn, the first hazard first
	//
	//	A hazard draws its class from here and hands it to its measures and
	//	down every requirement they control - see BuildHazards. It replaced
	//	SafetyOfFunction on 2026-10-18, which classified the SYS.1 by their
	//	function; the safety comes from the hazard since.
	SafetyOfHazards []string

	//	how many standards a project meets, and how many clauses each has
	//
	//	Three of five up to small, fifteen of five from medium - the user's
	//	counts of 2026-10-18. See BuildNormatives.
	Standards          int
	ClausesPerStandard int
}
