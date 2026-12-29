import { useCallback, useEffect, useState } from 'react';
import { SunburstChart, Tooltip } from 'recharts';
import usePicture, { PictureHeading, Pictured } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import { logError } from '../log';
import { fileName } from '../tabs';

//	the detailed design as three rings
//
//	subsystem, then the components it was cut into, then the units of each. A
//	treemap stood here and showed two of the three: it had no room for the
//	subsystem, and the components of every subsystem carried the same ten names,
//	so they arrived as ten tiles instead of forty.
//
//	The angle of a segment is how many SWE.3 requirements were written for it -
//	or, with TP, TC or TR chosen, how many of their tests were written or run -
//	and a ring adds up to the ring inside it: a component is the sum of its
//	units, because a requirement names both and is counted under each, and a
//	test under the requirement it was written for.
//
//	The colour is how far along the thing is. For requirements and testcases
//	as a share: red while more than a twentieth is still in draft, green once
//	more than nineteen of twenty are approved, amber in between. For
//	results stricter: red as soon as one has failed, green only when all have
//	passed. The reporter decides that and hands the state down - see
//	stateOfComponent there.
const colors = {
  draft: '#ff6347',
  review: '#FAF884',
  approved: 'green',
  passed: 'green',
  failed: '#ff6347',
  //	the change of the code, as the code tab's chart colours it
  new: '#ff6347',
  changed: '#FAF884',
  unchanged: 'green',
  //	no longer wanted, grey as in the chart of the requirements tab
  obsolete: '#adb5bd',
};

//	the states as text on white, where the amber of a segment is unreadable
const textColors = { ...colors, review: '#b8ae00', changed: '#b8ae00' };

//	what each of the chart's R, SC, TP, TC and TR counts, and how it is coloured
//
//	The states in the order they are worked through, which is the order the
//	reporter's Text names them in. The legend says the rule of each colour.
const counts = {
  R: {
    noun: 'requirements', states: ['draft', 'review', 'approved', 'obsolete'],
    legend: [['draft', 'more than 5% draft'], ['review', 'in between'], ['approved', 'more than 95% approved']],
  },
  SC: {
    noun: 'code', states: ['new', 'changed', 'unchanged'],
    legend: [['new', 'more than 5% new'], ['changed', 'in between'], ['unchanged', 'more than 95% unchanged']],
  },
  //	a test procedure is code, and counted as code since 2026-11-16
  TP: {
    noun: 'test procedures', states: ['new', 'changed', 'unchanged'],
    legend: [['new', 'more than 5% new'], ['changed', 'in between'], ['unchanged', 'more than 95% unchanged']],
  },
  TC: {
    noun: 'test cases', states: ['draft', 'review', 'approved', 'obsolete'],
    legend: [['draft', 'more than 5% draft'], ['review', 'in between'], ['approved', 'more than 95% approved']],
  },
  TR: {
    noun: 'test results', states: ['failed', 'passed'],
    legend: [['failed', 'a result failed'], ['passed', 'every result passed']],
  },
};

//	a ring for the subsystem, which has no state of its own
const subsystemColor = '#bab0ac';

function EmptyChart({ text }) {
  return (
    <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>
  );
}

//	the tooltip of a sunburst gets the node itself
//
//	SunburstChart passes payload: [activeNode], so payload[0] is the node and
//	not a series entry with the row under .payload. It also looks the position
//	up by the node's name, so two nodes of the same name would draw the tooltip
//	of one over the other - which the names cannot do any more: a component is
//	component-<rproject>-<subsystem>-<n> and carries where it belongs.
function CustomTooltip({ active, payload, count }) {

  if (!active || !payload || payload.length === 0) {
    return null;
  }

  const node = payload[0];
  if (!node || !node.name) {
    return null;
  }

  return (
    <div style={{ background: '#fff', border: '1px solid #999', padding: '0.5rem' }}>
      <div><b>{node.name}</b></div>
      <div style={{ color: '#6c757d' }}>{node.kind}</div>
      {node.mstatus ? <div>status: {node.mstatus}</div> : null}
      {node.kind === 'subsystem' ? null : count.states.map((state) => (
        <div key={state} style={{ color: textColors[state] }}>{state}: {(node.states || {})[state] || 0}</div>
      ))}
      <div style={{ color: '#6c757d' }}>{count.noun}: {node.value}</div>
    </div>
  );
}

/** @implements SR_40@1.2.1, SR_47@2.2.1, SR_59@1.2.1, SR_86@1.1.1 */
export default function ChartComponents({ rows, counted, level, onSaver, scope }) {

  //	what these rows count - the kind they were loaded for, see componentsKind
  const count = counts[counted] || counts.R;

  //	which subsystem is open, or null for all of them
  //
  //	Four subsystems with ten components and a hundred units each is 440
  //	segments in the outer ring, and the names do not fit in them. Opening one
  //	subsystem draws its own three rings, which is where a unit becomes
  //	readable. The hooks are called before any early return, or React sees a
  //	different number of them between renders.
  const [opened, setOpened] = useState(null);

  //	the chart as a png - our own div, since useCurrentPng wants
  //	ref.current.parentElement and a recharts ref is not a DOM node
  const pictured = usePicture();
  const getPng = pictured.take;
  const save = useCallback(async () => {
    const png = await getPng();
    if (!png) {
      logError('the chart gave no image - is the ref on a DOM node?');
      return;
    }
    // @implements SR_94@3.1.1
    FileSaver.saveAs(png, fileName('components', '', 'png'));
  }, [getPng]);

  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  const data = Array.isArray(rows) ? rows : [];
  if (data.length === 0) {
    return <EmptyChart text="no components - press the magnifier" />;
  }

  //	the units of each component, by the link the reporter hands down
  //
  //	Not by cutting the name at a dash: parent says it, and a convention in a
  //	name is what nothing checks.
  const unitsOf = new Map();
  data.forEach((r) => {
    if (r.category !== 'unit' || !r.parent) {
      return;
    }
    if (!unitsOf.has(r.parent)) {
      unitsOf.set(r.parent, []);
    }
    unitsOf.get(r.parent).push(r);
  });

  //	subsystem -> its components
  const componentsOf = new Map();
  data.forEach((r) => {
    if (r.category === 'unit') {
      return;
    }
    const subsystem = r.subsystem || 'no subsystem';
    if (!componentsOf.has(subsystem)) {
      componentsOf.set(subsystem, []);
    }
    componentsOf.get(subsystem).push(r);
  });

  //	a segment of angle zero draws nothing and takes its tooltip with it, so a
  //	unit nobody has written for is left out - the table beside this is where
  //	an empty one is visible
  const nodeOf = (r, kind, children) => ({
    name: r.name,
    kind,
    value: r.total || 0,
    states: r.states || {},
    mstatus: r.mstatus,
    fill: colors[r.mstatus] || '#c8c8c8',
    ...(children && children.length > 0 ? { children } : {}),
  });

  const subsystems = [...componentsOf.keys()]
    .filter((s) => !opened || s === opened)
    .sort()
    .map((subsystem) => {
      const components = componentsOf.get(subsystem)
        .filter((c) => (c.total || 0) > 0)
        .map((c) => nodeOf(c, 'component',
          (unitsOf.get(c.name) || [])
            .filter((u) => (u.total || 0) > 0)
            .map((u) => nodeOf(u, 'unit'))));

      return {
        name: subsystem,
        kind: 'subsystem',
        value: components.reduce((sum, c) => sum + c.value, 0),
        fill: subsystemColor,
        children: components,
      };
    })
    .filter((s) => s.value > 0);

  if (subsystems.length === 0) {
    return <EmptyChart text={'the components hold no ' + count.noun} />;
  }

  //	the root carries the total, because the chart scales the first ring
  //	against it: rScale maps [0, root.value] onto the full turn
  const tree = {
    name: 'components',
    kind: 'all',
    value: subsystems.reduce((sum, s) => sum + s.value, 0),
    fill: '#ffffff',
    children: subsystems,
  };

  //	a square, and not a ResponsiveContainer: SunburstChart takes width and
  //	height as numbers and draws into a div of its own
  const size = 720;

  const drawing = (picture) => (
    <>
      {picture && <PictureHeading scope={scope} />}
      <ChartTitle>{level ? level + ' - ' : ''}the detailed design: subsystem, its components, their units - {count.noun}</ChartTitle>

      {/*	where we are, and the way back */}
      <div style={{ padding: '0.3rem 1rem', fontSize: '0.95rem' }}>
        <span
          onClick={() => setOpened(null)}
          style={{ cursor: opened ? 'pointer' : 'default', color: opened ? '#0d6efd' : '#212529' }}
        >
          all subsystems
        </span>
        {opened ? <span> &rsaquo; {opened} <span style={{ color: '#6c757d' }}>(click to go back)</span></span> : null}
      </div>

      <div style={{ display: 'flex', justifyContent: 'center' }}>
        <SunburstChart
          data={tree}
          width={size}
          height={size}
          innerRadius={60}
          outerRadius={size / 2 - 10}
          ringPadding={3}
          textOptions={{ fill: '#000', fontSize: '9px', pointerEvents: 'none' }}
          onClick={(node) => {
            //	only a subsystem opens, and only from the whole picture
            if (!opened && node && node.kind === 'subsystem') {
              setOpened(node.name);
            }
          }}
        >
          <Tooltip content={<CustomTooltip count={count} />} />
        </SunburstChart>
      </div>

      {/*	the legend: recharts has none for a sunburst, and the colours are the
          whole point of the picture */}
      <div style={{ display: 'flex', gap: '1.5rem', padding: '0.5rem 1rem', fontSize: '0.9rem' }}>
        {count.legend.map(([state, rule]) => (
          <span key={state}><span style={{ background: colors[state], padding: '0 0.8rem', marginRight: '0.4rem' }} />{rule}</span>
        ))}
        <span><span style={{ background: subsystemColor, padding: '0 0.8rem', marginRight: '0.4rem' }} />subsystem (inner ring)</span>
      </div>

    </>
  );

  return <Pictured picture={pictured} drawing={drawing} />;
}
