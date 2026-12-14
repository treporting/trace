import { describe, it, expect, afterEach, vi } from "vitest";
import { render, screen, cleanup } from "@testing-library/react";
import Rail from "./Rail";
import { navTabs } from "../tabs";

//	the band along the left edge, against the list it is drawn from
//
//	The tabs moved out of the navbar into this band on 2026-10-11, and tabs.js
//	stayed the one place that says what a tab is. So what has to hold is that
//	the band draws that list and nothing of its own: a tab added there appears
//	here without this file being touched, and the band cannot hold a tab the
//	list does not have.
describe("the rail", () => {

	afterEach(cleanup);

	it("draws one button per tab, in the order of the list", () => {
		render(<Rail tabs={navTabs} chosen="requirements" onPick={() => {}} labels={true} width="5rem" />);

		const buttons = screen.getAllByRole("button");
		expect(buttons.map((b) => b.getAttribute("title"))).toEqual(navTabs.map((t) => t.label));
	});

	//	the name is in the title either way, so a narrow window loses the label
	//	and not the tab
	it("writes the names only when it is told to", () => {
		render(<Rail tabs={navTabs} chosen="requirements" onPick={() => {}} labels={true} width="5rem" />);
		expect(screen.getByText("requirements")).toBeTruthy();
		cleanup();

		render(<Rail tabs={navTabs} chosen="requirements" onPick={() => {}} labels={false} width="3.4rem" />);
		expect(screen.queryByText("requirements")).toBe(null);
		//	every tab is still there, under its title
		expect(screen.getAllByRole("button")).toHaveLength(navTabs.length);
		expect(screen.getByTitle("requirements")).toBeTruthy();
	});

	//	marked for a reader and not only by colour
	it("marks the chosen one", () => {
		render(<Rail tabs={navTabs} chosen="systems" onPick={() => {}} labels={true} width="5rem" />);

		const marked = screen.getAllByRole("button").filter((b) => b.getAttribute("aria-current") === "page");
		expect(marked).toHaveLength(1);
		expect(marked[0].getAttribute("title")).toBe("systems");
	});

	//	the tests tab, because its label and its mode are not the same word
	//
	//	It was pressed by the title "testcases" and answered "testcases" until
	//	2026-10-13, so the two could have been one field and nothing here would
	//	have noticed. The tab is titled "tests" now - its chart answers
	//	testcases or their results - and the mode stayed "testcases", which is
	//	what every loader and view condition is written against. Pressing the
	//	one and getting the other is the whole of what Rail has to do.
	it("hands the mode of the tab that was pressed", () => {
		const picked = vi.fn();
		render(<Rail tabs={navTabs} chosen="systems" onPick={picked} labels={true} width="5rem" />);

		screen.getByTitle("tests").click();
		expect(picked).toHaveBeenCalledWith("testcases");
	});

	//	the head is the caller's: the mark goes in it, as it did in the navbar
	//
	//	There was a foot as well, which carried the build for an hour on
	//	2026-10-11. That is above the status band and not in the corner, so the
	//	build went to the left end of the band and the foot went with it.
	it("puts the head where it is given it", () => {
		render(<Rail tabs={navTabs} chosen="systems" onPick={() => {}} labels={true} width="5rem"
			head={<span>the mark</span>} />);

		expect(screen.getByText("the mark")).toBeTruthy();
	});

	//	the mark leads back to the start, where a caller asks for it
	// @implements TC_91@1.1.1
	it("takes the head back home when it is pressed", () => {
		const home = vi.fn();
		render(<Rail tabs={navTabs} chosen="systems" onPick={() => {}} onHome={home} labels={false}
			width="5rem" head={<span>the mark</span>} />);

		screen.getByTitle("home").click();
		expect(home).toHaveBeenCalledTimes(1);
	});

	it("is the width it is given", () => {
		const { container } = render(
			<Rail tabs={navTabs} chosen="systems" onPick={() => {}} labels={false} width="3.4rem" />);

		expect(container.firstChild.style.width).toBe("3.4rem");
	});
});
