//	the build, as one identification of what is running: this viewer's counter,
//	then the revision the api reports of itself
//
//	The counter is the build's stamp, "unknown" where the build stamped none -
//	a plain `npm run dev` - and then it is shown as "unknown" and not as
//	"vunknown": the v says a number follows, which it did until 2026-12-11.
//	A revision the api does not answer is shown as unknown as well; until
//	2026-12-28 the dot and the revision were left off.
//
// @implements SR_41@2.1.1, SR_42@3.2.1, SR_69@1.2.1
export function versionOf(build, apiRevision) {
	const viewer = !build || build === "unknown" ? "unknown" : "v" + build;
	return viewer + "." + answered(apiRevision);
}

//	a value the reporter answers about itself, unknown where it answers none -
//	when it was built, which data set it answers from
//
// @implements SR_42@3.2.1
export function answered(value) {
	return value ? value : "unknown";
}
