
//	the band along the left edge that holds the tabs
//
//	The tabs stood in the navbar as words, where seven of them took the room
//	the filters needed: the band carries two view icons, up to four selects and
//	three buttons beside them, and on a narrow window the lot folded away
//	behind the hamburger. Here they are an icon each, and the band keeps what
//	is left.
//
//	Ours and not a package. Every measurement is a value in this file - the
//	width, the padding, the icon, the label - so nothing has to be overridden
//	and nothing is keyed on a class name somebody else hands out. react-sidebar
//	went with this: 3.0.2, last published in 2022, and it imports a babel
//	helper that current @babel/runtime no longer exports.
//
//	A button and a piece of state, not a link. A tab is a view of this page,
//	which is what it was in the navbar too - there is no url to route and no
//	popstate to listen for.

//	bottom is where the status band begins, not the edge of the window
//
//	The band along the bottom is as tall as what it carries: the filters wrap,
//	so its height moves with the window and with the tab in view. Ending here
//	puts the lower edge of this band on the upper edge of that one, which is
//	one line across the page instead of two that nearly meet.
//	as quiet as it can be and still be a band
//
//	It had a background of its own, a border down its right side, the names
//	under the icons and the chosen one marked by a bar and a second
//	background - four signals for one piece of information, in the eye the
//	whole time one reads a table. The user put it as: everything in it is a
//	distraction.
//
//	So: no background, no border, no names, and the chosen tab is the colour
//	alone. What is left is seven grey glyphs in a 3.4rem strip, and the page
//	has nothing permanent in it but the two bands it is framed by.
const bandStyle = (width, bottom) => ({
	position: 'fixed',
	left: 0,
	top: 0,
	bottom,
	width,
	display: 'flex',
	flexDirection: 'column',
	//	above the navbar, which bootstrap puts at 1030
	zIndex: 1031,
});

//	the head, as tall as the navbar beside it
//
//	So the line under the mark and the lower edge of the navbar are one line
//	across the page. headHeight is measured from the navbar rather than written
//	here: it moves with the font size, with what the band carries, and with the
//	band folding away on a narrow window. Without it the caller would be
//	keeping a number in step with bootstrap's padding.
//
//	flex and not textAlign, so the mark is centred in both directions - it is a
//	20px glyph in a 5rem band, and off-centre is visible at that size.
const headStyle = (height) => ({
	flexShrink: 0,
	height,
	display: 'flex',
	alignItems: 'center',
	justifyContent: 'center',
	borderBottom: '1px solid rgba(30, 41, 59, 0.15)',
});

const listStyle = { flex: '1 1 auto', overflowY: 'auto', paddingTop: '4px' };

//	the mark as a button, which looks like the mark and nothing more
const homeStyle = {
	border: 0,
	padding: 0,
	background: 'transparent',
	cursor: 'pointer',
	display: 'flex',
	alignItems: 'center',
	justifyContent: 'center',
};

//	the chosen tab is the colour, and nothing else
//
//	It was a left bar plus a background plus a darker glyph. One of the three
//	is enough at icon size, and the other two were what made the band loud:
//	the project's own colour against grey reads at a glance, and nothing moves
//	when the choice changes.
const itemStyle = (chosen) => ({
	display: 'flex',
	flexDirection: 'column',
	alignItems: 'center',
	justifyContent: 'center',
	width: '100%',
	padding: '7px 2px',
	border: 0,
	backgroundColor: 'transparent',
	color: chosen ? '#1b6b7a' : '#adb5bd',
	font: 'inherit',
	cursor: 'pointer',
});

const labelStyle = { fontSize: '0.72rem', marginTop: '2px', whiteSpace: 'nowrap' };

//	Rail draws one entry per tab, in the order tabs.js gives them.
//
//	labels says whether the name is written under the icon. It is the only
//	thing a narrow window takes away - every tab stays reachable, and the name
//	is in the title either way, so it is there on hover and to a reader.
//
//	headHeight is the height of the navbar, so the line under the head meets
//	its lower edge. Undefined leaves the head as tall as what is in it.
//
//	bottom is the height of the status band, so this one ends where that one
//	begins. Undefined reaches the edge of the window and runs behind it.
//
//	No foot. It carried the build for an hour on 2026-10-11, which put it above
//	the status band rather than in the corner - the corner belongs to the band
//	this one ends on, so the build went there.
//
//	onHome makes the head a button back to the start - the picture of the
//	model and the hint to choose a tab. The user's wish of 2026-10-22: once a
//	tab was chosen there was no way back to it. Without onHome the head is
//	what it was, a mark.
//
// @implements SR_53@1.2.1
export default function Rail({ tabs, chosen, onPick, onHome, labels, width, bottom, head, headHeight }) {
	return (
		<div style={bandStyle(width, bottom)}>
			<div style={headStyle(headHeight)}>
				{onHome
					? <button type="button" title="home" aria-label="home" onClick={onHome} style={homeStyle}>{head}</button>
					: head}
			</div>
			<div style={listStyle}>
				{tabs.map((tab) => (
					<button
						key={tab.mode}
						type="button"
						title={tab.label}
						aria-current={chosen === tab.mode ? 'page' : undefined}
						onClick={() => onPick(tab.mode)}
						style={itemStyle(chosen === tab.mode)}>
						<tab.icon size="1.3em" />
						{labels && <span style={labelStyle}>{tab.label}</span>}
					</button>
				))}
			</div>
		</div>
	);
}
