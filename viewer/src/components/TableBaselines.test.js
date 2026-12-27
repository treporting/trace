import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";
import { render, screen, cleanup, within, fireEvent } from "@testing-library/react";
import TableBaselines from "./TableBaselines";
import TableMaturity from "./TableMaturity";

//	the grid measures its own width and draws only the columns that fit;
//	jsdom measures nothing, so a ResizeObserver that does nothing and a
//	bounding box of 3000 by 1000 give it room for every column and row; a
//	click focuses the header and the grid scrolls it into view, which jsdom
//	does not have, so that is a no-op here
beforeEach(() => {
	Element.prototype.scrollIntoView = () => {};
	vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
	vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue(
		{ width: 3000, height: 1000, top: 0, left: 0, right: 3000, bottom: 1000, x: 0, y: 0 });
});

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
	delete Element.prototype.scrollIntoView;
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

function headerNamed(name) {
	return screen.getAllByRole("columnheader").find((header) => header.textContent.trim() === name);
}

//	a release of the rproject and two libraries of its subsystem, the newest first
const baselines = [
	{ project: "rproject-1.1", name: "release-1.1.2", category: "release",
		start_at: "2026-03-01", end_at: "2026-06-30" },
	{ project: "lproject-1.1.1", name: "library-1.1.1.2", category: "library", childOf: "release-1.1.2",
		start_at: "2026-04-01", end_at: "2026-05-15" },
	{ project: "lproject-1.1.1", name: "library-1.1.1.1", category: "library", childOf: "release-1.1.1",
		start_at: "2026-01-10", end_at: "2026-02-20" },
];

describe("the baselines table", () => {

	//	the releases and libraries of a project: each with its start and its end, and each library with the release it was delivered into
	// @implements TC_74@1.1.1
	it("shows each release and library with its start and end, a library with its release", () => {
		render(<TableBaselines initialRows={baselines} height={1000} />);
		expect(drawnRows().map(({ name, category, childOf, start, end }) =>
			({ name, category, childOf, start, end }))).toEqual([
			{ name: "release-1.1.2", category: "release", childOf: "", start: "2026-03-01", end: "2026-06-30" },
			{ name: "library-1.1.1.2", category: "library", childOf: "release-1.1.2", start: "2026-04-01", end: "2026-05-15" },
			{ name: "library-1.1.1.1", category: "library", childOf: "release-1.1.1", start: "2026-01-10", end: "2026-02-20" },
		]);
	});

	//	the table of the baselines sorted by a column: its rows in the order of that column
	// @implements TC_145@1.1.1
	it("puts its rows in the order of the column whose header is clicked", () => {
		render(<TableBaselines initialRows={baselines} height={1000} />);
		fireEvent.click(headerNamed("start"));
		expect(drawnRows().map((row) => row.start)).toEqual(["2026-01-10", "2026-03-01", "2026-04-01"]);
		fireEvent.click(headerNamed("name"));
		expect(drawnRows().map((row) => row.name)).toEqual(["library-1.1.1.1", "library-1.1.1.2", "release-1.1.2"]);
	});
});

describe("a trace table", () => {

	//	a trace table: no column sorts
	// @implements TC_145@1.1.1
	it("keeps its rows in their order whichever header is clicked", () => {
		const head = [
			{ key: "r1", name: "SYS.1", views: "sys", at: 0 },
			{ key: "r2", name: "SYS.2", views: "sys", at: 1 },
		];
		const rows = [
			{ id: 1, feature: "feature-b", r1: "draft=1", r2: "approved=1" },
			{ id: 2, feature: "feature-c", r1: "approved=2", r2: "draft=2" },
			{ id: 3, feature: "feature-a", r1: "review=1", r2: "review=3" },
		];
		render(<TableMaturity initialRows={rows} head={head} mode="feature" showLevel="SYS" height={1000} />);
		const headers = screen.getAllByRole("columnheader");
		expect(headers.map((header) => header.textContent.trim())).toEqual(["feature", "SYS.1", "SYS.2"]);
		for (const header of headers) {
			fireEvent.click(header);
			expect(drawnRows().map((row) => row.feature)).toEqual(["feature-b", "feature-c", "feature-a"]);
			expect(screen.getAllByRole("columnheader").some((h) => h.hasAttribute("aria-sort"))).toBe(false);
		}
	});
});
