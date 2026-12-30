import { describe, it, expect } from "vitest";
import { designColumnOf, designLevelOf, navTabs, downloadable, chartable, tabLabel, appliedFilters, bandFilters, testKindIn, testColumnOf, componentColumnOf, componentKinds, codeKinds, codeColumnOf, unitsOfComponent, viewChoices, viewsOfTab, viewOnTab, loadKeyOf, loadedAt, needsLoad, hintOf, entriesLevelOf, fileName } from "./tabs";
import { statesUrl } from "./urls";

//	what the download button has to hand out, per tab and per view
//
//	baselines and artifacts had it switched off for both views. That was right
//	while only the table could download - neither had a csv route, and the
//	artifacts branch in handleButtonDownload was commented out. Every chart
//	registers a saver now, so in the chart view there is a picture to hand out
//	even there, and the button has to know which view it is in.
//
//	Both answer csv since 2026-10-12, so every tab hands out something in
//	either view. Both routes had been documented as format = json|csv from the
//	day they were written and took json alone; the swagger gate asks whether
//	every query key is documented, not whether the description is answered.
describe("the download button", () => {

	// @implements TC_85@1.2.1
	it("hands out a picture on every tab that draws a chart", () => {
		for (const tab of navTabs.filter((t) => t.chart)) {
			expect(downloadable(tab.mode, "chart", "feature-1.1"),
				tab.mode + " draws a chart").toBe(true);
		}
	});

	//	every tab hands out its csv in the table view
	//
	//	Every one of them says csv: true today. The loop is over the list and
	//	not over a spelled-out set, so a tab added without a csv route fails
	//	here rather than handing out nothing quietly - which is what baselines
	//	and artifacts did until 2026-10-12.
	// @implements TC_84@1.3.1
	it("hands out a csv in the table view of every tab that has one", () => {
		for (const tab of navTabs.filter((t) => t.csv)) {
			expect(downloadable(tab.mode, "table"),
				tab.mode + " answers csv").toBe(true);
		}
		expect(navTabs.filter((t) => !t.csv).map((t) => t.mode),
			"the tabs without a csv route").toEqual([]);
	});

	//	and a tab nobody has heard of hands out nothing
	it("hands out nothing on a tab that is not in the list", () => {
		expect(downloadable("no-such-view", "table")).toBe(false);
		expect(downloadable("no-such-view", "chart")).toBe(false);
	});

	// @implements TC_85@1.2.1
	it("hands out their picture in the chart view", () => {
		expect(downloadable("baselines", "chart")).toBe(true);
		expect(downloadable("artifacts", "chart")).toBe(true);
	});

	//	and projects, which drew its table in both views until it had rings
	// @implements TC_84@1.3.1
	it("hands out the csv of projects in the table view and its picture in the chart view", () => {
		expect(chartable("projects", "feature-1.1"), "projects draws its rings").toBe(true);
		expect(downloadable("projects", "table")).toBe(true);
		expect(downloadable("projects", "chart")).toBe(true);
	});

	//	the feature tab in the chart view has a picture only when it drew one
	//
	//	Without a chosen feature the view says there is no data, so there is
	//	nothing to save - and this.chartSave still holds the saver of the chart
	//	drawn before it, which is what would have been handed out instead.
	it("hands out nothing on the feature tab without a chosen feature", () => {
		expect(downloadable("features", "chart", "feature-1.1")).toBe(true);
		expect(downloadable("features", "chart", "")).toBe(false);
		expect(downloadable("features", "chart", "*")).toBe(false);
		expect(downloadable("features", "table", "")).toBe(true);
	});

	//	the functions tab is gone, so it hands out nothing at all
	//
	//	It asked the same route as the feature tab, which lists by feature
	//	either way, and differed only in which filter the client sent. The
	//	function select moved onto the feature tab.
	it("hands out nothing for the functions tab, which is gone", () => {
		expect(navTabs.find((t) => t.mode === "functions")).toBe(undefined);
		expect(downloadable("functions", "chart")).toBe(false);
		expect(downloadable("functions", "table")).toBe(false);
	});

	//	the brand screen before a tab is chosen
	it("hands out nothing for a mode that is not a tab", () => {
		expect(downloadable("brand", "chart")).toBe(false);
		expect(downloadable("brand", "table")).toBe(false);
	});

	//	the new tab, which has a csv route and a chart of its own
	// @implements TC_84@1.3.1, TC_85@1.2.1
	it("hands out both on testcases", () => {
		expect(downloadable("testcases", "table")).toBe(true);
		expect(downloadable("testcases", "chart")).toBe(true);
	});

	it("gives every tab both answers", () => {
		for (const tab of navTabs) {
			expect(typeof tab.csv, tab.mode + ".csv").toBe("boolean");
			expect(typeof tab.chart, tab.mode + ".chart").toBe("boolean");
		}
	});
});

//	which tab can draw a chart, and for which selection
//
//	The feature tab needs a chosen feature: its chart is the feature tree, and
//	for "every feature" that is the whole tree of the release - drawn, large,
//	and an answer to nothing anyone asked. The band disables the icon and the
//	view falls back to the table, and both read this one function.
describe("the chart of a tab", () => {

	it("needs a chosen feature on the feature tab", () => {
		expect(chartable("features", "feature-1.1")).toBe(true);
		expect(chartable("features", "EMPTY")).toBe(true);
		expect(chartable("features", "")).toBe(false);
		expect(chartable("features", "*")).toBe(false);
	});

	//	the other charts do not read a feature at all
	it("does not ask about the feature anywhere else", () => {
		for (const mode of ["systems", "baselines", "artifacts", "components", "requirements", "testcases"]) {
			expect(chartable(mode, ""), mode + " with every feature").toBe(true);
			expect(chartable(mode, "feature-1.1"), mode + " with one feature").toBe(true);
		}
	});

	it("is nothing for a mode that is not a tab", () => {
		expect(chartable("brand", "feature-1.1")).toBe(false);
		expect(chartable("functions", "feature-1.1")).toBe(false);
	});
});

//	the title the band shows beside the view icons
describe("the tab's title", () => {

	it("is the label the Rail shows, not the mode", () => {
		expect(tabLabel("features")).toBe("maturity");
		expect(tabLabel("testcases")).toBe("tests");
		for (const tab of navTabs) {
			expect(tabLabel(tab.mode), tab.mode).toBe(tab.label);
		}
	});

	it("is empty where no tab is chosen", () => {
		expect(tabLabel("brand")).toBe("");
		expect(tabLabel(undefined)).toBe("");
	});
});

//	which filters of the status band a tab applies, read off its url
describe("the filters a tab applies", () => {

	const names = (mode, view) => [...appliedFilters(mode, view)].sort();
	const all = bandFilters.map((f) => f.name);

	// @implements TC_51@1.1.1
	it("in the requirements and tests tables, every one and the view", () => {
		for (const mode of ["requirements", "code", "testcases"]) {
			expect(names(mode, "table")).toEqual([...all, "view", "keys", "below", ...(mode === "code" ? [] : ["above"])].sort());
		}
	});

	//	the chart spans every release and library of the subsystem
	// @implements TC_51@1.1.1
	it("in their charts, no release and no library, and no view", () => {
		for (const mode of ["requirements", "code", "testcases"]) {
			expect(names(mode, "chart")).toEqual(
				["LProject", "Organization", "RProject", "launch", "platform", "process", "stream"]);
		}
	});

	// @implements TC_51@1.1.1
	it("in the maturity table every one and the view, in its chart no view", () => {
		expect(names("features", "table")).toEqual([...all, "view", "below"].sort());
		//	the feature tree reads no head, so it is asked for no process
		expect(names("features", "chart")).toEqual(all.filter((name) => name !== "process").sort());
	});

	//	the url sends the lproject and the library chosen - the star where the
	//	reporter offers it, since 2026-11-25
	// @implements TC_51@1.1.1
	it("on the components tab, the subsystem and the library", () => {
		expect(names("components", "table")).toEqual(["LProject", "Library", "Organization", "RProject", "Release", "process"]);
	});

	// @implements TC_51@1.1.1
	it("on the organization's own lists, the organization alone", () => {
		expect(names("projects", "table")).toEqual(["Organization"]);
		//	and the process, whose names the levels of the stores carry
		expect(names("systems", "chart")).toEqual(["Organization", "process"]);
	});

	//	the releases of the rproject and the libraries of the lproject chosen
	// @implements TC_51@1.1.1
	it("on the baselines tab, the organization and the two projects", () => {
		expect(names("baselines", "chart")).toEqual(["LProject", "Organization", "RProject"]);
		expect(names("baselines", "table")).toEqual(["LProject", "Organization", "RProject"]);
	});

	//	every artifact of the two projects, so no release and no library
	// @implements TC_51@1.1.1
	it("on the artifacts tab, the organization and the two projects", () => {
		expect(names("artifacts", "chart")).toEqual(["LProject", "Organization", "RProject", "process"]);
		expect(names("artifacts", "table")).toEqual(["LProject", "Organization", "RProject", "process"]);
	});

	// @implements TC_51@1.1.1
	it("on the brand screen, none", () => {
		expect(names("brand", "table")).toEqual([]);
	});
});

//	the kind of test the tests tab shows, and the column it reads
describe("the kinds of test", () => {

	//	a head with procedures for SWE.1 alone, as the generator writes it
	const head = [
		{ key: "r5", kind: "requirement" },
		{ key: "r5tp", kind: "testprocedure", verifies: "r5" },
		{ key: "r5tc", kind: "testcase", verifies: "r5" },
		{ key: "r5tr", kind: "testresult", verifies: "r5" },
		{ key: "r7", kind: "requirement" },
		{ key: "sc1", kind: "implementation" },
		{ key: "r7tc", kind: "testcase", verifies: "r7" },
		{ key: "r7tr", kind: "testresult", verifies: "r7" },
	];

	// @implements TC_8@1.1.1
	it("finds the column of each kind for a requirement column", () => {
		expect(testColumnOf(head, "r5", "TP").key).toBe("r5tp");
		expect(testColumnOf(head, "r5", "TC").key).toBe("r5tc");
		expect(testColumnOf(head, "r5", "TR").key).toBe("r5tr");
	});

	it("finds none where the head has none, which greys the kind out", () => {
		expect(testColumnOf(head, "r7", "TP")).toBeUndefined();
		expect(testColumnOf(head, "", "TC")).toBeUndefined();
		//	a kind there is none of - TC was one until 2026-10-19, the old
		//	name of the implementation, and is the test case since
		expect(testColumnOf(head, "r5", "TX")).toBeUndefined();
	});

	//	the components chart counts the design or its tests, and SWE.3 is the design
	it("gives the components chart the design column for R and its tests for the rest", () => {
		expect(componentColumnOf(head, "R").key).toBe("r7");
		expect(componentColumnOf(head, "SC").key).toBe("sc1");
		expect(componentColumnOf(head, "TC").key).toBe("r7tc");
		expect(componentColumnOf(head, "TR").key).toBe("r7tr");
		expect(componentColumnOf(head, "TP")).toBeUndefined();
	});

	//	the table is a table of testcases and its route refuses a result column
	it("asks the table for TC where the chart asked for TR", () => {
		expect(testKindIn("TR", "chart")).toBe("TR");
		expect(testKindIn("TR", "table")).toBe("TR");
		expect(testKindIn("TP", "table")).toBe("TP");
		expect(testKindIn("TC", "chart")).toBe("TC");
	});
});


//	RISK on the tabs with a trace, and a tab without it falls back
describe("the views a tab offers", () => {

	it("offers RISK on the requirements tab and the features tab", () => {
		expect(viewsOfTab("requirements")).toEqual(viewChoices);
		expect(viewsOfTab("features")).toEqual(viewChoices);
	});

	//	since 2026-12-09: the reporter names the hazards above a test case's
	//	requirement where the levels above are switched on
	it("offers RISK on the testcases tab", () => {
		expect(viewsOfTab("testcases")).toEqual(viewChoices);
		expect(viewOnTab("testcases", "RISK+SYS+SWE")).toBe("RISK+SYS+SWE");
	});

	//	the user's rule of 2026-10-18
	it("takes RISK out on a tab that does not offer it", () => {
		expect(viewOnTab("compliance", "RISK+SYS")).toBe("SYS");
		expect(viewOnTab("compliance", "RISK+SYS+SWE")).toBe("SYS+SWE");
		expect(viewOnTab("compliance", "SWE")).toBe("SWE");
		expect(viewOnTab("features", "RISK+SYS")).toBe("RISK+SYS");
		expect(viewOnTab("compliance", "nonsense")).toBe("SYS+SWE");
	});
});

//	the compliance tab, since 2026-10-18: the table of a release and the
//	chart over every release
describe("the compliance tab", () => {

	it("is a tab with a table and a chart", () => {
		const tab = navTabs.find((t) => t.mode === "compliance");
		expect(tab).toBeDefined();
		expect(tab.csv && tab.chart).toBe(true);
	});

	//	the table is of one release; the chart spans them all and sends none
	// @implements TC_51@1.1.1
	it("marks the release for the table and not for the chart", () => {
		expect(appliedFilters("compliance", "table").has("Release")).toBe(true);
		expect(appliedFilters("compliance", "chart").has("Release")).toBe(false);
		expect(appliedFilters("compliance", "table").has("platform")).toBe(false);
	});

	it("offers no RISK view", () => {
		expect(viewsOfTab("compliance")).toEqual(["SYS", "SWE", "SYS+SWE"]);
	});
});

//	a tab loads with the filters when it is chosen, and says when they changed
describe("loading a tab with the filters", () => {

	const state = { selectedOrganization: "organization-1", selectedRelease: "release-1.1.5", selectedLevelToShow: "SYS" };

	// @implements TC_146@1.1.1
	it("loads a tab's view that was never loaded, and not the brand screen", () => {
		expect(needsLoad({}, "requirements", "table", state)).toBe(true);
		expect(needsLoad({}, "brand", "table", state)).toBe(false);
	});

	// @implements TC_146@1.1.1
	it("does not load again with the same filters, and does with others", () => {
		const loaded = { [loadedAt("requirements", "table")]: loadKeyOf(state) };
		expect(needsLoad(loaded, "requirements", "table", state)).toBe(false);
		expect(needsLoad(loaded, "requirements", "chart", state)).toBe(true);
		expect(needsLoad(loaded, "requirements", "table", { ...state, selectedRelease: "release-1.1.4" })).toBe(true);
	});

	//	the view of the columns picks out of what came and fetches nothing
	it("does not count the view of the columns as a filter", () => {
		expect(loadKeyOf(state)).toBe(loadKeyOf({ ...state, selectedLevelToShow: "SWE" }));
	});

	//	a key named leaves the level to the answer, so the level it arrives
	//	at is no change of the filters
	// @implements TC_152@1.1.1
	it("counts the key as a filter, and not the level a key arrives at", () => {
		const keyed = { ...state, selectedLevel: "r1", selectedKey: "SYS_4" };
		expect(loadKeyOf(keyed)).not.toBe(loadKeyOf({ ...keyed, selectedKey: "" }));
		expect(loadKeyOf(keyed)).toBe(loadKeyOf({ ...keyed, selectedLevel: "r3" }));
		expect(loadKeyOf({ ...state, selectedLevel: "r1" })).not.toBe(loadKeyOf({ ...state, selectedLevel: "r3" }));
	});

	// @implements TC_90@2.1.1
	it("hints at the tabs on the brand screen, and at the magnifier when the filters changed", () => {
		const loaded = { [loadedAt("baselines", "chart")]: loadKeyOf(state) };
		expect(hintOf(loaded, "brand", "table", state)).toBe("start");
		expect(hintOf(loaded, "baselines", "chart", state)).toBe(null);
		expect(hintOf(loaded, "baselines", "chart", { ...state, selectedRelease: "release-1.1.4" })).toBe("stale");
		expect(hintOf(loaded, "systems", "table", state)).toBe(null);
	});
});

//	the code tab, since 2026-11-11: the functions that implement SWE.3
describe("the code tab", () => {

	//	in the order of the V: SWE.3, the code, then what tests it
	it("stands between requirements and tests", () => {
		const modes = navTabs.map((t) => t.mode);
		expect(modes.indexOf("code")).toBe(modes.indexOf("requirements") + 1);
		expect(modes.indexOf("testcases")).toBe(modes.indexOf("code") + 1);
	});

	// @implements TC_84@1.3.1, TC_85@1.2.1
	it("hands out a csv and a picture", () => {
		expect(downloadable("code", "table")).toBe(true);
		expect(downloadable("code", "chart")).toBe(true);
	});

	//	its rows run up to SYS.1 and the hazards above it
	it("offers the views with RISK", () => {
		expect(viewsOfTab("code")).toEqual(viewChoices);
	});

	//	what the switch greys out where the head has no column
	it("finds SC in a head that has sc1, and nothing in one without", () => {
		const head = [{ key: "r7", kind: "requirement" }, { key: "sc1", kind: "implementation" }];
		expect(codeKinds.map((k) => k.kind)).toEqual(["SC", "OC"]);
		expect(codeColumnOf(head, "SC")).toBe(head[1]);
		expect(codeColumnOf([head[0]], "SC")).toBeUndefined();
	});

	//	a release with object code: the chart of the code tab asks the states
	//	route at oc1, which answers a bar per release and library - so the
	//	url names neither, only the lproject they are of
	//
	// @implements TC_116@1.1.1
	it("asks for the counted states of the object code per release and library", () => {
		const head = [{ key: "r7", kind: "requirement" }, { key: "sc1", kind: "implementation" },
			{ key: "oc1", kind: "implementation" }];
		expect(codeColumnOf(head, "OC")).toBe(head[2]);
		expect(codeColumnOf(head.slice(0, 2), "OC")).toBeUndefined();

		const url = new URL(statesUrl("https://host", {
			organization: "o", rproject: "rp", release: "P0511", lproject: "lp", library: "P0511.0",
			level: codeColumnOf(head, "OC").key,
		}));
		expect(url.searchParams.get("level")).toBe("oc1");
		expect(url.searchParams.get("lproject")).toBe("lp");
		expect(url.searchParams.has("release")).toBe(false);
		expect(url.searchParams.has("library")).toBe(false);
	});

	//	in the order of the V, between the design and its tests - the source
	//	code alone, as the components route counts no OC
	it("is counted on the components chart after R", () => {
		expect(componentKinds.map((k) => k.kind)).toEqual(["R", "SC", "TC", "TP", "TR"]);
	});

	//	the unit select follows the component select
	// @implements TC_55@1.1.1
	it("offers the units of the chosen component, of every one for the star", () => {
		const list = [
			{ name: "component-1-1-1", units: ["unit-1-1-1-2.m", "unit-1-1-1-1.c"] },
			{ name: "component-1-1-2", units: ["unit-1-1-2-1.c"] },
		];
		expect(unitsOfComponent(list, "component-1-1-1")).toEqual(["unit-1-1-1-1.c", "unit-1-1-1-2.m"]);
		expect(unitsOfComponent(list, "*")).toEqual(["unit-1-1-1-1.c", "unit-1-1-1-2.m", "unit-1-1-2-1.c"]);
		expect(unitsOfComponent(list, "component-9")).toEqual([]);
		expect(unitsOfComponent(undefined, "*")).toEqual([]);
	});

	it("loads again when the component or the unit changes", () => {
		const state = { selectedComponent: "*", selectedUnit: "*" };
		expect(loadKeyOf(state)).not.toBe(loadKeyOf({ ...state, selectedComponent: "component-1-1-1" }));
		expect(loadKeyOf(state)).not.toBe(loadKeyOf({ ...state, selectedUnit: "unit-1-1-1-1.c" }));
	});

	it("loads again when the kind of code changes", () => {
		const state = { selectedCodeKind: "SC" };
		expect(loadKeyOf(state)).not.toBe(loadKeyOf({ ...state, selectedCodeKind: "OC" }));
	});
});

//	function and feature are set on each level of its own, so the three tabs
//	that show one level ask the lists for it, and the others for the roots
describe("the level of the function and feature lists", () => {
	const levels = { requirements: "r5", testcases: "r5tc", code: "sc1" };

	it("is the level each of the three tabs sends to its own route", () => {
		expect(entriesLevelOf("requirements", levels)).toBe("r5");
		expect(entriesLevelOf("testcases", levels)).toBe("r5tc");
		expect(entriesLevelOf("code", levels)).toBe("sc1");
	});
	it("is none on the feature tab and on every other", () => {
		for (const mode of ["features", "baselines", "artifacts", "compliance", "brand"]) {
			expect(entriesLevelOf(mode, levels)).toBe("");
		}
	});
});

//	the design is the last requirement column of the head, whatever its key
describe("the design column", () => {
	const generated = [
		{ key: "h1", kind: "hazard" }, { key: "r1", kind: "requirement" },
		{ key: "r7", kind: "requirement" }, { key: "sc1", kind: "implementation" },
		{ key: "r7tc", kind: "testcase", verifies: "r7" },
	];
	const tools = [
		{ key: "n1", kind: "normative" }, { key: "r1", kind: "requirement" },
		{ key: "r2", kind: "requirement" }, { key: "r5", kind: "requirement" },
		{ key: "sc1", kind: "implementation" }, { key: "r5tc", kind: "testcase", verifies: "r5" },
	];

	it("is SWE.3 in generated data and SR in the tools repo", () => {
		expect(designColumnOf(generated).key).toBe("r7");
		expect(designColumnOf(tools).key).toBe("r5");
		expect(componentColumnOf(tools, "R").key).toBe("r5");
		expect(componentColumnOf(tools, "TC").key).toBe("r5tc");
	});

	it("is r7 while there is no head", () => {
		expect(designLevelOf([])).toBe("r7");
		expect(designLevelOf(undefined)).toBe("r7");
	});
});

//	the name of a file a tab hands out
describe("fileName", () => {
	// @implements TC_156@2.1.1
	it("names a file of a tab trace and the label of the tab", () => {
		expect(fileName("requirements", "", "csv")).toBe("trace-requirements.csv");
		expect(fileName("projects", "", "png")).toBe("trace-projects.png");
		expect(fileName("features", "", "csv"), "the tab of the features is labelled maturity").toBe("trace-maturity.csv");
	});

	// @implements TC_156@2.1.1
	it("puts what the tab shows one of in the name", () => {
		expect(fileName("testcases", "SwVal", "csv")).toBe("trace-tests-SwVal.csv");
		expect(fileName("code", "SC", "csv")).toBe("trace-code-SC.csv");
		expect(fileName("features", "feature-1.1", "png")).toBe("trace-maturity-feature-1.1.png");
		expect(fileName("testcases", "SWE.4 TC", "png"), "no space in a file name").toBe("trace-tests-SWE.4-TC.png");
	});

	// @implements TC_156@2.1.1
	it("names every tab with a csv after its label", () => {
		for (const tab of navTabs.filter((t) => t.csv)) {
			expect(fileName(tab.mode, "", "csv")).toBe("trace-" + tab.label + ".csv");
		}
	});
});
