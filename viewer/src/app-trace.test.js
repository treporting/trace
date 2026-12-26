import { describe, it, expect } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

//	what app-trace.js hands the url builders
//
//	urls.test.js checks that a builder sends what it is given; this checks that
//	it is given it. componentsUrl sent p.library from 2026-11-16 on, and both
//	callers here passed none: the tab asked library= and the reporter answered
//	422, an empty tab and nothing on screen to say why.
const source = readFileSync(join(__dirname, "app-trace.js"), "utf8");

function callsOf(builder) {
	const calls = [];
	const pattern = new RegExp(builder + "\\((?:baseUrl|apiBase\\(window\\.location\\)), \\{([^}]*)\\}", "g");
	for (const match of source.matchAll(pattern)) {
		calls.push(match[1]);
	}
	return calls;
}

describe("app-trace.js", () => {
	// @implements TC_33@2.1.1
	it("hands componentsUrl the chosen library, wherever it calls it", () => {
		const calls = callsOf("componentsUrl");
		expect(calls.length).toBeGreaterThan(0);
		for (const call of calls) {
			expect(call).toMatch(/library: this\.state\.selectedLibrary/);
		}
	});

	//	a wider choice resets the library to none chosen, never to the star:
	//	a star on the library is every lproject since 2026-11-25, so a reset
	//	to it turned each change of the lproject into all of them
	// @implements TC_34@1.2.1
	it("resets the library to empty, not to a star", () => {
		expect(source).not.toMatch(/selectedLibrary: "\*"/);
		for (const match of source.matchAll(/this\.loadConfiguration\(([^;]*)\);/g)) {
			expect(match[1]).not.toMatch(/"\*"\s*$/);
		}
	});

	//	the kind and never the column: the reporter chooses the column off the
	//	head since 2026-11-25
	it("hands componentsUrl the kind, never a level, wherever it calls it", () => {
		for (const call of callsOf("componentsUrl")) {
			expect(call).toMatch(/kind: /);
			expect(call).not.toMatch(/level: /);
		}
	});

	//	the tables of the requirements and the tests tab: two calls, and
	//	each sends the switch of the levels above - the code tab asks through
	//	codeQuery and sends none. The csv is written from the table drawn.
	// @implements TC_9@1.1.1
	it("hands requirementsUrl the switch of the levels above, wherever it lists the keys", () => {
		const calls = callsOf("requirementsUrl");
		expect(calls.length).toBe(2);
		for (const call of calls) {
			expect(call).toMatch(/above: this\.aboveQuery\(\)/);
		}
	});

	//	every request goes through ask, so every view says when the reporter
	//	is away - only the configuration did until 2026-12-09
	// @implements TC_95@2.1.1, TC_96@2.1.1
	//	the priorities from the reporter like the functions and the features,
	//	and no fixed list of the viewer's - since 2026-12-10
	// @implements TC_39@3.2.1
	it("asks the reporter for the priorities and offers them in its order", () => {
		expect(source).toMatch(/\["functions", "features", "priorities"\]\.map/);
		expect(source).toMatch(/let priorityList = choicesOf\(priorities\)/);
		expect(source).toMatch(/let safetyList = choicesOf\(this\.state\.safeties\)/);
		expect(source).not.toMatch(/"high", "medium", "low"/);
	});

	//	each query of the three lists is asked once: coming back to a tab
	//	shows what its query was answered before
	it("asks the lists of a query once and shows them again from what it kept", () => {
		expect(source).toMatch(/const known = this\.entriesKnown && this\.entriesKnown\[key\];\s*if \(known\) \{\s*this\.showEntries\(known\);\s*\} else \{\s*this\.loadEntries\(q, key\);/);
		expect(source).toMatch(/this\.entriesKnown = \{ \.\.\.this\.entriesKnown, \[key\]: lists \};/);
	});

	it("asks the reporter through ask alone", () => {
		const plain = [...source.matchAll(/[^.\w]fetch\(/g)];
		expect(plain.length).toBe(1);
		expect(source).toMatch(/async ask\(url, init\) \{[^]*?response = await fetch\(url, init\);/);
		expect(source.match(/this\.ask\(/g).length).toBeGreaterThan(15);
	});

	//	the same two, and the code tab's query, send the switch of the keys
	// @implements TC_12@1.1.1
	it("hands requirementsUrl the switch of the keys, the code tab too", () => {
		for (const call of callsOf("requirementsUrl")) {
			expect(call).toMatch(/keys: this\.keysQuery\(\)/);
		}
		expect(source).toMatch(/codeQuery\(\) \{[^}]*keys: this\.keysQuery\(\)/);
	});

	//	the process goes with every request whose route reads a head - the
	//	table and the csv of the maturity tab sent none until 2026-12-11,
	//	while the band said it applied (SR_24, SR_33)
	// @implements TC_66@1.1.1
	it("hands every url that carries the process the chosen one, wherever it calls it", () => {
		const scopes = {};
		for (const helper of ["codeQuery", "complianceScope"]) {
			const body = source.match(new RegExp(helper + "\\(\\) \\{[^]*?\\n\\t\\}"));
			expect(body, helper).not.toBeNull();
			scopes[helper] = body[0];
		}
		for (const builder of ["maturityUrl", "requirementsUrl", "statesUrl", "componentsUrl", "artifactsUrl",
			"systemsUrl", "complianceUrl", "complianceStatesUrl"]) {
			let calls = 0;
			for (const match of source.matchAll(new RegExp(builder + "\\(", "g"))) {
				let depth = 0;
				let end = match.index + builder.length;
				for (; end < source.length; end++) {
					if (source[end] === "(") depth++;
					if (source[end] === ")" && --depth === 0) break;
				}
				const argument = source.slice(match.index + builder.length, end + 1);
				const helper = Object.keys(scopes).find((name) => argument.includes("this." + name + "("));
				const passed = helper ? scopes[helper] : argument;
				expect(passed, builder + argument.slice(0, 60)).toMatch(/process: this\.state\.selectedProcess/);
				calls++;
			}
			expect(calls, builder).toBeGreaterThan(0);
		}
	});

	//	a refusal is shown in place of the view it was asked for: the reason,
	//	and the view before hidden, not shown as the answer (SR_57)
	// @implements TC_97@2.1.1
	it("shows the reason of a refusal in place of the view", () => {
		expect(source).toMatch(/const refused = refusalReason\(response\.status, response\.statusText, text\);/);
		expect(source).toMatch(/\{ this\.refusedHere\(\) \?\s*<div style=\{backendAwayStyle\}>[^]*?this\.state\.refused\.reason/);
		expect(source).toMatch(/<div style=\{\{ display: this\.refusedHere\(\) \? 'none' : undefined \}\}>\s*\{\s*\(this\.state\.selectedMode === "brand"\)/);
	});

	//	every csv it hands out is named by fileName, none by a name of its own:
	//	one download writes the table of every tab
	// @implements TC_156@2.1.1
	it("names every csv it hands out by fileName", () => {
		const names = [...source.matchAll(/a\.download = ([^;]*);/g)].map((m) => m[1]);
		expect(names.length).toBe(1);
		for (const name of names) {
			expect(name).toMatch(/^fileName\(.*"csv"\)$/);
		}
	});

	//	and every picture a chart hands out
	// @implements TC_156@2.1.1
	it("names every picture a chart hands out by fileName", () => {
		const charts = ["ChartArtifacts", "ChartBaselines", "ChartComponents", "ChartCompliance",
			"ChartFeatureTree", "ChartProjects", "ChartStates", "ChartSystems"];
		for (const chart of charts) {
			const code = readFileSync(join(__dirname, "components", chart + ".js"), "utf8");
			const saves = [...code.matchAll(/(?:saveAs|saveSvgAsPng)\(([^;]*)\);/g)].map((m) => m[1]);
			expect(saves.length, chart).toBe(1);
			expect(saves[0], chart).toMatch(/fileName\(.*'png'\)/);
		}
	});
});
