import { useEffect, useState, useMemo } from 'react';
import ReactDataGrid from 'react-data-grid';

//	this table is the delivery list
//
//	A row says which module at which revision was labelled with which
//	baseline: the release above SYS.3, the library below it, each of the two
//	being the baseline of its own side.
//
//	The row also carries the release of the rproject it went into, which is
//	not a column - below r3 that is a different thing from the baseline, and it
//	is the only place the model says which release a library belongs to,
//	because the two are spans of time and neither contains the other.
//
//	system, level and category come first: which store the artifact is kept in,
//	which level made it, and what kind of thing that level makes. name is last
//	because it says the same three things in the words a reader uses -
//	"Requirements SYS.1", "Testresults SYS.4 HiL" - so it is the column to
//	read rather than the one to narrow by.
//
//	It was empty from 2026-09-17 to 2026-10-12. The string the generator had
//	put there was split into category and level that day and the name was left
//	to the customer, which left this column 200px wide and blank in every row.
//	Nothing caught it: the api answers EdgedbArtifact.Name as json:"name" with
//	omitempty, so an empty name is not an empty column but no key at all, and
//	the grid draws nothing for a key a row does not have.
//
//	modulePath is where the artifact's module sits in the design tree. Only the
//	SWE.3 artifacts have one: that level is written per unit, so its module is a
//	unit, and the path names the component it belongs to as well.
//
//	The key behind moduleID is "module": that is the name the api answers with,
//	since EdgedbArtifact.ModuleID is tagged json:"module".
//
//	organization, rproject and lproject are not columns
//
//	The sidebar filters on all three and the band along the bottom says which
//	ones are chosen, so a column would repeat the same value down every row.
const baseColumns = [
  { key: 'system', name: 'system', width: 110, resizable: true, sortable: true, filterable: true, },
  { key: 'level', name: 'level', width: 130, resizable: true, sortable: true, filterable: true, },
  { key: 'category', name: 'category', width: 130, resizable: true, sortable: true, filterable: true, },
  { key: 'platform', name: 'platform', width: 120, resizable: true, sortable: true, filterable: true, },
  { key: 'stream', name: 'stream', width: 120, resizable: true, sortable: true, filterable: true, },
  { key: 'module', name: 'moduleID', width: 200, resizable: true, sortable: true, filterable: true, },
  { key: 'prefix', name: 'prefix', width: 170, resizable: true, sortable: true, filterable: true, },
  { key: 'module_path', name: 'modulePath', width: 300, resizable: true, sortable: true, filterable: true, },
  { key: 'revision', name: 'revision', width: 110, resizable: true, sortable: true, filterable: true, },
  { key: 'baseline', name: 'baseline', width: 190, resizable: true, sortable: true, filterable: true, },
  { key: 'name', name: 'name', width: 200, resizable: true, sortable: true, filterable: true, },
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

/** @implements SR_35@2.1.1 */
export default function TableArtifacts ({ initialRows, height, onShown }) {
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
		return row.system + 
			row.project + 
			row.module +
			row.revision +
			row.baseline +
			row.name;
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