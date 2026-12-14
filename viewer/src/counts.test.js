import { describe, it, expect } from "vitest";
import { countsLines } from "./counts";

describe("the objects the data holds", () => {

	//	a line each, the numbers padded to one width so they stand right-aligned
	// @implements TC_82@1.1.1
	it("says each type on a line of its own, the trace types first", () => {
		expect(countsLines({ requirements: 13664, testcases: 89249, testprocedures: 165,
			testresults: 61466, codes: 8556, hazards: 65, normatives: 75, artifacts: 3699 }))
			.toEqual([
				"13,664 R",
				"89,249 TC",
				"\u00a0\u00a0\u00a0165 TP",
				"61,466 TR",
				"\u00a08,556 SC",
				"\u00a0\u00a0\u00a0\u00a065 hazards",
				"\u00a0\u00a0\u00a0\u00a075 clauses",
				"\u00a03,699 artifacts",
			]);
	});

	//	an older api, or data still pending: nothing, which the mark leaves out
	// @implements TC_80@2.1.1
	it("says nothing where the api said nothing", () => {
		expect(countsLines(undefined)).toEqual([]);
		expect(countsLines({})).toEqual([]);
	});
});
