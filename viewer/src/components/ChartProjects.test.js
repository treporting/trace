import { describe, it, expect } from "vitest";
import { render } from "@testing-library/react";
import ChartProjects from "./ChartProjects";
import { sectorsOf } from "./testdata/recharts";

//	the projects chart as it is drawn
//
//	No mock of recharts, as for the components chart: the sunburst is given its
//	size as numbers. Read off the sectors it draws - their ring and their
//	angles.

//	the rows as the reporter answers them for the projects tab
const rows = [
	{ name: "rproject-1.1", category: "rproject", childOf: "", baselines: 5, artifacts: 80 },
	{ name: "lproject-1.1.1", category: "lproject", childOf: "rproject-1.1", baselines: 35, artifacts: 640 },
	{ name: "lproject-1.1.2", category: "lproject", childOf: "rproject-1.1", baselines: 20, artifacts: 280 },
	{ name: "rproject-1.2", category: "rproject", childOf: "", baselines: 5, artifacts: 0 },
	{ name: "lproject-1.2.1", category: "lproject", childOf: "rproject-1.2", baselines: 35, artifacts: 1000 },
];

//	the sectors by name, with the share of the turn each takes
function shares(container) {
	return Object.fromEntries(sectorsOf(container).map((s) => [s.name, { ...s, share: (s.end - s.start) / 360 }]));
}

describe("ChartProjects", () => {

	// a project: how it is split into its subsystems, and their components with their units
	// @implements TC_76@1.1.1
	it("draws each rproject inside and its lprojects around it", () => {
		const { container } = render(<ChartProjects rows={rows} counted="baselines" />);
		const drawn = shares(container);

		expect(Object.keys(drawn).sort()).toEqual(
			["lproject-1.1.1", "lproject-1.1.2", "lproject-1.2.1", "rproject-1.1", "rproject-1.2"]);

		//	the rprojects on the inner ring, their lprojects on the outer one
		const inner = drawn["rproject-1.1"].outer;
		expect(drawn["rproject-1.2"].outer).toBe(inner);
		for (const name of ["lproject-1.1.1", "lproject-1.1.2", "lproject-1.2.1"]) {
			expect(drawn[name].outer, name).toBeGreaterThan(inner);
		}

		//	an lproject lies within the angles of its rproject
		const within = (child, parent) => drawn[child].start >= drawn[parent].start - 1e-6
			&& drawn[child].end <= drawn[parent].end + 1e-6;
		expect(within("lproject-1.1.1", "rproject-1.1")).toBe(true);
		expect(within("lproject-1.1.2", "rproject-1.1")).toBe(true);
		expect(within("lproject-1.2.1", "rproject-1.2")).toBe(true);
	});

	// a chart and the table beside it in the same narrowing: the chart counts exactly the objects the table shows
	// @implements TC_54@1.1.1
	it("counts the baselines or the artifacts of the table, an rproject with its own", () => {
		//	baselines: 5 + 35 + 20 and 5 + 35, out of 100
		let drawn = shares(render(<ChartProjects rows={rows} counted="baselines" />).container);
		expect(drawn["rproject-1.1"].share).toBeCloseTo(60 / 100, 6);
		expect(drawn["rproject-1.2"].share).toBeCloseTo(40 / 100, 6);
		expect(drawn["lproject-1.1.1"].share).toBeCloseTo(35 / 100, 6);
		expect(drawn["lproject-1.1.2"].share).toBeCloseTo(20 / 100, 6);

		//	the own 5 of rproject-1.1 is the gap after its last lproject
		expect(drawn["rproject-1.1"].end - Math.max(drawn["lproject-1.1.1"].end, drawn["lproject-1.1.2"].end))
			.toBeCloseTo(5 / 100 * 360, 4);

		//	artifacts: 80 + 640 + 280 and 0 + 1000, out of 2000
		document.body.innerHTML = "";
		drawn = shares(render(<ChartProjects rows={rows} counted="artifacts" />).container);
		expect(drawn["rproject-1.1"].share).toBeCloseTo(1000 / 2000, 6);
		expect(drawn["rproject-1.2"].share).toBeCloseTo(1000 / 2000, 6);
		expect(drawn["lproject-1.2.1"].share).toBeCloseTo(1000 / 2000, 6);
	});
});
