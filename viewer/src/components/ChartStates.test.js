import { describe, it, expect, vi } from "vitest";
import { render, fireEvent } from "@testing-library/react";
import ChartStates from "./ChartStates";
import { stackOf, ticksOf, legendOf, hover, narrowBrush, closeBrush } from "./testdata/recharts";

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
		{ name: "release-1", kind: "release", draft: 3, review: 2, approved: 1, total: 6 },
		{ name: "release-2", kind: "release", draft: 1, review: 2, approved: 4, total: 7 },
		{ name: "release-3", kind: "release", draft: 2, review: 1, approved: 8, total: 11 },
	];

	// a level with requirements in three releases: the chart has one point per release, with its counted states stacked
	// @implements TC_22@2.1.1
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

describe("ChartStates without states", () => {

	// a level whose requirements carry no state: the chart says that nothing of that level carries a state
	// @implements TC_23@1.2.1
	it("says that nothing of the level carries a state", () => {
		const rows = [
			{ name: "release-1", kind: "release", draft: 0, review: 0, approved: 0, total: 0 },
			{ name: "release-2", kind: "release", total: 0 },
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
			{ name: "library-1.1", kind: "library", release: "release-1", new: 5, changed: 0, unchanged: 0, total: 5 },
			{ name: "library-1.2", kind: "library", release: "release-1", new: 1, changed: 3, unchanged: 4, total: 8 },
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

	// a chart over the libraries of two releases: a line marks where the second release begins, and none stands before the first
	// @implements TC_148@1.1.1
	it("marks where the second release begins and not the first", () => {
		const rows = [
			{ name: "library-1.1", kind: "library", release: "release-1", new: 2, total: 2 },
			{ name: "library-1.2", kind: "library", release: "release-1", new: 1, changed: 1, total: 2 },
			{ name: "library-2.1", kind: "library", release: "release-2", changed: 2, unchanged: 1, total: 3 },
			{ name: "library-2.2", kind: "library", release: "release-2", unchanged: 3, total: 3 },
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
	// @implements TC_150@2.1.1
	it("names the png of the tests tab after the tests", async () => {
		let save;
		render(<ChartStates rows={[]} tab="testcases" column={{ name: "VAL.1 TC", kind: "testcase" }}
			onSaver={(fn) => { save = fn; }} />);

		saved.length = 0;
		await save();
		expect(saved).toEqual(["testcases_VAL.1-TC.png"]);
	});
});

describe("ChartStates over a span of baselines", () => {

	const rows = [1, 2, 3, 4, 5].map((i) => (
		{ name: "release-" + i, kind: "release", draft: i, review: 1, approved: 2, total: i + 3 }));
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
