import { describe, it, expect } from "vitest";
import { versionOf, answered } from "./version";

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

describe("answered", () => {

	// @implements TC_80@3.2.1
	it("shows a time of build the reporter does not answer as unknown, not left out", () => {
		expect(answered("2026-12-28T10:00Z")).toBe("2026-12-28T10:00Z");
		expect(answered("")).toBe("unknown");
		expect(answered(undefined)).toBe("unknown");
	});
});
