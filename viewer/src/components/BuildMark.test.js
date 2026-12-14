import { describe, it, expect, afterEach } from "vitest";
import { render, screen, cleanup, fireEvent, within } from "@testing-library/react";
import BuildMark from "./BuildMark";

//	what the build says about itself, behind something to hover
//
//	The panel is the one place on the page that says which data the api answers
//	from. Two reporters of the same build answer the same nineteen routes from a
//	generated tree and from a gel branch - they were held to that on 2026-10-12
//	- so nothing in a table says which one is being asked, and the difference is
//	four seconds a request against forty milliseconds.
describe("the build mark", () => {

	afterEach(cleanup);

	const entries = [
		{ name: "version", value: "v748.b9adc68" },
		{ name: "built", value: "2026-10-12T21:20Z" },
		{ name: "data", value: "gel:testdata" },
	];

	//	inside the panel and not on the page: the label that is hovered carries
	//	the version too, so looking for it anywhere finds it twice
	// @implements TC_77@2.1.1
	it("shows every entry it was given, with its name", async () => {
		render(<BuildMark label="v748.b9adc68" entries={entries} />);

		fireEvent.mouseOver(screen.getByRole("button"));
		const panel = await screen.findByRole("tooltip");

		for (const entry of entries) {
			expect(within(panel).getByText(entry.name)).toBeTruthy();
			expect(within(panel).getByText(entry.value)).toBeTruthy();
		}
	});

	//	the three forms the api answers, so that none of them is swallowed by
	//	a check for a value that looks empty
	// @implements TC_77@2.1.1
	it.each(["mem", "mem=medium", "file=/data/synthetic.json", "gel:testdata"])(
		"shows the data source %s",
		async (data) => {
			render(<BuildMark label="v1" entries={[{ name: "data", value: data }]} />);

			fireEvent.mouseOver(screen.getByRole("button"));

			expect(await screen.findByText(data)).toBeTruthy();
		},
	);

	//	a value the api does not answer is left out rather than shown empty
	//
	//	A reporter too old to know the route answers 404 and the viewer keeps
	//	all three fields empty, which is what it did before the route existed.
	it("drops a row with no value", async () => {
		render(<BuildMark label="v1" entries={[
			{ name: "version", value: "v1" },
			{ name: "data", value: "" },
		]} />);

		fireEvent.mouseOver(screen.getByRole("button"));

		expect(await screen.findByText("version")).toBeTruthy();
		expect(screen.queryByText("data")).toBeNull();
	});

	//	with nothing to show there is nothing to hover: no button, so the
	//	keyboard does not stop on a panel that would be empty
	it("is not a button when it has nothing to say", () => {
		render(<BuildMark label="v1" entries={[{ name: "data", value: "" }]} />);

		expect(screen.queryByRole("button")).toBeNull();
		expect(screen.getByText("v1")).toBeTruthy();
	});

	//	the mark turns red while the backend is away
	//
	//	It sits in the head of Rail, which is the one thing left on the band
	//	when a narrow window folds the rest away - so this is the state that
	//	is visible whatever else is hidden. The page says the same thing in
	//	words at the top of the content area; this is for the glance.
	describe("while the backend is away", () => {

		//	the colour is the message, so it is what is held - a class name
		//	would be a name nothing checks
		function markOf(container) {
			return container.querySelector('[aria-label="build"], span[title], span');
		}

		// @implements TC_95@2.1.1
		it("is red, with the glyph white against it", () => {
			const { container } = render(<BuildMark alarm={true} />);

			const mark = markOf(container);
			expect(mark.style.background).toBe("rgb(220, 53, 69)");
			expect(mark.style.color).toBe("rgb(255, 255, 255)");
		});

		it("is not red when the backend answers", () => {
			const { container } = render(<BuildMark />);

			expect(markOf(container).style.background).toBe("none");
		});

		//	and it says why on hover, for the reader who sees only a colour
		// @implements TC_95@2.1.1
		it("says what is wrong", () => {
			render(<BuildMark alarm={true} />);

			expect(screen.getByTitle("the backend is not answering")).toBeTruthy();
		});

		//	red applies to the glyph, not to the version in the foot of Rail:
		//	a red version would say the version is wrong
		it("leaves the label form alone", () => {
			render(<BuildMark alarm={true} label="v797"
				entries={[{ name: "version", value: "v797" }]} />);

			const label = screen.getByText("v797");
			expect(label.style.background).not.toBe("rgb(220, 53, 69)");
		});
	});
});

//	a value that is a list stands a line each - the counts of the data
describe("a list for a value", () => {
	// @implements TC_82@1.1.1
	it("shows each item on a line of its own, and leaves an empty list out", async () => {
		render(<BuildMark label="v1" entries={[
			{ name: "objects", value: ["13,664 R", "89,249 TC"] },
			{ name: "nothing", value: [] },
		]} />);

		fireEvent.mouseOver(screen.getByRole("button"));
		const panel = await screen.findByRole("tooltip");

		expect(within(panel).getByText("13,664 R")).toBeTruthy();
		expect(within(panel).getByText("89,249 TC")).toBeTruthy();
		expect(within(panel).queryByText("nothing")).toBeNull();
	});
});
