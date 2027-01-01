import { useCallback, useEffect, useState } from 'react';
import {
  ResponsiveContainer, ComposedChart, Area, Line, XAxis, YAxis,
  CartesianGrid, Tooltip, Legend, Brush, ReferenceLine,
} from 'recharts';
import usePicture, { PictureHeading, Pictured, animation } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import { FilterAllLabel, filterChosen } from '../filters';
import { logError } from '../log';
import { fileName } from '../tabs';

//	the states of one level over the libraries it was delivered in
//
//	The same picture viewer-requirements and viewer-tests draw: a stacked area
//	over time, so the work maturing is a shape rather than a table to read. The
//	x axis is time, each point at the date of its library, release or day and
//	labelled with its name: two libraries a day apart lie close, two a month
//	apart far. It was one step per entry until 2027-01-01, which drew both
//	gaps alike.
//
//	Which bands are drawn follows the data: a requirement level fills draft,
//	review and approved, a testcase level the same - stable until
//	2026-11-14 - a testresult level failed and passed. Drawing all of them
//	would put five empty bands under every picture.

const bands = [
  { key: 'draft', name: 'draft', color: '#ff6347' },
  { key: 'review', name: 'review', color: '#FAF884' },
  { key: 'approved', name: 'approved', color: 'green' },
  { key: 'failed', name: 'failed', color: '#ff6347' },
  { key: 'passed', name: 'passed', color: 'green' },
  //	the change of a function against the library before - the code tab
  //
  //	In the colours of the states above, the user's call of 2026-11-11: new
  //	as draft, changed as review, unchanged as approved.
  { key: 'new', name: 'new', color: '#ff6347' },
  { key: 'changed', name: 'changed', color: '#FAF884' },
  { key: 'unchanged', name: 'unchanged', color: 'green' },
  //	a requirement or a test no longer wanted, on top in grey - the user's
  //	call of 2026-11-14: the chart shows it, so together is what it draws
  { key: 'obsolete', name: 'obsolete', color: '#adb5bd' },
];

//	the coverage of the code, in percent of what was measured
//
//	The function coverage is the share of the measured functions the tests
//	call, the statement coverage the share of their statements the tests run.
//	A library the reporter answers no counts for gets null, and a line draws
//	no point there rather than one at 0, which would read as measured and
//	not covered.
const coverageLines = [
  { key: 'functionCoverage', name: 'function coverage', color: '#0d6efd' },
  { key: 'statementCoverage', name: 'statement coverage', color: '#6f42c1' },
];

function percentOf(part, whole) {
  return typeof part === 'number' && typeof whole === 'number' && whole > 0
    ? (100 * part) / whole : null;
}

//	a day as yy-mm-dd, which is what the axis reads
//
//	The reporter answers a day of the view over time under every lproject as
//	yyyy-mm-dd, of kind "day", since 2026-12-29; the century says nothing on
//	an axis of days that lie weeks apart.
//
// @implements SR_10@4.1.1
function labelled(row) {
  return row.kind === 'day' && typeof row.name === 'string' && row.name.length === 'yyyy-mm-dd'.length
    ? { ...row, name: row.name.slice('yy'.length) } : row;
}

//	the moment an entry stands for on the time axis, in milliseconds
//
//	Its end: a library or a release is counted as it was delivered, and a day
//	starts and ends on itself. The reporter answers a date, or a date and a
//	time without a zone; both are read as UTC, so a date and a time on the same
//	day do not lie apart by the zone of the browser.
//
// @implements SR_10@4.1.1
function placed(row) {
  const end = typeof row.end_at === 'string' ? row.end_at : '';
  const utc = end.length === 'yyyy-mm-dd'.length ? end + 'T00:00:00Z'
    : /[zZ]|[+-]\d\d:\d\d$/.test(end) ? end : end + 'Z';
  return { ...row, at: Date.parse(utc) };
}

function withCoverage(row) {
  return {
    ...row,
    functionCoverage: percentOf(row.coverage_functions_called, row.coverage_functions),
    statementCoverage: percentOf(row.coverage_statements_run, row.coverage_statements),
  };
}

function EmptyChart({ text }) {
  return (
    <div style={{ padding: '2rem', textAlign: 'center', color: '#6c757d' }}>
      {text}
    </div>
  );
}

function CustomTooltip({ active, payload }) {
  if (!active || !payload || payload.length === 0) {
    return null;
  }
  const row = payload[0].payload;
  return (
    <div style={{ background: '#fff', border: '1px solid #dee2e6', padding: '6px 10px', fontSize: '0.8rem' }}>
      <div><b>{row.name}</b></div>
      <div>{row.start_at} .. {row.end_at}</div>
      <div style={{ color: '#6c757d' }}>{row.kind === 'library' ? row.release : row.kind}</div>
      {payload.filter((p) => p.value !== null && p.value !== undefined).map((p) => (
        <div key={p.dataKey} style={{ color: p.color }}>
          {p.name}: {p.unit === '%' ? `${p.value.toFixed(1)} %` : p.value}
        </div>
      ))}
      <div style={{ color: '#6c757d' }}>together: {row.total}</div>
    </div>
  );
}

/** @implements SR_10@4.1.1, SR_12@2.1.1, SR_17@1.2.1, SR_47@2.2.1, SR_59@1.2.1, SR_98@2.1.1 */
export default function ChartStates({ rows, column, onSaver, scope, tab = 'requirements',
  chosenFeature = '*', chosenPriority = '*', chosenSafety = '*' }) {

  //	the chart as a png
  //
  //	useGenerateImage, through usePicture, and a div of our own, not
  //	useCurrentPng on the chart.
  //	useCurrentPng reaches for ref.current.parentElement, so its ref has to
  //	land on a DOM node; on a recharts chart it lands on the component, that
  //	reads as undefined, and the hook then returns no image at all - no
  //	error, no file, nothing in the console. A div we hold ourselves is a
  //	DOM node whatever recharts does with refs.
  //
  //	The hooks are called before any early return, or React sees a different
  //	number of them between renders.
  //	the column the chart is of: its name is what is shown, its kind what the
  //	chart is about. Not passed yet while /configuration has not answered.
  const level = column ? column.name : '';
  const kind = column ? column.kind : '';

  const pictured = usePicture();
  const getPng = pictured.take;
  const save = useCallback(async () => {
    const png = await getPng();
    if (!png) {
      logError('the chart gave no image - is the ref on a DOM node?');
      return;
    }
    //	named after the tab and the level, as its csv is
    //
    // @implements SR_94@3.1.1
    FileSaver.saveAs(png, fileName(tab, level, 'png'));
  }, [getPng, level, tab]);

  //	the toolbar's download button saves it
  //
  //	Handed up rather than driven down: viewer-requirements passes an
  //	isDownloading flag the other way and keeps two more pieces of state to
  //	stop a re-render saving the file twice. The button asks for the picture
  //	instead, and the table beside it goes on asking the api for csv.
  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  //	the span the zoom bar leaves, as the indices of its first and last entry
  //
  //	The ticks of the time axis are the entries themselves, and recharts
  //	draws every tick it is given, also those the zoom bar has cut away. So
  //	the span is kept here and the ticks are taken from it. Kept with the rows
  //	it was chosen on: new rows start the bar over the whole way again. A
  //	saved picture has no bar and shows the whole way.
  const [span, setSpan] = useState(null);

  const data = (Array.isArray(rows) ? rows : []).map(withCoverage).map(labelled).map(placed);
  if (data.length === 0) {
    return <EmptyChart text="no data to show - press the magnifier" />;
  }

  //	only the bands this level actually fills
  const shown = bands.filter((b) => data.some((z) => (z[b.key] || 0) > 0));
  if (shown.length === 0) {
    return <EmptyChart text={`nothing of level ${level} carries a state`} />;
  }

  //	the two lines of the coverage, where any library has some measured
  const covered = data.some((row) => row.functionCoverage !== null || row.statementCoverage !== null);

  //	where a release begins
  //
  //	The x axis is the time of the libraries, and the releases of the
  //	rproject run beside it - a library belongs to the
  //	release its dates fall in. A line at the first library of each release
  //	says where one ended and the next began, which the library names alone do
  //	not: l-2 and l-3 look alike and lie four months apart.
  //
  //	Not the first entry of all: there is no boundary before the picture
  //	starts.
  // @implements SR_93@1.1.1
  const releaseStarts = data
    .map((row, i) => (i > 0 && row.release && row.release !== data[i - 1].release ? row : null))
    .filter(Boolean);

  //	what the chart is of, read off the column's kind and not passed in
  //
  //	The kind the server read off the key, the same one TypesOfKey reads in
  //	storage. It was " TR" and " TC" found in the name until
  //	2026-10-15, which said nothing about a TP or TC column and nothing about
  //	a project that names its levels otherwise. Read off the column here so
  //	the heading cannot come to name one thing while the column is another -
  //	which a second prop, set at the caller, could.
  //
  //	The specification and the implementation apart since 2026-10-15, when
  //	the tests tab began to show both: one word for the two said nothing
  //	about which the picture is of.
  const subject =
    kind === 'testresult' ? 'test results'
      : kind === 'testprocedure' ? 'test procedures'
        : kind === 'testcase' ? 'test cases'
          : kind === 'hazard' ? 'hazards'
            : kind === 'implementation' ? 'code'
              : 'requirements';

  //	a selection as the band shows it, not as the wire carries it
  //
  //	feature sends the empty string for "every one of them" -
  //	the routes read `feature != ""` and let everything through - while
  //	priority sends the star itself, which filters.js carries as a decision
  //	of its own. So the heading printed nothing for two of the three where
  //	the select beside it showed a star. filterChosen knows both spellings;
  //	asking it here keeps the one answer in the one place.
  const reads = (value) => (filterChosen(value) ? value : FilterAllLabel);

  //	the name a tick of the time axis is labelled with
  //
  //	A tick stands at the moment of an entry and reads its name. Two entries of
  //	the same moment share one tick, which reads the first of them.
  const nameAt = new Map();
  data.forEach((row) => { if (!nameAt.has(row.at)) { nameAt.set(row.at, row.name); } });
  const kept = span !== null && span.rows === rows;
  const spanned = kept ? data.slice(span.start, span.end + 1) : data;

  const drawing = (picture) => (
    <>
      {picture && <PictureHeading scope={scope} />}
      <ChartTitle>
        status for {subject} level=<b>'{level}'</b>{' '}
        over {data[0].kind === 'library' ? 'libraries' : data[0].kind === 'day' ? 'days' : 'releases'}{' '}
        {/*	and the three selects of the band, which narrowed what is drawn

          function left on 2026-11-29 with its select: the three tabs this
          chart is drawn on neither offer nor send it.

          The picture is of what those three left, and a saved png carries no
          band to say which they were. "*" where one narrows nothing, because
          that is what the select says and a heading that leaves it out reads
          as though the question had not been asked. */}
        for feature=<b>'{reads(chosenFeature)}'</b>,{' '}
        priority=<b>'{reads(chosenPriority)}'</b> and safety=<b>'{reads(chosenSafety)}'</b>
      </ChartTitle>
      <ResponsiveContainer width="100%" height={660} initialDimension={pictured.initial(picture)}>
        <ComposedChart data={data} margin={{ top: 30, right: 40, bottom: 80, left: 20 }}>

          <CartesianGrid strokeDasharray="3 3" />
          {/*	the full name, upright, and as many of them as fit

            It was cut at the last dot, which read as l-7 for the
            o-1.rp-1.lp-1.l-7 of the time and as nothing useful outside the
            generated data: a real library's name does not end in its own
            number. A library was called v1.24.31.1 from 2026-10-11, so the
            same cut read as "1" on every bar. The whole name goes on the
            axis.

            No interval of our own: recharts measures the labels and drops as
            many as it must. interval={0} would draw every one of them and let
            them overlap into a grey band. */}
          <XAxis
            dataKey="at"
            type="number"
            scale="time"
            domain={['dataMin', 'dataMax']}
            ticks={(picture ? data : spanned).map((row) => row.at)}
            tickFormatter={(at) => nameAt.get(at)}
            tick={{ fontSize: 10 }}
            label={{ value: data[0].kind, position: 'insideBottomRight', offset: -5 }}
          />
          <YAxis label={{ value: 'count', angle: -90, position: 'insideLeft' }} />
          {covered && (
            <YAxis yAxisId="percent" orientation="right" domain={[0, 100]} unit="%"
              label={{ value: 'coverage', angle: 90, position: 'insideRight' }} />
          )}
          <Tooltip content={<CustomTooltip />} />
          <Legend />
          {/*	the zoom bar below the axis label, not on top of it

            recharts puts a Brush at the foot of the drawing area, which is
            where the label of the x axis sits. The bottom margin makes room
            for both and y puts the bar underneath. */}
          {!picture && <Brush dataKey="name" y={595} height={22} stroke="#8884d8"
            startIndex={kept ? span.start : 0} endIndex={kept ? span.end : data.length - 1}
            onChange={({ startIndex, endIndex }) => setSpan({ rows, start: startIndex, end: endIndex })} />}

              {releaseStarts.map((row) => (
                <ReferenceLine key={row.name} x={row.at} stroke="blue" strokeWidth={1}
                  label={{ value: row.release, position: 'top', fill: 'blue', fontSize: 11 }} />
              ))}

          {shown.map((b) => (
            <Area isAnimationActive={animation(picture)} key={b.key} stackId="state" dataKey={b.key} name={b.name}
              stroke={b.color} fill={b.color} />
          ))}

          {covered && coverageLines.map((l) => (
            <Line isAnimationActive={animation(picture)} key={l.key} yAxisId="percent" dataKey={l.key} name={l.name} unit="%"
              stroke={l.color} strokeWidth={2} dot={{ r: 3 }} connectNulls={false} />
          ))}

        </ComposedChart>
      </ResponsiveContainer>
    </>
  );

  return <Pictured picture={pictured} drawing={drawing} />;
}
