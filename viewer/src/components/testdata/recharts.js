import React from "react";
import { fireEvent } from "@testing-library/react";

//	recharts with a container that has a size
//
//	ResponsiveContainer measures its parent, which jsdom gives no size, and
//	then draws nothing. This stands in for it with a fixed 800 by 400 and hands
//	that size to the chart inside. Used from vi.mock("recharts", ...) in the
//	chart tests; the sources stay as they are.
export const width = 800;
export const height = 400;

//
//	The bars, too, without their animation: recharts grows a bar from nothing
//	over 400 ms and draws no rectangle until it has, so a test reading it at
//	once would find none. A subclass, because the chart finds its parts by
//	their type and calls their static methods.
export function sizedRecharts(original) {
	class Bar extends original.Bar {}
	Bar.defaultProps = { ...original.Bar.defaultProps, isAnimationActive: false };
	return {
		...original,
		Bar,
		ResponsiveContainer: ({ children }) => (
			<div style={{ width, height }}>
				{React.cloneElement(children, { width, height })}
			</div>
		),
	};
}

//	the points an svg path passes through
//
//	The end point of each move, line or curve - the control points of a curve
//	are left out, so a monotone area gives its data points as a linear one does.
export function pointsOf(d) {
	return [...String(d).matchAll(/([MLC])([^MLCZ]*)/g)].map((m) => {
		const numbers = m[2].trim().split(/[,\s]+/).map(Number);
		return { x: numbers[numbers.length - 2], y: numbers[numbers.length - 1] };
	});
}

//	the filled area of one band of a stacked area chart, by its name
//
//	recharts draws it as the top edge from left to right and then the bottom
//	edge back, so the first half of the points is the top and the second half,
//	turned round, the bottom.
export function bandOf(container, name) {
	const path = container.querySelector(`path.recharts-area-area[name="${name}"]`);
	if (!path) {
		return null;
	}
	const points = pointsOf(path.getAttribute("d"));
	const half = points.length / 2;
	return {
		top: points.slice(0, half),
		bottom: points.slice(half).reverse(),
		fill: path.getAttribute("fill"),
	};
}

//	the texts on the ticks of an axis, "xAxis" or "yAxis"
export function ticksOf(container, axis) {
	return [...container.querySelectorAll(`.${axis} .recharts-cartesian-axis-tick-value`)]
		.map((t) => ({ text: t.textContent, x: Number(t.getAttribute("x")), y: Number(t.getAttribute("y")) }));
}

//	the names in the legend recharts draws
export function legendOf(container) {
	return [...container.querySelectorAll(".recharts-legend-item-text")].map((t) => t.textContent);
}

//	the tooltip at a point of the drawing
//
//	jsdom places every element at 0,0, so the page coordinates are the
//	coordinates in the svg.
//
//	The mouse leaves the chart before it moves. recharts throttles its
//	mouse moves to one in 16 ms, so a second hover within that time was
//	held back and the tooltip of the first one was read - a test reading
//	two bars one after the other failed or passed by how fast it ran.
//	Leaving cancels the throttle, and the move is taken at once.
export function hover(fireEvent, container, x, y) {
	const wrapper = container.querySelector(".recharts-wrapper");
	fireEvent.mouseLeave(wrapper);
	fireEvent.mouseMove(wrapper, { clientX: x, clientY: y, pageX: x, pageY: y });
	const tooltip = container.querySelector(".recharts-tooltip-wrapper");
	return tooltip ? tooltip.textContent : "";
}

//	the bands of a stacked area chart, from the bottom band up
//
//	heights[k][i] is how tall band k is at point i; onTop says whether each
//	band starts where the one below it ends.
export function stackOf(container, names) {
	const bands = names.map((name) => bandOf(container, name));
	const heights = bands.map((b) => b.top.map((p, i) => b.bottom[i].y - p.y));
	const onTop = bands.slice(1).every((b, k) => b.bottom.every((p, i) => Math.abs(p.y - bands[k].top[i].y) < 1e-6));
	return { bands, heights, onTop };
}

//	the colour of each name in the legend, as its icon is filled
export function legendColoursOf(container) {
	return Object.fromEntries([...container.querySelectorAll(".recharts-legend-item")].map((li) => [
		li.querySelector(".recharts-legend-item-text").textContent,
		li.querySelector(".recharts-legend-icon").getAttribute("fill"),
	]));
}

//	a width and height on every svg, for react-d3-tree
//
//	Not recharts, but the same gap: d3-zoom, which the feature tree pans
//	with, asks the svg for its width and height, and jsdom gives none.
export function sizeSvgs() {
	for (const side of ["width", "height"]) {
		Object.defineProperty(SVGSVGElement.prototype, side, {
			configurable: true,
			get: () => ({ baseVal: { value: width } }),
		});
	}
}

export function unsizeSvgs() {
	delete SVGSVGElement.prototype.width;
	delete SVGSVGElement.prototype.height;
}

//	the zoom bar of a chart narrowed as a user does with the keyboard: its
//	start traveller that many steps to the right, its end traveller that many
//	to the left, a row of the chart each
export function narrowBrush(container, { start = 0, end = 0 }) {
	const [first, last] = container.querySelectorAll(".recharts-brush-traveller");
	for (let i = 0; i < start; i++) {
		fireEvent.keyDown(first, { key: "ArrowRight" });
	}
	for (let i = 0; i < end; i++) {
		fireEvent.keyDown(last, { key: "ArrowLeft" });
	}
}

//	the start traveller dragged onto the end one with the mouse - the keyboard
//	stops a traveller one step before the other, a drag does not
export function closeBrush(container) {
	const [first, last] = container.querySelectorAll(".recharts-brush-traveller");
	const at = (traveller) => Number(traveller.querySelector("rect").getAttribute("x"));
	//	jsdom reads pageX off clientX, and recharts reads pageX
	fireEvent.mouseDown(first, { clientX: at(first) });
	fireEvent.mouseMove(window, { clientX: at(last) });
	fireEvent.mouseUp(window);
}

//	the sectors in the order drawn, with ring radius and angles in degrees,
//	counted anticlockwise from three o'clock round the centre
export function sectorsOf(container) {
	return [...container.querySelectorAll(".recharts-sunburst g[aria-label]")].map((g) => {
		const path = g.querySelector("path.recharts-sector");
		const cx = Number(path.getAttribute("cx"));
		const cy = Number(path.getAttribute("cy"));
		const m = path.getAttribute("d").replace(/\s+/g, " ")
			.match(/M ([\d.e-]+),([\d.e-]+) A ([\d.e-]+),[\d.e-]+,0, \d,\d, ([\d.e-]+),([\d.e-]+)/);
		const angle = (x, y) => (Math.atan2(cy - Number(y), Number(x) - cx) * 180 / Math.PI + 360) % 360;
		const start = angle(m[1], m[2]);
		let end = angle(m[4], m[5]);
		if (end <= start + 1e-6) {
			end += 360;
		}
		return { name: g.getAttribute("aria-label"), fill: path.getAttribute("fill"), outer: Number(m[3]), start, end, path };
	});
}
