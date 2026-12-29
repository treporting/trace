import { useCallback, useEffect } from 'react';
import { SunburstChart, Tooltip } from 'recharts';
import usePicture, { PictureHeading, Pictured } from './usePicture';
import FileSaver from 'file-saver';
import ChartTitle from './ChartTitle';
import { logError } from '../log';
import { fileName } from '../tabs';

//	the projects of an organization as two rings
//
//	The rprojects inside, the lprojects each was cut into around them - the
//	split the table says with its childOf column, as the components tab draws
//	the split of an lproject into components and units. There is no time
//	in it, so it is rings and not an axis.
//
//	The angle is what the switch beside the view icons chooses: the baselines
//	of a project, or its artifacts - the two counts of the table beside it.
//	An rproject has baselines and artifacts of its own besides those of its
//	lprojects, so its segment is both together, and the ring around it leaves
//	its own share open: the gap after the last lproject is what the rproject
//	holds itself.
const colors = {
  rproject: '#bab0ac',
  lproject: '#4e79a7',
};

//	what the switch counts, and the word for it
export const projectCounts = [
  { key: 'baselines', label: 'baselines' },
  { key: 'artifacts', label: 'artifacts' },
];

function EmptyChart({ text }) {
  return (
    <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>
  );
}

//	the tooltip of a sunburst gets the node itself - see ChartComponents
function CustomTooltip({ active, payload, noun }) {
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
      <div style={{ color: '#6c757d' }}>{node.category}</div>
      <div>{noun}: {node.value}</div>
      {node.category === 'rproject'
        ? <div style={{ color: '#6c757d' }}>of its own: {node.own}</div>
        : null}
    </div>
  );
}

//	the rings as the chart draws them: each rproject with its own count and
//	its lprojects', the lprojects around it with theirs
//
//	An lproject whose rproject is not among the rows still gets one, of
//	nothing of its own, rather than being left out. A project counting nothing
//	is left out: a segment of angle zero draws nothing.
export function projectRings(rows, counted) {
  const data = Array.isArray(rows) ? rows : [];
  const count = (r) => Number(r[counted]) || 0;

  const rprojects = new Map();
  const rprojectOf = (name) => {
    if (!rprojects.has(name)) {
      rprojects.set(name, { name, own: 0, children: [] });
    }
    return rprojects.get(name);
  };
  data.forEach((r) => {
    if (r.category === 'rproject') {
      rprojectOf(r.name).own = count(r);
    }
  });
  data.forEach((r) => {
    if (r.category === 'lproject' && count(r) > 0) {
      rprojectOf(r.childOf || 'no rproject').children.push(
        { name: r.name, category: 'lproject', value: count(r), fill: colors.lproject });
    }
  });

  return [...rprojects.values()]
    .map((p) => ({
      name: p.name,
      category: 'rproject',
      own: p.own,
      value: p.own + p.children.reduce((sum, c) => sum + c.value, 0),
      fill: colors.rproject,
      ...(p.children.length > 0 ? { children: p.children } : {}),
    }))
    .filter((p) => p.value > 0);
}

/** @implements SR_26@1.2.1, SR_40@1.2.1, SR_47@2.2.1, SR_59@1.2.1, SR_94@3.1.1 */
export default function ChartProjects({ rows, counted = 'baselines', onSaver, scope }) {

  const noun = (projectCounts.find((c) => c.key === counted) || projectCounts[0]).label;

  //	the chart as a png - our own div, as on every chart here
  const pictured = usePicture();
  const getPng = pictured.take;
  const save = useCallback(async () => {
    const png = await getPng();
    if (!png) {
      logError('the chart gave no image - is the ref on a DOM node?');
      return;
    }
    FileSaver.saveAs(png, fileName('projects', '', 'png'));
  }, [getPng]);

  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  if (!Array.isArray(rows) || rows.length === 0) {
    return <EmptyChart text="no projects - press the magnifier" />;
  }

  const rings = projectRings(rows, counted);
  if (rings.length === 0) {
    return <EmptyChart text={'the projects hold no ' + noun} />;
  }

  //	the root carries the total, which the chart scales the first ring
  //	against - see ChartComponents
  const tree = {
    name: 'projects',
    category: 'all',
    value: rings.reduce((sum, p) => sum + p.value, 0),
    fill: '#ffffff',
    children: rings,
  };

  const size = 720;

  const drawing = (picture) => (
    <>
      {picture && <PictureHeading scope={scope} />}
      <ChartTitle>the projects: rproject, its lprojects - {noun}</ChartTitle>

      <div style={{ display: 'flex', justifyContent: 'center' }}>
        <SunburstChart
          data={tree}
          width={size}
          height={size}
          innerRadius={60}
          outerRadius={size / 2 - 10}
          ringPadding={3}
          textOptions={{ fill: '#000', fontSize: '9px', pointerEvents: 'none' }}
        >
          <Tooltip content={<CustomTooltip noun={noun} />} />
        </SunburstChart>
      </div>

      {/*	the legend: recharts has none for a sunburst */}
      <div style={{ display: 'flex', gap: '1.5rem', padding: '0.5rem 1rem', fontSize: '0.9rem' }}>
        <span><span style={{ background: colors.rproject, padding: '0 0.8rem', marginRight: '0.4rem' }} />rproject (inner ring), with its own {noun}</span>
        <span><span style={{ background: colors.lproject, padding: '0 0.8rem', marginRight: '0.4rem' }} />lproject</span>
      </div>

    </>
  );

  return <Pictured picture={pictured} drawing={drawing} />;
}
