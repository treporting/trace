import { describe, it, expect, vi } from "vitest";
import { render } from "@testing-library/react";
import ChartBaselines from "./ChartBaselines";
import { ticksOf, legendOf, narrowBrush } from "./testdata/recharts";

vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./testdata/recharts");
	return sizedRecharts(await importOriginal());
});

//	the baselines chart as it is drawn
//
//	Read off the svg recharts draws: the tick texts of both axes, the
//	rectangle of each library's span and the reference line of each release.

const day = 86400000;
const daysBetween = (from, to) => Math.round((Date.parse(to) - Date.parse(from)) / day);

describe("ChartBaselines", () => {

	const releases = [
		{ name: "release-1", category: "release", project: "rproject-1", start_at: "2026-01-01", end_at: "2026-03-31" },
		{ name: "release-2", category: "release", project: "rproject-1", start_at: "2026-04-01", end_at: "2026-06-30" },
	];
	const libraries = [
		{ name: "library-a1", category: "library", project: "lproject-a", start_at: "2026-01-01", end_at: "2026-02-28", release: "release-1" },
		{ name: "library-a2", category: "library", project: "lproject-a", start_at: "2026-03-01", end_at: "2026-05-31", release: "release-2" },
		{ name: "library-b1", category: "library", project: "lproject-b", start_at: "2026-01-15", end_at: "2026-04-15", release: "release-1" },
	];

	// the libraries of two subsystems: shown as spans on a time axis, the releases as lines
	// @implements TC_75@1.1.1
	it("draws the libraries as spans in time and the releases as lines", () => {
		const { container } = render(<ChartBaselines rows={[...releases, ...libraries]} />);

		//	a row per library of both subsystems, none for a release
		expect(ticksOf(container, "yAxis").map((t) => t.text)).toEqual(["library-a1", "library-a2", "library-b1"]);
		expect(legendOf(container)).toEqual(["library"]);

		//	the x axis reads dates, from the earliest start on
		const dates = ticksOf(container, "xAxis");
		expect(dates.length).toBeGreaterThan(1);
		for (const t of dates) {
			expect(t.text).toMatch(/^\d{4}-\d{2}-\d{2}$/);
		}
		expect(dates[0].text).toBe("2026-01-01");
		const origin = dates[0].x;

		//	each span starts at its start date and lasts its days, on one scale
		const spans = [...container.querySelectorAll("path.recharts-rectangle")]
			.filter((r) => r.getAttribute("fill") !== "transparent");
		expect(spans.map((r) => r.getAttribute("name"))).toEqual(libraries.map((l) => l.name));
		const first = libraries[0];
		const perDay = Number(spans[0].getAttribute("width")) / (daysBetween(first.start_at, first.end_at) + 1);
		libraries.forEach((library, i) => {
			const x = Number(spans[i].getAttribute("x"));
			const width = Number(spans[i].getAttribute("width"));
			expect(x, library.name).toBeCloseTo(origin + daysBetween("2026-01-01", library.start_at) * perDay, 6);
			expect(width, library.name).toBeCloseTo((daysBetween(library.start_at, library.end_at) + 1) * perDay, 6);
		});

		//	a line where each release begins, named along the top
		const lines = [...container.querySelectorAll(".recharts-reference-line")];
		expect(lines.map((l) => l.textContent)).toEqual(["release-1", "release-2"]);
		releases.forEach((release, i) => {
			const x = Number(lines[i].querySelector("line").getAttribute("x1"));
			expect(x, release.name).toBeCloseTo(origin + daysBetween("2026-01-01", release.start_at) * perDay, 6);
		});
	});
});

describe("ChartBaselines over a span of baselines", () => {

	//	five releases of a month each, and a library of each subsystem in each
	const months = ["01", "02", "03", "04", "05"];
	const releases = months.map((m, i) => ({ name: "release-" + (i + 1), category: "release",
		project: "rproject-1", start_at: "2026-" + m + "-01", end_at: "2026-" + m + "-28" }));
	const libraries = ["a", "b"].flatMap((s) => months.map((m, i) => ({ name: "library-" + s + (i + 1),
		category: "library", project: "lproject-" + s, start_at: "2026-" + m + "-02", end_at: "2026-" + m + "-20",
		release: "release-" + (i + 1) })));

	// a span from the first to the third of five baselines: the view over time shows those three, and none of the other two
	// @implements TC_35@1.1.1
	it("shows the time of the three releases of the span chosen and not the other two", () => {
		const { container } = render(<ChartBaselines rows={[...releases, ...libraries]} />);
		expect(ticksOf(container, "yAxis")).toHaveLength(10);

		narrowBrush(container, { end: 2 });

		//	the libraries of those three releases, of both subsystems
		expect(ticksOf(container, "yAxis").map((t) => t.text))
			.toEqual(["library-a1", "library-a2", "library-a3", "library-b1", "library-b2", "library-b3"]);

		//	the lines of those three releases, and the axis from the start of
		//	the first to the end of the third
		const lines = [...container.querySelectorAll(".recharts-reference-line")];
		expect(lines.map((l) => l.textContent)).toEqual(["release-1", "release-2", "release-3"]);
		const dates = ticksOf(container, "xAxis").map((t) => t.text);
		expect(dates[0]).toBe("2026-01-01");
		expect(dates.at(-1) <= "2026-03-29", dates.at(-1)).toBe(true);
	});

	// a span from the first to the third of five baselines: the view over time shows those three, and none of the other two
	// @implements TC_35@1.1.1
	it("keeps the bar on the span chosen when the chart is drawn anew", () => {
		const { container, rerender } = render(<ChartBaselines rows={[...releases, ...libraries]} />);
		narrowBrush(container, { end: 2 });
		const travellers = () => [...container.querySelectorAll(".recharts-brush-traveller rect")]
			.map((r) => r.getAttribute("x"));
		const narrowed = travellers();

		//	the same rows handed over anew, as a new answer is: recharts sets
		//	the bar back to what it is told to start from, as it does when the
		//	width changes - which it does in a browser as the chart grows
		//	shorter with the span and the scroll bar goes
		rerender(<ChartBaselines rows={[...releases, ...libraries]} />);

		expect(travellers()).toEqual(narrowed);
		expect(ticksOf(container, "yAxis").map((t) => t.text))
			.toEqual(["library-a1", "library-a2", "library-a3", "library-b1", "library-b2", "library-b3"]);
	});
});

