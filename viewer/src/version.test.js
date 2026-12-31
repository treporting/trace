import { describe, it, expect } from "vitest";
import { versionOf, shownVersion, answered } from "./version";

//	the version the foot shows, and what the reporter answers about itself
describe("versionOf", () => {

	// @implements TC_78@1.3.1
	it("shows a build that stamped none as unknown, not as vunknown", () => {
		expect(versionOf("unknown", "c5fdbfe")).toBe("unknown.c5fdbfe");
		expect(versionOf("", "c5fdbfe")).toBe("unknown.c5fdbfe");
	});

	// @implements TC_79@3.2.1
	it("shows a stamped build as its counter, with the api's revision, unknown where it answers none", () => {
		expect(versionOf("687", "c5fdbfe")).toBe("v687.c5fdbfe");
		expect(versionOf("687")).toBe("v687.unknown");
		expect(versionOf("687", "")).toBe("v687.unknown");
	});
});

describe("shownVersion", () => {

	// @implements TC_110@2.1.1
	it("shows the tag alone where the reporter answers one", () => {
		expect(shownVersion("1040", "P053.0", "P053.0")).toBe("P053.0");
		expect(shownVersion("unknown", "P053.0", "P053.0")).toBe("P053.0");
	});

	// @implements TC_168@1.1.1
	it("shows the version of the viewer with the revision of the reporter where the tag is empty", () => {
		expect(shownVersion("1040", "01b1af6", "")).toBe("v1040.01b1af6");
		expect(shownVersion("1040", "01b1af6")).toBe("v1040.01b1af6");
	});
});

describe("answered", () => {

	// @implements TC_80@3.2.1
	it("shows a time of build the reporter does not answer as unknown, not left out", () => {
		expect(answered("2026-12-28T10:00Z")).toBe("2026-12-28T10:00Z");
		expect(answered("")).toBe("unknown");
		expect(answered(undefined)).toBe("unknown");
	});
});
