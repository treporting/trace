//	the lower end of a logarithmic count axis
//
//	Below 1 and not at it. A bar is drawn from its base to its value, and the
//	base of the first segment of a stack is 0, which a logarithmic axis cannot
//	place - allowDataOverflow clips it to the lower end of the domain. With the
//	domain starting at 1, a bar of one artifact ran from 1 to 1 and had no
//	height: the artifacts tab showed nothing for SWE.1, SWE.2, SYS.2, SYS.3 and
//	SWE.6 TC, one artifact each, and the systems tab the same for a level of
//	one at the foot of a store's stack. Half a step down gives a count of one
//	the height of the step from 0.5 to 1, the same as from 1 to 2.
//
//	The axis then starts at 0.5, which no count is. That is the price, and the
//	ticks say it: they are drawn at the powers of ten the data reaches.
export const logCountDomain = [0.5, 'auto'];

//	whether a count of one is drawn with any height on that axis
export function oneHasHeight(domain) {
	return typeof domain[0] === 'number' && domain[0] > 0 && domain[0] < 1;
}
