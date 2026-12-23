//go:build unit

package storage

import "testing"

// the grade of each level, as the calculation stands
//
//	Not as it should be: the calculation is not defined - see MaturityGradeOf.
//	This test is here so that defining it is a
//	visible change rather than a quiet one, and so that the two writers that
//	read the rule cannot come to disagree about it again. They each had their
//	own copy of these branches.
func Test_MaturityGradeOf(t *testing.T) {

	for _, tt := range []struct {
		level string
		want  string
	}{
		{level: "SYS.1", want: "RG1"},
		{level: "SYS.2", want: "RG1"},
		{level: "SYS.3", want: "RG1"},
		{level: "SWE.1", want: "RG1"},
		{level: "SWE.2", want: "RG1"},
		{level: "SWE.3", want: "RG3"},
		{level: "SWE.4", want: "RG3"},
		//	these three land beside SYS.1, which is one of the open questions
		{level: "SWE.6", want: "RG1"},
		{level: "SYS.4", want: "RG1"},
		{level: "SYS.5", want: "RG1"},
		//	and these reach RG5 by being left out rather than by being named
		{level: "SWE.5", want: "RG5"},
		{level: "Vehicle", want: "RG5"},
		{level: "SYS.3=SWE.1", want: "RG5"},

		//	a header entry is the level and what is behind it, and the grade
		//	is read off the first word
		{level: "SWE.4 TC", want: "RG3"},
		{level: "SWE.4 TR MiL", want: "RG3"},
		{level: "SYS.4 TC", want: "RG1"},
		{level: "VAL.1 TR", want: "RG5"},

		//	a name the rule does not know, and an empty one
		{level: "SWE.9", want: "RG5"},
		{level: "", want: "RG5"},
	} {
		if got := MaturityGradeOf(tt.level); got != tt.want {
			t.Errorf("MaturityGradeOf(%q) = %q, want %q", tt.level, got, tt.want)
		}
	}
}

// the two shapes this repository asks for are not the same number as the
// columns of a file export
//
//	One int called format meant both: here a 2 is the maturity grade, there it
//	is two sub-columns per level. The types keep a 2 from meaning the wrong
//	one; this says the two sets are what they are.
func Test_TheTwoNumberingsAreApart(t *testing.T) {

	if int(ShapeSingleRequirements) != 0 || int(ShapeTotals) != 1 || int(ShapeMaturityGrade) != 2 {
		t.Errorf("the shapes are %d, %d, %d - want 0, 1, 2 as the writers branch on them",
			ShapeSingleRequirements, ShapeTotals, ShapeMaturityGrade)
	}
	if int(ColumnsName) != 1 || int(ColumnsWithUnit) != 5 {
		t.Errorf("the columns run %d to %d - want 1 to 5", ColumnsName, ColumnsWithUnit)
	}
}
