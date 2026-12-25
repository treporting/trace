//	the csv of a table as it is shown
//
//	The columns a table draws, under the names it gives them and in its
//	order, and the rows it draws, filtered and sorted as on the screen. The
//	reporter's csv is the csv of its json: every field, under the json's
//	name, whatever the view shows.
//
//	A cell is the row's field as text: a list of names one per line, as the
//	reporter writes it.
//
//	The separator is ";", as the reporter's csv has it.
//
// @implements SR_46@3.1.1
export function csvOfTable(columns, rows) {
	const shown = Array.isArray(columns) ? columns : [];
	const lines = [shown.map((column) => quoted(column.name))];
	for (const row of Array.isArray(rows) ? rows : []) {
		lines.push(shown.map((column) => quoted(cellText(column, row))));
	}
	return lines.map((cells) => cells.join(";")).join("\n") + "\n";
}

function cellText(column, row) {
	const value = row[column.key];
	if (value === undefined || value === null) {
		return "";
	}
	if (Array.isArray(value)) {
		return value.map((item) => String(item)).join("\n");
	}
	if (typeof value === "object") {
		return JSON.stringify(value);
	}
	return String(value);
}

//	in quotes where the cell holds the separator, a quote or a line break
function quoted(text) {
	const value = String(text === undefined || text === null ? "" : text);
	if (/[;"\r\n]/.test(value)) {
		return '"' + value.replace(/"/g, '""') + '"';
	}
	return value;
}
