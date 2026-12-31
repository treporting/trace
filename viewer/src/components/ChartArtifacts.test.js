import { describe, it, expect } from "vitest";
import { artifactsPerLevel, coloursOf } from "./ChartArtifacts";
import { logCountDomain, oneHasHeight } from "./logAxis";
import answer from "./testdata/artifacts-release-1.1.1.json";

//	the artifacts chart against an answer the reporter really gave
//
//	testdata/artifacts-release-1.1.1.json is /configuration/artefacts of
//	reporter-trace on the live branch, then ORGA / PAA / R110 / LAA1 /
//	v1.24.03.1, cut down to the five fields the chart reads, and renamed to
//	the names the generator gives since 2026-12-03 -
//	organization-1 / rproject-1.1 / release-1.1.1 / lproject-1.1.1 /
//	library-1.1.1.1. Eight of its thirteen levels hold one artifact,
//	which is the case the chart drew no bar for.

describe("artifactsPerLevel", () => {

	const { chartData, stores } = artifactsPerLevel(answer);

	// @implements TC_71@2.2.1
	it("makes a row for every level the answer has", () => {
		const levels = new Set(answer.map((a) => a.level));
		expect(chartData.map((r) => r.name).sort()).toEqual([...levels].sort());
	});

	// @implements TC_71@2.2.1
	it("counts every artifact once", () => {
		const total = chartData.reduce((sum, r) => sum + r.total, 0);
		expect(total).toBe(answer.length);

		for (const row of chartData) {
			const perStore = stores.reduce((sum, s) => sum + (row[s] || 0), 0);
			expect(perStore, row.name).toBe(row.total);
		}
	});

	// @implements TC_71@2.2.1
	it("keeps the levels of one artifact", () => {
		for (const level of ["SWE.1", "SWE.2", "SYS.2", "SYS.3", "SWE.6 TC"]) {
			const row = chartData.find((r) => r.name === level);
			expect(row, level).toBeDefined();
			expect(row.total, level).toBe(1);
		}
	});

	it("puts the requirements before the tests", () => {
		const firstTest = chartData.findIndex((r) => r.category === "Testcase");
		const lastRequirement = chartData.map((r) => r.category).lastIndexOf("Requirement");
		expect(lastRequirement).toBeLessThan(firstTest);
	});
});

//	the same artifacts switched per category
describe("artifactsPerLevel per category", () => {

	const store = "GITHUB/treporting/trace";
	const data = [
		{ level: "d1", category: "Sourcecode", system: store, module_id: "m1", baseline: "b1" },
		{ level: "d1", category: "Sourcecode", system: store, module_id: "m2", baseline: "b1" },
		{ level: "d1", category: "Requirement", system: store, module_id: "m3", baseline: "b1" },
	];

	// Work products of two categories at one level, in one store. Switched per category, each category is counted once. Per level, the one level is counted.
	// @implements TC_169@1.1.1
	it("counts each category once, and per level the one level", () => {
		const perCategory = artifactsPerLevel(data, "category").chartData;
		expect(perCategory.map((r) => [r.name, r.total, r[store]])).toEqual([
			["Requirement", 1, 1], ["Sourcecode", 2, 2]]);

		const perLevel = artifactsPerLevel(data).chartData;
		expect(perLevel.map((r) => [r.name, r.total, r[store]])).toEqual([["d1", 3, 3]]);
	});
});

//	each store its own colour, also one of no generated name
describe("coloursOf", () => {

	it("gives the generated stores their colours and every other store one of its own", () => {
		const colour = coloursOf(["GITHUB/treporting/connector", "GITHUB/treporting/tools", "GITHUB/treporting/trace", "s-1"]);
		expect(colour["s-1"]).toBe("#4e79a7");
		const others = ["GITHUB/treporting/connector", "GITHUB/treporting/tools", "GITHUB/treporting/trace"].map((s) => colour[s]);
		expect(new Set(others).size).toBe(3);
	});
});

//	the axis gives a count of one some height
//
//	A logarithmic axis that starts at 1 draws a bar of one from 1 to 1. Both
//	ChartArtifacts and ChartSystems read this domain.
describe("logCountDomain", () => {

	it("starts below one", () => {
		expect(oneHasHeight(logCountDomain)).toBe(true);
	});

	it("is what the old domain was not", () => {
		expect(oneHasHeight([1, "auto"])).toBe(false);
	});

	it("is below the smallest count the answer has", () => {
		const smallest = Math.min(...artifactsPerLevel(answer).chartData.map((r) => r.total));
		expect(logCountDomain[0]).toBeLessThan(smallest);
	});
});
