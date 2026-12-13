package storage

// The levels a vehicle project's data carries, with how many objects carry
// each.
//
//	What the check that a project's data and its head agree reads - see
//	Head.UnmappedLevels. A level is a name, and only the project's head says
//	which column it means; a name the head does not have takes its objects
//	out of every table, chart and filter without a word. Counting the levels
//	is how that is said.

// countLevels is the levels of a model's five lists, over the projects
// named.
//
//	Every object once: the lists are flat and hold each object once, which is
//	what ScopedReduced answers.
func countLevels(data SyntheticDataModel, projects map[string]bool) map[string]int {

	counted := map[string]int{}
	for _, requirement := range data.Requirements {
		if projects[requirement.Project] {
			counted[requirement.Level]++
		}
	}
	for _, testcase := range data.Testcases {
		if projects[testcase.Project] {
			counted[testcase.Level]++
		}
	}
	for _, testresult := range data.Testresults {
		if projects[testresult.Project] {
			counted[testresult.Level]++
		}
	}
	for _, hazard := range data.Hazards {
		if projects[hazard.Project] {
			counted[hazard.Level]++
		}
	}
	for _, clause := range data.Normatives {
		if projects[clause.Project] {
			counted[clause.Level]++
		}
	}
	for _, code := range data.Codes {
		if projects[code.Project] {
			counted[code.Level]++
		}
	}
	return counted
}

// LevelCounts is the levels the generated tree carries for this vehicle
// project, with how many objects carry each.
//
//	Out of the three lists ScopedReduced gathers, narrowed to the vehicle
//	project and its subsystems - a release holds the work of both.
func (m Memory) LevelCounts(organization, rproject string) (map[string]int, error) {

	data, err := m.ScopedReduced(FilterTrace{Organization: organization, RProject: rproject},
		TypeRequirement|TypeTestcase|TypeTestresult|TypeHazard|TypeNormative|TypeCode)
	if err != nil {
		return nil, err
	}

	return countLevels(data, ProjectsOfRProject(SyntheticData.Organizations, rproject)), nil
}

// levelCount is one row of a count per level.
type levelCount struct {
	Level string `gel:"level"`
	N     int64  `gel:"n"`
}

// LevelCounts is the levels this branch holds for this vehicle project, with
// how many objects carry each.
//
//	Counted in the query, one group per type: the rows themselves are 164,793
//	on the live branch and the answer is twenty numbers.
func (b Branch) LevelCounts(organization, rproject string) (map[string]int, error) {

	read, err := b.readScopeOf(FilterTrace{Organization: organization, RProject: rproject})
	if err != nil {
		return nil, &ReadError{Err: err}
	}

	counted := map[string]int{}
	for _, each := range []struct {
		what string
		typ  string
		of   ReadTypes
	}{
		{"requirements", "Requirement", TypeRequirement},
		{"testcases", "Test", TypeTestcase},
		{"testresults", "Testresult", TypeTestresult},
		{"hazards", "Hazard", TypeHazard},
		{"normatives", "Normative", TypeNormative},
		{"code", "Code", TypeCode},
	} {
		var rows []levelCount
		query := "select (group (select " + each.typ + read.where(each.of) + ") by .level) " +
			"{ level := .key.level, n := count(.elements) }"
		if err := b.query(each.what+" per level", query, &rows); err != nil {
			return nil, err
		}
		for _, row := range rows {
			counted[row.Level] += int(row.N)
		}
	}

	return counted, nil
}
