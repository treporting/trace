import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";
import { render, screen, cleanup, within } from "@testing-library/react";
import TableArtifacts from "./TableArtifacts";

//	the grid measures its own width and draws only the columns that fit;
//	jsdom measures nothing, so a ResizeObserver that does nothing and a
//	bounding box of 3000 by 1000 give it room for every column and row
beforeEach(() => {
	vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
	vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue(
		{ width: 3000, height: 1000, top: 0, left: 0, right: 3000, bottom: 1000, x: 0, y: 0 });
});

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

//	the drawn rows, each as its cells under the header names
function drawnRows() {
	const names = {};
	for (const header of screen.getAllByRole("columnheader")) {
		names[header.getAttribute("aria-colindex")] = header.textContent.trim();
	}
	return screen.getAllByRole("row").slice(1).map((row) => Object.fromEntries(
		within(row).getAllByRole("gridcell").map((cell) => [names[cell.getAttribute("aria-colindex")], cell.textContent])));
}

//	a work product of each of the two projects, as the reporter answers them
const products = [
	{ system: "s-1", level: "SYS.3", category: "Requirement", module_id: "module-SYS.3:project-1",
		revision: "12", baseline: "release-1.1.1", name: "Requirements SYS.3" },
	{ system: "s-3", level: "SWE.3", category: "Sourcecode", module_id: "unit-1-1-1-1.c",
		revision: "7", baseline: "library-1.1.1.1", name: "Sourcecode SWE.3" },
];

describe("the artifacts table", () => {

	//	the work products of the projects chosen: each with its revision, its baseline, its level, its kind and its store
	// @implements TC_69@2.1.1
	it("shows each work product with its store, level, kind, revision and baseline", () => {
		render(<TableArtifacts initialRows={products} height={1000} />);
		expect(drawnRows().map(({ system, level, category, revision, baseline }) =>
			({ system, level, category, revision, baseline }))).toEqual([
			{ system: "s-1", level: "SYS.3", category: "Requirement", revision: "12", baseline: "release-1.1.1" },
			{ system: "s-3", level: "SWE.3", category: "Sourcecode", revision: "7", baseline: "library-1.1.1.1" },
		]);
	});

	//	a work product no baseline holds: shown, without a baseline
	// @implements TC_70@2.1.1
	it("shows a work product no baseline holds, with the baseline empty", () => {
		//	the api leaves an empty baseline out altogether, so the row has no key for it
		const unlabelled = { system: "s-2", level: "SWE.1", category: "Requirement",
			module_id: "module-SWE.1:project-1", revision: "3", name: "Requirements SWE.1" };
		render(<TableArtifacts initialRows={[products[0], unlabelled]} height={1000} />);
		const rows = drawnRows();
		expect(rows.map((row) => row.module_id)).toEqual(["module-SYS.3:project-1", "module-SWE.1:project-1"]);
		expect(rows[1].baseline).toBe("");
		expect(rows[1].revision).toBe("3");
	});
});
