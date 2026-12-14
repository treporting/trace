//	the objects the data holds, a line each for the build's details
//
//	Since 2026-10-22, the user's wish: /api/v1/version answers how many
//	objects of each type the reporter holds, and the build's details say it
//	beside which data it is. The trace types under their marks - R, TC, TP,
//	TR, SC - then the hazards, the clauses of the standards and the documents.
//	Empty where the api says nothing, which BuildMark leaves out. TP and SC
//	since 2026-11-17, the user's wish.
const parts = [
	{ key: "requirements", label: "R" },
	{ key: "testcases", label: "TC" },
	{ key: "testprocedures", label: "TP" },
	{ key: "testresults", label: "TR" },
	{ key: "codes", label: "SC" },
	{ key: "hazards", label: "hazards" },
	{ key: "normatives", label: "clauses" },
	{ key: "artifacts", label: "artifacts" },
];

//
//	A line each, since the same day - the user's: one line was four times as
//	long as the build time beside it. The numbers are padded to one width so
//	they stand right-aligned in the monospace of the panel.
//
// @implements SR_44@1.2.1
export function countsLines(counts) {
	if (!counts || typeof counts !== "object") {
		return [];
	}
	const known = parts.filter((part) => typeof counts[part.key] === "number");
	const numbers = known.map((part) => counts[part.key].toLocaleString("en-US"));
	const width = Math.max(0, ...numbers.map((n) => n.length));
	return known.map((part, i) => numbers[i].padStart(width, "\u00a0") + " " + part.label);
}
