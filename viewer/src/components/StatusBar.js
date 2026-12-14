import React from 'react';

//	the band along the bottom that says what is being looked at
//
//	The sidebar holds the filters and is often scrolled away or folded, so what
//	the table on screen is actually showing had to be remembered. This puts it
//	in one line: the ones that say which data is on screen at all, in the order
//	the sidebar asks for them and under the names it gives them, with an empty
//	one shown as a dash rather than left out - a filter that is not set is worth
//	seeing too. The caller decides which; it was five while platform, launch
//	and stream still stood in the navbar, where they could be read off.
//
//	build is at the very left, before the filters, because that is the lower
//	left corner of the page: Rail ends at the upper edge of this band, so this
//	band owns the corner. It was a group at the right edge until 2026-10-11,
//	and then the foot of Rail for an hour - which is above this band and not in
//	the corner at all.
//
//	A node and not a string: what hangs behind it is the caller's. In
//	viewer-trace that is BuildMark with a label, so the version is on screen
//	and hovering it says which revision and when it was built - the two rows
//	that used to hang under the mark in the navbar.
//
//	It went here and not into the navbar for the reason the filters did: the
//	navbar's brand is the one place that cannot grow, and a version with a
//	revision on it does not fit beside four tabs and six selects. This band
//	already wraps and scrolls, and it is the place one looks when one wants to
//	know something rather than glance.

const bandStyle = {
  position: 'fixed',
  left: 0,
  right: 0,
  bottom: 0,
  zIndex: 1030,
  background: '#f8f9fa',
  borderTop: '1px solid #dee2e6',
  padding: '4px 10px',
  fontSize: '0.78rem',
  lineHeight: '1.5',
  display: 'flex',
  flexWrap: 'wrap',
  gap: '0 14px',
  maxHeight: '4.5rem',
  overflowY: 'auto',
};

const nameStyle = { color: '#6c757d', marginRight: '3px' };
const valueStyle = { fontFamily: 'monospace', fontWeight: 600, color: '#212529' };
const bandNameStyle = { color: '#6c757d', fontWeight: 600, letterSpacing: '0.04em' };

//	the build at the left end, set apart from the filters by a rule rather than
//	by a gap: the two say different kinds of thing, and the band wraps, so a
//	gap alone would stop meaning anything on the second line
const buildStyle = {
  fontFamily: 'monospace',
  fontWeight: 600,
  color: '#212529',
  paddingRight: '10px',
  marginRight: '4px',
  borderRight: '1px solid #dee2e6',
};

//	a filter the tab on screen applies, in blue
//
//	The band shows every filter of the offcanvas, and not every tab reads every
//	one: the chart of the requirements tab spans all releases, the projects tab
//	reads the organization alone. The caller says which apply - see
//	appliedFilters in tabs.js - and their names stand out; the values stay as
//	they are, so the band reads the same whichever tab is open.
const appliedColor = '#0d6efd';

//	the process in green, apart from the blue of the filters: it is not a
//	filter but what every column is called - tried on 2026-10-18
const processColor = '#198754';

//	the process the data is read as, first and apart from the filters
const processStyle = {
  paddingRight: '10px',
  marginRight: '4px',
  borderRight: '1px solid #dee2e6',
};
const processSelectStyle = {
  fontFamily: 'monospace',
  fontWeight: 600,
  fontSize: '0.78rem',
  padding: '0 2px',
  border: '1px solid #ced4da',
  borderRadius: '3px',
  background: '#fff',
};

//	the process: a select where the reporter offers a choice - it holds
//	generated data, which carries keys and reads as any process - and the
//	name alone where it does not. A branch's head names its process, or none.
//
//	In the band and not in the offcanvas since 2026-10-18: it decides what
//	every column is called, so it stands where it is always seen.
//
// @implements SR_33@1.2.1, SR_34@2.1.1
function Process({ process }) {
  const name = { ...nameStyle, color: processColor };
  const choices = process.options || [];
  return (
    <span style={processStyle} data-applied={process.applied ? 'true' : 'false'}>
      <span style={name}>process</span>
      {choices.length > 0
        ? (
          <select aria-label="process" value={process.value} style={processSelectStyle}
            onChange={(e) => process.onChange(e.target.value)}>
            {choices.map((choice) => <option key={choice} value={choice}>{choice}</option>)}
          </select>
        )
        : <span style={valueStyle}>{process.value || '-'}</span>}
    </span>
  );
}

/** @implements SR_23@1.2.1, SR_24@1.2.1 */
function Entry({ entry }) {
  const name = entry.applied ? { ...nameStyle, color: appliedColor } : nameStyle;
  return (
    <span data-applied={entry.applied ? 'true' : 'false'}>
      <span style={name}>{entry.name}</span>
      <span style={valueStyle}>
        {entry.value === undefined || entry.value === null || entry.value === ''
          ? '-'
          : String(entry.value)}
      </span>
    </span>
  );
}

//	forwardRef, so a caller can measure it
//
//	viewer-trace has a band along its left edge that ends where this one
//	begins, and this one is as tall as what it carries - the filters wrap, so
//	its height moves with the window and with the tab in view. A number written
//	down somewhere else would be wrong at the first wrap.
//
// @implements SR_23@1.2.1, SR_33@1.2.1, SR_41@2.1.1, SR_69@1.2.1
const StatusBar = React.forwardRef(function StatusBar({ items, build, process }, ref) {
  const filters = items || [];

  if (filters.length === 0 && !build) {
    return null;
  }
  return (
    <div ref={ref} style={bandStyle}>
      {build && <span style={buildStyle}>{build}</span>}
      {process && (process.value || (process.options || []).length > 0) && <Process process={process} />}
      {filters.length > 0 && <span style={bandNameStyle}>filter</span>}
      {filters.map((entry) => (
        <Entry key={entry.name} entry={entry} />
      ))}
    </div>
  );
});

export default StatusBar;
