//	the errors and warnings of the viewer, in the console of the browser
//
//	Each with the time it happened and its cause, so that a line in the
//	console can be put next to the reporter's log. They went to console.log
//	until 2026-12-09, with no time and neither as an error nor as a warning,
//	so the console's own filters did not find them either.
//
//	console.error and console.warn: the browser marks them as such and keeps
//	the stack, which console.log does not.

//	the time a line is written, as the reporter writes its own
export function stamp(now = new Date()) {
	return now.toISOString();
}

//	logError says that something failed: what was asked, and why it failed.
//
// @implements SR_63@2.1.1
export function logError(cause, now = new Date()) {
	console.error(stamp(now) + ' error: ' + cause);
}

//	logWarning says that something went wrong and the viewer went on - with
//	the configuration on screen, say.
//
// @implements SR_63@2.1.1
export function logWarning(cause, now = new Date()) {
	console.warn(stamp(now) + ' warning: ' + cause);
}
