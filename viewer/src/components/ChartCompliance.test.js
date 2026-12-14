import { describe, it, expect, vi } from "vitest";
import { render } from "@testing-library/react";
import ChartCompliance from "./ChartCompliance";
import { stackOf, ticksOf, legendOf, narrowBrush } from "./testdata/recharts";

vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./testdata/recharts");
	return sizedRecharts(await importOriginal());
});

//	the compliance chart as it is drawn
//
//	Read off the svg recharts draws: the tick texts of the x axis, the legend
//	and the filled path of each of the three areas.
describe("ChartCompliance", () => {

	//	from the bottom of the stack up, as the chart draws them
	const segments = ["verified", "addressed", "open"];
	const rows = [
		{ name: "release-1", open: 6, addressed: 3, verified: 1 },
		{ name: "release-2", open: 4, addressed: 4, verified: 2 },
		{ name: "release-3", open: 1, addressed: 3, verified: 6 },
	];

	// three releases: per release the clauses open, addressed and verified, stacked
	// @implements TC_65@1.1.1
	it("stacks the open, addressed and verified clauses per release", () => {
		const { container } = render(<ChartCompliance rows={rows} />);

		const ticks = ticksOf(container, "xAxis");
		expect(ticks.map((t) => t.text)).toEqual(["release-1", "release-2", "release-3"]);
		expect([...legendOf(container)].sort()).toEqual([...segments].sort());

		const { bands, heights, onTop } = stackOf(container, segments);

		//	a point per release, at its tick
		for (const band of bands) {
			expect(band.top.map((p) => p.x)).toEqual(ticks.map((t) => t.x));
		}

		//	each area on the one below, as tall as its count on one scale
		expect(onTop).toBe(true);
		const unit = heights[0][0] / rows[0].verified;
		segments.forEach((segment, k) => {
			rows.forEach((row, i) => {
				expect(heights[k][i], segment + " of " + row.name).toBeCloseTo(row[segment] * unit, 6);
			});
		});
	});
});

describe("ChartCompliance over a span of baselines", () => {

	const rows = [1, 2, 3, 4, 5].map((i) => ({ name: "release-" + i, open: 6 - i, addressed: 2, verified: i }));

	// a span from the first to the third of five baselines: the view over time shows those three, and none of the other two
	// @implements TC_35@1.1.1
	it("shows the three releases of the span chosen and not the other two", () => {
		const { container } = render(<ChartCompliance rows={rows} />);
		expect(ticksOf(container, "xAxis")).toHaveLength(5);

		narrowBrush(container, { end: 2 });

		expect(ticksOf(container, "xAxis").map((t) => t.text)).toEqual(["release-1", "release-2", "release-3"]);
		const { bands } = stackOf(container, ["verified", "addressed", "open"]);
		for (const band of bands) {
			expect(band.top).toHaveLength(3);
		}
	});
});
