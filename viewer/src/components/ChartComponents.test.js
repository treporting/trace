import { describe, it, expect } from "vitest";
import { render, fireEvent } from "@testing-library/react";
import ChartComponents from "./ChartComponents";
import { sectorsOf } from "./testdata/recharts";

//	the components chart as it is drawn
//
//	No mock of recharts here: the sunburst is given its size as numbers and
//	needs no container to measure. Read off the svg it draws - each sector is
//	a group labelled with its node's name, holding a path whose outer arc says
//	its ring (the radius) and its share (the angles) - and off the tooltip a
//	sector shows when the mouse enters it, and the legend below.

//	a colour as the dom writes it, so a fill and a css background compare
function colourOf(value) {
	const e = document.createElement("span");
	e.style.background = value;
	return e.style.background;
}

const rows = [
	{ name: "component-1-a-1", category: "component", subsystem: "subsystem-a", total: 6, mstatus: "draft", states: { draft: 3, review: 2, approved: 1 } },
	{ name: "unit-1-a-1-1", category: "unit", parent: "component-1-a-1", total: 4, mstatus: "draft", states: { draft: 3, review: 1 } },
	{ name: "unit-1-a-1-2", category: "unit", parent: "component-1-a-1", total: 2, mstatus: "review", states: { review: 1, approved: 1 } },
	{ name: "component-1-a-2", category: "component", subsystem: "subsystem-a", total: 3, mstatus: "review", states: { review: 2, approved: 1 } },
	{ name: "unit-1-a-2-1", category: "unit", parent: "component-1-a-2", total: 3, mstatus: "review", states: { review: 2, approved: 1 } },
	{ name: "component-1-b-1", category: "component", subsystem: "subsystem-b", total: 5, mstatus: "approved", states: { approved: 5 } },
	{ name: "unit-1-b-1-1", category: "unit", parent: "component-1-b-1", total: 5, mstatus: "approved", states: { approved: 5 } },
];

const subsystemOf = { "component-1-a-1": "subsystem-a", "component-1-a-2": "subsystem-a", "component-1-b-1": "subsystem-b" };
const componentOf = Object.fromEntries(rows.filter((r) => r.parent).map((r) => [r.name, r.parent]));

describe("ChartComponents", () => {

	// a project: how it is split into its subsystems, and their components with their units
	// @implements TC_76@1.1.1
	it("draws subsystems, their components and their units as rings", () => {
		const { container } = render(<ChartComponents rows={rows} counted="R" />);

		//	a fixed size, measured from nothing
		const svg = container.querySelector("svg.recharts-surface");
		expect(svg.getAttribute("width")).toBe("720");
		expect(svg.getAttribute("height")).toBe("720");

		//	three rings, from the inside out: subsystems, components, units
		const sectors = sectorsOf(container);
		const radii = [...new Set(sectors.map((s) => s.outer))].sort((a, b) => a - b);
		expect(radii).toHaveLength(3);
		const ring = (i) => sectors.filter((s) => s.outer === radii[i]).map((s) => s.name).sort();
		expect(ring(0)).toEqual(["subsystem-a", "subsystem-b"]);
		expect(ring(1)).toEqual(Object.keys(subsystemOf).sort());
		expect(ring(2)).toEqual(Object.keys(componentOf).sort());

		//	each sector lies within the one it belongs to
		const byName = Object.fromEntries(sectors.map((s) => [s.name, s]));
		const within = (child, parent) => {
			expect(byName[child].start, child).toBeGreaterThanOrEqual(byName[parent].start - 1e-6);
			expect(byName[child].end, child).toBeLessThanOrEqual(byName[parent].end + 1e-6);
		};
		Object.entries(subsystemOf).forEach(([component, subsystem]) => within(component, subsystem));
		Object.entries(componentOf).forEach(([unit, component]) => within(unit, component));

		//	and takes the share of the whole turn its count is
		const all = rows.filter((r) => r.category === "component").reduce((sum, r) => sum + r.total, 0);
		for (const row of rows) {
			const s = byName[row.name];
			expect(s.end - s.start, row.name).toBeCloseTo(row.total / all * 360, 6);
		}
	});

	// the kind test cases chosen: each component and unit is shown with the counted states of its test cases, and each component in the state the reporter answers, with its rule
	// @implements TC_134@1.1.1
	it("shows the counted test case states and colours a component by its state with the rule", () => {
		const { container } = render(<ChartComponents rows={rows} counted="TC" />);
		const sectors = sectorsOf(container);
		const byName = Object.fromEntries(sectors.map((s) => [s.name, s]));

		//	the tooltip of each component and unit counts its test cases by state
		for (const row of rows) {
			fireEvent.mouseEnter(byName[row.name].path);
			//	the sunburst keeps a second, hidden wrapper; the shown one counts
			const tooltip = [...container.querySelectorAll(".recharts-tooltip-wrapper")]
				.filter((w) => w.style.visibility === "visible").map((w) => w.textContent).join("");
			expect(tooltip, row.name).toContain(row.name);
			for (const state of ["draft", "review", "approved", "obsolete"]) {
				expect(tooltip, row.name).toContain(`${state}: ${row.states[state] || 0}`);
			}
			expect(tooltip, row.name).toContain(`test cases: ${row.total}`);
			fireEvent.mouseLeave(byName[row.name].path);
		}

		//	the legend: one swatch per rule, in the colour of its state
		const legend = Object.fromEntries([...container.querySelectorAll("span > span[style]")]
			.map((swatch) => [swatch.parentElement.textContent, swatch.style.background]));
		const rule = { draft: "more than 5% draft", review: "in between", approved: "more than 95% approved" };
		for (const text of Object.values(rule)) {
			expect(legend[text], text).toBeDefined();
		}

		//	each component in the colour of the rule its state names
		for (const row of rows.filter((r) => r.category === "component")) {
			expect(colourOf(byName[row.name].fill), row.name).toBe(legend[rule[row.mstatus]]);
		}
	});
});
