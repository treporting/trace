import { describe, it, expect, vi } from "vitest";
import { act, fireEvent, screen, within } from "@testing-library/react";
import { reporter, renderApp, requestsTo, byLevel, asksFor, chooseTab, chooseView,
	magnifier, pressMagnifier, bandSelect, chooseInBand, chooseInFilters, statusValue,
	status, answered, settle } from "./testdata/app";
import { ticksOf, legendOf } from "./components/testdata/recharts";
import configuration from "./testdata/configuration.json";
import configurationOfRelease from "./testdata/configuration-release-1.1.2.json";
import configurationOfRProject from "./testdata/configuration-rproject-1.2.json";
import requirementsR1 from "./testdata/requirements-r1.json";
import requirementsR2 from "./testdata/requirements-r2.json";
import maturityNewest from "./testdata/maturity-release-1.1.5.json";
import maturityOlder from "./testdata/maturity-release-1.1.2.json";
import statesR1 from "./testdata/states-r1.json";
import statesR1tc from "./testdata/states-r1tc.json";
import statesR5tp from "./testdata/states-r5tp.json";
import statesR5tr from "./testdata/states-r5tr.json";

//	recharts with a size, as jsdom gives its container none
vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./components/testdata/recharts");
	return sizedRecharts(await importOriginal());
});

//	the viewer as a whole, rendered against a reporter that answers from files
//
//	See testdata/app.js. Each test renders the app, does what a user does and
//	reads what is on screen and what the app asked the reporter.

//	the entries of the dropdown of the offcanvas that a name stands before
function entriesOf(name) {
	const label = within(screen.getByRole("dialog")).getByText(name, { selector: "span" });
	const toggle = label.nextElementSibling.querySelector("button");
	fireEvent.click(toggle);
	const menu = label.nextElementSibling.querySelector(".dropdown-menu");
	const entries = [...menu.querySelectorAll(".dropdown-item")].map((item) => item.textContent);
	fireEvent.click(toggle);
	return entries;
}

describe("the version at the foot", () => {

	//	the foot's label, once the version is answered: the one build button
	//	that carries text - the mark at the head of Rail is the glyph alone
	async function footLabel(expected) {
		let label;
		await vi.waitFor(() => {
			label = screen.getAllByRole("button", { name: "build" }).find((button) => button.textContent !== "");
			expect(label.textContent).toMatch(expected);
		});
		return label;
	}

	// a reporter that answers a tag: the foot shows the tag alone, the panel
	// under it the version of the viewer and the revision of the reporter
	// @implements TC_110@2.1.1
	it("shows the tag alone where the reporter answers one", async () => {
		reporter({ "/api/v1/version": { ...answered["/api/v1/version"], revision: "P053.0", tag: "P053.0" } });
		await renderApp();

		const label = await footLabel(/^P053\.0$/);

		fireEvent.focus(label);
		const panel = await screen.findByRole("tooltip");
		expect(panel.textContent).toMatch(/version.*\.P053\.0/);
	});

	// a reporter that answers an empty tag: the version of the viewer with the
	// revision of the reporter
	// @implements TC_168@1.1.1
	it("shows the version of the viewer with the revision where the tag is empty", async () => {
		reporter({ "/api/v1/version": { ...answered["/api/v1/version"], tag: "" } });
		await renderApp();

		await footLabel(/^vtest\.c0ffee1$/);
	});
});

describe("the scope", () => {

	// the lists of organization, project, subsystem, release and library: exactly the ones the reporter answers
	// @implements TC_31@1.1.1
	it("offers in each list exactly what the reporter answers", async () => {
		reporter();
		await renderApp();

		fireEvent.click(screen.getByTitle("filter"));

		expect(entriesOf("Organization")).toEqual(configuration.organizations);
		expect(entriesOf("RProject")).toEqual(configuration.rprojects);
		expect(entriesOf("LProject")).toEqual(configuration.lprojects);
		expect(entriesOf("Release")).toEqual(configuration.releases);
		expect(entriesOf("Library")).toEqual(configuration.libraries);
	});
});

describe("the process reference model", () => {

	// no process reference model chosen: the viewer shows the one in use
	// @implements TC_67@1.1.1
	it("shows the model the reporter reads with when none was chosen", async () => {
		const asked = reporter();
		const { container } = await renderApp();

		const first = requestsTo(asked, "/api/v1/configuration")[0];
		expect(first.body.process).toBe("");

		const shown = [...container.querySelectorAll("select")]
			.find((select) => [...select.options].some((option) => option.value === "airborne"));
		expect(shown).toBeDefined();
		expect(shown.value).toBe(configuration.process);
	});
});

//	the cells of the rows the grid draws, the summary rows left out
//
//	Under jsdom the grid draws the frozen columns and the one beside them.
function drawnRows(container) {
	return [...container.querySelectorAll(".rdg-row")]
		.filter((row) => !row.className.includes("rdg-summary-row"))
		.map((row) => [...row.querySelectorAll('[role="gridcell"]')].map((cell) => cell.textContent.trim()));
}

//	the names of those rows, out of their first cell
function drawnRowNames(container) {
	return drawnRows(container).map((cells) => cells[0]);
}

//	the requirements route, answering by level
const requirements = { "/api/v1/maturity/requirements": byLevel({ r1: requirementsR1, r2: requirementsR2 }) };

describe("the level of the requirements tab", () => {

	// a level chosen to start at: the rows are the objects of that level
	// @implements TC_5@1.1.1
	it("asks for the level chosen and draws the rows answered for it", async () => {
		const asked = reporter(requirements);
		const { container } = await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");

		await chooseInBand("level", "r2");
		await pressMagnifier();

		const request = await asksFor(asked, "/api/v1/maturity/requirements", 2);
		expect(request.query.get("level")).toBe("r2");
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(requirementsR2.rows.map((row) => row.object_key)));
	});
});

describe("the level a trace starts at", () => {

	// no level chosen: the trace starts at the first requirement level of the head, and the viewer shows which
	// @implements TC_6@1.1.1
	it("starts at the first requirement level of the head and shows it", async () => {
		const asked = reporter(requirements);
		const { container } = await renderApp();
		await chooseTab("requirements");

		//	the first requirement column of the head, which a hazard column stands before
		const first = configuration.headerColumns.find((column) => column.kind === "requirement");
		const request = await asksFor(asked, "/api/v1/maturity/requirements");
		expect(request.query.get("level")).toBe(first.key);

		//	the select of the tab's row names it
		expect(bandSelect("level").value).toBe(first.key);
		expect(bandSelect("level").selectedOptions[0].textContent).toBe(first.name);

		//	and the table frames its column
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(requirementsR1.rows.map((row) => row.object_key)));
		const framed = [...container.querySelectorAll('[role="columnheader"].level-chosen')];
		expect(framed.map((header) => header.textContent)).toEqual([expect.stringContaining(first.name)]);
	});

	// a level chosen by its name, such as SYS.1: the request carries the key of its column, such as r2
	// @implements TC_7@1.1.1
	it("sends the key of the column whose name was chosen", async () => {
		const asked = reporter(requirements);
		await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");

		//	the entry the select shows as SYS.2
		const named = [...bandSelect("level").options].find((option) => option.textContent === "SYS.2");
		await chooseInBand("level", named.value);
		await pressMagnifier();

		const request = await asksFor(asked, "/api/v1/maturity/requirements", 2);
		expect(request.query.get("level")).toBe("r2");
		expect(configuration.headerColumns.find((column) => column.key === "r2").name).toBe("SYS.2");
	});

	// the levels offered to start the trace at: each requirement level and each hazard level of the head, by its name, and a test level as the requirement level it verifies with the kind TC, TP or TR
	// @implements TC_4@2.1.1
	it("offers the requirement and hazard levels by name, and a test level as the level it verifies with a kind", async () => {
		const asked = reporter(requirements);
		await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");

		const names = (select) => [...select.options].map((option) => option.textContent);

		//	the hazard and requirement levels of the head, in its order - no
		//	test level among them
		expect(names(bandSelect("level"))).toEqual(
			["HARA", "Safety Goal", "SYS.1", "SYS.2", "SYS.3", "SYS.3=SWE.1", "SWE.1", "SWE.2", "SWE.3"]);

		//	the tests tab: the requirement levels something verifies, by name,
		//	and beside them the kinds the level has - SWE.1 the one with all three
		await chooseTab("tests");
		expect(names(bandSelect("testedLevel"))).toEqual(["SYS.1", "SYS.2", "SYS.3", "SWE.1", "SWE.2", "SWE.3"]);
		await chooseInBand("testedLevel", "r5");
		expect(["test cases", "test procedures", "test results"].map((kind) => screen.getByTitle(kind).title))
			.toEqual(["test cases", "test procedures", "test results"]);

		//	SYS.2 with its test results is the column of those results
		await chooseInBand("testedLevel", "r2");
		fireEvent.click(screen.getByTitle("test results"));
		await pressMagnifier();
		const last = requestsTo(asked, "/api/v1/maturity/requirements").at(-1);
		expect(last.query.get("level")).toBe("r2tr");
	});
});

describe("a key named", () => {

	//	what the reporter answers for a key it holds at r3: that row, and r3
	const keyAtR3 = { ...requirementsR1, level: "r3",
		rows: [{ ...requirementsR1.rows[0], object_key: "SYS_4" }] };

	//	the requirements route: the key where one is sent, else by level
	function byKey(keys) {
		const levels = byLevel({ r1: requirementsR1, r3: requirementsR2 });
		return (url) => url.searchParams.has("key")
			? keys[url.searchParams.get("key")]
			: levels(url);
	}

	//	a key typed into the band's field, and Enter
	async function enterKey(key) {
		const field = document.getElementById("bandKey");
		fireEvent.change(field, { target: { value: key } });
		fireEvent.submit(field.closest("form"));
		await settle();
	}

	// a key entered that the baseline holds at r3: the requirements tab shows r3 with only the row of that key
	// @implements TC_152@1.1.1
	it("shows the level that holds the key, with only its row", async () => {
		const asked = reporter({ "/api/v1/maturity/requirements": byKey({ SYS_4: keyAtR3 }) });
		const { container } = await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");

		await enterKey("SYS_4");

		//	the key and no level: the reporter names the level
		const request = await asksFor(asked, "/api/v1/maturity/requirements", 2);
		expect(request.query.get("key")).toBe("SYS_4");
		expect(request.query.has("level")).toBe(false);

		//	r3 chosen as if by hand, and the one row
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(["SYS_4"]));
		expect(bandSelect("level").value).toBe("r3");
		expect(screen.queryByText("The filters changed.")).toBeNull();

		//	cleared: the table of r3 again, without the key
		fireEvent.click(screen.getByTitle("clear the key"));
		await settle();
		const back = await asksFor(asked, "/api/v1/maturity/requirements", 3);
		expect(back.query.get("level")).toBe("r3");
		expect(back.query.has("key")).toBe(false);
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(requirementsR2.rows.map((row) => row.object_key)));
	});

	// negative case: a key entered that the baseline holds at no level: the viewer says that the baseline holds no requirement of that key
	// @implements TC_153@1.1.1
	it("says that the baseline holds no requirement of a key it does not hold", async () => {
		const asked = reporter({ "/api/v1/maturity/requirements": byKey({
			ARC_999: status(404, "Not Found", "the baseline holds no requirement ARC_999"),
		}) });
		await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");

		await enterKey("ARC_999");
		await asksFor(asked, "/api/v1/maturity/requirements", 2);

		const said = await screen.findByText("The reporter refused this view");
		expect(said.parentElement.textContent).toContain("the baseline holds no requirement ARC_999");
	});
});

describe("another release", () => {

	//	the configuration and the maturity table, each answered for the release asked
	const routes = {
		"/api/v1/configuration": (url, init) =>
			JSON.parse(init.body).release === configurationOfRelease.release ? configurationOfRelease : configuration,
		"/api/v1/maturity/features": (url) => ({
			[configuration.release]: maturityNewest,
			[configurationOfRelease.release]: maturityOlder,
		})[url.searchParams.get("release")] || status(404, "Not Found", "no such release in the test"),
	};

	// another release chosen: the rows count the states of that release
	// @implements TC_20@1.1.1
	it("counts the states of the release chosen", async () => {
		const asked = reporter(routes);
		const { container } = await renderApp();
		await chooseTab("maturity");
		await asksFor(asked, "/api/v1/maturity/features");

		//	the name of each row and its cell of the first level
		const drawn = (rows) => rows.map((row) => [row.feature, row.r1]);
		await vi.waitFor(() => expect(drawnRows(container)).toEqual(drawn(maturityNewest.rows)));

		await chooseInFilters("Release", configurationOfRelease.release);
		await asksFor(asked, "/api/v1/configuration", 2);
		await vi.waitFor(() => expect(statusValue("Release")).toBe(configurationOfRelease.release));

		//	the change alone loads nothing, the magnifier does
		await pressMagnifier();
		const request = await asksFor(asked, "/api/v1/maturity/features", 2);
		expect(request.query.get("release")).toBe(configurationOfRelease.release);
		expect(request.query.get("library")).toBe(configurationOfRelease.library);

		//	the same rows, counted as that release counts them
		await vi.waitFor(() => expect(drawnRows(container)).toEqual(drawn(maturityOlder.rows)));
	});
});

describe("the tests tab", () => {

	//	the states of a test column, answered by its key
	const states = { "/api/v1/maturity/states": byLevel({ r1tc: statesR1tc, r5tp: statesR5tp, r5tr: statesR5tr }) };

	//	the heading the chart draws over its states
	const chartTitle = (container) => [...container.querySelectorAll("div")]
		.find((div) => div.textContent.startsWith("status for ")).textContent;

	// test cases chosen: the states of the test cases are shown
	// @implements TC_24@1.1.1
	it("charts the states of the test cases", async () => {
		const asked = reporter(states);
		const { container } = await renderApp();
		await chooseView("chart");
		await chooseTab("tests");

		const request = await asksFor(asked, "/api/v1/maturity/states");
		expect(request.query.get("level")).toBe("r1tc");

		await vi.waitFor(() => expect(ticksOf(container, "xAxis").map((tick) => tick.text))
			.toEqual(statesR1tc.map((row) => row.name)));
		expect(chartTitle(container)).toContain("status for test cases level='VAL.1 TC'");
		expect(legendOf(container).sort()).toEqual(["approved", "draft", "review"]);
	});

	// test procedures chosen, then test results: the states of the one chosen each time
	// @implements TC_25@1.1.1
	it("charts the states of the kind chosen, each time it is loaded", async () => {
		const asked = reporter(states);
		const { container } = await renderApp();
		await chooseView("chart");
		await chooseTab("tests");
		await asksFor(asked, "/api/v1/maturity/states");

		//	SWE.1, the one level of the head with test procedures
		await chooseInBand("testedLevel", "r5");

		fireEvent.click(screen.getByTitle("test procedures"));
		await pressMagnifier();
		const procedures = await asksFor(asked, "/api/v1/maturity/states", 2);
		expect(procedures.query.get("level")).toBe("r5tp");
		await vi.waitFor(() => expect(chartTitle(container)).toContain("status for test procedures level='SWE.6 TP'"));
		expect(ticksOf(container, "xAxis").map((tick) => tick.text)).toEqual(statesR5tp.map((row) => row.name));
		expect(legendOf(container).sort()).toEqual(["changed", "new", "unchanged"]);

		fireEvent.click(screen.getByTitle("test results"));
		await pressMagnifier();
		const results = await asksFor(asked, "/api/v1/maturity/states", 3);
		expect(results.query.get("level")).toBe("r5tr");
		await vi.waitFor(() => expect(ticksOf(container, "xAxis").map((tick) => tick.text))
			.toEqual(statesR5tr.map((row) => row.name)));
		expect(chartTitle(container)).toContain("status for test results level='SWE.6 TR PiL'");
		expect(legendOf(container).sort()).toEqual(["failed", "passed"]);
	});
});

describe("another project", () => {

	// another project chosen: the lists of subsystem, release and library are the ones the reporter answers for it
	// @implements TC_32@1.1.1
	it("offers the subsystems, releases and libraries answered for the project", async () => {
		const asked = reporter({
			"/api/v1/configuration": (url, init) =>
				JSON.parse(init.body).rproject === configurationOfRProject.rproject ? configurationOfRProject : configuration,
		});
		await renderApp();

		await chooseInFilters("RProject", configurationOfRProject.rproject);
		const request = await asksFor(asked, "/api/v1/configuration", 2);
		expect(request.body).toMatchObject({ rproject: configurationOfRProject.rproject, release: "*", lproject: "", library: "" });
		await vi.waitFor(() => expect(statusValue("Release")).toBe(configurationOfRProject.release));

		expect(entriesOf("LProject")).toEqual(configurationOfRProject.lprojects);
		expect(entriesOf("Release")).toEqual(configurationOfRProject.releases);
		expect(entriesOf("Library")).toEqual(configurationOfRProject.libraries);
	});
});

describe("the filters on screen", () => {

	//	where each key of a request is shown: under its name in the status
	//	band, or in a select of the tab's row
	const inStatusBand = {
		organization: "Organization", rproject: "RProject", release: "Release", lproject: "LProject",
		library: "Library", platform: "platform", launch: "launch", stream: "stream", process: "process",
	};
	const inTabRow = ["level", "feature", "priority", "safety"];

	//	what the screen shows for a key of the request, as the request spells it
	function shownFor(key) {
		if (key in inStatusBand) {
			return statusValue(inStatusBand[key]);
		}
		if (inTabRow.includes(key)) {
			return bandSelect(key).value;
		}
		//	the switches, on in the status band where the request carries them
		if (key === "above" || key === "below" || key === "keys") {
			return statusValue(key) === "on" ? "true" : statusValue(key);
		}
		return undefined;
	}

	//	every key the request carries but its format, against the screen
	function expectEveryFilterShown(request) {
		for (const [key, value] of request.query) {
			if (key !== "format") {
				expect(shownFor(key), key).toBe(value);
			}
		}
	}

	// any view: every filter in effect is shown with its value, also those of the selects of the tab
	// @implements TC_48@1.1.1
	it("shows every filter the table and the chart of the requirements are loaded with", async () => {
		const asked = reporter({ ...requirements, "/api/v1/maturity/states": statesR1 });
		await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");

		//	some of each kind set away from what they start at
		await chooseInBand("level", "r2");
		await chooseInBand("priority", "high");
		await chooseInFilters("platform", "platform-2");
		fireEvent.click(screen.getByLabelText("keys"));
		await pressMagnifier();

		const table = await asksFor(asked, "/api/v1/maturity/requirements", 2);
		expect(table.query.get("keys")).toBe("true");
		expectEveryFilterShown(table);

		await chooseView("chart");
		expectEveryFilterShown(await asksFor(asked, "/api/v1/maturity/states"));
	});

	// the filter chosen for the rows only, then below as well: every request carries the choice made at the time
	// @implements TC_165@2.2.1
	it("sends the filter below the rows with every table, as chosen at the time", async () => {
		const asked = reporter(requirements);
		await renderApp();
		await chooseTab("requirements");

		//	the rows only, the choice the viewer starts with
		const rowsOnly = await asksFor(asked, "/api/v1/maturity/requirements");
		expect(rowsOnly.query.has("below")).toBe(false);
		expect(statusValue("below")).toBe("off");

		//	below as well
		if (!screen.queryByRole("dialog")) {
			fireEvent.click(screen.getByTitle("filter"));
		}
		fireEvent.click(screen.getByLabelText("filter below"));
		await pressMagnifier();
		const belowToo = await asksFor(asked, "/api/v1/maturity/requirements", 2);
		expect(belowToo.query.get("below")).toBe("true");
		expectEveryFilterShown(belowToo);

		//	and the table of the feature tab with it
		await chooseTab("maturity");
		expect((await asksFor(asked, "/api/v1/maturity/features")).query.get("below")).toBe("true");

		//	the rows only again
		await chooseTab("requirements");
		const before = requestsTo(asked, "/api/v1/maturity/requirements").length;
		if (!screen.queryByRole("dialog")) {
			fireEvent.click(screen.getByTitle("filter"));
		}
		fireEvent.click(screen.getByLabelText("filter below"));
		await pressMagnifier();
		const again = await asksFor(asked, "/api/v1/maturity/requirements", before + 1);
		expect(again.query.has("below")).toBe(false);
	});
});

describe("the chart and the table of a tab", () => {

	// a narrowing changed: the chart and the table change alike
	// @implements TC_53@1.1.1
	it("loads the table and the chart with the same narrowing after it changed", async () => {
		const asked = reporter({ ...requirements, "/api/v1/maturity/states": statesR1 });
		await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");
		await chooseView("chart");
		await asksFor(asked, "/api/v1/maturity/states");
		await chooseView("table");

		await chooseInBand("level", "r2");
		await chooseInBand("feature", "feature-1.1");
		await chooseInBand("priority", "high");
		await chooseInBand("safety", "QM");
		await chooseInFilters("platform", "platform-2");
		await chooseInFilters("stream", "stream-2");

		await pressMagnifier();
		const table = await asksFor(asked, "/api/v1/maturity/requirements", 2);
		await chooseView("chart");
		const chart = await asksFor(asked, "/api/v1/maturity/states", 2);

		expect(table.query.get("level")).toBe("r2");
		expect(table.query.get("feature")).toBe("feature-1.1");
		expect(table.query.get("platform")).toBe("platform-2");
		for (const key of ["level", "launch", "platform", "stream", "feature", "priority", "safety", "process"]) {
			expect(chart.query.get(key), key).toBe(table.query.get(key));
		}
	});
});

describe("loading", () => {

	// a view while it is loading: the viewer shows that it is
	// @implements TC_92@1.1.1
	it("spins the magnifier until the answer is there", async () => {
		let answer;
		const later = new Promise((resolve) => { answer = resolve; });
		const asked = reporter({ "/api/v1/maturity/requirements": () => later });
		const { container } = await renderApp();
		expect(magnifier().querySelector(".spinner-grow")).toBeNull();

		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");
		expect(magnifier().querySelector(".spinner-grow")).not.toBeNull();

		await act(async () => answer(requirementsR1));
		await vi.waitFor(() => expect(magnifier().querySelector(".spinner-grow")).toBeNull());
		expect(drawnRowNames(container)).toEqual(requirementsR1.rows.map((row) => row.object_key));
	});

	// negative case: a filter changed: nothing is loaded, and the view says that the filters changed and how to load it with them
	// @implements TC_147@1.1.1
	it("loads nothing on a change of a filter and says how to load", async () => {
		const asked = reporter(requirements);
		await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");
		await vi.waitFor(() => expect(magnifier().querySelector(".spinner-grow")).toBeNull());
		expect(screen.queryByText("The filters changed.")).toBeNull();
		const before = asked.length;

		//	one of the tab's row and one of the offcanvas
		await chooseInBand("priority", "high");
		await chooseInFilters("stream", "stream-2");

		expect(asked.slice(before).map((request) => request.path)).toEqual([]);
		const hint = screen.getByText("The filters changed.").parentElement;
		expect(hint.textContent).toContain("press");
		expect(hint.textContent).toContain("to load it with these");
		expect(hint.querySelector("svg")).not.toBeNull();
		expect(magnifier().className).toContain("btn-primary");
	});
});

describe("the feature tree", () => {

	// negative case: no feature chosen: no tree is asked for, and the chart says to choose a feature
	// @implements TC_133@1.4.1
	it("asks for no tree without a feature and says to choose one", async () => {
		const asked = reporter();
		await renderApp();
		await chooseView("chart");
		await chooseTab("maturity");
		await pressMagnifier();

		expect(bandSelect("feature").value).toBe("*");
		expect(requestsTo(asked, "/api/v1/requirements/features")).toEqual([]);
		expect(screen.getByText("to view tree choose a feature and press the magnifier")).toBeTruthy();
	});
});

describe("the kinds of the components tab", () => {

	// negative case: a kind the head has no level for: it cannot be chosen
	// @implements TC_135@1.1.1
	it("offers no kind the head has no column for", async () => {
		const asked = reporter({ "/api/v1/maturity/components": [] });
		await renderApp();
		await chooseTab("components");
		const first = await asksFor(asked, "/api/v1/maturity/components");
		expect(first.query.get("kind")).toBe("R");

		//	the design is SWE.3, and the head has no test procedure verifying it
		expect(configuration.headerColumns.some((column) => column.verifies === "r7" && column.kind === "testprocedure")).toBe(false);
		const procedures = screen.getByTitle("test procedures - none of the design");
		expect(procedures.getAttribute("aria-disabled")).toBe("true");

		fireEvent.click(procedures);
		await vi.waitFor(() => expect(magnifier().querySelector(".spinner-grow")).toBeNull());
		expect(screen.queryByText("The filters changed.")).toBeNull();
		await pressMagnifier();
		expect((await asksFor(asked, "/api/v1/maturity/components", 2)).query.get("kind")).toBe("R");

		//	where the head has the column, the kind is taken
		fireEvent.click(screen.getByTitle("test cases"));
		await pressMagnifier();
		expect((await asksFor(asked, "/api/v1/maturity/components", 3)).query.get("kind")).toBe("TC");
	});
});

describe("a reporter whose data are not there yet", () => {

	//	what the reporter answers while it builds its data
	const preparing = status(503, "Service Unavailable", "the data is still being prepared");

	//	the five seconds the viewer waits before it asks again
	async function waitForTheRetry() {
		await act(async () => {
			await vi.advanceTimersByTimeAsync(5000);
		});
	}

	// negative case: the reporter says its data are not there yet: the viewer asks again by itself, and fills the view on screen when they arrive, without a reload
	// @implements TC_93@2.1.1
	it("asks again by itself and fills the screen once the data are there", async () => {
		vi.useFakeTimers({ shouldAdvanceTime: true });
		let ready = false;
		const asked = reporter({
			"/api/v1/configuration": () => (ready ? configuration : preparing),
			"/api/v1/version": () => (ready ? answered["/api/v1/version"] : preparing),
		});
		const { container } = await renderApp({ configured: false });

		await screen.findByText("Waiting for the backend");
		expect(container.textContent).toContain("the data is still being prepared");
		expect(statusValue("RProject")).toBe("*");
		const page = container.firstChild;

		ready = true;
		await waitForTheRetry();

		//	asked again, and the same page filled - not a new one
		await vi.waitFor(() => expect(statusValue("RProject")).toBe(configuration.rproject));
		expect(requestsTo(asked, "/api/v1/configuration").length).toBe(2);
		expect(statusValue("Release")).toBe(configuration.release);
		expect(statusValue("Library")).toBe(configuration.library);
		expect(screen.queryByText("Waiting for the backend")).toBeNull();
		expect(container.firstChild).toBe(page);
	});
	// negative case: a view whose own request is answered that the data are not there yet: the viewer asks again for that one too
	// @implements TC_94@2.1.1
	it("asks again for the view whose answer was not there yet", async () => {
		vi.useFakeTimers({ shouldAdvanceTime: true });
		let ready = false;
		const rows = byLevel({ r1: requirementsR1 });
		const asked = reporter({ "/api/v1/maturity/requirements": (url) => (ready ? rows(url) : preparing) });
		const { container } = await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");
		await screen.findByText("Waiting for the backend");

		ready = true;
		await waitForTheRetry();

		await asksFor(asked, "/api/v1/maturity/requirements", 2);
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(requirementsR1.rows.map((row) => row.object_key)));
		expect(screen.queryByText("Waiting for the backend")).toBeNull();
	});
});

describe("the code tab", () => {

	// negative case: a head with no level of source code: no trace from the code is shown, and the code tab shows the reporter's reason in its place
	// @implements TC_141@2.1.1
	it("shows the reporter's reason in place of the table where the head has no source code", async () => {
		const withoutCode = { ...configuration,
			headerColumns: configuration.headerColumns.filter((column) => column.kind !== "implementation") };
		const asked = reporter({
			"/api/v1/configuration": withoutCode,
			"/api/v1/maturity/requirements": status(422, "Unprocessable Entity", "unknown on parameter=level"),
		});
		const { container } = await renderApp();
		await chooseTab("code");
		await asksFor(asked, "/api/v1/maturity/requirements");

		const refusal = await screen.findByText("The reporter refused this view");
		expect(refusal.parentElement.textContent).toContain("unknown on parameter=level");
		expect(drawnRows(container)).toEqual([]);
	});
});

describe("the address of the reporter", () => {

	// a web server in front of the viewer configured with the reporter's address: the viewer asks the reporter through it, at the host its page came from
	// @implements TC_102@3.1.1
	it("asks every question at the host its page came from", async () => {
		reporter(requirements);
		await renderApp();
		await chooseTab("requirements");

		const urls = globalThis.fetch.mock.calls.map(([url]) => new URL(url));
		expect(urls.length).toBeGreaterThan(1);
		for (const url of urls) {
			expect(url.origin, url.href).toBe(window.location.origin);
			expect(url.pathname, url.href).toMatch(/^\/api\//);
		}
	});
});

describe("a file handed out", () => {

	// a table handed out: the file is named after the view it shows
	// @implements TC_149@2.2.1, TC_156@2.1.1
	it("names the csv of the tests tab after the tests", async () => {
		const named = [];
		URL.createObjectURL = () => "blob:test";
		const click = vi.spyOn(HTMLAnchorElement.prototype, "click")
			.mockImplementation(function () { named.push(this.download); });
		try {
			const asked = reporter();
			await renderApp();
			await chooseTab("tests");
			await asksFor(asked, "/api/v1/maturity/requirements");

			fireEvent.click(screen.getByTitle("download"));
			await vi.waitFor(() => expect(named).toHaveLength(1));
			expect(named[0], "the label of the tab and the name of the level, VAL.1 TC").toBe("trace-tests-VAL.1-TC.csv");
		} finally {
			click.mockRestore();
			delete URL.createObjectURL;
		}
	});
});

describe("the csv of a table", () => {

	//	the download pressed once, its file as lines
	async function download() {
		const blobs = [];
		URL.createObjectURL = (blob) => { blobs.push(blob); return "blob:test"; };
		const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
		try {
			fireEvent.click(screen.getByTitle("download"));
			await vi.waitFor(() => expect(blobs).toHaveLength(1));
			//	jsdom's Blob has no text()
			const text = await new Promise((resolve) => {
				const reader = new FileReader();
				reader.onload = () => resolve(reader.result);
				reader.readAsText(blobs[0]);
			});
			return text.trimEnd().split("\n");
		} finally {
			click.mockRestore();
			delete URL.createObjectURL;
		}
	}

	// the table of each view handed out as CSV: the file holds the rows and columns of the table
	// @implements TC_84@1.3.1
	it("holds the columns of the view and the rows the requirements tab draws", async () => {
		const asked = reporter(requirements);
		const { container } = await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(requirementsR1.rows.map((row) => row.object_key)));

		//	the view SYS+SWE: no column of the risk or the norm view
		const shown = configuration.headerColumns.filter((column) => /sys|swe/.test(column.views));
		const lines = await download();
		expect(lines[0]).toBe(["key", "title", "verification_method", ...shown.map((column) => column.name)].join(";"));
		expect(lines.slice(1)).toEqual(requirementsR1.rows.map((row) =>
			[row.object_key, row.object_title || "", row.method, ...shown.map((column) => row[column.key] || "")].join(";")));
	});

	// @implements TC_84@1.3.1
	it("holds only the rows the filter boxes leave", async () => {
		const asked = reporter(requirements);
		const { container } = await renderApp();
		await chooseTab("requirements");
		await asksFor(asked, "/api/v1/maturity/requirements");
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual(requirementsR1.rows.map((row) => row.object_key)));

		const wanted = requirementsR1.rows[0].object_key;
		fireEvent.change(container.querySelector(".rdg-header-row input"), { target: { value: wanted } });
		await vi.waitFor(() => expect(drawnRowNames(container)).toEqual([wanted]));

		const lines = await download();
		expect(lines.slice(1).map((line) => line.split(";")[0])).toEqual([wanted]);
	});

	// @implements TC_84@1.3.1
	it("names the columns of the baselines tab as the table does", async () => {
		const baselines = [
			{ name: "release-1.1.5", project: "rproject-1.1", category: "release", assignedTo: "rproject-1.1",
				childOf: "", start_at: "2026-11-18", end_at: "2026-11-19", artifacts: 14,
				platforms: "platform-1=launch-1", safeties: "EMPTY", streams: "" },
		];
		const asked = reporter({ "/api/v1/configuration/baselines": baselines });
		const { container } = await renderApp();
		await chooseTab("baselines");
		await asksFor(asked, "/api/v1/configuration/baselines");
		await vi.waitFor(() => expect(drawnRows(container)).toHaveLength(1));

		const lines = await download();
		expect(lines).toEqual([
			"project;name;category;childOf;assignedTo;start;end;platforms;safeties;streams",
			"rproject-1.1;release-1.1.5;release;;rproject-1.1;2026-11-18;2026-11-19;platform-1=launch-1;EMPTY;",
		]);
	});
});

describe("the projects tab", () => {

	//	the rows of the table, as the reporter answers them
	const projects = [
		{ name: "rproject-1.1", category: "rproject", childOf: "", storedAt: "s-1", baselines: 5, artifacts: 80 },
		{ name: "lproject-1.1.1", category: "lproject", childOf: "rproject-1.1", storedAt: "s-1", baselines: 35, artifacts: 640 },
	];

	// a chart and the table beside it in the same narrowing: the chart counts exactly the objects the table shows
	// @implements TC_54@1.1.1
	it("draws the rows of its table as rings, by baselines or by artifacts", async () => {
		const asked = reporter({ "/api/v1/configuration/projects": projects });
		const { container } = await renderApp();
		await chooseTab("projects");
		await chooseView("chart");
		await asksFor(asked, "/api/v1/configuration/projects");

		const title = () => [...container.querySelectorAll("div")]
			.find((div) => div.textContent.startsWith("the projects: ")).textContent;
		await vi.waitFor(() => expect(title()).toContain("baselines"));
		expect([...container.querySelectorAll(".recharts-sunburst g[aria-label]")]
			.map((g) => g.getAttribute("aria-label")).sort()).toEqual(["lproject-1.1.1", "rproject-1.1"]);

		//	the switch draws at once, from the rows on screen
		const before = requestsTo(asked, "/api/v1/configuration/projects").length;
		fireEvent.click(screen.getByTitle("count the artifacts"));
		await settle();
		expect(title()).toContain("artifacts");
		expect(requestsTo(asked, "/api/v1/configuration/projects")).toHaveLength(before);
	});
});
