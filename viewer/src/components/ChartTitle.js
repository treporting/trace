
//	the heading of a chart
//
//	It was an SVG <text x={80} y={24} textAnchor="start"> in four of the six
//	charts, and the other two carried none. Four copies of a coordinate that
//	depended on each chart's own top margin without saying so, and a heading
//	that ran off the right edge instead of wrapping, because svg text does not
//	wrap.
//
//	Html, above the chart and inside the div the png is taken from, so it still
//	travels into the saved picture: recharts-to-png draws the whole element the
//	ref sits on, which is why the legend of the sunburst comes out too.
//
//	indent is where the chart's own content begins, so the heading lines up with
//	it rather than with the edge of the page. 80 is the old x=80 and holds for a
//	chart laid out the usual way: its left margin of 20 to 40 plus the 60 recharts
//	gives a YAxis it is not told the width of.
//
//	No chart passes one today. ChartBaselines looked wrong and it was the chart
//	that was out of place, not the heading: laid out sideways, it reserved 160
//	pixels for its names and put the bars that far in. It moved, not the
//	heading - see the margin there.
const style = (indent) => ({
	padding: '0.6rem 1rem 0.2rem ' + indent + 'px',
	fontSize: '0.95rem',
	color: '#212529',
});

/** @implements SR_59@1.2.1 */
export default function ChartTitle({ children, indent = 80 }) {
	return <div style={style(indent)}>{children}</div>;
}
