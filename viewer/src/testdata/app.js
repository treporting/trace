//	the whole viewer rendered against a reporter that answers from files
//
//	The answers are those the reporter gave for the generated data of its
//	medium size, organization-1 and rproject-1.1, captured once: the
//	configuration the app asks for first, and the five lists it asks for after
//	it. A test hands its own answer for a route where it needs another one,
//	and every request the app made is in asked.
//
//	The answers of the tables and charts, in the files beside this one, were
//	captured the same way for the scope of the configuration, each cut down to
//	a few rows - and without the summary, which counted the rows left out.
//
//	jsdom has no matchMedia, which the offcanvas asks for its breakpoint; it
//	answers no match here, the narrow layout.
import { afterEach, vi } from "vitest";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import App from "../app-maturity";
import configuration from "./configuration.json";
import safety from "./safety.json";
import components from "./components.json";
import functions from "./functions.json";
import features from "./features.json";
import priorities from "./priorities.json";

export const answered = {
	"/api/v1/configuration": configuration,
	"/api/v1/version": { service: "reporter-trace", revision: "c0ffee1", data: "mem=medium" },
	"/api/v1/configuration/safety": safety,
	"/api/v1/configuration/components": components,
	"/api/v1/configuration/functions": functions,
	"/api/v1/configuration/features": features,
	"/api/v1/configuration/priorities": priorities,
};

//	an answer that is not a 200 with json
export function status(code, text, body = "") {
	return { status: code, text: text, body: body };
}

function responseOf(answer) {
	if (answer && answer.status !== undefined && answer.text !== undefined) {
		return new Response(answer.body, { status: answer.status, statusText: answer.text });
	}
	return new Response(JSON.stringify(answer), {
		status: 200, headers: { "Content-Type": "application/json" },
	});
}

//	a reporter answering each route by its path
//
//	routes holds what differs from answered: an answer, an answer made by
//	status, or a function of the url and the request that returns one - or a
//	promise of one, which a test resolves when it wants the answer to arrive.
//	A route nobody answers is a 404, so a test sees a request it did not
//	expect.
export function reporter(routes = {}) {
	const asked = [];
	const fetch = vi.fn(async (url, init) => {
		const method = (init && init.method) || "GET";
		const parsed = new URL(url);
		asked.push({ method: method, path: parsed.pathname, query: parsed.searchParams,
			body: init && init.body ? JSON.parse(init.body) : undefined });
		const answer = parsed.pathname in routes ? routes[parsed.pathname] : answered[parsed.pathname];
		if (answer === undefined) {
			return responseOf(status(404, "Not Found", "no such route in the test"));
		}
		return responseOf(typeof answer === "function" ? await answer(parsed, init) : answer);
	});
	vi.stubGlobal("fetch", fetch);
	return asked;
}

//	a route answering by the level its query carries, 404 for another one
export function byLevel(answers) {
	return (url) => answers[url.searchParams.get("level")] || status(404, "Not Found", "no such level in the test");
}

//	the app rendered, once it has taken the configuration over - or at once,
//	for a test whose reporter is not answering it yet
export async function renderApp({ configured = true } = {}) {
	window.matchMedia = () => ({
		matches: false,
		addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {},
	});
	const rendered = render(<App />);
	if (!configured) {
		return rendered;
	}
	await waitFor(() => {
		if (!rendered.container.textContent.includes(configuration.rproject)) {
			throw new Error("the configuration is not taken over yet");
		}
	});
	return rendered;
}

//	the requests to one route
export function requestsTo(asked, path) {
	return asked.filter((request) => request.path === path);
}

//	until the app has asked a route this many times
export async function asksFor(asked, path, count = 1) {
	await waitFor(() => {
		if (requestsTo(asked, path).length < count) {
			throw new Error(path + " is not asked " + count + " times yet");
		}
	});
	return requestsTo(asked, path).at(-1);
}

//	a tab chosen in the Rail, by the label it carries
export async function chooseTab(label) {
	const tab = [...document.querySelectorAll("button")].find((button) => button.title === label);
	fireEvent.click(tab);
	await settle();
}

//	the table or the chart, by the icons of the band
export async function chooseView(view) {
	fireEvent.click(screen.getByTitle(view));
	await settle();
}

//	the magnifier of the band, which loads the view with the filters
export function magnifier() {
	return screen.getByTitle("get - load with the filters");
}

export async function pressMagnifier() {
	fireEvent.click(magnifier());
	await settle();
}

//	a select of the tab's row in the band, by its name - level, feature ...
export function bandSelect(name) {
	return document.getElementById("bandSelect-" + name);
}

export async function chooseInBand(name, value) {
	fireEvent.change(bandSelect(name), { target: { value: value } });
	await settle();
}

//	an entry of a dropdown of the filter offcanvas, which this opens
export async function chooseInFilters(name, entry) {
	if (!screen.queryByRole("dialog")) {
		fireEvent.click(screen.getByTitle("filter"));
	}
	const label = within(screen.getByRole("dialog")).getByText(name, { selector: "span" });
	fireEvent.click(label.nextElementSibling.querySelector("button"));
	const menu = label.nextElementSibling.querySelector(".dropdown-menu");
	fireEvent.click([...menu.querySelectorAll(".dropdown-item")].find((item) => item.textContent === entry));
	await settle();
}

//	what the status band shows under a name, "-" for nothing - the process
//	is a select there where the reporter offers a choice
export function statusValue(name) {
	const entry = [...document.querySelectorAll("[data-applied] > span:first-child")]
		.find((span) => span.textContent === name);
	if (!entry) {
		return undefined;
	}
	const value = entry.nextElementSibling;
	return value.tagName === "SELECT" ? value.value : value.textContent;
}

//	let the app take what is pending in
export async function settle() {
	await act(async () => {
		await new Promise((resolve) => setTimeout(resolve, 0));
	});
}

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	vi.useRealTimers();
});
