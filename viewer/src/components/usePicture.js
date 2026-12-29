import { useCallback, useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { useGenerateImage } from 'recharts-to-png';
import { FilterAllLabel, filterChosen } from '../filters';
import ChartTitle from './ChartTitle';

//	the picture of a chart, as the download button hands it out
//
//	A copy of the chart, drawn off the screen for as long as the picture is
//	taken: headed by the scope the chart was drawn for and without its zoom bar.
//	A saved png carries no band to say which organization, rproject, release,
//	lproject, library, platform, launch and stream it shows, and a zoom bar in
//	it does nothing. On the screen the band says the scope and the bar zooms,
//	so neither changes there.
//
//	A copy and not the chart itself drawn once more: drawn the picture's way
//	and back, the chart on the screen lost its zoom bar and grew a heading for
//	a moment, and that flickered - the user's of 2026-12-29.
//
//	A chart draws itself by a function of one flag, picture, and hands it to
//	Pictured, which draws it for the screen and, while a picture is taken, the
//	copy. take draws the copy at once - flushSync, so it is on the page when
//	recharts-to-png is asked for the image - and not by waiting for an effect,
//	which a test inside act would only run after take had returned.
//
//	The copy is as wide as the chart on the screen. Its ResponsiveContainer is
//	told that width from the start - initial - since it measures only after
//	the first drawing, too late for the picture, and its series are drawn
//	without animation - animation - or the picture caught them before they had
//	grown: an empty chart under the right heading.
//
// @implements SR_47@2.2.1
export default function usePicture() {

  const [getPng, { ref }] = useGenerateImage({ type: 'image/png' });
  const screen = useRef(null);

  //	the width of the copy, and 0 while none is drawn
  const [width, setWidth] = useState(0);

  const take = useCallback(async () => {
    const measured = screen.current ? screen.current.getBoundingClientRect().width : 0;
    flushSync(() => setWidth(measured > 0 ? measured : 1200));
    try {
      await drawnIn(screen.current);
      return await getPng();
    } finally {
      setWidth(0);
    }
  }, [getPng]);

  const initial = useCallback((picture) => (picture ? { width, height: -1 } : undefined), [width]);

  return { ref, screen, width, picturing: width > 0, initial, take };
}

//	drawnIn waits until the copy holds its chart, a frame at a time and for a
//	second at most
//
//	The copy is on the page once flushSync returns, but recharts draws the svg
//	into its ResponsiveContainer a moment later, initial width or not: taken at
//	once, the picture held the two headings over a blank. Measured in Chrome on
//	2026-12-29 - no svg when the copy was added, the chart in it by the next
//	turn of the event loop.
async function drawnIn(screen) {

  for (let frame = 0; frame < 60; frame++) {
    const copy = screen && screen.querySelector("[data-testid='picture']");
    if (copy && copy.querySelector('svg')) {
      return;
    }
    await new Promise((resolve) => requestAnimationFrame(() => resolve()));
  }
}

//	animation is the isAnimationActive of a series: off in the picture, and on
//	the screen not given, so recharts keeps its own default
export function animation(picture) {

  return picture ? false : undefined;
}

//	Pictured draws a chart for the screen and, while its picture is taken, the
//	copy the picture is taken of, off the screen - see usePicture
export function Pictured({ picture, drawing }) {

  return (
    <div style={{ width: '100%' }} ref={picture.screen}>
      {drawing(false)}
      {picture.picturing && (
        <div ref={picture.ref} data-testid="picture"
          style={{ position: 'fixed', left: -100000, top: 0, width: picture.width, background: 'white' }}>
          {drawing(true)}
        </div>
      )}
    </div>
  );
}

//	headingOf is the line that heads a picture: each entry of the scope with its
//	value, a star where it narrows nothing - what the select says.
//
// @implements SR_47@2.2.1
export function headingOf(scope) {

  return (Array.isArray(scope) ? scope : [])
    .map((entry) => `${entry.name}='${filterChosen(entry.value || '') ? entry.value : FilterAllLabel}'`)
    .join(', ');
}

//	PictureHeading heads a picture with its scope, see headingOf - as the title
//	of the chart is written, so the two lines read alike
export function PictureHeading({ scope }) {

  return (
    <div data-testid="picture-heading">
      <ChartTitle>{headingOf(scope)}</ChartTitle>
    </div>
  );
}
