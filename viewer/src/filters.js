//	the filter selections of the band, and what "every one of them" is

//	FilterAll is the value that means every one of them.
//
//	A star, as priority and safety send it, since 2026-12-09 (SR_20: every
//	one as `*` or not at all). It was the empty string, because the routes
//	read a star for function and feature as an ordinary value then and found
//	nothing under it; the reporter reads both the same way now - measured on
//	2026-12-09, empty, star and none answer the same rows.
//
// @implements SR_20@2.2.1
export const FilterAll = "*";

//	FilterAllLabel is what the all entry reads as on screen: the star it sends.
export const FilterAllLabel = "*";

//	filterChosen says whether this selection names something.
//
//	Both spellings, the star and the empty value a state may still hold before
//	its list arrives. This is the same question storage asks as
//	FilterChosen, and the two have to agree - a view that is only meaningful
//	for one named feature is decided by it on this side.
export function filterChosen(value) {
	return value !== FilterAll && value !== "";
}

//	keptOrAll is the selection to hold after its list has been reloaded.
//
//	Kept where the new list still has it, and "all" otherwise. It fell back to
//	the first entry of the list before, and that was the whole fault: the
//	feature select sat on the feature tab alone, where picking one is the
//	point, so nobody minded that the state could not say "every feature". With
//	the select on the requirements and the testcases tab too, that fallback
//	meant neither table could be read for a whole level - there was always a
//	feature filter, set by the loader rather than by anyone.
//
//	FilterAll is held without being in the list. The list comes from the api
//	and holds the names that exist; "all" is not one of them, and "EMPTY" -
//	the bucket for the objects that carry no feature - is, because picking it
//	is a question somebody can mean.
//
// @implements SR_22@3.1.1
export function keptOrAll(list, chosen) {

	if (chosen === FilterAll) {
		return FilterAll;
	}

	return Array.isArray(list) && list.includes(chosen) ? chosen : FilterAll;
}

//	keptOrFirst is the selection to hold for platform, launch and stream.
//
//	Not keptOrAll: those three may not be empty on the wire. maturity/features,
//	maturity/requirements and features/tree all refuse a request without
//	platform, launch or stream with 422. Platform and launch offer a star
//	beside their names since 2026-12-10 - see platformChoices - and the stream
//	none, so the selection is one of the list or, for those two, the star.
//
//	Kept where the new list still has it, the first otherwise. An empty list
//	leaves the choice alone: a scope whose requirements name no platform cannot
//	be asked about one, and the answer to that is an empty table rather than a
//	422 on every request.
//
// @implements SR_22@3.1.1
export function keptOrFirst(list, chosen) {

	if (!Array.isArray(list) || list.length === 0) {
		return chosen;
	}

	return list.includes(chosen) ? chosen : list[0];
}

//	the views a choice of the view select names, and whether a column stands
//	in one of them
//
//	The choice is its parts joined by "+": SYS, SWE, SYS+SWE, RISK+SYS and
//	RISK+SYS+SWE since 2026-10-18, the user's list. A column stands in the
//	views the server gives it, "sys", "swe", "sys,swe" or "risk", and is shown
//	where one of them is chosen. SYS+SWE was no filter at all until that day,
//	which was right while every column stood in sys or swe and drew the
//	hazard columns once they came.
export function viewsOf(choice) {
	return String(choice || "").toLowerCase().split("+").map((v) => v.trim()).filter(Boolean);
}

/** @implements SR_28@2.1.1 */
export function standsInView(columnViews, choice) {
	const chosen = viewsOf(choice);
	const views = Array.isArray(columnViews)
		? columnViews
		: String(columnViews || "").split(",").map((v) => v.trim());
	return views.some((view) => chosen.includes(view));
}

//	the platforms to choose from: every one, then those the reporter answers
//
//	The star as the first entry since 2026-12-10. The reporter reads it as
//	every platform - measured on the generated data that day: platform=* with
//	launch=* answers 224 rows. It was not offered before, when the filter
//	compared it as a name and matched nothing.
//
//	A star the reporter answers itself is not offered twice: the live data
//	carry "*" as their platform and launch where they name none, and
//	/configuration answers it as one.
//
// @implements SR_18@3.1.1
export function platformChoices(platforms) {
	return [FilterAll, ...(platforms || []).map((item) => item.platform)
		.filter((platform) => platform !== FilterAll)];
}

//	the launches to choose from: every one alone where every platform is
//	chosen, and the launches of the platform where one is
//
//	A launch belongs to its platform, so every launch goes with every
//	platform and one platform with one of its own - one platform with every
//	launch narrowed nothing, measured: platform-1 with launch=* answered the
//	224 rows of every platform. The user's call of 2026-12-10, trace #163;
//	the launch offered a star of its own beside any platform the same day.
//
//	A platform that names no launch of its own has every one alone, which is
//	the only launch the request can send for it.
//
// @implements SR_18@3.1.1
export function launchChoices(platforms, platform) {
	if (platform === FilterAll) {
		return [FilterAll];
	}
	const chosen = (platforms || []).find((item) => item.platform === platform);
	const launches = ((chosen && chosen.launches) || []).filter((launch) => launch !== FilterAll);
	return launches.length > 0 ? launches : [FilterAll];
}

//	the launch to hold once the platform is chosen, or the list is answered
//	again: every one with every platform, and with one platform the launch
//	chosen where it has it, its first otherwise - its list offers no every one
//	(SR_22). Keeping a launch of another platform would send a pair the data
//	do not carry.
//
// @implements SR_18@3.1.1, SR_22@3.1.1
export function launchAfter(platforms, platform, launch) {
	const choices = launchChoices(platforms, platform);
	return choices.includes(launch) ? launch : choices[0];
}

//	the platform to hold once the list is answered again: the one chosen
//	where the list still has it, every one otherwise - the list offers it
//	(SR_22). A first load, where none is chosen yet, holds every one.
//
// @implements SR_18@3.1.1, SR_22@3.1.1
export function platformAfter(platforms, platform) {
	return platformChoices(platforms).includes(platform) ? platform : FilterAll;
}

//	the entries of a select of function, feature, priority or safety class:
//	every one first, then those the reporter answers, in its order
//
//	The reporter's order and not one of the viewer's: it answers the
//	priorities and the safety classes in the order the configuration of the
//	project gives them, lowest first, since 2026-12-10. The priorities were a
//	fixed list here until then - high, medium, low. A star the reporter
//	answers is not offered twice.
//
// @implements SR_78@3.1.1
export function choicesOf(list) {
	return [FilterAll, ...(list || []).filter((entry) => entry !== FilterAll)];
}
