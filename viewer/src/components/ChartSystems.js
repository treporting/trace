import { useCallback, useEffect, useState } from 'react';
import {
  ResponsiveContainer, BarChart, Bar, XAxis, YAxis,
  CartesianGrid, Tooltip, Legend, LabelList,
} from 'recharts';
import usePicture, { PictureHeading, Pictured, animation } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import CountedBy from './CountedBy';
import { logCountDomain } from './logAxis';
import { logError } from '../log';
import { fileName } from '../tabs';

//	what each store holds, at a glance
//
//	One bar per store, cut into the levels kept in it. The height is how many
//	artifacts are there altogether, so a store that should hold something and
//	holds nothing is a bar that is not drawn - which is the thing worth seeing.
//
//	The levels are the segments and not the bars: a level lives in one store,
//	so a stack per store reads as a list of what is in it, while a stack per
//	level would be one segment tall everywhere.

//	a colour per level, kept stable by walking the level names as they come
const palette = [
  '#4e79a7', '#f28e2b', '#e15759', '#76b7b2', '#59a14f',
  '#edc948', '#b07aa1', '#ff9da7', '#9c755f', '#bab0ac',
  '#86bcb6', '#d37295', '#a0cbe8', '#ffbe7d', '#8cd17d',
  '#f1ce63', '#d4a6c8', '#fabfd2', '#d7b5a6', '#79706e',
];

function EmptyChart({ text }) {
  return <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>;
}

function CustomTooltip({ active, payload, label }) {

  if (!active || !payload || payload.length === 0) {
    return null;
  }

  //	only the segments that are in this bar, biggest first
  const shown = payload
    .filter((p) => (p.value || 0) > 0)
    .sort((a, b) => b.value - a.value);

  const row = payload[0].payload;

  return (
    <div style={{ background: '#fff', border: '1px solid #999', padding: '0.5rem' }}>
      <div><b>{label}</b> &mdash; {row.category}</div>
      {shown.map((p) => (
        <div key={p.dataKey} style={{ color: p.color }}>{p.dataKey}: {p.value}</div>
      ))}
      <div style={{ color: '#6c757d' }}>together: {row.total}</div>
    </div>
  );
}

/** @implements SR_47@2.2.1, SR_59@1.2.1, SR_84@2.1.1 */
export default function ChartSystems({ rows, onSaver, scope }) {

  const pictured = usePicture();
  const [by, setBy] = useState('level');
  const getPng = pictured.take;
  const save = useCallback(async () => {
    const png = await getPng();
    if (!png) {
      logError('the chart gave no image - is the ref on a DOM node?');
      return;
    }
    // @implements SR_94@3.1.1
    FileSaver.saveAs(png, fileName('systems', '', 'png'));
  }, [getPng]);

  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  const data = Array.isArray(rows) ? rows : [];
  if (data.length === 0) {
    return <EmptyChart text="no systems - press the magnifier" />;
  }

  //	one row per store, one field per level it holds
  //	per level the counts the store has of each level, per category those of
  //	each category of the artifact - the category beside the name is the
  //	store's own, GITHUB or gel
  const levels = [];
  const chartData = data.map((store) => {
    const counts = by === 'category'
      ? (store.categories || []).map((c) => ({ level: c.category || '(no category)', count: c.count }))
      : (store.levels || []);
    const row = { name: store.name, category: store.category, total: 0 };
    counts.forEach((l) => {
      row[l.level] = l.count;
      row.total += l.count;
      if (!levels.includes(l.level)) {
        levels.push(l.level);
      }
    });
    return row;
  });

  const switched = <CountedBy by={by} onChange={setBy} />;
  if (levels.length === 0) {
    return <>{switched}<EmptyChart text="the stores hold nothing" /></>;
  }

  const drawing = (picture) => (
    <>
      {picture && <PictureHeading scope={scope} />}
      <ChartTitle>{by === 'category' ? 'artifacts per store, by their category'
        : 'artifacts per store, by the level that made them'}</ChartTitle>
      {!picture && switched}
      <ResponsiveContainer width="100%" height={620} initialDimension={pictured.initial(picture)}>
        {/*	top 30 for the label above the tallest bar

            The store name sits at position="top" on the stack, which draws it
            above the plot area and therefore into this margin. The y domain
            ends at the data maximum, so the tallest bar - s-3, which holds
            hundreds of thousands - reaches the top of the plot area exactly,
            and 10px left its name half cut off. ChartBaselines and ChartStates
            carry 30 for the same reason. */}
        <BarChart data={chartData} margin={{ top: 30, right: 40, bottom: 60, left: 40 }}>

          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="name" label={{ value: 'store', position: 'insideBottomRight', offset: -5 }} />
          {/*	logarithmic, because the stores differ by orders of magnitude:
              s-3 holds hundreds of thousands and s-7 a few hundred, and on a
              linear axis the small ones are a line at the foot of the picture
              that cannot be read at all.

              What it costs: the segments of a stack no longer add up by eye -
              a small one low in a bar takes more height than its share. The
              bars are for comparing stores with each other, not the parts of
              one bar; the tooltip carries the numbers. A store that holds
              nothing is still no bar, which is what this picture is for. */}
          <YAxis scale="log" domain={logCountDomain} allowDataOverflow
            label={{ value: 'artifacts (log)', angle: -90, position: 'insideLeft' }} />
          <Tooltip content={<CustomTooltip />} />
          <Legend />

          {levels.map((level, i) => (
            <Bar isAnimationActive={animation(picture)} key={level} stackId="store" dataKey={level} name={level}
              fill={palette[i % palette.length]} />
          ))}

          {/*	the tool on top of the bar, so the store is named twice: what it
              is called below and what it is above */}
          <Bar isAnimationActive={animation(picture)} dataKey="__none" stackId="store" fill="none" legendType="none">
            <LabelList dataKey="category" position="top" fill="#6c757d" fontSize={12} />
          </Bar>

        </BarChart>
      </ResponsiveContainer>
    </>
  );

  return <Pictured picture={pictured} drawing={drawing} />;
}
