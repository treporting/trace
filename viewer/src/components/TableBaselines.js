import { useEffect, useState, useMemo } from 'react';
import ReactDataGrid from 'react-data-grid';

//	the baselines of an rproject
//
//	Its own, category "release", and those of its subsystems, category
//	"library" - the two sides each label their own work, and both are spans of
//	time.
//
//	childOf is the release a library was delivered into, and empty on a release
//	- named after the link it is. Baseline declares parentOf beside childOf and
//	only parentOf is written, a release baseline naming the libraries delivered
//	into it, so this column is that one relation read from the other end.
//
//	It was a property called release until 2026-10-12, which held this on a
//	library baseline and the row's own name on a release one.
//
//	assignedTo is the projects that have work under this baseline, by name -
//	the link read out. One for a library baseline, the subsystem that made it,
//	and several for a release, because SWE.1 and SWE.2 sit inside a subsystem
//	and still carry release baselines.
//
//	It replaced two columns, release and library, on 2026-10-12. Both said what
//	the row already held: library was the baseline's own name on every library
//	baseline and empty on every release one, and release was the own name on a
//	release baseline and the delivery relation on a library one - which is a
//	link in the schema now, not a name on the row.
//
//	platforms, safeties and streams are the filter values the baseline
//	carries since 2026-11-26 - what the band offers when it is chosen. A
//	library has streams only.
//
//	organization and rproject are not columns: the sidebar filters on them and
//	the band along the bottom says which ones are chosen.
const baseColumns = [
  { key: 'project', name: 'project', width: 220, resizable: true, sortable: true, filterable: true, },
  { key: 'name', name: 'name', width: 220, resizable: true, sortable: true, filterable: true, },
  { key: 'category', name: 'category', width: 110, resizable: true, sortable: true, filterable: true, },
  { key: 'childOf', name: 'childOf', width: 180, resizable: true, sortable: true, filterable: true, },
  { key: 'assignedTo', name: 'assignedTo', width: 300, resizable: true, sortable: true, filterable: true, },
  { key: 'start_at', name: 'start', width: 130, resizable: true, sortable: true, filterable: true, },
  { key: 'end_at', name: 'end', width: 130, resizable: true, sortable: true, filterable: true, },
  { key: 'platforms', name: 'platforms', width: 300, resizable: true, sortable: true, filterable: true, },
  { key: 'safeties', name: 'safeties', width: 160, resizable: true, sortable: true, filterable: true, },
  { key: 'streams', name: 'streams', width: 220, resizable: true, sortable: true, filterable: true, },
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

/** @implements SR_38@1.2.1 */
export default function TableBaselines ({ initialRows, height, onShown }) {
	//console.table(initialRows)
	
	//	the rows come from the prop, they are not copied into state
	//
	//	useState(initialRows) takes the value on the first render only, and
	//	setRows was never called, so the table kept whatever it was mounted
	//	with - the artefacts of the release the configuration defaulted to.
	//	Reloading fetched the right rows and the table went on showing the
	//	old ones. TableMaturity beside it reads its prop directly.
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
		//	anything but a list is no rows
		//
		//	The prop starts out as the empty state the app was built with and
		//	only becomes a list once the api has answered. Reading .filter off
		//	an object threw before the table had ever been searched.
		let rows = Array.isArray(initialRows) ? initialRows : [];
		rows = rows.filter((row) => matchesFilters(row, filters));
		if (sortColumns.length === 0) {
			return rows;
		}
		return rows.toSorted(multilevelSort(sortColumns))

	}, [initialRows, sortColumns, filters]);
	
	

	function rowKeyGetter(row) {
		return row.project + row.name;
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