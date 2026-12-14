import { describe, it, expect } from "vitest";
import { isConfiguration, scopeLists, awayReason, refusalReason } from "./configuration";

//	what may replace the configuration in the state, and what may not
//
//	An answer of another shape replaced it and the next render threw on
//	configuration.organizations.length, with the page gone. The guard keeps the
//	configuration that is on screen and says so in the console instead - a
//	narrowed band would be worse, because an empty select looks like a scope
//	with nothing in it.
describe("an answer that can be the configuration", () => {

	const complete = {
		organization: "organization-1", rproject: "rproject-1.1", release: "release-1.1.1",
		lproject: "lproject-1.1.1", library: "library-1.1.1.1",
		organizations: ["organization-1"], rprojects: ["rproject-1.1"], lprojects: ["lproject-1.1.1"],
		releases: ["release-1.1.1"], libraries: ["library-1.1.1.1"],
		header: "ASPICE", platforms: [], streams: [],
	};

	it("takes the answer the route gives", () => {
		expect(isConfiguration(complete)).toBe(true);
	});

	//	empty lists are an answer: a scope can hold nothing
	it("takes empty lists", () => {
		const emptyLists = { ...complete };
		for (const name of scopeLists) {
			emptyLists[name] = [];
		}
		expect(isConfiguration(emptyLists)).toBe(true);
	});

	//	one missing list is what took the page down
	it("refuses an answer with one list missing", () => {
		for (const name of scopeLists) {
			const withoutKey = { ...complete };
			delete withoutKey[name];
			expect(isConfiguration(withoutKey), name + " is missing").toBe(false);
		}
	});

	it("refuses a list that is not one", () => {
		expect(isConfiguration({ ...complete, releases: "release-1.1.1" })).toBe(false);
		expect(isConfiguration({ ...complete, releases: null })).toBe(false);
	});

	//	the shape that found this: the answer of /api/v1/version
	it("refuses the answer of another route", () => {
		expect(isConfiguration({
			service: "reporter-trace", revision: "73f698b", built: "2026-10-11T07:16Z",
		})).toBe(false);
	});

	it("refuses what is not an object at all", () => {
		for (const notConfiguration of [null, undefined, "", "a string", 7, [], [complete]]) {
			expect(isConfiguration(notConfiguration), JSON.stringify(notConfiguration)).toBe(false);
		}
	});
});


//	what the band says when the reporter is not there
describe("awayReason", () => {

	//	the reporter's own reason, as it gives it
	// @implements TC_96@2.1.1
	it("says the reporter's text for a 503", () => {
		expect(awayReason(503, "Service Unavailable", "the data source cannot be read"))
			.toBe("the data source cannot be read");
		expect(awayReason(503, "Service Unavailable", "")).toBe("it is not ready");
	});

	//	the proxy's 502 and 504: the reporter is gone or does not answer, and
	//	the proxy's page is no reason to show
	// @implements TC_95@2.1.1
	it("says the reporter cannot be reached for a 502 and a 504", () => {
		expect(awayReason(502, "Bad Gateway", "<html>nginx</html>")).toBe("it cannot be reached (502 Bad Gateway)");
		expect(awayReason(504, "Gateway Timeout", "")).toBe("it cannot be reached (504 Gateway Timeout)");
	});

	it("says nothing for an answer to read", () => {
		expect(awayReason(200, "OK", "")).toBeNull();
		expect(awayReason(422, "Unprocessable Entity", "unknown parameter=x")).toBeNull();
	});
});

//	what the view says of a request the reporter refused (SR_57)
describe("refusalReason", () => {

	// @implements TC_97@2.1.1
	it("is the reporter's reason for a request it refused", () => {
		expect(refusalReason(422, "Unprocessable Entity", "unknown value on parameter=keys"))
			.toBe("unknown value on parameter=keys");
		expect(refusalReason(404, "Not Found", "")).toBe("Not Found");
	});

	it("is nothing for an answer, and for a reporter that is away", () => {
		for (const status of [200, 502, 503, 504]) {
			expect(refusalReason(status, "", "text"), String(status)).toBeNull();
		}
	});
});

