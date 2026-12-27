import { describe, it, expect, vi, beforeAll, afterAll } from "vitest";
import { render } from "@testing-library/react";
import * as d3 from "d3v4";
import ChartStates from "./ChartStates";
import ChartBaselines from "./ChartBaselines";
import ChartArtifacts from "./ChartArtifacts";
import ChartSystems from "./ChartSystems";
import ChartComponents from "./ChartComponents";
import ChartFeatureTree from "./ChartFeatureTree";
import ChartCompliance from "./ChartCompliance";
import { sizeSvgs, unsizeSvgs } from "./testdata/recharts";

vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./testdata/recharts");
	return sizedRecharts(await importOriginal());
});

beforeAll(sizeSvgs);
afterAll(unsizeSvgs);

//	the title of every chart
//
//	Each chart drawn with the least data it draws anything for, and its title
//	read: ChartTitle is the first element inside the chart's own div.
function titleOf(element) {
	const { container } = render(element);
	return container.firstChild.firstChild.textContent;
}

describe("the title of a chart", () => {

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the requirements on the states chart of a requirement level", () => {
		const rows = [{ name: "release-1", kind: "release", draft: 1, total: 1 }];
		expect(titleOf(<ChartStates rows={rows} column={{ name: "SYS.2", kind: "requirement" }} />))
			.toMatch(/^status for requirements level='SYS.2'/);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the test cases on the states chart of a test case level", () => {
		const rows = [{ name: "release-1", kind: "release", draft: 1, total: 1 }];
		expect(titleOf(<ChartStates rows={rows} column={{ name: "SWE.6 TC", kind: "testcase" }} />))
			.toMatch(/^status for test cases level='SWE.6 TC'/);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the code on the states chart of the code", () => {
		const rows = [{ name: "library-1", kind: "library", release: "release-1", new: 1, total: 1 }];
		expect(titleOf(<ChartStates rows={rows} column={{ name: "SWE.4", kind: "implementation" }} />))
			.toMatch(/^status for code level='SWE.4'/);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the libraries on the baselines chart", () => {
		const rows = [{ name: "library-1", category: "library", project: "lproject-1", start_at: "2026-01-01", end_at: "2026-01-14" }];
		expect(titleOf(<ChartBaselines rows={rows} />)).toMatch(/^libraries /);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the artifacts on the artifacts chart", () => {
		const rows = [{ level: "SYS.2", category: "Requirement", system: "s-1", module_id: "module-1", baseline: "release-1" }];
		expect(titleOf(<ChartArtifacts rows={rows} />)).toMatch(/^artifacts per level/);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the artifacts on the systems chart", () => {
		const rows = [{ name: "s-1", category: "gel", total: 1, levels: [{ level: "SYS.2", count: 1 }] }];
		expect(titleOf(<ChartSystems rows={rows} />)).toMatch(/^artifacts per store/);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names what the components chart counts", () => {
		const rows = [{ name: "component-1", category: "component", subsystem: "subsystem-1", total: 1, mstatus: "draft", states: { draft: 1 } }];
		expect(titleOf(<ChartComponents rows={rows} counted="R" />)).toMatch(/ - requirements$/);
		expect(titleOf(<ChartComponents rows={rows} counted="TC" />)).toMatch(/ - test cases$/);
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the requirements on the feature tree", () => {
		const tree = d3.hierarchy({ object_key: "feature-1", feature: "feature-1", level: "feature" }, (d) => d.parentOf);
		tree.each((d) => {
			d.name = d.data.object_key;
		});
		expect(titleOf(<ChartFeatureTree tree={tree} feature="feature-1" />))
			.toBe("the requirements of feature 'feature-1', down the levels");
	});

	// every chart: its title names the objects it counts
	// @implements TC_99@1.1.1
	it("names the clauses on the compliance chart", () => {
		const rows = [{ name: "release-1", open: 1, addressed: 0, verified: 0 }];
		expect(titleOf(<ChartCompliance rows={rows} />)).toMatch(/^clauses of the standards/);
	});
});
