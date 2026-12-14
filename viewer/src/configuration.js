//	what the api answers for the scope, and what the band needs of it

//	the lists the band turns into selects
//
//	Named here rather than read out of the answer, because the question is not
//	"what did it send" but "can the band be drawn from it". The render indexes
//	each of these - configuration.organizations.length and .map - so one of
//	them missing takes the page down rather than narrowing it.
export const scopeLists = [
	'organizations', 'rprojects', 'lprojects', 'releases', 'libraries',
];

//	isConfiguration says whether this answer can be the configuration.
//
//	The five lists and nothing else. platforms and streams are read with a
//	fallback where they are used - a scope whose requirements name no platform
//	is an answer and not a fault - and the five single values are written into
//	the selection, where an undefined reads as "nothing chosen".
//
//	It exists because an answer of another shape replaced the configuration and
//	the next render threw: "Cannot read properties of undefined (reading
//	'length')", with the page gone and the console the only place that said so.
//	Found on 2026-10-11 by a test stub that answered every route with the
//	version payload. The service does not do that - but nothing between the
//	fetch and the render would have stopped it either.
//
//	Kept apart from the state it guards so that the question can be asked in a
//	test without a browser.
export function isConfiguration(answer) {
	if (!answer || typeof answer !== 'object' || Array.isArray(answer)) {
		return false;
	}

	return scopeLists.every((name) => Array.isArray(answer[name]));
}

//	awayReason is what the band says when an answer means the reporter is not
//	available, and null when the answer is one to read.
//
//	503 is the reporter itself saying it is not ready - building its data, or
//	not reaching its source - and its text is the reason. 502 and 504 come
//	from the proxy in front of it when the reporter is gone or does not answer
//	in time; their body is the proxy's page, so the status names the reason.
//	Only 503 made the band say anything until 2026-12-09, and only on the
//	configuration: with the reporter gone, every view stayed silent (SR_56).
//
// @implements SR_56@1.2.1
export function awayReason(status, statusText, text) {
	if (status === 503) {
		return text || 'it is not ready';
	}
	if (status === 502 || status === 504) {
		return 'it cannot be reached (' + status + (statusText ? ' ' + statusText : '') + ')';
	}
	return null;
}

//	refusalReason is what the view says when the reporter refused the request,
//	and null when it did not.
//
//	A 4xx answer is the reporter saying it cannot answer what was asked -
//	a value it does not know, a key it does not read - and its text is the
//	reason. That reason went to the console alone until 2026-12-11, and the
//	view stayed empty or kept the answer before (SR_57).
//
// @implements SR_57@1.2.1
export function refusalReason(status, statusText, text) {
	if (status >= 400 && status < 500) {
		return text || statusText || String(status);
	}
	return null;
}
