import {
	BsBuilding, BsCpu, BsTags, BsBoxes, BsDiagram3, BsListCheck,
	BsCheck2Square, BsShieldCheck, BsCodeSlash,
} from "react-icons/bs";

//	the one mark not out of the bootstrap set
//
//	BsGraphUp stood on the maturity tab and is also the chart view's icon in
//	the band, so the same picture meant "this tab" in one place and "this view"
//	in the other. It stays with the view, which is where it is one of a pair
//	with BsTable, and the tab took a mark of its own.
import { PiChartBarHorizontalThin } from "react-icons/pi";

import { filterChosen } from "./filters";
import {
	maturityUrl, requirementsUrl, statesUrl, featureTreeUrl,
	projectsUrl, systemsUrl, baselinesUrl, componentsUrl, artifactsUrl,
	complianceUrl, complianceStatesUrl,
} from "./urls";

//	the tabs of the band, in the order they are drawn
//
//	mode is the Nav.Link's eventKey and its selectedMode in one, so clicking
//	a tab needs no translation. It used to be a number, "1" to "7", mapped to
//	a name in a chain of seven branches - three places for one tab, and a new
//	one meant picking a free number.
//
//	The band is drawn from this list, so this is the one place: the order here
//	is the order on screen, a tab is one line, and nothing can disagree with
//	it. label is apart from mode only where the two differ, as the feature
//	tab does.
//
//	There was a "functions" tab beside the feature one until 2026-10-10. The
//	two asked the same route, which lists by feature either way, and differed
//	in which of the two filters the client sent - so the functions tab was the
//	feature table narrowed to one function. It is gone and the function select
//	moved onto this tab, in front of the feature select.
//
//	icon is the component and not an element, so the size is the rail's to
//	decide. It is here because a tab is one line in this list and the icon is
//	part of what a tab is - the rail draws the list, it does not keep a second
//	one beside it.
//
//	The order is projects, baselines, systems, artifacts and then the rest,
//	chosen on 2026-10-12: it reads from the thing that is split down to the
//	objects that carry a baseline. systems and baselines were the other way
//	round before.
//
//	projects draws its rows as rings since 2026-12-14, the user's call: the
//	rprojects inside, their lprojects around them, by their baselines or their
//	artifacts. It had chart: false before and drew its table in both views -
//	"a chart of six rows that name one another is a picture of a list" - but
//	the split and where the work lies are what the rows say, and no axis of
//	time fits them.
//
//	csv and chart say what the download button has to hand out, and they are
//	not the same question: the table asks the api for csv, the chart saves
//	itself as a png. baselines and artifacts had the button switched off
//	altogether, which was right while only the table could download - every
//	chart registers a saver now, so in the chart view there is always a picture
//	to hand out. functions has no chart at all; it draws its table in both
//	views.
//
//	baselines and artifacts answer csv since 2026-10-12. Both routes had been
//	documented as format = json|csv since they were written and took json
//	alone, so the button had nothing to ask for. Every tab hands out a csv in
//	the table view now, which is what Test_tabs holds.
//
// @implements SR_46@3.1.1
export const navTabs = [
	{ mode: "projects", label: "projects", icon: BsBuilding, csv: true, chart: true },
	{ mode: "baselines", label: "baselines", icon: BsTags, csv: true, chart: true },
	{ mode: "systems", label: "systems", icon: BsCpu, csv: true, chart: true },
	{ mode: "artifacts", label: "artifacts", icon: BsBoxes, csv: true, chart: true },
	{ mode: "components", label: "components", icon: BsDiagram3, csv: true, chart: true },
	//	"maturity" and not "feature", and the mode stays "features"
	//
	//	The same split as the tests tab: the mode is the key every loader,
	//	select and view condition is written against, the label is what the
	//	reader sees. This tab draws the maturity of a feature's requirements
	//	down the levels, and "feature" named the filter rather than the view.
	{ mode: "features", label: "maturity", icon: PiChartBarHorizontalThin, csv: true, chart: true },
	{ mode: "requirements", label: "requirements", icon: BsListCheck, csv: true, chart: true },
	//	the functions that implement SWE.3, since 2026-11-11: a row per
	//	function with the chain above it, and their changes over the
	//	libraries. Between requirements and tests, in the order of the V -
	//	SWE.3, the code, then what tests it.
	{ mode: "code", label: "code", icon: BsCodeSlash, csv: true, chart: true },
	//	"tests" and not "testcases", because the chart view answers both: the
	//	TC/TR switch beside it picks whether the states chart is filled with
	//	testcases or with their results. The mode stays "testcases" - it is the
	//	key every loader, select and view condition is written against, and the
	//	label is what the reader sees.
	{ mode: "testcases", label: "tests", icon: BsCheck2Square, csv: true, chart: true },
	//	the clauses of the norm, since 2026-10-18: a table of them and a chart
	//	of how far they are shown, release by release
	{ mode: "compliance", label: "compliance", icon: BsShieldCheck, csv: true, chart: true },
];

//	what a tab is called, which the band shows beside the view icons
//
//	The label and not the mode, so the band says what the Rail says - "maturity"
//	for the mode "features", "tests" for "testcases". Empty for a mode no tab
//	has, which is the brand screen before a tab is chosen.
export function tabLabel(mode) {
	const tab = navTabs.find((item) => item.mode === mode);
	return tab ? tab.label : "";
}

//	the name of a file a tab hands out: trace and the label of the tab, and
//	what of the tab it shows where it shows one of several - the level of
//	the tests, the code and a chart of the states, the feature of the tree
//
//	The name is the label on the tab, not its mode: the tab of the features
//	is labelled maturity, that of the test cases tests. Anything but a letter,
//	a digit, a dot or = in what is shown becomes -, as "SWE.4 TC" would put a
//	space in the name of the file.
//
// @implements SR_94@3.1.1
export function fileName(mode, shown, extension) {
	const parts = ["trace", tabLabel(mode) || mode];
	if (shown) {
		parts.push(String(shown).replace(/[^A-Za-z0-9.=]+/g, "-"));
	}
	return parts.join("-") + "." + extension;
}

//	is there anything to download on this tab in this view
//
//	The two views hand out different things: the table asks the api for csv,
//	the chart saves itself as a png. An unknown tab hands out nothing rather
//	than everything - the brand screen, before a tab is chosen, is one.
//
//	In the chart view it is chartable that answers, not tab.chart: the feature
//	tab draws its chart only for a chosen feature, and without one there is no
//	picture to hand out. The saver of the chart drawn before it would be, which
//	is the fault this question was written to avoid.
//
// @implements SR_46@3.1.1, SR_47@2.2.1
export function downloadable(mode, view, feature) {
	const tab = navTabs.find((item) => item.mode === mode);
	if (!tab) {
		return false;
	}
	return view === "chart" ? chartable(mode, feature) : tab.csv;
}

//	chartable says whether this tab can draw a chart for this selection.
//
//	The feature tab needs a chosen feature. Its chart is the feature tree, and
//	for "every feature" that is the whole tree of the release - a picture that
//	is drawn, large, and says nothing anyone asked. The table is what answers
//	"every feature", and it is what the tab shows until one is picked.
//
//	The other charts do not read a feature: a state chart over every feature is
//	the question somebody means by leaving the select alone.
export function chartable(mode, feature) {
	const tab = navTabs.find((item) => item.mode === mode);
	if (!tab || !tab.chart) {
		return false;
	}
	if (mode === "features") {
		return filterChosen(feature);
	}
	return true;
}

//	the filters the status band shows, under its names, with the key a url
//	carries each in
//
// @implements SR_23@1.2.1, SR_24@1.2.1
export const bandFilters = [
	{ name: "process", key: "process" },
	{ name: "Organization", key: "organization" },
	{ name: "RProject", key: "rproject" },
	{ name: "Release", key: "release" },
	{ name: "LProject", key: "lproject" },
	{ name: "Library", key: "library" },
	{ name: "platform", key: "platform" },
	{ name: "launch", key: "launch" },
	{ name: "stream", key: "stream" },
];

//	the url a tab asks in a view - the same choice loadForView makes
//
// @implements SR_24@1.2.1
function urlOfView(mode, view) {
	const chart = view === "chart";
	switch (mode) {
		case "features": return chart ? featureTreeUrl : maturityUrl;
		case "requirements":
		case "code":
		case "testcases": return chart ? statesUrl : requirementsUrl;
		case "baselines": return baselinesUrl;
		case "artifacts": return artifactsUrl;
		case "projects": return projectsUrl;
		case "systems": return systemsUrl;
		case "components": return componentsUrl;
		case "compliance": return chart ? complianceStatesUrl : complianceUrl;
		default: return null;
	}
}

//	which filters of the status band narrow what this tab shows in this view
//
//	Read off the url the tab asks, not written down beside it: each filter is
//	handed to the url with a value of its own, and a filter whose value comes
//	back in the query is one the request carries. So the band cannot come to
//	mark a filter the request does not send - the chart of the requirements
//	tab spans every release and library and sends neither.
//
//	view is the one that travels otherwise: SYS, SWE or both picks the columns
//	of the three maturity tables, in the viewer, and the charts do not read it.
//
// @implements SR_24@1.2.1, SR_100@2.1.1
export function appliedFilters(mode, view) {

	const applied = new Set();

	const build = urlOfView(mode, view);
	if (build) {
		const probe = {};
		for (const filter of bandFilters) {
			probe[filter.key] = "probe-" + filter.key;
		}
		const params = new URLSearchParams(build("https://probe", probe).split("?")[1]);
		for (const filter of bandFilters) {
			if (params.get(filter.key) === probe[filter.key]) {
				applied.add(filter.name);
			}
		}
	}

	if (view !== "chart" && ["features", "requirements", "code", "testcases"].includes(mode)) {
		applied.add("view");
	}
	//	the switch of the levels above, which only these two tables send
	if (view !== "chart" && ["requirements", "testcases"].includes(mode)) {
		applied.add("above");
	}
	//	the switch of the filter below the rows, which the four tables send
	if (view !== "chart" && ["features", "requirements", "code", "testcases"].includes(mode)) {
		applied.add("below");
	}
	//	the switch of the keys in the cells, which the code table sends too
	if (view !== "chart" && ["requirements", "code", "testcases"].includes(mode)) {
		applied.add("keys");
	}
	return applied;
}

//	the three kinds of test the tests tab can show, and the column of each
//
//	TC is the test case, TP the test procedure that carries it out, TR its
//	result - column kinds the server reads off the key (r5tc, r5tp, r5tr).
//	The table and the chart take all three since 2026-12-09, the user's call:
//	the switch says which kind both show, a row each in the table. The table
//	took TC and TP alone before, as the route refused a result column.
//
//	TC, TP, TR - the order of the switch, the user's of 2026-11-10: the case
//	first, then the procedure that carries it out, then its result.
//
// @implements SR_11@1.2.1
export const testKinds = [
	{ kind: "TC", label: "test cases", columnKind: "testcase", table: true },
	{ kind: "TP", label: "test procedures", columnKind: "testprocedure", table: true },
	{ kind: "TR", label: "test results", columnKind: "testresult", table: true },
];

//	the kinds of code the code tab can show, and the column of each
//
//	The columns that are built: SC, the source code, since 2026-11-11, OC,
//	the object code, since 2026-12-19 - one level per kind of code, the kinds
//	of coverage are no levels of their own (attributes.md 25.1.1); a kind the
//	head has no column of is greyed out, as on the tests tab.
//
// @implements SR_12@2.1.1, SR_76@1.1.1
export const codeKinds = [
	{ kind: "SC", label: "source code", key: "sc1" },
	{ kind: "OC", label: "object code", key: "oc1" },
];

//	the column of the head a kind of code is, undefined where it has none
//
// @implements SR_12@2.1.1
export function codeColumnOf(columns, kind) {
	const entry = codeKinds.find((k) => k.kind === kind);
	return entry ? columns.find((column) => column.key === entry.key) : undefined;
}

//	the units the unit select of the code tab offers: those of the chosen
//	component, or of every component where none is chosen - each once, sorted
//
// @implements SR_27@1.2.1
export function unitsOfComponent(list, component) {
	const of = (Array.isArray(list) ? list : [])
		.filter((c) => component === undefined || component === "*" || component === "" || c.name === component);
	return [...new Set(of.flatMap((c) => c.units || []))].sort();
}

//	the requirement column the components chart is drawn over
//
//	The detailed design: the last requirement column of the head, the one
//	level written per component and per unit - SWE.3, r7, in generated data,
//	SR, r5, in the tools repo. r7 was written here until 2026-11-14, and the
//	chart of tools stayed empty, as its head has no r7. A key and not a
//	name - a key says the place in the V, a name is what a project calls it,
//	see header.go.
export function designColumnOf(columns) {
	return (Array.isArray(columns) ? columns : []).filter((column) => column.kind === "requirement").at(-1);
}

//	the key of the design column, r7 while the head is not there yet
export function designLevelOf(columns) {
	const column = designColumnOf(columns);
	return column ? column.key : "r7";
}

//	what the components chart can count: R, the source code that implements
//	it, and the three kinds of test - in the order of the V, as the Rail has
//	them. SC since 2026-11-11; the object code is the code tab's alone, as
//	the components route counts SC and no OC.
export const componentKinds = [
	{ kind: "R", label: "requirements" },
	...codeKinds.filter((k) => k.kind === "SC"),
	...testKinds,
];

//	the column of the head a kind on the components chart counts
//
//	The design column itself for R, the test column verifying it for the
//	other three. undefined where the head has none - SWE.4 has no
//	procedures in the generated data - which greys the kind out.
export function componentColumnOf(columns, kind) {
	if (kind === "R") {
		return designColumnOf(columns);
	}
	if (codeKinds.some((k) => k.kind === kind)) {
		return codeColumnOf(columns, kind);
	}
	return testColumnOf(columns, designLevelOf(columns), kind);
}

//	the kind the tab asks for in a view - the one chosen, in both views since
//	2026-12-09; a kind that is no kind of test becomes TC
//
// @implements SR_11@1.2.1, SR_26@1.2.1
export function testKindIn(kind, view) {
	const entry = testKinds.find((k) => k.kind === kind);
	if (!entry || (view !== "chart" && !entry.table)) {
		return "TC";
	}
	return kind;
}

//	the column of the head a kind of test is, for one requirement column
//
//	The pairing is the server's: a test column says which requirement column
//	it verifies. undefined where the head has no such column - SWE.6 is the
//	one level with procedures in the generated data - which is what
//	greys a kind out in the switch.
//
// @implements SR_11@1.2.1
export function testColumnOf(columns, verifies, kind) {
	const entry = testKinds.find((k) => k.kind === kind);
	if (!entry || !verifies) {
		return undefined;
	}
	return columns.find((column) => column.verifies === verifies && column.kind === entry.columnKind);
}


//	the choices of the view select, and which of them a tab offers
//
//	RISK joins a side of the V, never stands alone: the hazards and their
//	measures are above SYS.1, and a row of them runs down the system side.
//	Offered on the requirements tab and the features tab, the user's calls of
//	2026-10-18: a table entered at a SYS.1 writes the measure and the hazard
//	above it into the two columns (FilterTrace.Above), so both tabs have
//	something to show there, and so does the code tab, whose rows run up to
//	SYS.1 and the hazards above it. On the testcases tab since 2026-12-09, the
//	user's call: the reporter names the measure and the hazard there too where
//	the levels above are switched on, which it did not before - and offered no
//	RISK until then, a choice that could only draw empty columns.
//
// @implements SR_28@2.1.1, SR_87@1.1.1
export const viewChoices = ["SYS", "SWE", "SYS+SWE", "RISK+SYS", "RISK+SYS+SWE"];

/** @implements SR_28@2.1.1 */
export function viewsOfTab(mode) {
	if (mode === "requirements" || mode === "features" || mode === "code" || mode === "testcases") {
		return viewChoices;
	}
	return viewChoices.filter((choice) => !choice.split("+").includes("RISK"));
}

//	the view a tab shows for the one chosen before
//
//	Kept where the tab offers it; otherwise RISK is taken out, so RISK+SYS
//	comes to SYS and RISK+SYS+SWE to SYS+SWE - the user's rule - and anything
//	else to SYS+SWE, the view every tab opens with.
export function viewOnTab(mode, choice) {
	const offered = viewsOfTab(mode);
	if (offered.includes(choice)) {
		return choice;
	}
	const without = String(choice || "").split("+").filter((part) => part !== "RISK").join("+");
	return offered.includes(without) ? without : "SYS+SWE";
}

//	what the data of a tab is fetched with: the fields of the state a loader
//	reads, the band's selects and the switches of the tabs
//
//	The view of the columns - SYS, SWE, RISK - is not among them: it picks
//	columns out of what came, in the viewer, and fetches nothing.
export const loadFields = [
	"selectedOrganization", "selectedRProject", "selectedRelease", "selectedLProject",
	"selectedLibrary", "selectedProcess", "selectedPlatform", "selectedLaunch",
	"selectedStream", "selectedPriority", "selectedSafety", "selectedFunction",
	"selectedFeature", "selectedLevel", "selectedTestedLevel", "selectedTestKind",
	"selectedComponentKind", "selectedCodeKind", "selectedComponent", "selectedUnit",
	"selectedKey",
];

//	the filters a load was made with, as one value two loads can be compared by
//
//	Without the level where a key is named: the answer then says the level,
//	and the tab takes it over - so the level it arrives at is no change of
//	the filters the load was made with.
//
// @implements SR_96@1.1.1
export function loadKeyOf(state) {
	return JSON.stringify(loadFields.map((field) =>
		field === "selectedLevel" && state.selectedKey ? "" : state[field] ?? ""));
}

//	where in the loaded map a tab's view is kept
export function loadedAt(mode, view) {
	return mode + "|" + (view === "chart" ? "chart" : "table");
}

//	whether a tab's view has to be fetched: never yet, or with other filters
//	than the ones it was fetched with
//
//	Since 2026-10-22, the feedback of the day: a tab chosen showed an empty
//	table until the magnifier was pressed, and nobody knew it had to be. The
//	brand screen fetches nothing.
// @implements SR_92@1.1.1
export function needsLoad(loaded, mode, view, state) {
	if (!navTabs.some((tab) => tab.mode === mode)) {
		return false;
	}
	return (loaded || {})[loadedAt(mode, view)] !== loadKeyOf(state);
}

//	what the hint under the band says, if anything
//
//	"start" on the brand screen - choose a tab, it loads with the filters;
//	"stale" where the tab's view was fetched and the filters changed since -
//	press the magnifier; nothing otherwise. A view never fetched says nothing:
//	choosing it fetches it.
// @implements SR_92@1.1.1
export function hintOf(loaded, mode, view, state) {
	if (!navTabs.some((tab) => tab.mode === mode)) {
		return "start";
	}
	const at = (loaded || {})[loadedAt(mode, view)];
	if (at !== undefined && at !== loadKeyOf(state)) {
		return "stale";
	}
	return null;
}

//	the level whose function and feature lists the band offers on a tab
//
//	The requirements, tests and code tabs show one level, and function and
//	feature are set on each level of its own - so a list of another level
//	offered entries the tab found nothing for. Every other tab gets "", which
//	the reporter answers with the entries of the roots: the feature tab
//	filters on the first level it lists. Decided 2026-11-12.
//
//	levels holds the key each of the three sends to its own route, so the
//	lists follow the same choice as the table.
export function entriesLevelOf(mode, levels) {
	if (mode === "requirements" || mode === "testcases" || mode === "code") {
		return levels[mode] || "";
	}
	return "";
}
