import { useCallback, useEffect } from 'react';
import {
  ResponsiveContainer, BarChart, Bar, XAxis, YAxis,
  CartesianGrid, Tooltip, Legend,
} from 'recharts';
import usePicture, { PictureHeading, Pictured, animation } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import { palette as sequence } from './ChartSystems';
import { logCountDomain } from './logAxis';
import { logError } from '../log';
import { fileName } from '../tabs';

//	the artifacts of one delivery, by level and by store
//
//	One bar per level, cut into the stores its artifacts are kept in. Three
//	things are readable at once: which levels produced anything at all, how much
//	each produced, and whether a level is split across stores - which only the
//	test results of the rproject should be, one platform to SVN and the
//	other to a document management system.
//
//	The table beside it has the rows; this has the shape. A level that should be
//	there and is not is a bar that is missing from a row of bars, which the eye
//	finds and a table of five thousand lines does not.

const palette = {
  's-1': '#4e79a7',
  's-2': '#a0cbe8',
  's-3': '#59a14f',
  's-4': '#f28e2b',
  's-5': '#ffbe7d',
  's-6': '#e15759',
  's-7': '#b07aa1',
};
//	a store of no such name - a repository of extracted data - takes the next
//	colour of the systems chart's, in the order the stack draws the stores; it
//	was one grey for all of them, so three repositories read as one
//
// @implements SR_36@3.1.1
export function coloursOf(stores) {

  let next = 0;
  return Object.fromEntries(stores.map((store) => {
    if (palette[store]) {
      return [store, palette[store]];
    }
    return [store, sequence[next++ % sequence.length]];
  }));
}

function EmptyChart({ text }) {
  return <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>;
}

function CustomTooltip({ active, payload, label }) {

  if (!active || !payload || payload.length === 0) {
    return null;
  }

  const shown = payload.filter((p) => (p.value || 0) > 0);
  const row = payload[0].payload;

  return (
    <div style={{ background: '#fff', border: '1px solid #999', padding: '0.5rem' }}>
      <div><b>{label}</b> &mdash; {row.category}</div>
      {shown.map((p) => (
        <div key={p.dataKey} style={{ color: p.color }}>{p.dataKey}: {p.value}</div>
      ))}
      <div style={{ color: '#6c757d' }}>together: {row.total}</div>
      <div style={{ color: '#6c757d' }}>{row.modules} module(s), {row.baselines} baseline(s)</div>
    </div>
  );
}

//	the artifacts counted per level, or per category, split by the store each
//	is kept in
//
//	One row per level - or per category - that has any, with a count per
//	store; and the stores in the order the stack is drawn in. Apart from the
//	component so it can be held by a test without drawing a chart, which jsdom
//	cannot size.
//
// @implements SR_36@3.1.1
export function artifactsPerLevel(data, by = 'level') {

  //	counted per level or per category, split by the store each artifact is
  //	kept in
  const perLevel = new Map();
  const stores = [];
  data.forEach((a) => {
    const level = by === 'category' ? (a.category || '(no category)') : (a.level || '(no level)');
    const store = a.system || '(no store)';

    let row = perLevel.get(level);
    if (!row) {
      row = { name: level, category: a.category || '', total: 0, modules: new Set(), baselines: new Set() };
      perLevel.set(level, row);
    }
    row[store] = (row[store] || 0) + 1;
    row.total += 1;
    row.modules.add(a.module_id);
    row.baselines.add(a.baseline);

    if (!stores.includes(store)) {
      stores.push(store);
    }
  });
  stores.sort();

  //	the levels in the order the model builds them: requirements, then the
  //	tests of them - specified, then implemented - then the results
  //	the documents in the order the work makes them: what is asked, how it is
  //	tested, how it is run, what came out - since 2026-10-19 by the kind of
  //	document, see Category in generator/levels.go
  const order = { Requirement: 0, Testspecification: 1, Testprocedure: 2, Testreport: 3 };
  const chartData = [...perLevel.values()]
    .map((r) => ({ ...r, modules: r.modules.size, baselines: r.baselines.size }))
    .sort((a, b) => (
      (order[a.category] ?? 9) - (order[b.category] ?? 9)
      || String(a.name).localeCompare(String(b.name))
    ));

  return { chartData, stores };
}

/** @implements SR_36@3.1.1, SR_47@2.2.1, SR_59@1.2.1 */
export default function ChartArtifacts({ rows, onSaver, scope, by = 'level' }) {

  const pictured = usePicture();
  const getPng = pictured.take;
  const save = useCallback(async () => {
    const png = await getPng();
    if (!png) {
      logError('the chart gave no image - is the ref on a DOM node?');
      return;
    }
    // @implements SR_94@3.1.1
    FileSaver.saveAs(png, fileName('artifacts', '', 'png'));
  }, [getPng]);

  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  const data = Array.isArray(rows) ? rows : [];
  if (data.length === 0) {
    return <EmptyChart text="no artifacts - press the magnifier" />;
  }

  const { chartData, stores } = artifactsPerLevel(data, by);
  const colour = coloursOf(stores);

  const drawing = (picture) => (
    <>
      {picture && <PictureHeading scope={scope} />}
      <ChartTitle>artifacts per {by}, by the store they are kept in</ChartTitle>
      <ResponsiveContainer width="100%" height={620} initialDimension={pictured.initial(picture)}>
        <BarChart data={chartData} margin={{ top: 10, right: 40, bottom: 110, left: 40 }}>

          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="name" angle={-40} textAnchor="end" interval={0} height={100}
            tick={{ fontSize: 11 }} />
          {/*	logarithmic, for the reason ChartSystems gives: the levels differ
              by orders of magnitude, and on a linear axis the small ones are a
              line at the foot of the picture. The segments of a stack stop
              adding up by eye in exchange - the tooltip carries the numbers,
              and a level that holds nothing is still no bar. */}
          <YAxis scale="log" domain={logCountDomain} allowDataOverflow
            label={{ value: 'artifacts (log)', angle: -90, position: 'insideLeft' }} />
          <Tooltip content={<CustomTooltip />} />
          <Legend verticalAlign="top" />

          {stores.map((store) => (
            <Bar isAnimationActive={animation(picture)} key={store} stackId="level" dataKey={store} name={store}
              fill={colour[store]} />
          ))}

        </BarChart>
      </ResponsiveContainer>
    </>
  );

  return <Pictured picture={pictured} drawing={drawing} />;
}
