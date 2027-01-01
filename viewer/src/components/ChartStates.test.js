import { describe, it, expect, vi } from "vitest";
import { render, fireEvent } from "@testing-library/react";
import ChartStates from "./ChartStates";
import { stackOf, ticksOf, legendOf, hover, narrowBrush, closeBrush, pointsOf } from "./testdata/recharts";

vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./testdata/recharts");
	return sizedRecharts(await importOriginal());
});

//	the png handed out: its picture is not what a test reads - jsdom draws no
//	canvas - but the name it is saved under is
const saved = vi.hoisted(() => []);
vi.mock("recharts-to-png", () => ({
	useGenerateImage: () => [async () => "data:image/png;base64,", { ref: () => {} }],
}));
vi.mock("file-saver", () => ({ default: { saveAs: (png, name) => saved.push(name) } }));

//	the states chart as it is drawn
//
//	Read off the svg recharts draws: the tick texts of the x axis, the filled
//	path of each band, the reference lines, and the tooltip on hover.

describe("ChartStates over releases", () => {

	const states = ["draft", "review", "approved"];
	const rows = [
		{ name: "release-1", kind: "release", end_at: "2026-01-01", draft: 3, review: 2, approved: 1, total: 6 },
		{ name: "release-2", kind: "release", end_at: "2026-02-01", draft: 1, review: 2, approved: 4, total: 7 },
		{ name: "release-3", kind: "release", end_at: "2026-03-01", draft: 2, review: 1, approved: 8, total: 11 },
	];

	// a level with requirements in three releases: the chart has one point per release, with its counted states stacked
	// @implements TC_22@2.3.1
	it("draws a point per release with the states stacked", () => {
		const { container } = render(<ChartStates rows={rows} column={{ name: "SYS.2", kind: "requirement" }} />);

		//	a tick per release along the x axis
		const ticks = ticksOf(container, "xAxis");
		expect(ticks.map((t) => t.text)).toEqual(["release-1", "release-2", "release-3"]);
		expect(legendOf(container)).toEqual(states);

		const { bands, heights, onTop } = stackOf(container, states);

		//	every band has one point per release, at that release's tick
		for (const band of bands) {
			expect(band.top.map((p) => p.x)).toEqual(ticks.map((t) => t.x));
		}

		//	each band starts where the one below it ends
		expect(onTop).toBe(true);

		//	and is as tall as its count, on one scale for all of them
		const unit = heights[0][0] / rows[0].draft;
		states.forEach((state, k) => {
			rows.forEach((row, i) => {
				expect(heights[k][i], state + " of " + row.name).toBeCloseTo(row[state] * unit, 6);
			});
		});
	});
});

describe("ChartStates over days", () => {

	const rows = [
		{ name: "2026-12-01", kind: "day", start_at: "2026-12-01", end_at: "2026-12-01", release: "", draft: 3, approved: 1, total: 4 },
		{ name: "2026-12-02", kind: "day", start_at: "2026-12-02", end_at: "2026-12-02", release: "", draft: 1, approved: 4, total: 5 },
		{ name: "2026-12-05", kind: "day", start_at: "2026-12-05", end_at: "2026-12-05", release: "", draft: 0, approved: 6, total: 6 },
	];

	// a view over days: the chart has one point per day, each labelled with its day as yy-mm-dd
	// @implements TC_161@1.2.1
	it("draws a point per day, labelled yy-mm-dd", () => {
		const { container } = render(<ChartStates rows={rows} column={{ name: "SR", kind: "requirement" }} />);

		const ticks = ticksOf(container, "xAxis");
		expect(ticks.map((t) => t.text)).toEqual(["26-12-01", "26-12-02", "26-12-05"]);
		expect(container.textContent).toContain("over days");

		//	a point of every band at each day
		for (const band of stackOf(container, ["draft", "approved"]).bands) {
			expect(band.top.map((p) => p.x)).toEqual(ticks.map((t) => t.x));
		}
	});
});

describe("ChartStates without states", () => {

	// a level whose requirements carry no state: the chart says that nothing of that level carries a state
	// @implements TC_23@1.4.1
	it("says that nothing of the level carries a state", () => {
		const rows = [
			{ name: "release-1", kind: "release", end_at: "2026-01-01", draft: 0, review: 0, approved: 0, total: 0 },
			{ name: "release-2", kind: "release", end_at: "2026-02-01", total: 0 },
		];
		const { container } = render(<ChartStates rows={rows} column={{ name: "SYS.2", kind: "requirement" }} />);

		expect(container.textContent).toBe("nothing of level SYS.2 carries a state");
		expect(container.querySelector("svg")).toBeNull();
	});
});

describe("ChartStates over libraries", () => {

	const code = ["new", "changed", "unchanged"];

	// a release with source code: its counted states shown per release and library
	// @implements TC_26@2.1.1
	it("shows the code states per library with its release", () => {
		const rows = [
			{ name: "library-1.1", kind: "library", end_at: "2026-01-01", release: "release-1", new: 5, changed: 0, unchanged: 0, total: 5 },
			{ name: "library-1.2", kind: "library", end_at: "2026-01-02", release: "release-1", new: 1, changed: 3, unchanged: 4, total: 8 },
		];
		const { container } = render(<ChartStates rows={rows} column={{ name: "SWE.4", kind: "implementation" }} />);

		expect(container.textContent).toContain("status for code level='SWE.4' over libraries");
		expect(legendOf(container)).toEqual(code);

		//	a point per library, the bands stacked on one scale
		const ticks = ticksOf(container, "xAxis");
		expect(ticks.map((t) => t.text)).toEqual(["library-1.1", "library-1.2"]);
		const { heights, onTop } = stackOf(container, code);
		expect(onTop).toBe(true);
		const unit = heights[0][0] / rows[0].new;
		code.forEach((state, k) => {
			rows.forEach((row, i) => {
				expect(heights[k][i], state + " of " + row.name).toBeCloseTo(row[state] * unit, 6);
			});
		});

		//	the tooltip of a library names its release and its counts
		const tooltip = hover(fireEvent, container, ticks[1].x, 100);
		expect(tooltip).toContain("library-1.2");
		expect(tooltip).toContain("release-1");
		expect(tooltip).toContain("new: 1");
		expect(tooltip).toContain("changed: 3");
		expect(tooltip).toContain("unchanged: 4");
	});

	// the chart of the code tab over three libraries, two answered with the counts of their coverage and one without: it draws the function coverage, coverage_functions_called of coverage_functions, and the statement coverage, coverage_statements_run of coverage_statements, as two lines in percent on an axis to the right, with no point for the library without
	// @implements TC_155@2.1.1
	it("draws the coverage as two lines in percent on the right", () => {
		const rows = [
			{ name: "library-1.1", kind: "library", end_at: "2026-01-01", release: "release-1", new: 4, total: 4,
				coverage_functions: 4, coverage_functions_called: 2, coverage_statements: 40, coverage_statements_run: 10 },
			{ name: "library-1.2", kind: "library", end_at: "2026-01-02", release: "release-1", new: 1, unchanged: 3, total: 4 },
			{ name: "library-1.3", kind: "library", end_at: "2026-01-03", release: "release-1", unchanged: 4, total: 4,
				coverage_functions: 4, coverage_functions_called: 4, coverage_statements: 40, coverage_statements_run: 30 },
		];
		const { container } = render(<ChartStates rows={rows} tab="code" column={{ name: "SWE.4", kind: "implementation" }} />);

		expect(legendOf(container)).toEqual(["new", "unchanged", "function coverage", "statement coverage"]);

		//	the axis to the right, in percent from 0 to 100
		const axes = [...container.querySelectorAll(".yAxis")];
		expect(axes.length).toBe(2);
		const right = axes.find((axis) => axis.querySelector(".recharts-cartesian-axis-tick-value[text-anchor='start']"));
		expect(right, "an axis to the right").toBeTruthy();
		const percents = [...right.querySelectorAll(".recharts-cartesian-axis-tick-value")].map((t) => t.textContent);
		expect(percents[0]).toBe("0%");
		expect(percents[percents.length - 1]).toBe("100%");
		const tickY = Object.fromEntries([...right.querySelectorAll(".recharts-cartesian-axis-tick-value")]
			.map((t) => [t.textContent, Number(t.getAttribute("y"))]));
		const yOf = (percent) => tickY["0%"] + (tickY["100%"] - tickY["0%"]) * percent / 100;

		//	a point per library with counts, none for the one without
		const ticks = ticksOf(container, "xAxis");
		const lineOf = (name) => pointsOf(container.querySelector(`path.recharts-line-curve[name="${name}"]`)
			.getAttribute("d"));
		const functions = lineOf("function coverage");
		const statementsRun = lineOf("statement coverage");
		expect(functions.map((p) => p.x)).toEqual([ticks[0].x, ticks[2].x]);
		expect(statementsRun.map((p) => p.x)).toEqual([ticks[0].x, ticks[2].x]);

		//	coverage_functions_called of coverage_functions and coverage_statements_run
		//	of coverage_statements, on the axis to the right
		expect(functions[0].y).toBeCloseTo(yOf(50), 6);
		expect(functions[1].y).toBeCloseTo(yOf(100), 6);
		expect(statementsRun[0].y).toBeCloseTo(yOf(25), 6);
		expect(statementsRun[1].y).toBeCloseTo(yOf(75), 6);

		//	the tooltip of a library with counts names both in percent
		const tooltip = hover(fireEvent, container, ticks[0].x, 100);
		expect(tooltip).toContain("function coverage: 50.0 %");
		expect(tooltip).toContain("statement coverage: 25.0 %");
	});

	// a chart over libraries none of which is answered with counts of its coverage: no line and no axis to the right
	// @implements TC_155@2.1.1
	it("draws no coverage where none is measured", () => {
		const rows = [
			{ name: "library-1.1", kind: "library", end_at: "2026-01-01", release: "release-1", new: 2, total: 2 },
			{ name: "library-1.2", kind: "library", end_at: "2026-01-02", release: "release-1", unchanged: 2, total: 2 },
		];
		const { container } = render(<ChartStates rows={rows} tab="code" column={{ name: "SWE.4", kind: "implementation" }} />);

		expect(legendOf(container)).toEqual(["new", "unchanged"]);
		expect(container.querySelectorAll(".recharts-line").length).toBe(0);
		expect(container.querySelectorAll(".yAxis").length).toBe(1);
	});

	// a chart over the libraries of two releases: a line marks where the second release begins, and none stands before the first
	// @implements TC_148@1.1.1
	it("marks where the second release begins and not the first", () => {
		const rows = [
			{ name: "library-1.1", kind: "library", end_at: "2026-01-01", release: "release-1", new: 2, total: 2 },
			{ name: "library-1.2", kind: "library", end_at: "2026-01-02", release: "release-1", new: 1, changed: 1, total: 2 },
			{ name: "library-2.1", kind: "library", end_at: "2026-02-01", release: "release-2", changed: 2, unchanged: 1, total: 3 },
			{ name: "library-2.2", kind: "library", end_at: "2026-02-02", release: "release-2", unchanged: 3, total: 3 },
		];
		const { container } = render(<ChartStates rows={rows} column={{ name: "SWE.4", kind: "implementation" }} />);

		//	the reference lines recharts draws, with their labels
		const lines = [...container.querySelectorAll(".recharts-reference-line")];
		expect(lines).toHaveLength(1);
		expect(lines[0].textContent).toBe("release-2");

		//	at the first library of the second release
		const ticks = ticksOf(container, "xAxis");
		const at = Number(lines[0].querySelector("line").getAttribute("x1"));
		expect(at).toBe(ticks.find((t) => t.text === "library-2.1").x);
		expect(at).not.toBe(ticks.find((t) => t.text === "library-1.1").x);
	});
});

describe("ChartStates handed out", () => {

	// a chart handed out: the file is named after the view it shows
	// @implements TC_150@2.2.1, TC_156@2.1.1
	it("names the png of the tests tab after the tests", async () => {
		let save;
		render(<ChartStates rows={[]} tab="testcases" column={{ name: "VAL.1 TC", kind: "testcase" }}
			onSaver={(fn) => { save = fn; }} />);

		saved.length = 0;
		await save();
		expect(saved).toEqual(["trace-tests-VAL.1-TC.png"]);
	});
});

describe("ChartStates over a span of baselines", () => {

	const rows = [1, 2, 3, 4, 5].map((i) => (
		{ name: "release-" + i, kind: "release", end_at: "2026-0" + i + "-01", draft: i, review: 1, approved: 2, total: i + 3 }));
	const column = { name: "SYS.2", kind: "requirement" };

	// a span from the first to the third of five baselines: the view over time shows those three, and none of the other two
	// @implements TC_35@1.1.1
	it("shows the three baselines of the span chosen and not the other two", () => {
		const { container } = render(<ChartStates rows={rows} column={column} />);
		expect(ticksOf(container, "xAxis").map((t) => t.text)).toHaveLength(5);

		narrowBrush(container, { end: 2 });

		expect(ticksOf(container, "xAxis").map((t) => t.text)).toEqual(["release-1", "release-2", "release-3"]);
		const { bands } = stackOf(container, ["draft", "review", "approved"]);
		for (const band of bands) {
			expect(band.top).toHaveLength(3);
		}
	});

	// a span of one baseline: the view over time shows that one
	// @implements TC_36@1.1.1
	it("shows the one baseline of a span of one", () => {
		const { container } = render(<ChartStates rows={rows} column={column} />);

		narrowBrush(container, { end: 2 });
		closeBrush(container);

		expect(ticksOf(container, "xAxis").map((t) => t.text)).toEqual(["release-3"]);
	});
});

describe("ChartStates over time", () => {

	//	how far apart two points lie, against how far apart their dates are
	const gaps = (points) => points.slice(1).map((p, i) => p.x - points[i].x);

	// three libraries, the second a day after the first and the third a month after the second: each point lies at the date of its library, so the gap before the third is the wider; each point is labelled with the name of its library
	// @implements TC_171@1.1.1
	it("places a library at its date and labels it with its name", () => {
		const rows = [
			{ name: "P048.0", kind: "library", release: "P048", end_at: "2026-11-01T10:00:00", new: 2, changed: 0, unchanged: 0, total: 2 },
			{ name: "P048.1", kind: "library", release: "P048", end_at: "2026-11-02T10:00:00", new: 1, changed: 1, unchanged: 0, total: 2 },
			{ name: "P048.2", kind: "library", release: "P048", end_at: "2026-12-02T10:00:00", new: 0, changed: 0, unchanged: 3, total: 3 },
		];
		const { container } = render(<ChartStates rows={rows} column={{ name: "SWE.4", kind: "implementation" }} />);

		const ticks = ticksOf(container, "xAxis");
		expect(ticks.map((t) => t.text)).toEqual(["P048.0", "P048.1", "P048.2"]);

		//	a point of every band at the tick of its library
		for (const band of stackOf(container, ["new", "changed", "unchanged"]).bands) {
			expect(band.top.map((p) => p.x)).toEqual(ticks.map((t) => t.x));
		}

		//	the gaps as wide as the time between the libraries: one day, then thirty
		const [short, long] = gaps(ticks);
		expect(long).toBeGreaterThan(short);
		expect(long / short).toBeCloseTo(30, 6);
	});

	// three days, the second a day after the first and the third a month after the second: each point lies at its day, so the gap before the third is the wider
	// @implements TC_172@1.1.1
	it("places a day at its day", () => {
		const rows = ["2026-11-01", "2026-11-02", "2026-12-02"].map((d, i) => (
			{ name: d, kind: "day", start_at: d, end_at: d, release: "", draft: 1 + i, approved: 1, total: 2 + i }));
		const { container } = render(<ChartStates rows={rows} column={{ name: "SR", kind: "requirement" }} />);

		const ticks = ticksOf(container, "xAxis");
		expect(ticks.map((t) => t.text)).toEqual(["26-11-01", "26-11-02", "26-12-02"]);
		for (const band of stackOf(container, ["draft", "approved"]).bands) {
			expect(band.top.map((p) => p.x)).toEqual(ticks.map((t) => t.x));
		}

		const [short, long] = gaps(ticks);
		expect(long).toBeGreaterThan(short);
		expect(long / short).toBeCloseTo(30, 6);
	});
});
