import { describe, it, expect, vi } from "vitest";
import { render, act, cleanup } from "@testing-library/react";
import ChartStates from "./ChartStates";
import ChartCompliance from "./ChartCompliance";
import ChartBaselines from "./ChartBaselines";
import ChartSystems from "./ChartSystems";
import { headingOf } from "./usePicture";

vi.mock("recharts", async (importOriginal) => {
	const { sizedRecharts } = await import("./testdata/recharts");
	return sizedRecharts(await importOriginal());
});

//	the picture as recharts-to-png would take it, and the screen beside it: jsdom
//	draws no canvas, so the image is the heading in the element the ref sits on
//	and whether a zoom bar is in it, and the screen is the page outside that
//	element - both read at the moment the picture is taken
const taken = vi.hoisted(() => []);
const pictureNode = vi.hoisted(() => ({ current: null }));
vi.mock("recharts-to-png", () => ({
	useGenerateImage: () => [async () => {
		const picture = pictureNode.current;
		const outside = (selector) => [...document.querySelectorAll(selector)]
			.filter((e) => !picture || !picture.contains(e)).length;
		const heading = picture && picture.querySelector("[data-testid='picture-heading']");
		taken.push({
			heading: heading ? heading.textContent : null,
			zoomBar: picture ? picture.querySelectorAll(".recharts-brush").length > 0 : null,
			screenZoomBar: outside(".recharts-brush") > 0,
			screenHeading: outside("[data-testid='picture-heading']") > 0,
		});
		return "data:image/png;base64,";
	}, { ref: (node) => { if (node) { pictureNode.current = node; } } }],
}));
vi.mock("file-saver", () => ({ default: { saveAs: () => {} } }));

//	the scope of the band, as app-trace hands it to a chart
const scope = [
	{ name: "Organization", value: "organization-1" },
	{ name: "RProject", value: "rproject-1.1" },
	{ name: "Release", value: "release-1.1.5" },
	{ name: "LProject", value: "*" },
	{ name: "Library", value: "library-1.1.1.20" },
	{ name: "platform", value: "platform-1" },
	{ name: "launch", value: "" },
	{ name: "stream", value: "stream-1" },
];
const heading = "Organization='organization-1', RProject='rproject-1.1', Release='release-1.1.5', "
	+ "LProject='*', Library='library-1.1.1.20', platform='platform-1', launch='*', stream='stream-1'";

const states = [1, 2, 3].map((i) => (
	{ name: "release-" + i, kind: "release", draft: i, review: 1, approved: 2, total: i + 3 }));
const compliance = [1, 2, 3].map((i) => ({ name: "release-" + i, open: i, addressed: 2, verified: 1 }));
const baselines = [
	{ name: "release-1", category: "release", project: "rproject-1", start_at: "2026-01-01", end_at: "2026-03-31" },
	{ name: "release-2", category: "release", project: "rproject-1", start_at: "2026-04-01", end_at: "2026-06-30" },
	{ name: "library-a1", category: "library", project: "lproject-a", start_at: "2026-01-01", end_at: "2026-02-28", release: "release-1" },
	{ name: "library-a2", category: "library", project: "lproject-a", start_at: "2026-03-01", end_at: "2026-05-31", release: "release-2" },
];

//	a chart drawn with the scope, saved once: what the picture showed, and the
//	page after
async function pictureOf(chart) {
	//	one chart on the page at a time: the picture reads the page
	cleanup();
	pictureNode.current = null;
	let save;
	const drawn = render(chart((fn) => { save = fn; }));
	taken.length = 0;
	await act(async () => { await save(); });
	return { picture: taken[0], page: drawn.container };
}

describe("a chart handed out as a picture", () => {

	// a chart handed out as a picture: its heading names the organization, rproject, release, lproject, library, platform, launch and stream the chart was drawn for
	// @implements TC_163@1.1.1
	it("heads the picture with the scope it was drawn for, a star where one narrows nothing", async () => {
		expect(headingOf(scope)).toBe(heading);

		for (const chart of [
			(onSaver) => <ChartStates rows={states} column={{ name: "SYS.2", kind: "requirement" }} scope={scope} onSaver={onSaver} />,
			(onSaver) => <ChartSystems rows={[{ name: "s-1", category: "gel", total: 3, levels: [{ level: "SYS.2", count: 3 }] }]} scope={scope} onSaver={onSaver} />,
		]) {
			const { picture } = await pictureOf(chart);
			expect(picture.heading).toBe(heading);
		}
	});

	// a chart with a zoom bar handed out as a picture: the picture has no zoom bar, and the chart on the screen keeps its zoom bar and shows no such heading
	// @implements TC_164@1.1.1
	it("leaves the zoom bar out of the picture and keeps it on the screen, without the heading", async () => {
		for (const chart of [
			(onSaver) => <ChartStates rows={states} column={{ name: "SYS.2", kind: "requirement" }} scope={scope} onSaver={onSaver} />,
			(onSaver) => <ChartCompliance rows={compliance} scope={scope} onSaver={onSaver} />,
			(onSaver) => <ChartBaselines rows={baselines} scope={scope} onSaver={onSaver} />,
		]) {
			const { picture, page } = await pictureOf(chart);
			expect(picture.zoomBar).toBe(false);
			//	the screen while the picture was taken, and after
			expect(picture.screenZoomBar).toBe(true);
			expect(picture.screenHeading).toBe(false);
			expect(page.querySelectorAll(".recharts-brush").length).toBeGreaterThan(0);
			expect(page.querySelector("[data-testid='picture-heading']")).toBeNull();
			expect(page.querySelector("[data-testid='picture']")).toBeNull();
		}
	});
});
