import { useCallback, useEffect } from 'react';
import {
	ResponsiveContainer, AreaChart, Area, XAxis, YAxis,
	CartesianGrid, Tooltip, Legend, Brush,
} from 'recharts';
import usePicture, { PictureHeading, Pictured, animation } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import { fileName } from '../tabs';

//	how far the clauses of the norm are shown, release by release
//
//	The releases along the axis, and the clauses that are verified, addressed
//	and open stacked as areas over them - the table of each release, counted.
//	An area and not a bar, the user's call: the picture is how the share of
//	verified clauses grows from release to release. Since 2026-10-18.
const segments = [
	{ key: 'verified', colour: '#59a14f' },
	{ key: 'addressed', colour: '#edc948' },
	{ key: 'open', colour: '#e15759' },
];

function EmptyChart({ text }) {
	return <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>;
}

/** @implements SR_17@1.2.1, SR_32@1.2.1, SR_47@2.2.1, SR_59@1.2.1 */
export default function ChartCompliance({ rows, onSaver, scope }) {

	const pictured = usePicture();
  const getPng = pictured.take;
	const save = useCallback(async () => {
		const png = await getPng();
		if (png) {
			// @implements SR_94@3.1.1
			FileSaver.saveAs(png, fileName('compliance', '', 'png'));
		}
	}, [getPng]);

	useEffect(() => {
		if (onSaver) {
			onSaver(save);
		}
	}, [onSaver, save]);

	const data = Array.isArray(rows) ? rows : [];
	if (data.length === 0) {
		return <EmptyChart text="no clauses - press the magnifier" />;
	}

	const drawing = (picture) => (
		<>
		  {picture && <PictureHeading scope={scope} />}
			<ChartTitle>clauses of the standards per release, verified, addressed and open</ChartTitle>
			<ResponsiveContainer width="100%" height={660} initialDimension={pictured.initial(picture)}>
				<AreaChart data={data} margin={{ top: 30, right: 40, bottom: 80, left: 40 }}>
					<CartesianGrid strokeDasharray="3 3" />
					<XAxis dataKey="name" label={{ value: 'release', position: 'insideBottomRight', offset: -5 }} />
					<YAxis allowDecimals={false} label={{ value: 'clauses', angle: -90, position: 'insideLeft' }} />
					<Tooltip />
					<Legend />
					{/*	the span of releases shown, chosen on a zoom bar below the
						axis label - as the states chart has it, and placed the same */}
					{!picture && <Brush dataKey="name" y={595} height={22} stroke="#8884d8" />}
					{segments.map((segment) => (
						<Area isAnimationActive={animation(picture)} key={segment.key} type="monotone" stackId="clauses" dataKey={segment.key}
							name={segment.key} stroke={segment.colour} fill={segment.colour} fillOpacity={0.6} />
					))}
				</AreaChart>
			</ResponsiveContainer>
		</>
	);

	return <Pictured picture={pictured} drawing={drawing} />;
}
