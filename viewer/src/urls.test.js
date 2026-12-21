import { describe, it, expect } from "vitest";
import { FilterAll } from "./filters";
import { apiBase, maturityUrl, requirementsUrl, statesUrl, featureTreeUrl, versionUrl, artifactsUrl, componentsUrl, componentListUrl, entriesListUrl,
	projectsUrl, systemsUrl, baselinesUrl, complianceUrl, complianceStatesUrl } from "./urls";

//	the keys each route reads, as the reporter reads them
//
//	Taken from reporter/routers/maturity.go GetMaturity and
//	requirements.go GetRequirements - every c.Query there is one entry here.
//	A key the reporter reads and the viewer does not send comes out as an empty
//	column: no error, no log, just a table that is missing something. That is
//	the whole reason this file exists.
//	priority and safety with the feature tab's two since 2026-12-09 (SR_77):
//	they were left out while that tab had no select for them, because a value
//	it could not show narrowed its table without saying so - a "high" left
//	over from the requirements tab turned 159 rows into none on 2026-10-10.
const maturityReads = [
	"format", "organization", "rproject", "release", "lproject",
	"library", "level", "launch", "platform", "stream",
	"function", "feature", "priority", "safety",
];

const requirementsReads = [
	"format", "organization", "rproject", "release", "lproject",
	"library", "level", "launch", "feature", "platform", "stream",
	"priority",
];

//	GetRequirementsForFeature in features.go. It reads no level: the line is
//	commented out there.
const featureTreeReads = [
	"format", "organization", "rproject", "release", "lproject",
	"library", "function", "feature", "launch", "platform",
	"stream", "priority", "safety",
];

//	GetStates in maturity.go, which reads six and no more
//
//	Not release and not library: a chart over the libraries cannot be narrowed
//	to one of them and still be a chart over them. Sending them would be
//	harmless and misleading, which is why they are named here as absent.
const statesReads = [
	"format", "organization", "rproject", "lproject", "level",
	"launch", "platform", "stream",
	"feature", "priority",
];

const complete = {
	format: "json",
	organization: "organization-1",
	rproject: "rproject-1.1",
	release: "release-1.1.1",
	lproject: "lproject-1.1.1",
	library: "library-1.1.1.1",
	level: "r1",
	launch: "1_branch-1",
	platform: "platform-1",
	stream: "stream-1",
	function: "function-1",
	feature: "EA 1.1",
	priority: "high",
	//	chosen too, since a key not chosen is not sent at all (SR_20)
	safety: "B",
	process: "automotive",
};

function keysOf(url) {
	return [...new URL(url).searchParams.keys()];
}

function paramsOf(url) {
	return new URL(url).searchParams;
}

describe("the maturity url", () => {

	// @implements TC_33@2.1.1
	it("carries every key the route reads", () => {
		const url = maturityUrl("https://host", { ...complete, mode: "features" });
		for (const key of maturityReads) {
			expect(keysOf(url), key + " is missing").toContain(key);
		}
	});

	//	both of them, since the two tabs became one
	//
	//	A mode said which one to send, because there were two tabs for it: one
	//	sent the function and the other the feature. The route lists by feature
	//	either way and reads both filters, so the functions tab was this table
	//	narrowed to one function.
	// @implements TC_41@1.1.1
	it("sends function and feature", () => {
		const p = paramsOf(maturityUrl("https://host", complete));
		expect(p.get("function")).toBe("function-1");
		expect(p.get("feature")).toBe("EA 1.1");
	});

	//	and no mode: nothing reads it any more
	it("sends no mode", () => {
		expect(keysOf(maturityUrl("https://host", { ...complete, mode: "features" })))
			.not.toContain("mode");
	});

	it("hands the values through unchanged", () => {
		const p = paramsOf(maturityUrl("https://host", complete));
		expect(p.get("platform")).toBe("platform-1");
		expect(p.get("stream")).toBe("stream-1");
		expect(p.get("launch")).toBe("1_branch-1");
		expect(p.get("level")).toBe("r1");
	});

	//	the feature names in this project carry spaces - "EA 1.1" - and an
	//	unencoded one ends the value at the space
	it("encodes a value with a space", () => {
		const p = paramsOf(maturityUrl("https://host", { ...complete, mode: "features", feature: "EA 1.1 & more" }));
		expect(p.get("feature")).toBe("EA 1.1 & more");
	});

	//	a filter not chosen is not sent at all: never as an empty value, and
	//	never as the word "undefined"
	// @implements TC_42@1.1.1
	it("sends no key for a value not chosen", () => {
		for (const unset of [undefined, null, ""]) {
			const url = maturityUrl("https://host", { ...complete, mode: "features", launch: unset });
			expect(paramsOf(url).has("launch"), String(unset)).toBe(false);
			expect(url).not.toMatch(/=(&|$)/);
		}
	});

	it("asks for the format it was given", () => {
		const p = paramsOf(maturityUrl("https://host", { ...complete, format: "csv", mode: "features" }));
		expect(p.get("format")).toBe("csv");
	});
});

describe("the requirements url", () => {

	// @implements TC_33@2.1.1
	it("carries every key the route reads", () => {
		const url = requirementsUrl("https://host", complete);
		for (const key of requirementsReads) {
			expect(keysOf(url), key + " is missing").toContain(key);
		}
	});

	//	this is the one that was broken: the url ended with a semicolon after
	//	platformSys, so the keys after it were never sent at all. bsmzz was one
	//	of the two then and is gone now, so this asks about what stands there
	//	today - the point is the keys after the truncation, not their names.
	it("carries the keys after stream, which the csv download once dropped", () => {
		const p = paramsOf(requirementsUrl("https://host", { ...complete, format: "csv" }));
		expect(p.get("stream")).toBe("stream-1");
		expect(p.get("priority")).toBe("high");
	});
});

describe("the key of the requirements tab", () => {

	//	the reporter answers the level that holds it where none is sent
	// @implements TC_152@1.1.1
	it("is sent where one is named, and only then", () => {
		const p = paramsOf(requirementsUrl("https://host", { ...complete, level: undefined, key: "SYS_4" }));
		expect(p.get("key")).toBe("SYS_4");
		expect(p.has("level")).toBe(false);
		expect(paramsOf(requirementsUrl("https://host", complete)).has("key")).toBe(false);
	});
});

describe("the levels above", () => {

	//	the reporter walks the chain only where above=true asks for it
	// @implements TC_9@1.1.1, TC_10@1.1.1
	it("are sent only when switched on", () => {
		expect(paramsOf(requirementsUrl("https://host", { ...complete, above: "true" })).get("above")).toBe("true");
		expect(paramsOf(requirementsUrl("https://host", complete)).has("above")).toBe(false);
	});
});

describe("the keys in the cells", () => {

	//	the reporter writes them instead of the counts where keys=true asks
	// @implements TC_12@1.1.1, TC_13@1.1.1
	it("are sent only when switched on", () => {
		expect(paramsOf(requirementsUrl("https://host", { ...complete, keys: "true" })).get("keys")).toBe("true");
		expect(paramsOf(requirementsUrl("https://host", complete)).has("keys")).toBe(false);
	});
});

describe("the api base", () => {

	it("leaves the port off when there is none", () => {
		expect(apiBase({ protocol: "https:", hostname: "host", port: "" }))
			.toBe("https://host");
	});

	it("keeps the port when there is one", () => {
		expect(apiBase({ protocol: "http:", hostname: "host", port: "8000" }))
			.toBe("http://host:8000");
	});
});

describe("the priority filter", () => {

	//	a star is every priority, the way it is every library - the reporter
	//	reads it, the viewer does not strip it
	// @implements TC_42@1.1.1
	it("sends the star through untouched", () => {
		const p = paramsOf(requirementsUrl("https://host", { ...complete, priority: "*" }));
		expect(p.get("priority")).toBe("*");
	});

	// @implements TC_41@1.1.1
	it("sends the chosen priority where the band offers one", () => {
		expect(paramsOf(requirementsUrl("https://host", complete)).get("priority")).toBe("high");
		expect(paramsOf(statesUrl("https://host", complete)).get("priority")).toBe("high");
	});

	//	and nothing at all where it does not
	//
	//	The feature tab carries function and feature and no priority. Sending
	//	one it cannot show is a filter nobody can see - 159 rows became none.
	//	the other way round for the function, since 2026-11-29: the
	//	requirements, tests and code tabs have no function select, so their
	//	two urls send none - a function left over from the feature tab would
	//	narrow them without the band saying so
	//	every function and every feature as a star, never as an empty value -
	//	the band's all entry, since 2026-12-09
	// @implements TC_42@1.1.1
	it("sends every function and every feature as a star", () => {
		const none = { ...complete, function: FilterAll, feature: FilterAll };
		const p = paramsOf(maturityUrl("https://host", none));
		expect(p.get("function")).toBe("*");
		expect(p.get("feature")).toBe("*");
		expect(paramsOf(requirementsUrl("https://host", none)).get("feature")).toBe("*");
		expect(paramsOf(statesUrl("https://host", none)).get("feature")).toBe("*");
		expect(paramsOf(featureTreeUrl("https://host", none)).get("function")).toBe("*");
	});

	it("sends no function from the two urls of the requirements, tests and code tabs", () => {
		expect(keysOf(requirementsUrl("https://host", complete))).not.toContain("function");
		expect(keysOf(statesUrl("https://host", complete))).not.toContain("function");
		expect(paramsOf(maturityUrl("https://host", complete)).get("function")).toBe("function-1");
	});

	//	the feature tab narrows by all four it offers, its table and its tree
	//	alike - it sent neither priority nor safety until 2026-12-09
	// @implements TC_117@1.1.1
	it("sends function, feature, priority and safety from the two urls of the feature tab", () => {
		const p = { ...complete, safety: "B" };
		for (const url of [maturityUrl, featureTreeUrl]) {
			const params = paramsOf(url("https://host", p));
			expect(params.get("function"), url.name).toBe("function-1");
			expect(params.get("feature"), url.name).toBe("EA 1.1");
			expect(params.get("priority"), url.name).toBe("high");
			expect(params.get("safety"), url.name).toBe("B");
		}
	});

	//	a priority not chosen is not sent, never as an empty value
	// @implements TC_42@1.1.1
	it("sends no priority where none is chosen", () => {
		const url = requirementsUrl("https://host", { format: "json" });
		expect(paramsOf(url).has("priority")).toBe(false);
		expect(url).not.toMatch(/=(&|$)/);
	});
});

//	two keys the viewer sent that no handler ever read
//
//	maturity was a flag that once told the maturity of the functions from the
//	single requirements, and bsmzz a switch on a state at SYS.1. Both switches
//	were commented out of the sidebar long ago, so the values were constant,
//	and no reporter read either key: tools/swaggerkeys found them being sent
//	and dropped. priority does what bsmzz was for.
describe("the keys that were taken out", () => {

	it("sends neither maturity nor bsmzz", () => {
		for (const url of [
			maturityUrl("https://host", complete),
			requirementsUrl("https://host", complete),
		]) {
			const keys = keysOf(url);
			expect(keys, "maturity is sent again").not.toContain("maturity");
			expect(keys, "bsmzz is sent again").not.toContain("bsmzz");
		}
	});
});

describe("the states url", () => {

	//	The chart of the requirements tab and of the testcases tab. Both built
	//	this url by hand and both sent four keys where the route reads six, so
	//	the picture stood for the whole level while the table beside it showed
	//	one feature of one priority.
	it("carries every key the route reads", () => {
		const url = statesUrl("https://host", complete);
		for (const key of statesReads) {
			expect(keysOf(url)).toContain(key);
		}
	});

	// @implements TC_33@2.1.1
	it("sends neither release nor library", () => {
		const keys = keysOf(statesUrl("https://host", complete));
		expect(keys).not.toContain("release");
		expect(keys).not.toContain("library");
	});

	//	a bar is the table of its release, so it narrows by the same three:
	//	without them the SYS.1 tests counted both platforms
	// @implements TC_52@1.1.1
	it("carries the launch, the platform and the stream of the band", () => {
		const params = paramsOf(statesUrl("https://host", complete));
		expect(params.get("launch")).toBe(complete.launch);
		expect(params.get("platform")).toBe(complete.platform);
		expect(params.get("stream")).toBe(complete.stream);
	});

	// @implements TC_41@1.1.1, TC_52@1.1.1, TC_40@2.1.1
	it("carries the feature and the priority of the band", () => {
		const params = paramsOf(statesUrl("https://host", complete));
		expect(params.get("feature")).toBe("EA 1.1");
		expect(params.get("priority")).toBe("high");
	});

	// @implements TC_42@1.1.1
	it("sends the star through untouched", () => {
		const params = paramsOf(statesUrl("https://host", { ...complete, priority: "*" }));
		expect(params.get("priority")).toBe("*");
	});

	//	json and not whatever the caller holds: this route answers no csv, and
	//	the two callers used to pass format: "json" by hand at both ends
	it("always asks for json", () => {
		const params = paramsOf(statesUrl("https://host", { ...complete, format: "csv" }));
		expect(params.get("format")).toBe("json");
	});
});

describe("the feature on the requirements url", () => {

	//	The route has read the key all along and the viewer never sent it, so
	//	the filter was there and did nothing. Both tabs that make this call now
	//	carry the select.
	// @implements TC_41@1.1.1
	it("is sent", () => {
		const params = paramsOf(requirementsUrl("https://host", complete));
		expect(params.get("feature")).toBe("EA 1.1");
	});

	// @implements TC_42@1.1.1
	it("is not sent when nothing is chosen", () => {
		const params = paramsOf(requirementsUrl("https://host", { ...complete, feature: undefined }));
		expect(params.has("feature")).toBe(false);
	});
});

describe("the feature tree url", () => {

	//	It sent neither launch nor platform nor stream, which the route reads,
	//	so the tree ignored three of the sidebar's selections while the tables
	//	beside it honoured them - and since those three may not be empty, the
	//	route would answer 422 now.
	// @implements TC_33@2.1.1
	it("carries every key the route reads", () => {
		const url = featureTreeUrl("https://host", complete);
		for (const key of featureTreeReads) {
			expect(keysOf(url), key + " is missing").toContain(key);
		}
	});

	//	the route does not read it, so sending it would be a key nobody reads
	it("sends no level", () => {
		expect(keysOf(featureTreeUrl("https://host", complete))).not.toContain("level");
	});

	it("carries the three that may not be empty", () => {
		const params = paramsOf(featureTreeUrl("https://host", complete));
		expect(params.get("launch")).toBe("1_branch-1");
		expect(params.get("platform")).toBe("platform-1");
		expect(params.get("stream")).toBe("stream-1");
	});
});

describe("versionUrl", () => {

	//	the path the reporter registers, as server.go registers it
	it("is the route the reporter registers", () => {
		expect(versionUrl("https://host")).toBe("https://host/api/v1/version");
	});

	//	it takes no parameters, so there is nothing to forget to send
	it("carries no query", () => {
		expect(versionUrl("https://host")).not.toContain("?");
	});
});

//	the artifacts of the two projects, and no delivery
//
//	The tab lists every artifact of the rproject and the lproject,
//	the ones no baseline labelled among them, and its table narrows to a
//	delivery. A release or a library sent here would narrow nothing on the
//	server and say it did.
describe("the artifacts url", () => {

	// @implements TC_33@2.1.1
	it("sends the organization and the two projects, and no release or library", () => {
		const keys = keysOf(artifactsUrl("https://host", complete));
		expect(keys).toEqual(["format", "organization", "rproject", "lproject", "process"]);
	});

	it("asks for json, and for csv when the download does", () => {
		expect(paramsOf(artifactsUrl("https://host", complete)).get("format")).toBe("json");
		expect(paramsOf(artifactsUrl("https://host", { ...complete, format: "csv" })).get("format")).toBe("csv");
	});
});


//	the releases of the rproject, and the libraries of the lproject chosen
describe("the baselines url", () => {

	// @implements TC_33@2.1.1
	it("sends the organization and the two projects, and no release or library", () => {
		const keys = keysOf(baselinesUrl("https://host", complete));
		expect(keys).toEqual(["format", "organization", "rproject", "lproject"]);
	});
});

//	the components of the rproject, counted the way the chart asks
//
//	The lproject and the library chosen - the star among the lprojects
//	where the reporter offers it, since 2026-11-25 - and the kind that says what is
//	counted. Never the column: the reporter chooses it off the head since
//	2026-11-25, and the viewer sent it as level until then.
describe("the components url", () => {

	// @implements TC_33@2.1.1
	it("sends the release, the subsystem, the library, and the kind", () => {
		const params = paramsOf(componentsUrl("https://host", { ...complete, kind: "TC" }));
		expect(keysOf(componentsUrl("https://host", { ...complete, kind: "TC" }))).toEqual(
			["format", "organization", "rproject", "release", "lproject", "library", "kind", "process"]);
		expect(params.get("lproject")).toBe(complete.lproject);
		expect(params.get("library")).toBe(complete.library);
		expect(params.get("kind")).toBe("TC");
	});

	//	the delivery the code tab shows, so both count the same code: the tab
	//	sent a star for the library until 2026-11-16, and T046.0 showed the
	//	numbers of T046.1
	// @implements TC_54@1.1.1
	it("counts the delivery the code tab shows", () => {
		const p = { ...complete, level: "sc1", kind: "SC" };
		const components = paramsOf(componentsUrl("https://host", p));
		const code = paramsOf(requirementsUrl("https://host", p));
		for (const key of ["release", "lproject", "library"]) {
			expect(components.get(key), key).toBe(code.get(key));
		}
	});

	it("asks for json, and for csv when the download does", () => {
		expect(paramsOf(componentsUrl("https://host", complete)).get("format")).toBe("json");
		expect(paramsOf(componentsUrl("https://host", { ...complete, format: "csv" })).get("format")).toBe("csv");
	});
});

//	the safety class, sent where the priority is sent
//
//	Every url of the tabs that carry the safety select - the feature tab's
//	two as well since 2026-12-09.
describe("the safety filter", () => {

	// @implements TC_41@1.1.1, TC_52@1.1.1, TC_40@2.1.1
	it("goes with the requirements table and the chart of states", () => {
		expect(paramsOf(requirementsUrl("https://host", { ...complete, safety: "B" })).get("safety")).toBe("B");
		expect(paramsOf(statesUrl("https://host", { ...complete, safety: "B" })).get("safety")).toBe("B");
	});

	it("goes with the feature tab's table and tree", () => {
		expect(paramsOf(maturityUrl("https://host", { ...complete, safety: "B" })).get("safety")).toBe("B");
		expect(paramsOf(featureTreeUrl("https://host", { ...complete, safety: "B" })).get("safety")).toBe("B");
	});
});

//	the process generated data is read as, sent where the route reads a head
describe("the process", () => {

	// @implements TC_66@1.1.1
	it("goes with every url whose route reads a head", () => {
		const p = { ...complete, process: "medical" };
		for (const url of [maturityUrl, requirementsUrl, statesUrl, componentsUrl, artifactsUrl]) {
			expect(paramsOf(url("https://host", p)).get("process"), url.name).toBe("medical");
		}
	});

	it("is not sent by the feature tree, which reads none", () => {
		expect(paramsOf(featureTreeUrl("https://host", { ...complete, process: "medical" })).has("process")).toBe(false);
	});
});

//	the component and the unit, since 2026-11-11: sent by the code tab alone
describe("the code tab's component and unit", () => {

	const p = { format: "json", organization: "organization-1", rproject: "rproject-1.1", release: "release-1.1.5",
		lproject: "lproject-1.1.1", library: "library-1.1.1.30", level: "sc1" };

	// @implements TC_55@1.1.1, TC_56@1.1.1
	it("travel with the table and the chart where they are handed over", () => {
		for (const build of [requirementsUrl, statesUrl]) {
			const params = new URLSearchParams(build("http://h", { ...p, component: "component-1-1-1", unit: "*" }).split("?")[1]);
			expect(params.get("component")).toBe("component-1-1-1");
			expect(params.get("unit")).toBe("*");
		}
	});

	it("stay away where they are not", () => {
		for (const build of [requirementsUrl, statesUrl]) {
			const params = new URLSearchParams(build("http://h", p).split("?")[1]);
			expect(params.has("component")).toBe(false);
			expect(params.has("unit")).toBe(false);
		}
	});

	it("are chosen from the list of the components", () => {
		expect(componentListUrl("http://h", p)).toBe(
			"http://h/api/v1/configuration/components?format=json&organization=organization-1&rproject=rproject-1.1&release=release-1.1.5&lproject=lproject-1.1.1");
	});
});

//	the function and feature lists: GetFunctions and GetFeatures in
//	configuration.go read the five of the scope, and level and process where
//	a tab shows a level
describe("the function and feature lists", () => {
	const p = { organization: "organization-1", rproject: "rproject-1.1", release: "release-1.1.5", lproject: "lproject-1.1.1",
		library: "library-1.1.1.30", process: "automotive" };

	// @implements TC_33@2.1.1
	it("are the roots' without a level, and send no process then", () => {
		const q = paramsOf(entriesListUrl("https://host", "functions", { ...p, level: "" }));
		expect([...q.keys()]).toEqual(["format", "organization", "rproject", "release", "lproject", "library"]);
		expect(q.get("library")).toBe("library-1.1.1.30");
	});
	it("are the level's with one, read with its process", () => {
		const url = entriesListUrl("https://host", "features", { ...p, level: "r5tc" });
		expect(url.startsWith("https://host/api/v1/configuration/features?")).toBe(true);
		expect(paramsOf(url).get("level")).toBe("r5tc");
		expect(paramsOf(url).get("process")).toBe("automotive");
	});
});

//	a name with an ampersand is one value: "process & tools" went out
//	unencoded from the safety list and the three csv downloads, so the
//	reporter read rproject "process " and a key " tools" - refused since
//	2026-12-09, read as the wrong project before
describe("a scope name with an ampersand", () => {
	const p = { organization: "treporting", rproject: "process & tools", release: "T0491",
		lproject: "process & tools", library: "T0491" };

	it("is one value on the safety list", () => {
		const q = paramsOf(entriesListUrl("https://host", "safety", p));
		expect([...q.keys()]).toEqual(["format", "organization", "rproject", "release", "lproject", "library"]);
		expect(q.get("rproject")).toBe("process & tools");
	});
	it("is one value on the csv downloads", () => {
		for (const url of [
			projectsUrl("https://host", { ...p, format: "csv" }),
			systemsUrl("https://host", { ...p, format: "csv", process: "automotive" }),
			baselinesUrl("https://host", { ...p, format: "csv" }),
		]) {
			const q = paramsOf(url);
			expect(q.get("format")).toBe("csv");
			expect([...q.keys()].every((key) => key.trim() === key)).toBe(true);
			if (q.has("rproject")) {
				expect(q.get("rproject")).toBe("process & tools");
			}
		}
	});
});

//	the lists the band's selects are filled from, handed every narrowing
describe("the lists of the selects", () => {

	//	a narrowing chosen: a request the reporter does not narrow by it, such as the one for the lists, does not carry it
	// @implements TC_43@1.1.1
	it("carry none of the narrowings they are not narrowed by", () => {
		expect(keysOf(entriesListUrl("https://host", "features", complete))).toEqual(
			["format", "organization", "rproject", "release", "lproject", "library", "level", "process"]);
		expect(keysOf(componentListUrl("https://host", complete))).toEqual(
			["format", "organization", "rproject", "release", "lproject"]);
	});
});

//	every subsystem of a release, the star of the lprojects
describe("every subsystem chosen", () => {

	//	a release delivering two subsystems, every subsystem (*) chosen: the requests carry * as the subsystem
	// @implements TC_122@1.1.1
	it("goes as the star on every url that carries the subsystem", () => {
		const every = { ...complete, lproject: "*" };
		for (const url of [
			(base, p) => entriesListUrl(base, "functions", p),
			componentListUrl, maturityUrl, requirementsUrl, statesUrl, featureTreeUrl,
			componentsUrl, artifactsUrl, complianceUrl, complianceStatesUrl, baselinesUrl,
		]) {
			expect(paramsOf(url("https://host", every)).get("lproject"), url.name).toBe("*");
		}
	});
});
