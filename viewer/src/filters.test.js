import { describe, it, expect } from "vitest";
import { FilterAll, FilterAllLabel, keptOrAll, keptOrFirst, standsInView, viewsOf, platformChoices, launchChoices,
	launchAfter, platformAfter, choicesOf } from "./filters";

//	the selection to hold when a list is reloaded
//
//	The band reloads the function and the feature list whenever the scope
//	changes, and the selection has to survive that where it still exists. What
//	it must not do is invent one: the old code fell back to the first entry of
//	the list, so the state could never say "every feature" and the requirements
//	and testcases tables could not be read for a whole level.
describe("keptOrAll", () => {

	const values = ["EMPTY", "feature-1.1", "feature-1.2"];

	// @implements TC_46@1.3.1
	it("keeps a selection the new list still has", () => {
		expect(keptOrAll(values, "feature-1.2")).toBe("feature-1.2");
	});

	//	this is the one that was broken: the fallback was values[0]
	// @implements TC_47@2.2.1
	it("falls back to all, not to the first entry", () => {
		expect(keptOrAll(values, "feature-9.9")).toBe(FilterAll);
		expect(keptOrAll(values, "feature-9.9")).not.toBe(values[0]);
	});

	//	all is held although the api never answers it
	// @implements TC_47@2.2.1
	it("keeps all even though it is not in the list", () => {
		expect(values).not.toContain(FilterAll);
		expect(keptOrAll(values, FilterAll)).toBe(FilterAll);
	});

	//	EMPTY is a question somebody can mean - the objects that carry no
	//	feature - so it is an ordinary entry and not the same as all
	// @implements TC_46@1.3.1
	it("keeps EMPTY, which is not all", () => {
		expect(keptOrAll(values, "EMPTY")).toBe("EMPTY");
		expect(FilterAll).not.toBe("EMPTY");
	});

	// @implements TC_47@2.2.1
	it("answers all for a list that is not one", () => {
		expect(keptOrAll(undefined, "feature-1.1")).toBe(FilterAll);
		expect(keptOrAll(null, "feature-1.1")).toBe(FilterAll);
		expect(keptOrAll([], "feature-1.1")).toBe(FilterAll);
	});
});

describe("the all entry", () => {

	//	a star on the wire and on screen, since 2026-12-09: it was empty on
	//	the wire, which SR_20 does not allow
	// @implements TC_49@1.1.1
	it("sends a star and shows a star", () => {
		expect(FilterAll).toBe("*");
		expect(FilterAllLabel).toBe("*");
	});
});

describe("keptOrFirst", () => {

	// @implements TC_46@1.3.1
	it("keeps the choice the new list still has", () => {
		expect(keptOrFirst(["stream-1", "stream-2"], "stream-2")).toBe("stream-2");
	});

	//	the fallback is the first and never the empty string: the three routes
	//	that read these refuse an empty one with 422
	// @implements TC_123@2.1.1
	it("takes the first when the choice is gone", () => {
		expect(keptOrFirst(["stream-3", "stream-4"], "stream-1")).toBe("stream-3");
	});

	//	a scope with no platform at all leaves the choice alone, so the request
	//	stays well formed and the table comes back empty
	it("leaves the choice alone when the list is empty", () => {
		expect(keptOrFirst([], "stream-1")).toBe("stream-1");
		expect(keptOrFirst(undefined, "stream-1")).toBe("stream-1");
	});
});

//	the view select names its parts, and a column stands where one is chosen
describe("the views a choice names", () => {

	it("reads the parts of a choice", () => {
		expect(viewsOf("RISK+SYS+SWE")).toEqual(["risk", "sys", "swe"]);
		expect(viewsOf("SYS")).toEqual(["sys"]);
		expect(viewsOf("")).toEqual([]);
	});

	//	the fault of 2026-10-18: SYS+SWE drew the hazard columns
	// @implements TC_58@2.1.1
	it("leaves the hazards out of SYS+SWE", () => {
		expect(standsInView("risk", "SYS+SWE")).toBe(false);
		expect(standsInView("sys", "SYS+SWE")).toBe(true);
		expect(standsInView("swe", "SYS+SWE")).toBe(true);
	});

	// @implements TC_57@2.1.1
	it("shows the hazards and the system side for RISK+SYS, not the software side", () => {
		expect(standsInView("risk", "RISK+SYS")).toBe(true);
		expect(standsInView("sys", "RISK+SYS")).toBe(true);
		expect(standsInView("swe", "RISK+SYS")).toBe(false);
	});

	//	the bridge stands in both sides, and the row's name in every view
	it("reads a column of several views, as a string or a list", () => {
		expect(standsInView("sys,swe", "SWE")).toBe(true);
		expect(standsInView(["sys", "swe", "risk"], "RISK+SYS")).toBe(true);
	});
});

//	platform and launch: every launch with every platform, one platform with
//	one of its own launches - trace #163
describe("the platforms and the launches", () => {

	//	as /configuration answers them
	const platforms = [
		{ platform: "platform-1", launches: ["1_branch-1", "2_branch-1", "shared"] },
		{ platform: "platform-2", launches: ["1_branch-2", "shared"] },
	];

	// @implements TC_37@3.1.1
	it("offers every platform, then those the reporter answers, and the launches of the one chosen", () => {
		expect(platformChoices(platforms)).toEqual(["*", "platform-1", "platform-2"]);
		expect(launchChoices(platforms, "platform-2")).toEqual(["1_branch-2", "shared"]);
	});

	// @implements TC_37@3.1.1
	it("offers every launch alone where every platform is chosen", () => {
		expect(launchChoices(platforms, FilterAll)).toEqual(["*"]);
	});

	// @implements TC_38@3.1.1
	it("holds one of the launches of another platform chosen, or every one with every platform", () => {
		//	one the platform has stays
		expect(launchAfter(platforms, "platform-2", "shared")).toBe("shared");
		//	one it does not have falls to its first
		expect(launchAfter(platforms, "platform-2", "1_branch-1")).toBe("1_branch-2");
		//	every launch is no launch of one platform
		expect(launchAfter(platforms, "platform-2", FilterAll)).toBe("1_branch-2");
		//	and every platform takes every launch, whichever was chosen
		expect(launchAfter(platforms, FilterAll, "1_branch-1")).toBe("*");
		//	never every launch with one platform, never one launch with every platform
		for (const platform of platformChoices(platforms)) {
			for (const launch of ["*", "1_branch-1", "1_branch-2", "shared"]) {
				const held = launchAfter(platforms, platform, launch);
				expect(launchChoices(platforms, platform)).toContain(held);
				expect(held === FilterAll).toBe(platform === FilterAll);
			}
		}
	});

	//	SR_22: the platform list offers every one, so that is the fallback
	// @implements TC_123@2.1.1
	it("keeps a platform the new answer has, and every one otherwise", () => {
		expect(platformAfter(platforms, FilterAll)).toBe("*");
		expect(platformAfter(platforms, "platform-2")).toBe("platform-2");
		expect(platformAfter(platforms, "platform-9")).toBe("*");
		//	a first load holds nothing yet, and takes every one with every launch
		expect(platformAfter(platforms, "")).toBe("*");
		expect(launchAfter(platforms, "*", "")).toBe("*");
	});

	//	the live data answer "*" as their platform and launch
	it("offers the star once where the reporter answers one", () => {
		const starred = [{ platform: "*", launches: ["*"] }];
		expect(platformChoices(starred)).toEqual(["*"]);
		expect(launchChoices(starred, "*")).toEqual(["*"]);
		expect(platformAfter(starred, "")).toBe("*");
		expect(launchAfter(starred, "*", "")).toBe("*");
		//	and no platform at all: every one, which the reporter reads as no narrowing
		expect(platformAfter([], "")).toBe("*");
		expect(launchAfter([], "*", "")).toBe("*");
	});

	//	a platform that names no launch of its own has every one alone
	it("offers every launch alone for a platform with none of its own", () => {
		const bare = [{ platform: "platform-3", launches: [] }];
		expect(launchChoices(bare, "platform-3")).toEqual(["*"]);
		expect(launchAfter(bare, "platform-3", "")).toBe("*");
	});
});

//	function, feature, priority and safety class: every one, then the
//	reporter's, in its order
describe("the choices of the four selects", () => {

	// @implements TC_39@3.2.1
	it("offers every one, then the ones the reporter answers in its order", () => {
		expect(choicesOf(["low", "medium", "high"])).toEqual(["*", "low", "medium", "high"]);
		expect(choicesOf(["QM", "A", "B"])).toEqual(["*", "QM", "A", "B"]);
		//	the order is the reporter's, not one of the viewer's
		expect(choicesOf(["high", "low"])).toEqual(["*", "high", "low"]);
		//	a star it answers itself is not offered twice
		expect(choicesOf(["*", "QM"])).toEqual(["*", "QM"]);
		expect(choicesOf(undefined)).toEqual(["*"]);
	});
});
