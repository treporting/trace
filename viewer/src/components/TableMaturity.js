import { useEffect, useState } from 'react';
import { standsInView } from "../filters";
import 'react-data-grid/lib/styles.css';
import './TableMaturity.css';
import ReactDataGrid from 'react-data-grid';

//	The columns are built per render out of the head the server answered - see
//	columnsOfHead below. A template of twenty entries stood here, one per
//	column of HeaderASPICE, carrying each column's key, its name and the views
//	it stands in. The names were overwritten from the answer's head on every
//	render and the keys and the views were not, so it worked only while both
//	were nineteen columns long: one off and the table kept the template's own
//	names, which are levels the server does not have - SYS.6 TC, SYS.6 TR and
//	SYS.4 TR HiL stood in it to the end.

//	the status a cell names, without the names before it
//
//	A cell of the feature tab is "Name, Name = Status", and the colour came
//	off the whole string: TestEndsWithOpenAndChangeHistory = passed was red
//	for the "open" in its name, 2026-11-14. The status is what stands after
//	each " = "; a cell that names nothing - approved=2 - is its status.
export function statusOfCell(value) {
	if (!value.includes(" = ")) {
		return value;
	}
	return [...value.matchAll(/ = ([^,]*)/g)].map((m) => m[1]).join(",");
}

//	the columns framed as the level chosen
//
//	The column of the level chosen and the columns of the tests that verify
//	it - test case, test procedure and test result, as far as the head has a
//	column for them - on the requirements tab and on the tests tab alike.
//	Which those are the head says, each test column naming the requirement
//	column it verifies; nothing is read off a name. No level chosen frames
//	nothing.
//
// @implements SR_83@2.1.1
export function markedColumns(head, level) {
	const keys = new Set();
	if (!level) {
		return keys;
	}
	keys.add(level);
	for (const column of Array.isArray(head) ? head : []) {
		if (column.verifies === level) {
			keys.add(column.key);
		}
	}
	return keys;
}

//	Each column defines its own renderCell, which is this. A free function of
//	that name also stood here, read a value nothing declared, and was called
//	by nobody - which is why it never threw.
//
//	The change of the code - new, changed, unchanged - in the colours the
//	code tab's chart gives it: new as draft, changed as review, unchanged as
//	approved. Grey before 2026-11-14, as nothing here knew the three; a word
//	of its own, as "changed" stands inside "unchanged".
//
//	The colour is read off the status alone, see statusOfCell. English words
//	only since 2026-11-14: neu, freigegeben and abgestimmt are gone.
//
//	The first group a cell holds in SR_6's order gives the colour: red, then
//	missing, then the yellow states, then passed, then approved. Until
//	2026-12-09 passed came before the yellow states and missing after them,
//	so passed=3, missingTestresult=1 was green and hid the missing result.
//
// @implements SR_6@2.1.1, SR_29@2.1.1
export const CellFormatter = ({ value }) => {
	let c="gray"
	if (value === undefined) {
		return <div style={{backgroundColor: c}}>{}</div>;
	}
	
	let valueComp = statusOfCell(value).toLowerCase()
	if (valueComp == "") {
		c="gray"
	} else if (valueComp.includes("failed") || valueComp.includes("open") || valueComp.includes("draft") ||
		/\bnew\b/.test(valueComp)) { 
		c="red" 
	} else if (valueComp.includes("missing")) {
		c="lightblue" 
	} else if (valueComp.includes("inconclusive") || valueComp.includes("error") || valueComp.includes("review") ||
		/\bchanged\b/.test(valueComp) || valueComp.includes("in ")) { 
		c="lightyellow" 
	} else if (valueComp.includes("passed") || valueComp.includes("success")) { 
		c="lightgreen" 
	} else if (valueComp.includes("approved") ||
		valueComp.includes("unchanged")) { 
		c="lightgreen" 
	} else if (valueComp != "") { 
		c="lightgray" 
	}
	
	return <div style={{backgroundColor: c}}>{value}</div>;
};

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

//	one filter box per column, drawn into the header
//
//	The same shape the artifacts and baselines tables have. react-data-grid
//	dropped its own filter row in version 7, so the header cell carries the
//	input and the grid is handed rows that are already filtered. The clicks
//	and keys have to be held back: the header cell is the sort button, and the
//	grid reads the arrow keys as navigation.
function FilterHeader({ column, value, onChange }) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', lineHeight: '1.6em' }}>
      <span>{column.name}</span>
      <input
        style={{ width: '90%', fontSize: '0.85em' }}
        value={value || ''}
        placeholder="filter"
        onChange={(e) => onChange(column.key, e.target.value)}
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.stopPropagation()}
      />
    </div>
  );
}

//	a row survives when every filter is a part of its column, ignoring case
//
//	A part and not the whole: a cell reads "draft=3, review=1", so "review"
//	has to find it.
// @implements SR_91@1.1.1
function matchesFilters(row, filters) {
  return Object.keys(filters).every((key) => {
    const wanted = (filters[key] || '').trim().toLowerCase();
    if (wanted === '') {
      return true;
    }
    return String(row[key] === undefined || row[key] === null ? '' : row[key])
      .toLowerCase()
      .includes(wanted);
  });
}

//	the name of a row, as its first column shows it: the key of its object,
//	or the feature it stands for, or in the summary the number of rows
export function subjectOf(row) {
	if (row.object_key) {
		return row.object_key
	}
	if (row.feature) {
		return row.feature
	}
	if (typeof row.row === 'number') {
		return row.row + ' rows'
	}
	return ''
}

//	whether the rows of a table are objects, with a key and a title, or
//	features, which have a name and no title
function ofObjects(mode) {
	return mode !== 'feature'
}

//	columnsOfHead is the grid's columns for the head the server answered.
//
//	One per column of the head, in its order, plus the subject column in
//	front - the row's own name, frozen, and in every view. A column says what it is
//	called, which key its cell travels under and which views it stands in; all
//	three come from the server, because none of them can be read off the
//	others. SYS.3=SWE.1 is the system requirement that becomes the software
//	one and stands in both views, and a key is the column's place in the V -
//	r3 is verified by r3tc and r3tr - so it says nothing about the level's
//	name and must not be guessed from it.
//
//	A head that has not arrived yet is no columns but the mode, which draws an
//	empty table rather than throwing.
//
// @implements SR_73@1.2.1, SR_75@1.1.1
export function methodOf(mode) {
	switch (mode) {
	case 'requirements':
		return 'verification_method'
	case 'test cases':
		return 'design_technique'
	default:
		return ''
	}
}

/** @implements SR_73@1.2.1, SR_75@1.1.1, SR_95@4.1.1, SR_97@3.1.1, SR_99@1.1.1 */
function columnsOfHead(head, mode, withProject, withOutput) {

	//	every view, risk among them since 2026-10-18 - the row's name stood
	//	in sys and swe alone, and the risk view drew rows nobody could name
	//
	//	The key of the object, headed key, and its title beside it, headed
	//	title, where the rows are objects; the name of the feature, headed
	//	feature, where they are features. One column held the key and the
	//	title until 2026-12-25, headed after the tab.
	//
	//	Before them the lproject of each object, headed project, where the
	//	table asked for every lproject: each numbers its keys itself, so two
	//	rows may carry the same key.
	const columns = []

	//	first the build output of each piece of object code, headed output,
	//	on the code tab at the object code: a function linked into two build
	//	outputs is two rows with the same key, told apart by it
	if (withOutput) {
		columns.push({
			key: 'output', views: ['sys', 'swe', 'risk'], name: 'output',
			width: 150, resizable: true, sortable: false, filterable: false, frozen: true,
		})
	}
	if (withProject) {
		columns.push({
			key: 'lproject', views: ['sys', 'swe', 'risk'], name: 'project',
			width: 200, resizable: true, sortable: false, filterable: false, frozen: true,
		})
	}
	columns.push({
		key: 'subject', views: ['sys', 'swe', 'risk'], name: ofObjects(mode) ? 'key' : mode,
		width: 200, resizable: true, sortable: false, filterable: false, frozen: true,
	})
	if (ofObjects(mode)) {
		columns.push({
			key: 'object_title', views: ['sys', 'swe', 'risk'], name: 'title',
			width: 300, resizable: true, sortable: false, filterable: false, frozen: true,
			renderCell(props) { return (<span title={props.row.object_title}>{props.row.object_title}</span>); },
		})
	}

	//	the method of the row's own object, frozen beside its name
	//
	//	The requirements tab names how a requirement is shown to be met, the
	//	test cases of the tests tab how a case was designed. The other modes
	//	have no method and keep the name alone in front.
	const method = methodOf(mode)
	if (method) {
		columns.push({
			key: 'method', views: ['sys', 'swe', 'risk'], name: method,
			width: 150, resizable: true, sortable: false, filterable: false, frozen: true,
		})
	}

	//	the coverage of the row's own function, frozen beside its name
	//
	//	The code tab only: as the reporter answers it, and empty where none
	//	is measured on the function.
	if (mode === 'functions') {
		columns.push({
			key: 'coverage', views: ['sys', 'swe', 'risk'], name: 'coverage',
			width: 150, resizable: true, sortable: false, filterable: false, frozen: true,
		})
	}

	for (const column of Array.isArray(head) ? head : []) {
		columns.push({
			key: column.key,
			name: column.name,
			//	"sys", "swe" or "sys,swe" - see EdgedbHeader
			views: String(column.views || '').split(',').map((view) => view.trim()),
			width: 120, resizable: true, sortable: false, filterable: false,
			renderCell(props) { return (<CellFormatter value={props.row[column.key]} />); },
		})
	}

	return columns
}

export default function TableMaturity ({ initialRows, summary, head, mode, showLevel, marked, height, onShown, everyLProject }) {

	const [filters, setFilters] = useState({});

	function setFilter(key, value) {
		setFilters((previous) => ({ ...previous, [key]: value }));
	}

	
	//console.log(initialRows)
	
	//	the columns of this render
	//
	//	The names used to be written into a template - "referenceColumns[i+1]
	//	.name = a[i]" - which made them a state that outlives the render that
	//	set them: an answer whose head had a different number of entries
	//	skipped the loop, and then the previous answer's names stood over this
	//	answer's columns. Three places draw this table, and two of them at once
	//	would have shown the names of whichever drew last.
	//
	//	The column project stands where every lproject was asked for and a row
	//	carries one: the reporter names none for an object of the rproject, so
	//	at UN, SYS and ARC it stays away.
	const withProject = Boolean(everyLProject) &&
		(Array.isArray(initialRows) ? initialRows : []).some((row) => row.lproject)

	//	The column output stands on the code tab where a row carries one: the
	//	reporter names it for object code alone, so at the source code it
	//	stays away.
	const withOutput = mode === 'functions' &&
		(Array.isArray(initialRows) ? initialRows : []).some((row) => row.output)
	const columnsNamed = columnsOfHead(head, mode, withProject, withOutput)

	//	the columns the view asked for shows
	//
	//	views is a field on the column, and a column can stand in more than
	//	one: SYS.3=SWE.1 is the system requirement that becomes the software
	//	one, so it is in both. That is what the filter did before, by looking
	//	for the letters "sys" and "swe" anywhere in the key - which worked
	//	only while the keys were spelled after the names. They are the V-model
	//	positions since 2026-10-15, r1 to r7 and their tests, and there is no
	//	"sys" in r3 at all: a view read out of a key would now drop every
	//	column, with nothing to say why.
	//
	//	So it is data, and since 2026-10-14 it comes from the server with the
	//	column rather than being written down on this side - see EdgedbHeader.
	//
	//	the subject stands in every view, and the project beside it where it is shown.
	//
	//	The choice names its parts since 2026-10-18 - SYS+SWE, RISK+SYS - and a
	//	column is shown where one of its views is chosen: see standsInView.
	//	SYS+SWE was no filter until then, and drew the hazard columns.
	// @implements SR_87@1.1.1
	const columns = columnsNamed.filter(obj => standsInView(obj.views, showLevel))

	//	a row with nothing in any shown column is left out
	//
	//	showLevel narrows the columns, not the rows. Picking SYS kept every row
	//	that only ever had SWE content, standing there as an empty line. The
	//	subject column is the row's own name and is always filled, so it does not
	//	count towards a row having something to show.
	// @implements SR_88@1.1.1
	const columnsWithValue = columns.filter(obj => !["output", "lproject", "subject", "object_title", "method", "coverage"].includes(obj.key))
	//	each with its name under the key of the first column, which the filter
	//	box of that column reads
	const rows = (Array.isArray(initialRows) ? initialRows : [])
		.map(row => ({ ...row, subject: subjectOf(row) }))
		.filter(row =>
			columnsWithValue.some(obj => {
				const value = row[obj.key]
				return value !== undefined && value !== null && String(value).trim() !== ""
			})
		)
		.filter(row => matchesFilters(row, filters))

	//	the summary row comes from the answer
	//
	//	The cells hold a state and not a number, so there is nothing to add up -
	//	what a column can say is how many objects reached that level at all.
	//	SYS.1 with five beside SWE.3 with eight hundred is the shape of the
	//	work, and the table could not show it: the rows are scrolled and the
	//	count of them stood nowhere.
	//
	//	Counted in the reporter, over every row it holds. Worked out here it
	//	would have counted the rows on screen, so a filter that leaves three of
	//	eight hundred would have said three - true of the screen and not of the
	//	data.
	// @implements SR_90@1.1.1
	const summaryRow = summary ? { id: 'summary', ...summary, subject: subjectOf(summary) } : null

	//	the columns and the rows on the screen, for the csv of this table
	//
	//	The view, the filter boxes and the names are applied here, so the file
	//	is written from what this render draws and not asked of the reporter
	//	again. The summary row is not one of the rows.
	// @implements SR_46@3.1.1
	useEffect(() => {
		if (onShown) {
			onShown({ columns, rows });
			return () => onShown(null);
		}
	});

	//	the filter boxes and the summary cell, one closure per column
	//
	//	On a copy, because a renderer closes over the column it belongs to and
	//	the grid is handed the result - the columns are built fresh per render
	//	and nothing is written back into them.
	//
	//	A column of the level chosen carries the class of the frame in its
	//	header, its cells and its summary cells, so the frame runs the whole
	//	column down (SR_83@2.1.1).
	const framed = marked instanceof Set ? marked : new Set(marked || [])
	const gridColumns = columns.map((column) => ({
		...column,
		...(framed.has(column.key) ? {
			headerCellClass: 'level-chosen',
			cellClass: 'level-chosen',
			summaryCellClass: 'level-chosen',
		} : {}),
		renderHeaderCell: (props) => (
			<FilterHeader column={props.column} value={filters[column.key]} onChange={setFilter} />
		),
		//	left, because the cell is "draft=24, missingTestcase=12" and not a
		//	number - it reads like the cells above it
		renderSummaryCell: (props) => (
			<div style={{ textAlign: 'left', fontWeight: 'bold' }}>
				{props.row[column.key]}
			</div>
		),
	}))

	function rowKeyGetter(row) {
		return row.id;
	}
	
	return (
		<ReactDataGrid 
			columns={gridColumns} rows={rows}
			headerRowHeight={62}
			renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
			rowKeyGetter={rowKeyGetter}
			topSummaryRows={summaryRow ? [summaryRow] : undefined}
			bottomSummaryRows={summaryRow ? [summaryRow] : undefined}
			summaryRowHeight={30}
			//	the room the page has for it, or 800
			//
			//	800 was the only height this ever had, and a window taller
			//	than that left the end of the table and the status band apart
			//	- on every tab, because all five tables carried the same
			//	number. The caller knows the room: it measures the two bands
			//	the page is framed by. 800 stays for a caller that does not.
			style={{ height: height || 800 }}
		/>
	);
}
