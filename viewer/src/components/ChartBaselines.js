import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  ResponsiveContainer, BarChart, Bar, XAxis, YAxis, LineChart,
  CartesianGrid, Tooltip, Legend, ReferenceLine, Brush,
} from 'recharts';
import usePicture, { PictureHeading, Pictured, animation } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import { logError } from '../log';
import { fileName } from '../tabs';

//	the baselines on a time axis
//
//	Each library is a span, so each is a bar from its start to its end, one row
//	per library of every subsystem. A table of dates says the same thing and
//	nobody can see it; here a library that runs past the end of its release, or
//	a gap where a subsystem delivered nothing, is a shape.
//
//	recharts has no range bar, so each row is two stacked segments: the days
//	before it starts, drawn in nothing, and the days it lasts.
//
//	The releases are not rows. They are the vertical lines the libraries are
//	read against, labelled along the top - the same picture ChartStates draws
//	beside this one, where the releases of the rproject run as lines across
//	the libraries of the lprojects. As rows they said how long a
//	release lasts and nothing about which library falls in which; as lines they
//	say the second, which is the question the chart is for.

const colors = {
  release: '#4e79a7',
  library: '#76b7b2',
};

function EmptyChart({ text }) {
  return <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>;
}

//	a date as a day number, so the axis can be a number line
function dayOf(date) {
  const t = Date.parse(date);
  return Number.isNaN(t) ? 0 : Math.round(t / 86400000);
}

function dateOf(day) {
  return new Date(day * 86400000).toISOString().slice(0, 10);
}

function CustomTooltip({ active, payload }) {

  if (!active || !payload || payload.length === 0) {
    return null;
  }

  const row = payload[0].payload;

  return (
    <div style={{ background: '#fff', border: '1px solid #999', padding: '0.5rem' }}>
      <div><b>{row.name}</b></div>
      <div>{row.category} of {row.project}</div>
      <div>{row.start_at} .. {row.end_at}</div>
      <div style={{ color: '#6c757d' }}>{row.days} days</div>
      {row.release ? <div style={{ color: '#6c757d' }}>in release {row.release}</div> : null}
    </div>
  );
}

/** @implements SR_17@1.2.1, SR_39@1.2.1, SR_47@2.2.1, SR_59@1.2.1 */
export default function ChartBaselines({ rows, onSaver, scope }) {

  //	the first and the last release of the span chosen, by name - null for
  //	all of them; a hook, so before any return
  const [span, setSpan] = useState(null);

  //	and the releases are the lines, in the order they began
  //
  //	The same array from one drawing to the next: the zoom bar over them
  //	starts from all of them again whenever its data is a new one, and
  //	every step on it draws this chart anew.
  const releases = useMemo(() => (Array.isArray(rows) ? rows : [])
    .filter((r) => r.category === 'release')
    .sort((a, b) => String(a.start_at).localeCompare(String(b.start_at))), [rows]);

  //	what the bar chose, by the names of its two ends
  const chooseSpan = useCallback(({ startIndex, endIndex }) => setSpan({
    from: releases[startIndex].name, to: releases[endIndex].name }), [releases]);

  const pictured = usePicture();
  const getPng = pictured.take;
  const save = useCallback(async () => {
    const png = await getPng();
    if (!png) {
      logError('the chart gave no image - is the ref on a DOM node?');
      return;
    }
    // @implements SR_94@3.1.1
    FileSaver.saveAs(png, fileName('baselines', '', 'png'));
  }, [getPng]);

  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  const data = Array.isArray(rows) ? rows : [];
  if (data.length === 0) {
    return <EmptyChart text="no baselines - press the magnifier" />;
  }

  //	the libraries are the rows, each subsystem's in time
  const sorted = data
    .filter((r) => r.category !== 'release')
    .sort((a, b) => {
      if (a.project !== b.project) {
        return String(a.project).localeCompare(String(b.project));
      }
      return String(a.start_at).localeCompare(String(b.start_at));
    });


  if (sorted.length === 0) {
    return <EmptyChart text="no libraries among the baselines" />;
  }

  //	the length goes in under a name of its own
  //
  //	It used to go in under the category, so a library row carried
  //	library = 214 - and release = "R130", the name of the release it
  //	belongs to, which the tooltip reads. The release bar plotted that string,
  //	which is how every library grew a second box beside it, starting where the
  //	library ends. One name for two things, and a chart is happy to draw either.
  //	the zero of the axis is the earliest of everything drawn, releases
  //	included: a release that began before the first library would otherwise
  //	sit at a negative offset, off the left edge and silently gone
  const first = Math.min(...[...sorted, ...releases].map((r) => dayOf(r.start_at)));

  //	the span of releases chosen on the zoom bar below the chart
  //
  //	recharts' Brush cuts the rows of its chart, and the rows here are the
  //	libraries, a subsystem after the other - a span of them is a cut through
  //	the subsystems, not through time. So the bar has a chart of its own whose
  //	rows are the releases, in the order they began, and what it chooses sets
  //	the time axis of this one: from the start of the first release chosen to
  //	the end of the last, with the libraries that reach into that time.
  //
  //	A release without an end lasts until the next begins, the last one until
  //	the latest end drawn.
  const last = Math.max(...[...sorted, ...releases].map((r) => dayOf(r.end_at || r.start_at)));
  const endOf = (i) => releases[i].end_at ? dayOf(releases[i].end_at)
    : (i + 1 < releases.length ? dayOf(releases[i + 1].start_at) - 1 : last);
  const fromIndex = span ? releases.findIndex((r) => r.name === span.from) : -1;
  const toIndex = span ? releases.findIndex((r) => r.name === span.to) : -1;
  //	the picture shows the span chosen, as the screen does: its copy is drawn
  //	from the same span, only without the bar that chose it
  const narrowed = fromIndex >= 0 && toIndex >= fromIndex
    && (fromIndex > 0 || toIndex < releases.length - 1);
  const spanFrom = narrowed ? dayOf(releases[fromIndex].start_at) : first;
  const spanTo = narrowed ? endOf(toIndex) : last;
  const shown = sorted.filter((r) => dayOf(r.end_at) >= spanFrom && dayOf(r.start_at) <= spanTo);
  const chartData = shown.map((r) => {
    const from = dayOf(r.start_at);
    const to = dayOf(r.end_at);
    const days = Math.max(1, to - from + 1);
    return {
      ...r,
      before: from - first,
      days,
      spanLibrary: days,
    };
  });

  //	one row is 18px, and the picture grows with the data rather than
  //	squeezing two hundred libraries into six hundred pixels
  const height = Math.max(420, 80 + chartData.length * 18);

  const drawing = (picture) => (
    <>
      {picture && <PictureHeading scope={scope} />}
      <ChartTitle>libraries over time, against the releases they fall in</ChartTitle>

      {/*	the zoom bar over the releases, above the chart and not below it,
          keyed by them so that a new answer starts from all of them again

          Told the span it shows, and not left to keep it: recharts sets the
          bar back to its startIndex and endIndex - all of them, where none are
          given - whenever the width or the data of its chart change, and the
          width changes as the chart grows shorter with the span and the
          scroll bar of the page goes. The bar stood on every release again
          and the chart on the span chosen, and the next drag took it from
          there.

          Below the chart it moved: a narrower span has fewer libraries, the
          chart grows shorter with them, and the bar rose under the mouse in
          the middle of a drag. Above it, it stays where the title leaves it. */}
      {releases.length > 1 && !picture ? (
        <ResponsiveContainer width="100%" height={40} initialDimension={pictured.initial(picture)}>
          <LineChart key={releases.map((r) => r.name).join('|')} data={releases}
            margin={{ top: 5, right: 40, bottom: 5, left: 90 }}>
            <Brush dataKey="name" y={5} height={22} stroke="#8884d8"
              startIndex={narrowed ? fromIndex : 0}
              endIndex={narrowed ? toIndex : releases.length - 1}
              onChange={chooseSpan} />
          </LineChart>
        </ResponsiveContainer>
      ) : null}

      <ResponsiveContainer width="100%" height={height} initialDimension={pictured.initial(picture)}>
        {/*	the top margin is no longer for a heading - that is html above the
            chart now - but for the release names on the reference lines, which
            recharts draws at position "top" and which would otherwise be cut
            off against the edge. A jsx comment cannot stand between two
            attributes, which is where this one first went.

            The left margin is what the library names stand in, and the YAxis
            width has to fit inside it or recharts draws the two over each
            other. It was 160 and 150, which put the bars 160 pixels in, far to
            the right of the heading above them; 90 and 80 brings them back
            under it. A name wider than 80 pixels is cut off - the tooltip
            keeps it whole, and the two numbers are one line each. */}
        <BarChart data={chartData} layout="vertical"
          margin={{ top: 30, right: 40, bottom: 30, left: 90 }}>

          <CartesianGrid strokeDasharray="3 3" />
          <XAxis type="number" tickFormatter={(d) => dateOf(first + d)}
            domain={narrowed ? [spanFrom - first, spanTo - first + 1] : [0, 'auto']}
            allowDataOverflow={narrowed}
            label={{ value: 'date', position: 'insideBottomRight', offset: -5 }} />
          <YAxis type="category" dataKey="name" width={80} interval={0}
            tick={{ fontSize: 10 }} />
          <Tooltip content={<CustomTooltip />} />
          <Legend />

          {/*	the run-up, drawn in nothing, so the bar begins where the span
              does */}
          <Bar isAnimationActive={animation(picture)} dataKey="before" stackId="span" fill="transparent" legendType="none" />
          <Bar isAnimationActive={animation(picture)} dataKey="spanLibrary" stackId="span" name="library" fill={colors.library} />

          {/*	where a release begins, with its name along the top */}
          {releases.map((r) => (
            <ReferenceLine key={r.name} x={dayOf(r.start_at) - first}
              stroke={colors.release} strokeWidth={1}
              label={{ value: r.name, position: 'top', fill: colors.release, fontSize: 11 }} />
          ))}

        </BarChart>
      </ResponsiveContainer>
    </>
  );

  return <Pictured picture={pictured} drawing={drawing} />;
}
