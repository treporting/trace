import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";
import { render, screen, cleanup, within, fireEvent } from "@testing-library/react";
import TableCompliance, { matchesFilters } from "./TableCompliance";

afterEach(cleanup);

//	the clauses of the norm, a row each
describe("the compliance table", () => {

	//	standard, key and text, the user's headings - jsdom draws the first
	//	columns only, so these are the ones to ask about
	// @implements TC_64@1.1.1
	it("heads the first columns standard and key", () => {
		render(<TableCompliance initialRows={[]} height={300} />);
		const headers = screen.getAllByRole("columnheader").map((e) => e.textContent);
		expect(headers[0].startsWith("standard")).toBe(true);
		expect(headers[1].startsWith("key")).toBe(true);
	});

	// @implements TC_62@2.1.1
	it("filters a row by a part of a column, numbers among them", () => {
		const row = { clause: "N1S1:3", status: "verified", verified: 2 };
		expect(matchesFilters(row, { status: "veri" })).toBe(true);
		expect(matchesFilters(row, { verified: "2" })).toBe(true);
		expect(matchesFilters(row, { status: "open" })).toBe(false);
	});
});

//	the grid measures its own width and draws only the columns that fit;
//	jsdom measures nothing, so a ResizeObserver that does nothing and a
//	bounding box of 3000 by 1000 give it room for every column and row
function giveRoom() {
	beforeEach(() => {
		vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
		vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue(
			{ width: 3000, height: 1000, top: 0, left: 0, right: 3000, bottom: 1000, x: 0, y: 0 });
	});
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});
}

//	the drawn rows, each as its cells under the header names
function drawnRows() {
	const names = {};
	for (const header of screen.getAllByRole("columnheader")) {
		names[header.getAttribute("aria-colindex")] = header.textContent.trim();
	}
	return screen.getAllByRole("row").slice(1).map((row) => Object.fromEntries(
		within(row).getAllByRole("gridcell").map((cell) => [names[cell.getAttribute("aria-colindex")], cell.textContent])));
}

const clauses = [
	{ spec: "N1", standard: "Norm One", clause: "N1S1:1", text: "plan", status: "verified" },
	{ spec: "N1", standard: "Norm One", clause: "N1S1:2", text: "review", status: "open" },
	{ spec: "N2", standard: "Norm Two", clause: "N2S1:1", text: "plan", status: "addressed" },
	{ spec: "N2", standard: "Norm Two", clause: "N2S1:2", text: "test", status: "Verified" },
];

describe("the compliance table with room for every column", () => {
	giveRoom();

	//	no filter typed: the clauses of every standard are shown, each with its standard
	// @implements TC_63@2.1.1
	it("shows the clauses of both standards, each with its standard, when no filter is typed", () => {
		render(<TableCompliance initialRows={clauses} height={1000} />);
		expect(drawnRows().map((row) => [row.standard, row.key])).toEqual([
			["Norm One", "N1S1:1"],
			["Norm One", "N1S1:2"],
			["Norm Two", "N2S1:1"],
			["Norm Two", "N2S1:2"],
		]);
	});

	//	a text in the filter of two columns: the table shows only the rows whose cells hold each text, whatever its case
	// @implements TC_144@1.1.1
	it("shows only the rows holding the text of both filters, whatever its case", () => {
		render(<TableCompliance initialRows={clauses} height={1000} />);
		const filterOf = (name) => within(screen.getAllByRole("columnheader")
			.find((header) => header.textContent.trim() === name)).getByPlaceholderText("filter");
		fireEvent.change(filterOf("text"), { target: { value: "PlAn" } });
		fireEvent.change(filterOf("status"), { target: { value: "VERI" } });
		expect(drawnRows().map((row) => row.key)).toEqual(["N1S1:1"]);
	});
});
