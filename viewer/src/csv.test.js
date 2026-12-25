import { describe, it, expect } from "vitest";
import { csvOfTable } from "./csv";

describe("csvOfTable", () => {

	// the table of each view handed out as CSV: the file holds the rows and columns of the table
	// @implements TC_84@1.3.1
	it("writes the columns under their names and in their order, a line per row", () => {
		const columns = [{ key: "startAt", name: "start" }, { key: "name", name: "name" }];
		const rows = [
			{ name: "release-1.1.5", startAt: "2026-11-18", artifacts: 14 },
			{ name: "release-1.1.4", startAt: "2026-10-01", artifacts: 12 },
		];

		expect(csvOfTable(columns, rows)).toBe(
			"start;name\n" +
			"2026-11-18;release-1.1.5\n" +
			"2026-10-01;release-1.1.4\n");
	});

	// @implements TC_84@1.3.1
	it("writes a cell the way its column says it reads", () => {
		const columns = [{ key: "mode", name: "requirements", csvCell: (row) => row.mode + " " + row.object_title }];

		expect(csvOfTable(columns, [{ mode: "SR_2", object_title: "a title" }])).toBe("requirements\nSR_2 a title\n");
	});

	// @implements TC_84@1.3.1
	it("quotes a cell holding the separator, a quote or a line break", () => {
		const columns = [{ key: "a", name: "a;b" }, { key: "b", name: "b" }, { key: "c", name: "c" }];
		const rows = [{ a: 'say "so"', b: ["one", "two"], c: undefined }];

		expect(csvOfTable(columns, rows)).toBe('"a;b";b;c\n"say ""so""";"one\ntwo";\n');
	});

	// @implements TC_84@1.3.1
	it("writes the head alone for a table without rows", () => {
		expect(csvOfTable([{ key: "standard", name: "standard" }], [])).toBe("standard\n");
	});
});
