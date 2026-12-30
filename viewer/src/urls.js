//	the urls the viewer asks the reporter for
//
//	They were written out four times, nearly the same each time: the two
//	maturity tables and the csv download of each. That is how one of the four
//	ended its string with a semicolon after platformSys, leaving platformSwe
//	and bsmzz standing as two statements of their own, never sent and never
//	missed.
//
//	One builder per route, and urls.test.js reads the keys out of what it
//	builds. A key the reporter reads and the viewer does not send is an empty
//	column, not an error - which is why this is worth a test at all.

//	the host the page itself came from
//
//	The port is left off when there is none, because "https://host:/api" is not
//	a url. Takes the location rather than reading window, so a test can hand it
//	one.
//
//	The reporter is asked there, at the web server in front of the viewer,
//	which hands /api on to the reporter at the address of its configuration -
//	nginx.conf. The viewer holds no address of the reporter of its own.
//
// @implements SR_62@3.1.1
export function apiBase(location) {
	if (!location.port) {
		return location.protocol + "//" + location.hostname;
	}
	return location.protocol + "//" + location.hostname + ":" + location.port;
}

//	a query string from pairs, every value encoded
//
//	The old code encoded level, launch, platform, stream, function and feature
//	and left organization, rproject, release, lproject and library raw. Those
//	five carry names like "library-1.1.1.7", where it makes no difference -
//	until one of them carries a space or an ampersand, and then the request is
//	quietly a different request. Encoding a value that needs none gives the
//	same string back.
//
//	A value not chosen - undefined, null or empty - is not sent at all
//	(SR_20): every one is a star or no key. It went as "key=" until
//	2026-12-11, which the reporter read as every one as well, but which says
//	"the empty value" to anyone reading the request; and never as the words
//	"undefined" and "null".
//
// @implements SR_20@2.2.1
function query(pairs) {
	return pairs
		.filter(([, value]) => value !== undefined && value !== null && value !== "")
		.map(([key, value]) => "&" + key + "=" + encodeURIComponent(String(value)))
		.join("");
}

//	the five that say which data is on screen at all
//
// @implements SR_16@2.1.1
function scope(p) {
	return [
		["organization", p.organization],
		["rproject", p.rproject],
		["release", p.release],
		["lproject", p.lproject],
		["library", p.library],
	];
}

//	the three the sidebar narrows a platform's work by
//
// @implements SR_18@3.1.1, SR_20@2.2.1
function platformFilter(p) {
	return [
		["launch", p.launch],
		["platform", p.platform],
		["stream", p.stream],
	];
}

//	the priority the sidebar narrows by, a star for all of them
//
//	Its own pair rather than part of the group above, because it narrows
//	something else: the three above say which platform's work is on screen,
//	this one says how urgent the work has to be. The reporter filters on it in
//	processFilterOnRequirements, per object and at every level.
//
//	Sent by every url of the four tabs that offer a priority select - the
//	feature tab's two as well since 2026-12-09 (SR_77). Until then the feature
//	tab had no select and sent none, because a value it could not show had
//	narrowed its table without saying so: measured on 2026-10-10, a "high"
//	left over from the requirements tab turned 159 rows into none. With the
//	select on that tab too, the value is on screen wherever it narrows. None of
//	the routes asks for the key, and an unsent one arrives empty, which is
//	every priority.
//
// @implements SR_19@2.1.1, SR_20@2.2.1, SR_77@1.1.1
function priorityFilter(p) {
	return [["priority", p.priority]];
}

//	the process generated data is read as, empty for the project's own head
//
//	Sent by the urls of the routes that read a head - the maturity tables,
//	the states, the components and the artifacts - and answered only where
//	the reporter holds generated data, which carries keys and is read as any
//	process. A branch ignores it: its projects carry their own heads.
//
// @implements SR_33@1.2.1
function processFilter(p) {
	return [["process", p.process]];
}

//	the safety class, beside the priority and sent by the same urls
//
//	A star for every class, the way the priority sends one. The routes keep an
//	object that carries none whatever is asked for, as they do for priority.
//
// @implements SR_19@2.1.1, SR_20@2.2.1, SR_77@1.1.1
function safetyFilter(p) {
	return [["safety", p.safety]];
}

//	the component and the unit the code tab narrows by, since 2026-11-11
//
//	Sent only where a caller hands them over, which is the code tab alone:
//	the reporter reads them for the code column and nowhere else, and a key
//	the other tabs cannot show should not travel with their requests.
//
// @implements SR_27@1.2.1
function codeFilter(p) {
	if (p.component === undefined && p.unit === undefined) {
		return [];
	}
	return [["component", p.component], ["unit", p.unit]];
}

//	the levels above each row, since 2026-11-18
//
//	Sent only when switched on: the reporter builds the chain above a row
//	where above=true asks for it, as it costs a walk of the whole tree, and
//	the code tab, which asks the same route, has its chain anyway.
//
// @implements SR_4@1.2.1
function aboveFilter(p) {
	return p.above ? [["above", p.above]] : [];
}

//	the filter below the rows as well, since 2026-12-29
//
//	Sent only when switched on, as the levels above: the reporter narrows the
//	rows of a table by the filter and, with below=true, every object linked
//	below them as well. Off by default, the user's call of 2026-12-29.
//
// @implements SR_100@2.1.1
function belowFilter(p) {
	return p.below ? [["below", p.below]] : [];
}

//	the keys in the cells instead of their count, since 2026-11-18
//
//	Sent only when switched on, as the levels above: each cell then says
//	"SYS_4 = approved, SYS_5 = draft", one row per subject still.
//
// @implements SR_5@1.2.1
function keysFilter(p) {
	return p.keys ? [["keys", p.keys]] : [];
}

//	the functions or the features the band offers, "functions" or "features"
//
//	Off the release and the library, and off the level the tab shows where
//	it shows one: function and feature are set on each level of its own, so
//	the requirements, tests and code tabs send theirs, the feature tab none
//	and gets the entries of the roots. Decided 2026-11-12. The process only
//	with a level, which is when the reporter reads the head. It sent
//	selectedLevelToShow as the level before, a view such as "SYS+SWE", which
//	the reporter did not read.
//
// @implements SR_78@3.1.1
export function entriesListUrl(base, list, p) {
	const pairs = [
		["format", "json"],
		...scope(p),
	];
	if (p.level) {
		pairs.push(["level", p.level], ...processFilter(p));
	}
	return base + "/api/v1/configuration/" + list + "?" + query(pairs).slice(1);
}

//	the components of the detailed design with their units, for the two
//	selects of the code tab
//
// @implements SR_16@2.1.1, SR_27@1.2.1
export function componentListUrl(base, p) {
	return base + "/api/v1/configuration/components?" + query([
		["format", "json"],
		["organization", p.organization],
		["rproject", p.rproject],
		["release", p.release],
		["lproject", p.lproject],
	]).slice(1);
}

//	the maturity table of the feature tab, narrowed by function and feature
//
//	Both of them, since 2026-10-10. A mode said which one to send - "functions"
//	sent the function and "features" the feature - because there were two tabs
//	for it. The route lists by feature either way and reads both filters, so
//	the functions tab was this table narrowed to one function, and the two have
//	been one tab since. An empty value selects everything.
//
//	By function, feature, priority and safety class, the four the tab offers.
//
// @implements SR_8@1.2.1, SR_20@2.2.1, SR_77@1.1.1, SR_100@2.1.1
export function maturityUrl(base, p) {
	return base + "/api/v1/maturity/features?" + query([
		["format", "json"],
		...scope(p),
		["level", p.level],
		...platformFilter(p),
		["function", p.function],
		["feature", p.feature],
		...priorityFilter(p),
		...safetyFilter(p),
		...belowFilter(p),
		...processFilter(p),
	]).slice(1);
}

//	the single requirements under the chosen level
//
//	No maturity: this route lists the requirements themselves, and the
//	aggregation the flag switches has nothing to aggregate.
//
//	No function, since 2026-11-29, the user's call: the requirements, tests
//	and code tabs that ask this have no function select, and a key they cannot
//	show is a filter nobody can see - the reason priorityFilter gives. The
//	route still reads it; unsent, it arrives empty, which is every function.
//
//	A key named goes as key, the requirements tab's alone: the reporter then
//	answers the row of that key, and the level that holds it where no level
//	is sent.
//
// @implements SR_20@2.2.1, SR_96@1.1.1, SR_100@2.1.1
export function requirementsUrl(base, p) {
	const pairs = [
		["format", "json"],
		...scope(p),
		["level", p.level],
		["key", p.key],
		["launch", p.launch],
		["feature", p.feature],
		["platform", p.platform],
		["stream", p.stream],
		...priorityFilter(p),
		...safetyFilter(p),
		...codeFilter(p),
		...aboveFilter(p),
		...belowFilter(p),
		...keysFilter(p),
		...processFilter(p),
	];

	return base + "/api/v1/maturity/requirements?" + query(pairs).slice(1);
}

//	the states of one level over the libraries, which is what the chart draws
//
//	Written out twice before this - once for the requirements tab and once for
//	the testcases tab - and both of them sent four keys where the route reads
//	six. feature and priority were never sent, so the picture stood for the
//	whole level while the table beside it showed one feature of one priority.
//
//	No scope(): this route reads organization, rproject and lproject and not
//	release or library, because a chart over the libraries cannot be narrowed
//	to one of them and still be a chart over them.
//
//	launch, platform and stream since 2026-10-15: a bar is the table of its
//	release, so it narrows by what the table narrows by. Without them the bar
//	of SYS.1 tests counted both platforms - 614 beside a table of 194.
//
//	No function since 2026-11-29, for the reason requirementsUrl gives: the
//	same three tabs draw this chart.
//
// @implements SR_16@2.1.1, SR_20@2.2.1, SR_25@1.2.1, SR_26@1.2.1
export function statesUrl(base, p) {
	const pairs = [
		["format", "json"],
		["organization", p.organization],
		["rproject", p.rproject],
		["lproject", p.lproject],
		["level", p.level],
		["launch", p.launch],
		["platform", p.platform],
		["stream", p.stream],
		["feature", p.feature],
		...priorityFilter(p),
		...safetyFilter(p),
		...codeFilter(p),
		...processFilter(p),
	];

	return base + "/api/v1/maturity/states?" + query(pairs).slice(1);
}

//	the requirements of one feature as a tree
//
//	The fourth url that was written out by hand, and the one that showed why
//	that matters: it sent neither launch nor platform nor stream, which the
//	route reads - so the tree ignored three of the sidebar's selections while
//	the tables beside it honoured them. Measured before the change: the same 11
//	requirements either way on the generated data, so nothing moves today - but
//	the keys are read, and a key read and not sent is an empty filter.
//
//	No level: features.go has `filterTrace.Level = c.Query("level")` commented
//	out, so the route does not read it. direction went from the url on
//	2026-10-12: the route answers downwards, which is the only way the viewer
//	ever asked.
//
//	The same four as the table, so the two views of the tab narrow alike.
//
// @implements SR_20@2.2.1, SR_77@1.1.1
export function featureTreeUrl(base, p) {
	const pairs = [
		["format", "json"],
		...scope(p),
		["function", p.function],
		["feature", p.feature],
		...priorityFilter(p),
		...safetyFilter(p),
		...platformFilter(p),
	];

	return base + "/api/v1/requirements/features?" + query(pairs).slice(1);
}

//	the five tabs whose url was written out in their loader
//
//	Here since 2026-10-15, so that what a tab sends can be read off in one
//	place: the status band marks the filters a tab applies by asking these,
//	see appliedFilters in tabs.js. The urls are the ones the loaders built.

//	the projects of an organization
//
// @implements SR_16@2.1.1
export function projectsUrl(base, p) {
	return base + "/api/v1/configuration/projects?" + query([
		["format", "json"],
		["organization", p.organization],
	]).slice(1);
}

//	the stores of an organization
//
// @implements SR_16@2.1.1
export function systemsUrl(base, p) {
	return base + "/api/v1/configuration/systems?" + query([
		["format", "json"],
		["organization", p.organization],
		...processFilter(p),
	]).slice(1);
}

//	the baselines of an rproject: every release of it, and the libraries of
//	the lproject chosen, or of every lproject where the band holds `*` or none
//
// @implements SR_16@2.1.1, SR_38@1.2.1
export function baselinesUrl(base, p) {
	return base + "/api/v1/configuration/baselines?" + query([
		["format", "json"],
		["organization", p.organization],
		["rproject", p.rproject],
		["lproject", p.lproject],
	]).slice(1);
}

//	the components of a release, in the subsystem and the library chosen
//
//	The band's lproject and library: the tab shows the components of the
//	chosen subsystem as the library chosen delivered them, and the reporter
//	takes the newest library where none is. lproject was a star until
//	2026-11-13, when the api began to refuse one, and is again where the
//	reporter offers it since 2026-11-25; the library was a star until
//	2026-11-16, and every library showed the newest one's numbers. Since
//	2026-11-25 a star on either is a star on both, and the reporter counts
//	each lproject in the newest library it delivered.
//
// @implements SR_16@2.1.1
export function componentsUrl(base, p) {
	return base + "/api/v1/maturity/components?" + query([
		["format", "json"],
		["organization", p.organization],
		["rproject", p.rproject],
		["release", p.release],
		["lproject", p.lproject],
		["library", p.library],
		//	what is counted: R, SC, TP, TC or TR - the reporter chooses the
		//	column off the head and names it in each row, since 2026-11-25
		["kind", p.kind],
		...processFilter(p),
	]).slice(1);
}

//	the artifacts of the rproject and the lproject
//
//	No release and no library since 2026-10-17: the tab lists every artifact
//	of the two projects, the ones no baseline labelled among them, and its
//	table's filter narrows to a delivery.
//
// @implements SR_16@2.1.1, SR_35@2.1.1
export function artifactsUrl(base, p) {
	return base + "/api/v1/configuration/artefacts?" + query([
		["format", "json"],
		["organization", p.organization],
		["rproject", p.rproject],
		["lproject", p.lproject],
		...processFilter(p),
	]).slice(1);
}

//	what the api says about its own build
//
//	No parameters, so this one is a path and not a query. It is here rather
//	than written out at the call site for the reason the other four are: the
//	route is one thing, and urls.test.js reads it from here.
export function versionUrl(base) {
	return base + "/api/v1/version";
}

//	the clauses of the norm in one release, each with its state
//
//	Since 2026-10-18. The scope of a release and the process, nothing of a
//	platform: a clause is addressed by requirements, whatever they are
//	launched on.
//
// @implements SR_30@2.1.1
export function complianceUrl(base, p) {
	return base + "/api/v1/maturity/compliance?" + query([
		["format", "json"],
		...scope(p),
		...processFilter(p),
	]).slice(1);
}

//	the clauses per release, open, addressed and verified - every release of
//	the rproject, so no release goes out
//
// @implements SR_16@2.1.1, SR_32@1.2.1
export function complianceStatesUrl(base, p) {
	return base + "/api/v1/maturity/compliance/states?" + query([
		["format", "json"],
		["organization", p.organization],
		["rproject", p.rproject],
		["lproject", p.lproject],
		["library", p.library],
		...processFilter(p),
	]).slice(1);
}
