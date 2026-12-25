import { useEffect, useState, useMemo } from 'react';
import ReactDataGrid from 'react-data-grid';

//	the projects of an organization: the rprojects and their lprojects
//
//	An rproject, a release project, realizes a system: r1 to r3 come into
//	being there, and at r3 the work is split across lprojects, library
//	projects, each realizing a subsystem. Each of the two is a project row of
//	its own, and the tree between them is a link since 2026-10-12 - it was the
//	name before, an lproject being "o-1.rp-1.lp-1" under "o-1.rp-1", so until
//	then this tab would have shown nothing the name did not already say.
//
//	childOf is the rproject an lproject was cut from, and empty on an
//	rproject - named after the link it is. Project declares parentOf
//	beside childOf and only parentOf is written, so this column is that one
//	relation read from the other end.
//
//	One column and not two. The other direction was a column too for one
//	afternoon, "subsystems", beside this one as "partOf": two columns of which
//	exactly one is ever filled, saying the same relation twice. Filtering this
//	one on an rproject's name answers what the other showed.
//
//	The rows arrive with each rproject followed by its lprojects, which
//	is the order of the tree. Sorting a column replaces that order, as on every
//	other tab.
//
//	organization is not a column: the sidebar filters on it and the band along
//	the bottom says which one is chosen.
const baseColumns = [
  { key: 'name', name: 'name', width: 110, resizable: true, sortable: true, },
  { key: 'category', name: 'category', width: 110, resizable: true, sortable: true, },
  { key: 'childOf', name: 'childOf', width: 120, resizable: true, sortable: true, },
  { key: 'storedAt', name: 'storedAt', width: 300, resizable: true, sortable: true, },
  { key: 'baselines', name: 'baselines', width: 110, resizable: true, sortable: true, },
  { key: 'artifacts', name: 'artifacts', width: 110, resizable: true, sortable: true, },
];

//	one filter box per column, drawn into the header
//
//	react-data-grid dropped its own filter row in version 7 - the
//	filterable: true above is a leftover from version 5 and does nothing. So
//	the header cell carries the input and the grid is handed rows that are
//	already filtered. The clicks and keys have to be held back: the header
//	cell is the sort button, and the grid reads the arrow keys as navigation.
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
// @implements SR_91@1.1.1
function matchesFilters(row, filters) {
  return Object.keys(filters).every((key) => {
    const wanted = (filters[key] || '').trim().toLowerCase();
    if (wanted === '') {
      return true;
    }
    return String(row[key] || '').toLowerCase().includes(wanted);
  });
}

function EmptyRowsRenderer() {
  return (
    <div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
      no data to show
    </div>
  );
}

// @implements SR_91@1.1.1
function multilevelSort(criteria) {
	// https://vinialbano.com/javascript-multilevel-array-sorting/
	
	const compareFunctions = criteria.map(
		({ columnKey, direction }) => {
		  return (a, b) => {
			if (a[columnKey] < b[columnKey]) return direction === 'ASC' ? -1 : 1;
			if (a[columnKey] > b[columnKey]) return direction === 'ASC' ? 1 : -1;
			return 0; // elements are equal
		  };
		},
	  );
	
	return combineComparisonFunctions(compareFunctions);
}
				  
function combineComparisonFunctions(compareFunctions) {
  return (a, b) => {
    return compareFunctions.reduce((result, compareFunction) => {
      return result || compareFunction(a, b);
    }, 0);
  };
}

/** @implements SR_40@1.2.1 */
export default function TableProjects ({ initialRows, height, onShown }) {

	const [sortColumns, setSortColumns] = useState([]);
	const [filters, setFilters] = useState({});

	function setFilter(key, value) {
		setFilters((previous) => ({ ...previous, [key]: value }));
	}

	const columns = useMemo(() => baseColumns.map((column) => ({
		...column,
		renderHeaderCell: (props) => (
			<FilterHeader column={props.column} value={filters[column.key]} onChange={setFilter} />
		),
	})), [filters]);

	const sortedRows = useMemo(() => {
		let rows = Array.isArray(initialRows) ? initialRows : [];
		rows = rows.filter((row) => matchesFilters(row, filters));
		if (sortColumns.length === 0) {
			return rows;
		}
		return rows.toSorted(multilevelSort(sortColumns))

	}, [initialRows, sortColumns, filters]);

	function rowKeyGetter(row) {
		return row.name;
	}

	//	the columns and the rows on the screen, for the csv of this table:
	//	the names of the head, filtered and sorted as drawn - see csvOfTable
	// @implements SR_46@3.1.1
	useEffect(() => {
		if (onShown) {
			onShown({ columns, rows: sortedRows });
			return () => onShown(null);
		}
	});

	return (
		<ReactDataGrid
			columns={columns}
			rows={sortedRows}
			renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
			rowKeyGetter={rowKeyGetter}
			//	the room the page has for it, or 800
			//
			//	800 was the only height this ever had, and a window taller
			//	than that left the end of the table and the status band apart
			//	- on every tab, because all five tables carried the same
			//	number. The caller knows the room: it measures the two bands
			//	the page is framed by. 800 stays for a caller that does not.
			style={{ height: height || 800 }}
			headerRowHeight={62}
			sortColumns={sortColumns}
			onSortColumnsChange={setSortColumns}
		/>
	);
}
