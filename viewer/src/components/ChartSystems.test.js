import { describe, it, expect, vi } from "vitest";
import { render, fireEvent } from "@testing-library/react";
import ChartSystems from "./ChartSystems";
import { ticksOf, legendOf, legendColoursOf, hover } from "./testdata/recharts";

vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./testdata/recharts");
	return sizedRecharts(await importOriginal());
});

//	the systems chart as it is drawn
//
//	Read off the svg recharts draws: the store names on the x axis, the
//	category above each bar, the segments of each bar with their fill against
//	the legend, and the counts in the tooltip of each bar - the axis is
//	logarithmic, so a height is no count to read.

//	what the chart shows of one store: category, segment colours, tooltip
function storeOf(container, name) {
	const tick = ticksOf(container, "xAxis").find((t) => t.text === name);
	const category = [...container.querySelectorAll(".recharts-label-list text")]
		.find((t) => Number(t.getAttribute("x")) === tick.x);
	const fills = [...container.querySelectorAll(`path.recharts-rectangle[name="${name}"]`)]
		.map((r) => r.getAttribute("fill"));
	const tooltip = hover(fireEvent, container, tick.x, 200);
	return { category: category ? category.textContent : null, fills, tooltip };
}

describe("ChartSystems", () => {

	const rows = [
		{ name: "s-1", category: "gel", total: 30, levels: [{ level: "SYS.2", count: 10 }, { level: "SWE.1", count: 20 }],
			categories: [{ category: "Requirement", count: 30 }] },
		{ name: "s-2", category: "sqlite", total: 15, levels: [{ level: "SWE.6 TC", count: 15 }],
			categories: [{ category: "Sourcecode", count: 5 }, { category: "Testspecification", count: 10 }] },
	];

	// a project with two stores holding artifacts of three levels: each store is shown with its category and its count per level
	// @implements TC_129@1.2.1
	it("shows each store with its category and a count per level", () => {
		const { container } = render(<ChartSystems rows={rows} />);

		expect(ticksOf(container, "xAxis").map((t) => t.text)).toEqual(["s-1", "s-2"]);
		expect(legendOf(container)).toEqual(["SYS.2", "SWE.1", "SWE.6 TC"]);
		const colour = legendColoursOf(container);

		const first = storeOf(container, "s-1");
		expect(first.category).toBe("gel");
		expect(first.fills).toEqual([colour["SYS.2"], colour["SWE.1"]]);
		expect(first.tooltip).toContain("SYS.2: 10");
		expect(first.tooltip).toContain("SWE.1: 20");

		const second = storeOf(container, "s-2");
		expect(second.category).toBe("sqlite");
		expect(second.fills).toEqual([colour["SWE.6 TC"]]);
		expect(second.tooltip).toContain("SWE.6 TC: 15");
	});

	// a store that holds artifacts of one level only: it is shown with that level and no other
	// @implements TC_130@1.2.1
	it("shows a store of one level with that level alone", () => {
		const { container } = render(<ChartSystems rows={rows} />);
		const colour = legendColoursOf(container);

		//	one segment, in the colour of its level
		const store = storeOf(container, "s-2");
		expect(store.fills).toEqual([colour["SWE.6 TC"]]);

		//	and the tooltip names that level and none of the other store's
		expect(store.tooltip).toContain("SWE.6 TC: 15");
		expect(store.tooltip).not.toContain("SYS.2");
		expect(store.tooltip).not.toContain("SWE.1");
	});

	// A project with two stores holding artifacts of two categories. Switched per category, each store is shown with its count per category of the artifact.
	// @implements TC_170@1.1.1
	it("shows each store with its count per category of the artifact, switched per category", () => {
		const { container } = render(<ChartSystems rows={rows} />);
		fireEvent.click([...container.querySelectorAll("button")].find((b) => b.textContent === "per category"));

		expect(legendOf(container)).toEqual(["Requirement", "Sourcecode", "Testspecification"]);
		const colour = legendColoursOf(container);

		const first = storeOf(container, "s-1");
		expect(first.category).toBe("gel");
		expect(first.fills).toEqual([colour["Requirement"]]);
		expect(first.tooltip).toContain("Requirement: 30");

		const second = storeOf(container, "s-2");
		expect(second.category).toBe("sqlite");
		expect(second.fills).toEqual([colour["Sourcecode"], colour["Testspecification"]]);
		expect(second.tooltip).toContain("Sourcecode: 5");
		expect(second.tooltip).toContain("Testspecification: 10");
		expect(second.tooltip).not.toContain("SWE.6 TC");
	});
});
