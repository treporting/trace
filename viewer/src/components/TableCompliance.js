import { useEffect, useState, useMemo } from 'react';
import ReactDataGrid from 'react-data-grid';

//	the clauses of the norm, what addresses each, and how far it is shown
//
//	A row per clause, since 2026-10-18: the spec it belongs to, the clause,
//	the levels and the keys of the requirements that address it, how many of
//	them the release holds and how many passed, and the state that follows -
//	open, addressed or verified. The standard is the one the clause belongs
//	to, out of the data - a project meets standards of its own choosing - and
//	the key the clause's own, N1S1:3: standard, key and text, the user's
//	headings.
//
// @implements SR_30@2.1.1, SR_31@1.2.1
function columnsFor() {
	return [
		{ key: 'standard', name: 'standard', width: 180, resizable: true, sortable: true },
		{ key: 'clause', name: 'key', width: 120, resizable: true, sortable: true },
		{ key: 'text', name: 'text', width: 180, resizable: true, sortable: true },
		{ key: 'levels', name: 'levels', width: 220, resizable: true, sortable: true },
		{ key: 'requirements', name: 'requirements', width: 260, resizable: true, sortable: true },
		{ key: 'addressed', name: 'addressed', width: 100, resizable: true, sortable: true },
		{ key: 'verified', name: 'verified', width: 100, resizable: true, sortable: true },
		{ key: 'status', name: 'status', width: 110, resizable: true, sortable: true },
	];
}

//	one filter box per column, drawn into the header - see TableSystems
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
// @implements SR_81@1.1.1
// @implements SR_91@1.1.1
export function matchesFilters(row, filters) {
	return Object.keys(filters).every((key) => {
		const wanted = (filters[key] || '').trim().toLowerCase();
		if (wanted === '') {
			return true;
		}
		return String(row[key] ?? '').toLowerCase().includes(wanted);
	});
}

function EmptyRowsRenderer() {
	return (
		<div style={{ textAlign: 'center', gridColumn: '1/-1' }}>
			no data to show
		</div>
	);
}

//	sorted by one column after another, the way the grid hands them
// @implements SR_91@1.1.1
function byColumns(criteria) {
	return (a, b) => {
		for (const { columnKey, direction } of criteria) {
			if (a[columnKey] < b[columnKey]) return direction === 'ASC' ? -1 : 1;
			if (a[columnKey] > b[columnKey]) return direction === 'ASC' ? 1 : -1;
		}
		return 0;
	};
}

export default function TableCompliance({ initialRows, height, onShown }) {

	const [sortColumns, setSortColumns] = useState([]);
	const [filters, setFilters] = useState({});

	function setFilter(key, value) {
		setFilters((previous) => ({ ...previous, [key]: value }));
	}

	const columns = useMemo(() => columnsFor().map((column) => ({
		...column,
		renderHeaderCell: (props) => (
			<FilterHeader column={props.column} value={filters[column.key]} onChange={setFilter} />
		),
	})), [filters]);

	const rows = useMemo(() => {
		let shown = Array.isArray(initialRows) ? initialRows : [];
		shown = shown.filter((row) => matchesFilters(row, filters));
		return sortColumns.length === 0 ? shown : shown.toSorted(byColumns(sortColumns));
	}, [initialRows, sortColumns, filters]);

	//	the columns and the rows on the screen, for the csv of this table:
	//	the names of the head, filtered and sorted as drawn - see csvOfTable
	// @implements SR_46@3.1.1
	useEffect(() => {
		if (onShown) {
			onShown({ columns, rows });
			return () => onShown(null);
		}
	});

	return (
		<ReactDataGrid
			columns={columns}
			rows={rows}
			renderers={{ noRowsFallback: <EmptyRowsRenderer /> }}
			rowKeyGetter={(row) => row.spec + '|' + row.clause}
			style={{ height: height || 800 }}
			headerRowHeight={62}
			sortColumns={sortColumns}
			onSortColumnsChange={setSortColumns}
		/>
	);
}
