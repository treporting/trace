import { describe, it, expect } from "vitest";
import { versionOf } from "./version";

//	the version the foot shows (SR_42)
describe("versionOf", () => {

	// @implements TC_78@1.2.1
	it("shows a build that stamped none as unknown, not as vunknown", () => {
		expect(versionOf("unknown")).toBe("unknown");
		expect(versionOf("")).toBe("unknown");
		expect(versionOf("unknown", "c5fdbfe")).toBe("unknown.c5fdbfe");
	});

	// @implements TC_79@2.1.1
	it("shows a stamped build as its counter, with the api's revision where it answers one", () => {
		expect(versionOf("687")).toBe("v687");
		expect(versionOf("687", "c5fdbfe")).toBe("v687.c5fdbfe");
	});
});
