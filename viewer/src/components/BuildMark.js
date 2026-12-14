import { OverlayTrigger, Tooltip } from 'react-bootstrap';

//	the mark at the left of the navbar, where the version used to be written
//
//	The version stood here as text and cost the width of five characters in the
//	one place of the band that cannot grow: the brand sits before the tabs and
//	the six filter selects. The mark is 20px, so it is narrower than the text it
//	replaces, and it says more - what the band had no room for now hangs under
//	the mark.
//
//	The shape is this project's trace and not a borrowed symbol: one node with
//	two children, which is SWE.1 <- SWE.2, SWE.3. Three elements survive the
//	20px; the other drafts did not - a hub with four spokes reads as a cog, so
//	as "settings".
//
//	It sits outside Navbar.Collapse, so it is the one thing left on the band
//	when a narrow window folds the rest away. That is why the viewer's own
//	identity hangs here rather than beside the filters.
function TraceGlyph({ size }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.9"
      strokeLinecap="round"
      aria-hidden="true"
    >
      <path d="M12 7.6v3.2M12 10.8 6.6 15.4M12 10.8l5.4 4.6" />
      <circle cx="12" cy="5" r="2.6" fill="currentColor" stroke="none" />
      <circle cx="5.5" cy="18" r="2.6" fill="currentColor" stroke="none" />
      <circle cx="18.5" cy="18" r="2.6" fill="currentColor" stroke="none" />
    </svg>
  );
}

//	no margin of its own
//
//	It carried marginRight: 8px while it sat in the navbar, to set it apart
//	from the tabs that followed it. The tabs are in Rail since 2026-10-11 and
//	the mark is in Rail's head, where a right margin puts it 4px off centre.
//	Spacing belongs to the call site: a component that carries the margin of
//	one of them cannot be centred in another.
const markStyle = {
  display: 'inline-flex',
  alignItems: 'center',
  background: 'none',
  border: 0,
  padding: '4px',
  borderRadius: '4px',
  color: '#1b6b7a',
  lineHeight: 0,
};

//	the mark while the backend is away
//
//	The mark is the one thing left on the band when a narrow window folds the
//	rest away, which makes it the place a state like this belongs: red here is
//	visible whatever else is hidden, and the glyph goes white so it still
//	reads against it.
//
//	A style of its own and not a merge at the call site, so the two states are
//	side by side and the difference is the whole of it.
const markAlarmStyle = {
  ...markStyle,
  background: '#dc3545',
  color: '#ffffff',
};

//	the label as a trigger: a button that reads as the text it holds
const labelStyle = {
  background: 'none',
  border: 0,
  padding: 0,
  color: 'inherit',
  font: 'inherit',
  cursor: 'help',
};

const rowNameStyle = { color: '#adb5bd', paddingRight: '10px', fontWeight: 400 };
const rowValueStyle = { fontFamily: 'monospace' };

//	BuildMark is what the build says about itself, behind something to hover.
//
//	entries is [{ name, value }] - whatever the caller knows. A value that is a
//	list stands a line each, since 2026-10-22: the counts of the data were one
//	line four times as long as the build time beside them. A value it does
//	not know yet is left out rather than invented: the reporter's own identity
//	joins this list once the api answers one.
//
//	label is what is hovered. Without it that is the glyph, which is how this
//	started: the mark replaced the version where it stood as text in the
//	navbar. With it, the version is on screen again - in the foot of Rail,
//	bottom left - and the glyph at the top is the mark and nothing else. The
//	two jobs are a trigger and a panel, and either trigger does.
//
//	OverlayTrigger rather than a css :hover, because it answers the keyboard
//	too: the trigger is a real button, so Tab reaches it and focus opens the
//	same panel the mouse does.
//	alarm turns the mark red: the backend is not answering, see app-maturity.
//	It does nothing to the label form - the foot of Rail carries the version,
//	and a red version would say the version is wrong.
//
// @implements SR_41@2.1.1, SR_44@1.2.1, SR_56@1.2.1, SR_69@1.2.1
export default function BuildMark({ entries, size = 20, label, alarm }) {
  //	a value may be a list - the counts, one type a line - and an empty
  //	list is no value, the way an empty string is none
  const hasValue = (value) => Array.isArray(value) ? value.length > 0 : Boolean(value);
  const shown = (entries || []).filter((entry) => entry && hasValue(entry.value));
  const glyphStyle = alarm ? markAlarmStyle : markStyle;

  if (shown.length === 0) {
    return label
      ? <span style={labelStyle}>{label}</span>
      : (
        <span style={glyphStyle} title={alarm ? 'the backend is not answering' : undefined}>
          <TraceGlyph size={size} />
        </span>
      );
  }

  //	bootstrap caps a tooltip at 200px - ".tooltip { --bs-tooltip-max-width:
  //	200px }" and ".tooltip-inner { max-width: var(--bs-tooltip-max-width) }",
  //	read out of the served css - and "built 2026-10-10T05:38Z" does not fit
  //	beside its label. The cap goes, and nowrap then keeps each row on one
  //	line; the panel is as wide as its longest value and no wider.
  const panel = (
    <Tooltip id="build-mark" style={{ '--bs-tooltip-max-width': 'none' }}>
      <table style={{ borderCollapse: 'collapse', textAlign: 'left', whiteSpace: 'nowrap' }}>
        <tbody>
          {shown.map((entry) => (
            <tr key={entry.name}>
              <th style={rowNameStyle}>{entry.name}</th>
              <td style={rowValueStyle}>
                {Array.isArray(entry.value)
                  ? entry.value.map((line) => <div key={line}>{line}</div>)
                  : entry.value}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </Tooltip>
  );

  //	bottom for the glyph in the head, top for the label in the foot: the
  //	panel has to open into the page and not off its edge
  return (
    <OverlayTrigger placement={label ? "top" : "bottom"} overlay={panel}>
      <button type="button" style={label ? labelStyle : glyphStyle} aria-label="build">
        {label || <TraceGlyph size={size} />}
      </button>
    </OverlayTrigger>
  );
}
