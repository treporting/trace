import { describe, it, expect, beforeAll, afterAll } from "vitest";
import { render } from "@testing-library/react";
import * as d3 from "d3v4";
import ChartFeatureTree, { childrenOf, nameOf } from "./ChartFeatureTree";
import { sizeSvgs, unsizeSvgs } from "./testdata/recharts";

//	the feature tree as it is drawn
//
//	Read off the svg react-d3-tree draws: a group per node, placed by its
//	transform, with the circle whose fill is the state and the name beside it,
//	the links between the nodes, and the legend above with a swatch per state.

beforeAll(sizeSvgs);
afterAll(unsizeSvgs);

//	the tree as the app builds it from the answer of the reporter
function treeOf(json) {
	const nodes = d3.hierarchy(json, childrenOf);
	nodes.each((d) => {
		d.name = nameOf(d.data);
	});
	return nodes;
}

//	each node drawn: its name, where it stands and the fill of its circle
function nodesOf(container) {
	return [...container.querySelectorAll("g.rd3t-node, g.rd3t-leaf-node")].map((g) => {
		const [, x, y] = g.getAttribute("transform").match(/translate\(([-\d.]+),\s*([-\d.]+)\)/);
		return {
			name: g.querySelector("text").textContent,
			x: Number(x),
			y: Number(y),
			fill: g.querySelector("circle").getAttribute("fill"),
		};
	});
}

//	a colour as the dom writes it, so a fill and a css background compare
function colourOf(value) {
	const e = document.createElement("span");
	e.style.background = value;
	return e.style.background;
}

describe("ChartFeatureTree", () => {

	const answer = {
		object_key: "feature-1", feature: "feature-1", level: "feature", parentOf: [
			{ object_key: "SYS2:1", level: "SYS.2", mstatus: "approved", mfeature: "feature-1", parentOf: [
				{ object_key: "SWE1:1", level: "SWE.1", mstatus: "review", mfeature: "feature-1", parentOf: [
					{ object_key: "SWE2:1", level: "SWE.2", mstatus: "draft", mfeature: "feature-1" },
				] },
			] },
		],
	};

	// a feature chosen whose requirements reach down three levels: they are shown as a tree down those levels, each in the colour of its state
	// @implements TC_131@1.4.1
	it("draws the requirements of a feature as a tree coloured by state", () => {
		const { container } = render(<ChartFeatureTree tree={treeOf(answer)} feature="feature-1" />);

		//	the feature, then one requirement on each of the three levels, each
		//	a step further down the tree
		const nodes = nodesOf(container);
		expect(nodes.map((n) => n.name)).toEqual(["feature-1", "SYS2:1", "SWE1:1", "SWE2:1"]);
		const step = nodes[1].x - nodes[0].x;
		expect(step).toBeGreaterThan(0);
		nodes.forEach((n, depth) => expect(n.x, n.name).toBe(nodes[0].x + depth * step));

		//	a link from each node to the one below it
		const links = [...container.querySelectorAll("path.rd3t-link")].map((l) => l.getAttribute("d"));
		expect(links).toHaveLength(3);
		for (let i = 1; i < nodes.length; i++) {
			expect(links).toContainEqual(expect.stringMatching(
				new RegExp(`^M${nodes[i - 1].x},${nodes[i - 1].y}.*,${nodes[i].x},${nodes[i].y}$`)));
		}

		//	each requirement in the colour the legend gives its state
		const legend = Object.fromEntries([...container.querySelectorAll("span > span[style]")]
			.map((swatch) => [swatch.parentElement.textContent, swatch.style.background]));
		const stateOf = { "SYS2:1": "approved", "SWE1:1": "review", "SWE2:1": "draft" };
		for (const n of nodes.slice(1)) {
			expect(colourOf(n.fill), n.name).toBe(legend[stateOf[n.name]]);
		}
	});

	// a requirement of the tree implemented by a source code that an object code is built from: the source code is shown below the requirement and the object code below the source code, each in the colour of its state
	// @implements TC_166@1.2.1
	it("draws the source code below a requirement and the object code below the source code", () => {
		const withCode = {
			object_key: "feature-1", feature: "feature-1", level: "feature", parentOf: [
				{ object_key: "SWE1:1", level: "SWE.1", mstatus: "approved", mfeature: "feature-1", implementedBy: [
					{ object_key: "SC:f", level: "SC", mstatus: "changed", mfeature: "feature-1", builtInto: [
						{ object_key: "OC:f", level: "OC", mstatus: "new", mfeature: "feature-1" },
					] },
				] },
			],
		};
		const { container } = render(<ChartFeatureTree tree={treeOf(withCode)} feature="feature-1" />);

		//	the feature, the requirement, its source code, the object code: each
		//	a step further down the tree
		const nodes = nodesOf(container);
		expect(nodes.map((n) => n.name)).toEqual(["feature-1", "SWE1:1", "SC:f", "OC:f"]);
		const step = nodes[1].x - nodes[0].x;
		expect(step).toBeGreaterThan(0);
		nodes.forEach((n, depth) => expect(n.x, n.name).toBe(nodes[0].x + depth * step));

		//	each in the colour the legend gives its state
		const legend = Object.fromEntries([...container.querySelectorAll("span > span[style]")]
			.map((swatch) => [swatch.parentElement.textContent, swatch.style.background]));
		const stateOf = { "SWE1:1": "approved", "SC:f": "changed", "OC:f": "new" };
		for (const n of nodes.slice(1)) {
			expect(legend[stateOf[n.name]], n.name).toBeTruthy();
			expect(colourOf(n.fill), n.name).toBe(legend[stateOf[n.name]]);
		}
	});

	// a source code of the tree and two object codes built from it into two programs: the source code is named by its function, each object code by its function and its program
	// @implements TC_167@1.1.1
	it("names the code by its function and the object code also by its program", () => {
		const twoPrograms = {
			object_key: "feature-1", feature: "feature-1", level: "feature", parentOf: [
				{ object_key: "SR_104", level: "SWE.1", mstatus: "approved", mfeature: "feature-1", implementedBy: [
					{ object_key: "sbom/create/originals.go@OriginalYAML", level: "sc1", module_id: "0674fa98",
						mstatus: "unchanged", mfeature: "feature-1", builtInto: [
						{ object_key: "sbom/create/originals.go@OriginalYAML", level: "oc1", module_id: "sbom",
							mstatus: "unchanged", mfeature: "feature-1" },
						{ object_key: "sbom/create/originals.go@OriginalYAML", level: "oc1", module_id: "testreport",
							mstatus: "unchanged", mfeature: "feature-1" },
					] },
				] },
			],
		};
		const { container } = render(<ChartFeatureTree tree={treeOf(twoPrograms)} feature="feature-1" />);

		//	the requirement by its key, the source code by its function, each
		//	object code by its function and the program it is built into
		expect(nodesOf(container).map((n) => n.name)).toEqual(
			["feature-1", "SR_104", "OriginalYAML", "OriginalYAML (sbom)", "OriginalYAML (testreport)"]);
	});

	// a requirement of the tree that does not carry the feature chosen: the features it carries are named beside it
	// @implements TC_132@2.3.1
	it("names the features beside a requirement that does not carry the one chosen", () => {
		const mixed = {
			object_key: "feature-1", feature: "feature-1", level: "feature", parentOf: [
				{ object_key: "SYS2:1", level: "SYS.2", mstatus: "approved", mfeature: "feature-1\nfeature-2" },
				{ object_key: "SYS2:2", level: "SYS.2", mstatus: "approved", mfeature: "feature-10" },
				{ object_key: "SYS2:3", level: "SYS.2", mstatus: "approved", mfeature: "feature-2\nfeature-3" },
			],
		};
		const { container } = render(<ChartFeatureTree tree={treeOf(mixed)} feature="feature-1" />);

		//	what each node writes beside its name, blue
		const beside = Object.fromEntries([...container.querySelectorAll("g.rd3t-node, g.rd3t-leaf-node")]
			.map((g) => [g.querySelector("text").textContent,
				[...g.querySelectorAll('text[fill="blue"]')].map((text) => text.textContent)]));

		//	a node that carries the feature chosen among others writes nothing,
		//	one that carries another, even a name the chosen one is part of,
		//	writes the features it carries - cut after 15 characters
		expect(beside).toEqual({
			"feature-1": [],
			"SYS2:1": [],
			"SYS2:2": ["feature-10"],
			"SYS2:3": ["feature-2, feat.."],
		});
	});
});

