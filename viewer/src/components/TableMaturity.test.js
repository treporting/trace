import { describe, it, expect, afterEach } from "vitest";
import { render, screen, cleanup, fireEvent } from "@testing-library/react";
import TableMaturity, { CellFormatter, statusOfCell, markedColumns } from "./TableMaturity";
import traceAnswer from "./testdata/maturity-features.json";
import testHead from "./testdata/configuration-head.json";

//	the maturity table against two answers the reporter really gave
//
//	testdata/maturity-features.json is a trace table, taken from a running
//	reporter-trace on -synthetic medium and trimmed to six rows.
//	testdata/configuration-head.json is the head out of /configuration of the
//	same service.
//
//	The contract they pin together: the keys of the cells in the trace answer
//	are the keys of the columns in the head. Nothing checked that - the table
//	held its own list of twenty columns with the keys written into it, and when
//	a key stopped agreeing with the server's (RequirementState becoming Status,
//	Coverages becoming Coverage) the column did not fail. It drew empty, for
//	every row, and the table looked like data nobody had entered yet.
//
//	The keys are r1 to r7 and their tests since 2026-10-15 - the V-model
//	position, not a spelling of the level's name. Both files were taken again
//	that day; the old ones said sys1 and swe4tc.
//
//	Two captured answers and not a list written out here, because a list
//	written out here is the fourth copy of the head - which is what this whole
//	change is against.

//	id, object_key, feature and row are the row's own, not columns of the
//	head: the grid numbers its own rows and the first column is the name the
//	row is listed by
const ownKeys = ["id", "object_key", "feature", "row", "method", "object_title", "lproject", "output", "coverage"];

const headKeys = testHead.headerColumns.map((c) => c.key);

afterEach(cleanup);

function renderTable(extra = {}) {
	return render(
		<TableMaturity
			initialRows={traceAnswer.rows}
			summary={traceAnswer.summary}
			head={testHead.headerColumns}
			mode="feature"
			showLevel="SYS+SWE"
			{...extra}
		/>
	);
}

describe("the two stored answers", () => {

	//	omitempty leaves an empty cell out altogether, so a key missing from a
	//	row says nothing - a key a row carries that the head does not name is
	//	the finding
	it("carries no cell key the head does not name", () => {
		const allowedKeys = [...ownKeys, ...headKeys];
		for (const row of traceAnswer.rows) {
			for (const key of Object.keys(row)) {
				expect(allowedKeys, key + " is in a row of the trace answer").toContain(key);
			}
		}
		for (const key of Object.keys(traceAnswer.summary || {})) {
			expect(allowedKeys, key + " is in the summary").toContain(key);
		}
	});

	//	the head names the columns of the table, so its names are the names the
	//	trace answer carries - both come from the same project
	it("names the same columns in the head and in the trace answer", () => {
		expect(testHead.headerColumns.map((c) => c.name)).toEqual(traceAnswer.header);
	});

	//	the order is the order the columns run in, counted from 0
	it("numbers the head from 0 without a gap", () => {
		testHead.headerColumns.forEach((c, at) => {
			expect(c.at, c.name + " stands at " + c.at).toBe(at);
		});
	});

	//	no two columns under one key: the second would draw over the first
	it("gives every column a key of its own", () => {
		expect(new Set(headKeys).size).toBe(headKeys.length);
	});
});

describe("the views of the columns", () => {

	//	every column says which views it stands in
	//
	//	Without the field a column would simply drop out of both narrowed
	//	views - an empty space where a level was, which is what this whole
	//	file is against. It is a string from the server, "sys", "swe" or
	//	"sys,swe", and the table splits it.
	it("gives every column at least one view", () => {
		for (const c of testHead.headerColumns) {
			const views = String(c.views).split(",");
			expect(views.length, c.key + " stands in no view").toBeGreaterThan(0);
			for (const v of views) {
				expect(["sys", "swe"], c.key + " stands in " + v).toContain(v);
			}
		}
	});

	//	SYS.3=SWE.1 is the system requirement that becomes the software one,
	//	so it stands in both - which is what a key-substring filter did, and
	//	what the server now says out loud
	it("shows the bridge column in both views", () => {
		expect(testHead.headerColumns.find((c) => c.name === "SYS.3=SWE.1").views)
			.toBe("sys,swe");
	});
});

describe("the maturity table", () => {

	//	react-data-grid draws only the columns it can fit, and under jsdom it
	//	measures nothing, so what reaches the dom is the frozen first column
	//	and the one beside it. Asserting all nineteen headers would be
	//	asserting the grid's virtualisation, not our contract - the keys are
	//	checked above, without a dom at all.
	function headerCells() {
		return screen.getAllByRole("columnheader").map((e) => e.textContent.trim());
	}

	it("names the first column of the features table feature, and has no title", () => {
		renderTable({ mode: "feature" });
		expect(headerCells()[0]).toBe("feature");
		expect(headerCells()).not.toContain("title");
	});

	//	the requirements tab names how a requirement is shown to be met,
	//	frozen beside the key and the title, so it stays in view while the
	//	levels scroll
	// @implements TC_114@1.1.1
	it("puts the verification method beside the key and the title on the requirements tab", () => {
		renderTable({ mode: "requirements", initialRows: [{ id: 1, object_key: "R5P1:1", method: "test", r5: "draft" }] });
		expect(headerCells().slice(0, 3)).toEqual(["key", "title", "verification_method"]);
		expect(screen.getByText("test")).toBeTruthy();
		const frozen = screen.getAllByRole("columnheader").slice(0, 3)
			.map((e) => e.className.includes("frozen"));
		expect(frozen).toEqual([true, true, true]);
	});

	//	a test case in the table is shown with its design technique, beside the
	//	key and the title
	// @implements TC_162@1.1.1
	it("puts the design technique beside the key and the title for the test cases", () => {
		renderTable({ mode: "test cases", initialRows: [{ id: 1, object_key: "TC_1", method: "boundary values", r5tc: "draft" }] });
		expect(headerCells().slice(0, 3)).toEqual(["key", "title", "design_technique"]);
		expect(screen.getByText("boundary values")).toBeTruthy();
	});

	//	the key of each object in a column headed key, and its title in one
	//	headed title, as the reporter answers them, on the requirements, the
	//	tests and the code tab with one lproject chosen; empty for a function
	// @implements TC_151@4.4.1
	it.each([
		["requirements", { id: 1, object_key: "SR_1", object_title: "show the trace", r5: "draft" }, "show the trace"],
		["test cases", { id: 1, object_key: "TC_1", object_title: "a request for the trace", r5: "draft" }, "a request for the trace"],
		["test procedures", { id: 1, object_key: "check/check_test.go@TestCheck", object_title: "func TestCheck(t *testing.T) {}", r5: "passed" }, "func TestCheck(t *testing.T) {}"],
		["test results", { id: 1, object_key: "TestCheck", object_title: "TestCheck", r5: "passed" }, "TestCheck"],
		["functions", { id: 1, object_key: "check.go@Check", r5: "draft" }, ""],
	])("shows the key and the title apart on the %s tab", (mode, row, title) => {
		const { container } = renderTable({ mode, initialRows: [{ ...row, lproject: "connector/jira" }] });
		const names = headerCells();
		expect(names).toContain("key");
		expect(names).toContain("title");
		const cells = container.querySelectorAll('[role="row"][aria-rowindex="3"] [role="gridcell"]');
		expect(cells[names.indexOf("key")].textContent).toBe(row.object_key);
		expect(cells[names.indexOf("title")].textContent).toBe(title);
	});

	// @implements TC_151@4.4.1
	it("shows a feature by its name alone", () => {
		const { container } = renderTable({ mode: "feature", initialRows: [{ id: 1, feature: "feature-1", r5: "draft" }] });
		const first = container.querySelector('[role="row"][aria-rowindex="3"] [role="gridcell"]');
		expect(first.textContent).toBe("feature-1");
	});

	//	every lproject asked for, on the requirements tab at SR and the tests
	//	tab at TC: the project of each row beside its key and title, which
	//	tells apart two rows of the same key
	// @implements TC_157@2.2.1
	it.each([
		["requirements", "SR_2", "send the system only requests that read, GET"],
		["test cases", "TC_2", "a request that writes"],
	])("shows the project first on the %s tab with every lproject", (mode, key, title) => {
		let shown = null;
		const { container } = renderTable({ mode, everyLProject: true, onShown: (table) => { shown = table || shown; }, initialRows: [
			{ id: 1, lproject: "connector/bitbucket", object_key: key, object_title: title, r5: "draft" },
			{ id: 2, lproject: "connector/jira", object_key: key, object_title: title, r5: "draft" },
		] });
		const names = headerCells();
		for (const name of ["project", "key", "title"]) {
			expect(names).toContain(name);
		}
		const first = [...container.querySelectorAll('[role="row"][aria-rowindex="3"] [role="gridcell"]')];
		expect(["project", "key", "title"].map((name) => first[names.indexOf(name)].textContent))
			.toEqual(["connector/bitbucket", key, title]);

		//	jsdom draws the first row only; the rows the table shows, as its
		//	csv takes them, hold the second
		const keys = ["project", "key", "title"].map((name) => shown.columns.find((column) => column.name === name).key);
		expect(shown.rows.map((row) => keys.map((k) => row[k]))).toEqual([
			["connector/bitbucket", key, title],
			["connector/jira", key, title],
		]);
	});

	//	no column project where the rows are the rproject's, at SYS, nor with
	//	one lproject chosen at SR
	// @implements TC_158@2.2.1
	it.each([
		["every lproject at SYS", true, { id: 1, object_key: "SYS_2", object_title: "read only", r3: "draft" }],
		["one lproject at SR", false, { id: 1, lproject: "connector/jira", object_key: "SR_2", object_title: "read only", r5: "draft" }],
	])("shows no project with %s", (_, everyLProject, row) => {
		renderTable({ mode: "requirements", everyLProject, initialRows: [row] });
		expect(headerCells()).not.toContain("project");
	});

	//	the code tab shows the coverage of each function in a column headed
	//	coverage, as the reporter answers it, and an empty cell where it
	//	answers none
	// @implements TC_154@3.4.1
	it.each([
		["the coverage the reporter answers", { id: 1, object_key: "check.go@Check", coverage: "called; 12/15", r5: "draft" }, "called; 12/15"],
		["an empty cell where it answers none", { id: 1, object_key: "check.go@Other", r5: "draft" }, ""],
	])("shows the coverage on the code tab: %s", (_, row, want) => {
		const { container } = renderTable({ mode: "functions", initialRows: [row] });
		const names = headerCells();
		expect(names).toContain("coverage");
		const cells = container.querySelectorAll('[role="row"][aria-rowindex="3"] [role="gridcell"]');
		expect(cells[names.indexOf("key")].textContent).toBe(row.object_key);
		expect(cells[names.indexOf("coverage")].textContent).toBe(want);
	});

	//	the code tab at the object code, a function linked into two build
	//	outputs: a column headed output shows the build output of each row,
	//	and tells the two rows of the same key apart
	// @implements TC_159@1.1.1
	it("shows the build output of each row at the object code", () => {
		let shown = null;
		const { container } = renderTable({ mode: "functions", onShown: (table) => { shown = table || shown; }, initialRows: [
			{ id: 1, output: "reporter", object_key: "model/definitions.go@Decrypt", r5: "draft" },
			{ id: 2, output: "encryptsystems", object_key: "model/definitions.go@Decrypt", r5: "draft" },
		] });
		const names = headerCells();
		expect(names).toContain("output");
		const first = container.querySelectorAll('[role="row"][aria-rowindex="3"] [role="gridcell"]');
		expect(first[names.indexOf("output")].textContent).toBe("reporter");

		//	jsdom draws the first row only; the rows the table shows hold both
		expect(shown.rows.map((row) => [row.output, row.object_key])).toEqual([
			["reporter", "model/definitions.go@Decrypt"],
			["encryptsystems", "model/definitions.go@Decrypt"],
		]);
	});

	//	negative case: the code tab at the source code, whose rows carry no
	//	build output, has no column output
	// @implements TC_160@1.1.1
	it("shows no output at the source code", () => {
		renderTable({ mode: "functions", initialRows: [{ id: 1, object_key: "model/definitions.go@Decrypt", r5: "draft" }] });
		expect(headerCells()).not.toContain("output");
	});

	it("has no coverage column on the requirements tab", () => {
		renderTable({ mode: "requirements" });
		expect(headerCells()).not.toContain("coverage");
	});

	it("has no method column for the test procedures", () => {
		renderTable({ mode: "test procedures" });
		expect(headerCells()).not.toContain("design_technique");
	});

	it("has no method column on the maturity tab", () => {
		renderTable({ mode: "feature" });
		expect(headerCells()).not.toContain("verification_method");
	});

	//	the names come from the head, in its order
	it("takes the column names from the head", () => {
		renderTable();
		expect(headerCells()[1]).toBe(testHead.headerColumns[0].name);
	});

	//	showLevel drops the columns of the other side, so the one beside the
	//	mode changes with it
	it("shows the sys side when asked for SYS", () => {
		renderTable({ showLevel: "SYS" });
		expect(headerCells()[1]).toBe("SYS.1");
	});

	//	the swe view starts at the bridge, because that is where the software
	//	requirements come from
	it("shows the swe side, the bridge column first, when asked for SWE", () => {
		renderTable({ showLevel: "SWE" });
		expect(headerCells()[1]).toBe("SYS.3=SWE.1");
	});

	//	RISK+SYS: the hazard, its measure and the system side they reach, and
	//	not the software side - since 2026-10-18. A head written out here and
	//	not the captured one, which was taken before h1 and h2 existed.
	// @implements TC_57@2.1.1
	it("shows the hazards and the system side when asked for RISK+SYS", () => {
		renderTable({
			showLevel: "RISK+SYS",
			initialRows: [],
			summary: null,
			head: [
				{ key: "h1", name: "HARA", views: "risk", kind: "hazard", at: 0 },
				{ key: "h2", name: "Safety Goal", views: "risk", kind: "hazard", at: 1 },
				{ key: "r1", name: "SYS.1", views: "sys", kind: "requirement", at: 2 },
				{ key: "r5", name: "SWE.1", views: "swe", kind: "requirement", at: 3 },
			],
		});
		const shown = headerCells();
		//	the row's name first, which stands in every view, then the hazard -
		//	jsdom draws the frozen column and the one beside it, see above
		expect(shown.slice(0, 2)).toEqual(["feature", "HARA"]);
		expect(shown).not.toContain("SWE.1");
	});

	//	and SYS+SWE leaves the hazards out, which it did not on the first day
	// @implements TC_58@2.1.1
	it("leaves the hazards out of SYS+SWE", () => {
		renderTable({
			showLevel: "SYS+SWE",
			initialRows: [],
			summary: null,
			head: [
				{ key: "h1", name: "HARA", views: "risk", kind: "hazard", at: 0 },
				{ key: "r1", name: "SYS.1", views: "sys", kind: "requirement", at: 1 },
			],
		});
		expect(headerCells().slice(0, 2)).toEqual(["feature", "SYS.1"]);
	});

	//	a choice with the hazards shows their columns, the same choice without
	//	them does not
	// @implements TC_137@1.1.1
	it("shows the hazard columns with RISK+SYS and not with SYS", () => {
		const head = [
			{ key: "h1", name: "HARA", views: "risk", kind: "hazard", at: 0 },
			{ key: "r1", name: "SYS.1", views: "sys", kind: "requirement", at: 1 },
		];
		renderTable({ showLevel: "RISK+SYS", initialRows: [], summary: null, head });
		expect(headerCells().slice(0, 2)).toEqual(["feature", "HARA"]);
		cleanup();

		renderTable({ showLevel: "SYS", initialRows: [], summary: null, head });
		expect(headerCells().slice(0, 2)).toEqual(["feature", "SYS.1"]);
		expect(headerCells()).not.toContain("HARA");
	});

	//	a head of any length draws that head
	//
	//	This is what the table could not do. The columns were a template of
	//	twenty entries whose names were overwritten from the answer's head only
	//	when there was one name per column - "if (a.length+1 ===
	//	referenceColumns.length)" - so a head of three drew the template's own
	//	nineteen names and said nothing. A project whose software branch has no
	//	test level of its own has seven columns, and that is a real head.
	it("draws a head of three columns", () => {
		renderTable({ head: [
			{ at: 0, name: "EINS", key: "r1", views: "sys,swe" },
			{ at: 1, name: "ZWEI", key: "r2", views: "sys,swe" },
			{ at: 2, name: "DREI", key: "r3", views: "sys,swe" },
		] });

		expect(headerCells()[1]).toBe("EINS");
		//	and nothing of the nineteen is left standing
		expect(headerCells()).not.toContain("SWE.4 TC");
	});

	//	and the head before it is not still there
	//
	//	The names used to be written into the template, so they outlived the
	//	render that set them: draw once with a head that fitted, then once with
	//	one that did not, and the second answer's columns stood under the first
	//	answer's names.
	it("does not keep the names of the head before it", () => {
		const otherNames = testHead.headerColumns.map((c, i) => ({ ...c, name: "OTHER-" + i }));

		renderTable({ head: otherNames });
		expect(headerCells()[1], "the first head does name the columns").toBe("OTHER-0");
		cleanup();

		renderTable({ head: [{ at: 0, name: "ALLEIN", key: "r1", views: "sys,swe" }] });
		expect(headerCells()[1], "the name of the head before it is still there")
			.toBe("ALLEIN");
	});

	//	a head that has not arrived yet draws the subject column and no more
	it("draws an empty table before the head arrives", () => {
		renderTable({ head: [] });
		expect(headerCells()).toEqual(["feature"]);
	});

	//	a row with a cell on the first level under SYS+SWE is drawn, cell and all
	// @implements TC_139@1.1.1
	it("draws the first row the reporter sent", () => {
		renderTable();
		const firstRow = traceAnswer.rows[0];
		expect(screen.getAllByText(firstRow.feature).length,
			"the row " + firstRow.feature + " is not drawn").toBeGreaterThan(0);
		expect(screen.getAllByText(firstRow.r1).length,
			"its SYS.1 cell says " + firstRow.r1).toBeGreaterThan(0);
	});

	//	the summary carries the sum of the contents per column, not a count of
	//	the entries - see WriteMaturityToObjectJson. Its first column is the
	//	one thing there is to say about the rows: how many.
	it("draws the summary row", () => {
		renderTable();
		expect(screen.getAllByText(traceAnswer.summary.row + " rows").length,
			"the summary says " + traceAnswer.summary.row + " rows").toBeGreaterThan(0);
		expect(screen.getAllByText(traceAnswer.summary.r1).length,
			"its SYS.1 sum says " + traceAnswer.summary.r1).toBeGreaterThan(0);
	});
});

//	the change of the code in the colours of the code tab's chart
describe("the colour of a cell", () => {
	afterEach(cleanup);

	const colourOf = (value) => {
		const { container } = render(<CellFormatter value={value} />);
		return container.firstChild.style.backgroundColor;
	};

	it("gives the change of the code the colours of draft, review and approved", () => {
		expect(colourOf("new=1")).toBe("red");
		expect(colourOf("changed=1")).toBe("lightyellow");
		expect(colourOf("unchanged=1")).toBe("lightgreen");
		expect(colourOf("draft=2")).toBe("red");
		expect(colourOf("approved=2")).toBe("lightgreen");
	});

	// @implements TC_14@1.2.1, TC_15@1.2.1, TC_16@1.2.1, TC_121@1.1.1
	it("takes the first group a cell holds: red, missing, yellow, passed, approved", () => {
		expect(colourOf("approved=2, missingLink=1")).toBe("lightblue");
		expect(colourOf("passed=1, missingLink=1")).toBe("lightblue");
		expect(colourOf("missingTestcase=1")).toBe("lightblue");
		expect(colourOf("missingImplementation=1")).toBe("lightblue");
		expect(colourOf("missingTestresult=1")).toBe("lightblue");
		expect(colourOf("passed=3, missingTestresult=1")).toBe("lightblue");
		expect(colourOf("draft=1, missingTestresult=1")).toBe("red");
		expect(colourOf("passed=3, review=1")).toBe("lightyellow");
		expect(colourOf("review=1, missingLink=1")).toBe("lightblue");
		expect(colourOf("passed=3, approved=1")).toBe("lightgreen");
	});

	it("reads the status and not the names before it", () => {
		expect(colourOf("TestEndsWithOpenAndChangeHistory = passed")).toBe("lightgreen");
		expect(colourOf("TestA, TestDraftOfB = passed")).toBe("lightgreen");
		expect(colourOf("TestPassedOnce = failed")).toBe("red");
		expect(statusOfCell("A = passed, B = failed")).toBe("passed,failed");
		expect(statusOfCell("approved=2")).toBe("approved=2");
	});
});

//	the frame round the column of the level chosen
//
//	A head of the shape the reporter answers since kind and verifies: a
//	requirement column and the test columns that name it as the one they
//	verify, and a test column of another level beside them. The procedure
//	column stands in it although the captured head has none, so that what a
//	head with one gets is said too.
const headWithTests = [
	{ key: "r2", name: "SYS.2", kind: "requirement", views: "sys" },
	{ key: "r3", name: "SYS.3", kind: "requirement", views: "sys" },
	{ key: "r3tc", name: "SYS.4 TC", kind: "testcase", verifies: "r3", views: "sys" },
	{ key: "r3tp", name: "SYS.4 TP", kind: "testprocedure", verifies: "r3", views: "sys" },
	{ key: "r3tra", name: "SYS.4 TR HiL", kind: "testresult", verifies: "r3", views: "sys" },
	{ key: "r2tc", name: "SYS.5 TC", kind: "testcase", verifies: "r2", views: "sys" },
];

describe("the column of the level chosen", () => {

	//	one list for both tabs since SR_83 2.1.1, so one test for both cases
	// @implements TC_124@2.1.1, TC_125@1.2.1
	it("frames the level and the columns that verify it, no other", () => {
		expect([...markedColumns(headWithTests, "r3")].sort())
			.toEqual(["r3", "r3tc", "r3tp", "r3tra"]);
	});

	it("frames nothing where no level is chosen", () => {
		expect(markedColumns(headWithTests, "").size).toBe(0);
	});

	//	the class reaches the header and the cells of the column, and not
	//	the one of the row's name beside it - two columns, because under
	//	jsdom the grid draws no more than the frozen ones and the next
	// @implements TC_124@2.1.1
	it("draws the frame on the header and the cells of the column", () => {
		render(
			<TableMaturity
				initialRows={[{ id: 1, object_key: "R3P1:1", r3: "draft" }]}
				head={[headWithTests[1]]}
				mode="feature"
				showLevel="SYS"
				marked={markedColumns(headWithTests, "r3")}
			/>
		);
		const [name, level] = screen.getAllByRole("columnheader");
		expect(name.className).not.toContain("level-chosen");
		expect(level.className).toContain("level-chosen");
		expect(screen.getByText("draft").closest('[role="gridcell"]').className).toContain("level-chosen");
	});
});

//	what the grid draws of the rows the reporter answers
//
//	Under jsdom the grid draws the frozen columns and one beside them, and
//	five rows, so each case hands it a head of one level and no more rows
//	than that. A case about several levels draws them one after the other.
describe("the rows of a trace table", () => {

	//	the column of the captured head under its key
	const columnOf = (key) => testHead.headerColumns.find((c) => c.key === key);

	//	the names of the rows drawn, the summary rows left out
	function drawnRowNames() {
		return [...document.querySelectorAll(".rdg-row")]
			.filter((row) => !row.className.includes("rdg-summary-row"))
			.map((row) => row.querySelector('[role="gridcell"]').textContent.trim());
	}

	//	the cells of the summary rows, one list per row
	function summaryCells() {
		return [...document.querySelectorAll(".rdg-summary-row")]
			.map((row) => [...row.querySelectorAll('[role="gridcell"]')].map((cell) => cell.textContent.trim()));
	}

	function headerNames() {
		return screen.getAllByRole("columnheader").map((e) => e.textContent.trim());
	}

	//	the place of the row a text stands in, counted by the grid
	const rowIndexOf = (element) => Number(element.closest('[role="row"]').getAttribute("aria-rowindex"));

	//	a release with two features: a row each, and in it the counted states
	//	of every level
	// @implements TC_19@1.1.1
	it("draws one row per feature with the counted states of each level", () => {
		const rows = [
			{ id: 1, feature: "feature-A", r1: "draft=2", r2: "approved=3, review=1", r3: "draft=1, missingLink=1" },
			{ id: 2, feature: "feature-B", r1: "approved=1", r2: "draft=4", r3: "review=2" },
		];
		for (const key of ["r1", "r2", "r3"]) {
			renderTable({ initialRows: rows, summary: null, head: [columnOf(key)] });
			expect(drawnRowNames(), "rows under " + key).toEqual(["feature-A", "feature-B"]);
			for (const row of rows) {
				expect(screen.getByText(row[key]), row.feature + " under " + key).toBeTruthy();
			}
			cleanup();
		}
	});

	//	three features the reporter answers as a row each: three groups
	// @implements TC_21@2.1.1
	it("draws the maturity of three features as three groups, one per feature", () => {
		//	no summary, which would take the room of two rows under jsdom
		renderTable({ initialRows: traceAnswer.rows.slice(0, 3), summary: null });
		expect(drawnRowNames()).toEqual(["feature-1.1", "feature-1.2", "feature-1.3"]);
	});

	//	one row per test case, its result and the requirement it verifies in it
	// @implements TC_27@1.1.1
	it("draws one row per test case with its result and the requirement it verifies", () => {
		const rows = [
			{ id: 1, object_key: "TC.1", method: "boundary values", r7a: "SWE 3.1 = draft", r7tc: "TC.1 = draft", r7btr: "TR.1 = passed" },
			{ id: 2, object_key: "TC.2", method: "equivalence classes", r7a: "SWE 3.2 = review", r7tc: "TC.2 = review", r7btr: "TR.2 = failed" },
		];
		for (const key of ["r7btr", "r7a"]) {
			renderTable({ mode: "test cases", showLevel: "SWE", initialRows: rows, summary: null, head: [columnOf(key)] });
			expect(drawnRowNames(), "rows under " + key).toEqual(["TC.1", "TC.2"]);
			for (const row of rows) {
				expect(rowIndexOf(screen.getByText(row[key])), row.object_key + " under " + key)
					.toBe(rowIndexOf(screen.getByText(row.object_key)));
			}
			cleanup();
		}
	});

	//	a test case without a result shows the missing result in its row
	// @implements TC_28@1.1.1
	it("shows the missing result in the row of a test case that has none", () => {
		renderTable({
			mode: "test cases", showLevel: "SWE", summary: null, head: [columnOf("r7btr")],
			initialRows: [{ id: 1, object_key: "TC.3", r7tc: "draft=1", r7btr: "missingTestresult=1" }],
		});
		const cell = screen.getByText("missingTestresult=1");
		expect(rowIndexOf(cell)).toBe(rowIndexOf(screen.getByText("TC.3")));
		expect(cell.style.backgroundColor).toBe("lightblue");
	});

	//	SYS, SWE and SYS+SWE in turn: the levels of SYS, of SWE, of both, and
	//	the level that is in both in each
	// @implements TC_136@1.1.1
	it("shows the levels the head gives the view chosen", () => {
		const sysOnly = columnOf("r1");
		const both = columnOf("r4");
		const sweOnly = columnOf("r5");
		const shown = {
			"SYS": [sysOnly, both],
			"SWE": [both, sweOnly],
			"SYS+SWE": [sysOnly, both, sweOnly],
		};
		for (const choice of Object.keys(shown)) {
			for (const column of [sysOnly, both, sweOnly]) {
				renderTable({ showLevel: choice, initialRows: [], summary: null, head: [column] });
				const wanted = shown[choice].includes(column) ? ["feature", column.name] : ["feature"];
				expect(headerNames(), column.name + " under " + choice).toEqual(wanted);
				cleanup();
			}
		}
	});

	//	SYS chosen: a row with something on SWE levels only is not drawn
	// @implements TC_138@1.1.1
	it("leaves out a row with content on SWE levels only when SYS is chosen", () => {
		renderTable({
			showLevel: "SYS", summary: null,
			initialRows: [
				{ id: 1, object_key: "only-swe", r5: "draft=2", r6: "draft=1", r7a: "draft=3" },
				{ id: 2, object_key: "with-sys", r1: "draft=1" },
			],
		});
		expect(drawnRowNames()).toEqual(["with-sys"]);
		expect(screen.queryByText("only-swe")).toBeNull();
	});

	//	the trace from the code: a row per function, the chain around it in
	//	that row
	// @implements TC_140@1.1.1
	it("draws one row per function with the chain the reporter answers", () => {
		const rows = [
			{ id: 1, object_key: "func_a", r5: "SWE 1.1 = draft", r6: "SWE 2.1 = draft", r7a: "SWE 3.1 = draft", r7tc: "TC.1 = draft" },
			{ id: 2, object_key: "func_b", r5: "SWE 1.2 = review", r6: "SWE 2.2 = review", r7a: "SWE 3.2 = review", r7tc: "TC.2 = review" },
		];
		for (const key of ["r5", "r6", "r7a", "r7tc"]) {
			renderTable({ mode: "functions", showLevel: "SWE", initialRows: rows, summary: null, head: [columnOf(key)] });
			expect(drawnRowNames(), "rows under " + key).toEqual(["func_a", "func_b"]);
			for (const row of rows) {
				expect(rowIndexOf(screen.getByText(row[key])), row.object_key + " under " + key)
					.toBe(rowIndexOf(screen.getByText(row.object_key)));
			}
			cleanup();
		}
	});

	//	the summary row the reporter answers stands above the rows and below
	//	them
	// @implements TC_142@1.1.1
	it("draws the summary row above and below the rows", () => {
		renderTable({ initialRows: traceAnswer.rows.slice(0, 3) });
		const wanted = [traceAnswer.summary.row + " rows", traceAnswer.summary.r1];
		expect(summaryCells()).toEqual([wanted, wanted]);

		//	with the summary rows jsdom draws the first row only; the grid
		//	numbers the rows it does not draw all the same, so the last of the
		//	three stands two below the first
		const [above, below] = screen.getAllByText(traceAnswer.summary.row + " rows").map(rowIndexOf);
		const first = rowIndexOf(screen.getByText("feature-1.1"));
		expect(above).toBeLessThan(first);
		expect(below).toBeGreaterThan(first + 2);
	});

	//	a text typed into the filter of a column narrows the rows and leaves
	//	the summary row as the reporter answered it
	// @implements TC_143@1.1.1
	it("keeps the summary row the reporter answers when a column filter narrows the rows", () => {
		renderTable({ initialRows: traceAnswer.rows.slice(0, 3), head: [columnOf("r5")] });
		const wanted = [traceAnswer.summary.row + " rows", traceAnswer.summary.r5];
		expect(summaryCells()).toEqual([wanted, wanted]);

		//	the filter boxes run in the order of the columns: the name, then SWE.1
		const levelFilter = screen.getAllByPlaceholderText("filter")[1];
		fireEvent.change(levelFilter, { target: { value: "missingTestcase=4" } });

		expect(drawnRowNames()).toEqual(["feature-1.1"]);
		expect(summaryCells()).toEqual([wanted, wanted]);
	});
});

//	the trace of a hazard, its measures and the requirements they control
//
//	A head written out here, as the captured one was taken before the hazard
//	levels existed. The reporter counts a missing link into the cell of the
//	hazard's or the measure's column, and the cell holds the missing link
//	beside the state.
describe("the missing links of the hazards", () => {

	const hazard = { key: "h1", name: "HARA", views: "risk", kind: "hazard", at: 0 };
	const measure = { key: "h2", name: "Safety Goal", views: "risk", kind: "hazard", at: 1 };

	function showHazards(column, row) {
		return render(
			<TableMaturity initialRows={[row]} head={[column]} mode="feature" showLevel="RISK" />
		);
	}

	//	a hazard without a measure: a missing link in the hazard's column
	// @implements TC_59@2.1.1
	it("shows a hazard with no measure as a missing link in its column", () => {
		showHazards(hazard, { id: 1, object_key: "HZ-1", h1: "approved=1, missingLink=1" });
		expect(screen.getByText("approved=1, missingLink=1").style.backgroundColor).toBe("lightblue");
	});

	//	a measure that controls no requirement: a missing link in the
	//	measure's column
	// @implements TC_60@2.1.1
	it("shows a measure that controls no requirement as a missing link in its column", () => {
		showHazards(measure, { id: 1, object_key: "HZ-2", h1: "approved=1", h2: "approved=1, missingLink=1" });
		expect(screen.getByText("approved=1, missingLink=1").style.backgroundColor).toBe("lightblue");
	});

	//	every measure controls a requirement: no missing link in the hazard's
	//	column nor in the measure's
	// @implements TC_61@2.1.1
	it("shows no missing link where each measure controls a requirement", () => {
		const row = { id: 1, object_key: "HZ-3", h1: "approved=1", h2: "approved=2", r1: "approved=2" };
		for (const column of [hazard, measure]) {
			showHazards(column, row);
			const cell = screen.getByText(row[column.key]);
			expect(cell.textContent, column.name).not.toContain("missing");
			expect(cell.style.backgroundColor, column.name).toBe("lightgreen");
			cleanup();
		}
	});
});
