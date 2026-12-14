import { describe, it, expect, afterEach } from "vitest";
import { render, cleanup } from "@testing-library/react";
import StatusBar from "./StatusBar";

//	a filter the tab applies stands out, the others do not
describe("the status band", () => {

	afterEach(cleanup);

	// @implements TC_50@1.1.1
	it("marks the filters the tab applies, and only those", () => {
		const { container } = render(
			<StatusBar items={[
				{ name: "Release", value: "release-1.1.5", applied: true },
				{ name: "Library", value: "library-1.1.1.15", applied: false },
			]} />);

		const entries = container.querySelectorAll("[data-applied]");
		expect(entries).toHaveLength(2);

		const [release, library] = entries;
		expect(release.getAttribute("data-applied")).toBe("true");
		expect(library.getAttribute("data-applied")).toBe("false");

		//	the name in blue, the value as every other value
		const blue = "rgb(13, 110, 253)";
		expect(release.children[0].style.color).toBe(blue);
		expect(release.children[1].style.color).not.toBe(blue);
		expect(library.children[0].style.color).not.toBe(blue);
		expect(library.children[1].style.color).not.toBe(blue);
	});
});

//	the process reference models the reporter offers, and no other
//
//	The viewer has no list of its own: it offers what /configuration
//	answers, which for generated data is the six of the reporter's
//	Processes, software (ISO/IEC/IEEE 12207) since 2026-12-09.
describe("the process select", () => {

	afterEach(cleanup);

	// @implements TC_68@2.1.1
	it("offers the six the reporter answers, no other", () => {
		const six = ["automotive", "airborne", "railway", "medical", "industrial", "software"];
		const { container } = render(
			<StatusBar items={[{ name: "Release", value: "release-1.1.5" }]} process={{ value: "automotive", options: six, onChange: () => {}, applied: true }} />);

		const offered = [...container.querySelectorAll("select[aria-label=process] option")].map((o) => o.value);
		expect(offered).toEqual(six);
	});
});
