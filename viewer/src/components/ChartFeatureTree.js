import { useCallback, useEffect } from 'react';
import { OverlayTrigger, Tooltip } from 'react-bootstrap';
import Tree from 'react-d3-tree';
import * as print from 'save-svg-as-png';
import { headingOf } from './usePicture';
import ChartTitle from './ChartTitle';
import { logWarning } from '../log';
import { codeKinds, fileName } from '../tabs';

//	the requirements of one feature as a tree
//
//	The picture app-requirements draws, moved here so both pages have one copy
//	of it. A feature starts at SYS.1 and reaches down through the levels, and a
//	tree is the only shape that shows where a branch stops - a requirement that
//	nothing below it implements is a leaf where its neighbours have children.
//
//	A node is coloured by its status, in the colours the rest of the page uses
//	for a status - draft red, review yellow, approved green, and the two a test
//	carries beside them. Grey where the node has none.
//
//	It used to be coloured by the feature: green for the one asked for, blue for
//	another. That answer is still there and did not need a colour of its own -
//	the nodes carrying another feature write its name beside them, and that is
//	the rarer case. The status is on every node and is what a reader walks the
//	tree for.

//	the colours of a status, as ChartStates and ChartComponents use them
const colors = {
  draft: '#ff6347',
  review: '#FAF884',
  approved: 'green',
  failed: '#ff6347',
  passed: 'green',
  //	the change of the code against the library before, in the colours of
  //	the states above as ChartStates draws them: new as draft, changed as
  //	review, unchanged as approved
  new: '#ff6347',
  changed: '#FAF884',
  unchanged: 'green',
};

//	what hangs below a node of the tree: the requirements below a
//	requirement, the source code that implements it, and the object code
//	built from a source code
//
//	The reporter answers the object code under the source code it is built
//	from (builtInto), and that under the requirement (implementedBy), so
//	the tree reaches below the requirements to the code, each with its state.
//
// @implements SR_85@4.1.1
export function childrenOf(data) {
  return [...(data.parentOf ?? []), ...(data.implementedBy ?? []), ...(data.builtInto ?? [])];
}

//	the kind of code a node is - "SC" or "OC" - and undefined for a
//	requirement, by the column of the head its level is
function codeKindOf(data) {
  return codeKinds.find((k) => k.key === data.level)?.kind;
}

//	the name a node is drawn with
//
//	A requirement by its key. The code by its function: the key of the code
//	is the file and the function, e.g. sbom/create/originals.go@OriginalYAML,
//	and is longer than the distance between the levels, so the name of a
//	source code ran into the object code below it. The object code also by
//	the program it is built into, its module_id: one function is built into
//	more than one program, and each is an object code of its own below the
//	same source code. The whole key is in the tooltip.
//
// @implements SR_85@4.1.1
export function nameOf(data) {
  const key = data.name || data.object_key || data.level || '';
  const kind = codeKindOf(data);
  if (kind === undefined) {
    return key;
  }
  const at = key.lastIndexOf('@');
  const name = at < 0 ? key : key.substring(at + 1);
  return kind === 'OC' && data.module_id ? `${name} (${data.module_id})` : name;
}

//	the text of the tooltip of a node: of a requirement its text, of the code
//	its whole key - the text of a source code is all of its lines
function tooltipOf(nodeDatum) {
  const data = nodeDatum.data;
  if (codeKindOf(data) !== undefined) {
    return data.object_key || nodeDatum.name;
  }
  return data.object_text || data.object_key || nodeDatum.name;
}

const separation = {
  nonSiblings: 0.2,
  siblings: 0.2,
};

const nodeSize = {
  x: 200,
  y: 200,
};

//	one node: a circle, its name, and its features where the one chosen is not
//	among them
const renderNode = ({ nodeDatum, toggleNode, foreignObjectProps }) => {
  const others = otherFeatures(nodeDatum.data, foreignObjectProps.selectedFeature);
  return (
  <g>

    <circle r="10" onClick={toggleNode}
      fill={colors[nodeDatum.data.mstatus] || colors[nodeDatum.data.status] || 'gray'} />

    <OverlayTrigger placement="bottom" delay={{ show: 400, hide: 100 }} overlay={
      <Tooltip id={`tooltip-${nodeDatum.name}`} width="450px">
        {tooltipOf(nodeDatum)}
      </Tooltip>
    }>
      <text className="rd3t-label__title" x="20" y="4" fill="black">
        {nodeDatum.name}
      </text>
    </OverlayTrigger>

    {others === null
      ? null
      : (
        <text className="rd3t-label__title" x="20" dy="20" fill="blue">
          {others.length <= 15 ? others : others.substring(0, 15) + '..'}
        </text>
      )}

  </g>
  );
};

//	the features a node belongs to: the mapped value, its own or what it took
//	from its parents - the original holds only what its author wrote, since
//	2026-12-03; the root the tree hangs from carries the chosen feature alone
export function featureOf(data) {
  return data.mfeature ?? data.feature;
}

//	the features written beside a node: those it carries, where the feature
//	chosen is not among them - null where it is, or where it carries none
//
//	The field holds one feature per line, as the reporter writes every list.
//	Each is compared whole: a part of a line matched before, and a node of
//	feature-10 was taken to carry feature-1 and showed nothing.
//
// @implements SR_85@4.1.1
export function otherFeatures(data, chosen) {
  const features = String(featureOf(data) ?? '').split('\n').map((f) => f.trim()).filter((f) => f !== '');
  if (features.length === 0 || features.includes(chosen)) {
    return null;
  }
  return features.join(', ');
}

function EmptyChart({ text }) {
  return <div style={{ padding: '2rem', color: '#6c757d' }}>{text}</div>;
}

/** @implements SR_47@2.2.1, SR_59@1.2.1 */
export default function ChartFeatureTree({ tree, feature, onSaver, scope }) {

  //	the tree as a png
  //
  //	Not recharts-to-png here: react-d3-tree draws its own svg and
  //	save-svg-as-png takes that element directly, which is what
  //	app-requirements has always done.
  const save = useCallback(async () => {
    const found = document.getElementsByClassName('rd3t-svg');
    if (!found || found.length === 0) {
      logWarning('the tree has not been drawn yet');
      return;
    }

    //	a copy of the svg, off the screen, headed by its scope as every chart
    //	picture is: the tree on the screen shows no such heading and does not
    //	change while it is saved - see usePicture. The heading at the top left
    //	of the svg itself, outside the group the tree is moved and zoomed in.
    const copy = found[0].cloneNode(true);
    //	the svg has no background of its own, and a png without one is
    //	transparent - which reads as black in most viewers
    copy.style.backgroundColor = 'white';
    const heading = document.createElementNS('http://www.w3.org/2000/svg', 'text');
    heading.setAttribute('x', '10');
    heading.setAttribute('y', '20');
    heading.setAttribute('font-size', '15');
    heading.setAttribute('data-testid', 'picture-heading');
    heading.textContent = headingOf(scope);
    copy.insertBefore(heading, copy.firstChild);
    const offScreen = document.createElement('div');
    offScreen.style.position = 'fixed';
    offScreen.style.left = '-100000px';
    offScreen.style.top = '0';
    offScreen.appendChild(copy);
    document.body.appendChild(offScreen);
    try {
      // @implements SR_94@3.1.1
      await print.saveSvgAsPng(copy, fileName('features', feature || 'all', 'png'));
    } finally {
      offScreen.remove();
    }
  }, [feature, scope]);

  useEffect(() => {
    if (onSaver) {
      onSaver(save);
    }
  }, [onSaver, save]);

  if (!tree || !tree.data) {
    return <EmptyChart text="to view tree choose a feature and press the magnifier" />;
  }

  return (
    <div>
      <ChartTitle>the requirements of feature <b>'{feature}'</b>, down the levels</ChartTitle>

      {/*	the legend: react-d3-tree has none, and the colour is the point */}
      <div style={{ display: 'flex', gap: '1.5rem', padding: '0.5rem 1rem', fontSize: '0.9rem' }}>
        {['draft', 'review', 'approved', 'failed', 'passed', 'new', 'changed', 'unchanged'].map((name) => (
          <span key={name}>
            <span style={{ background: colors[name], padding: '0 0.8rem', marginRight: '0.4rem' }} />
            {name}
          </span>
        ))}
        <span>
          <span style={{ background: 'gray', padding: '0 0.8rem', marginRight: '0.4rem' }} />
          none
        </span>
      </div>

      <div id="treeWrapper" style={{ width: '120em', height: '100em' }}>
      <Tree
        data={tree}
        depthFactor={200}
        separation={separation}
        nodeSize={nodeSize}
        renderCustomNodeElement={(rd3tProps) => renderNode({
          ...rd3tProps,
          foreignObjectProps: { selectedFeature: feature },
        })}
      />
      </div>
    </div>
  );
}
