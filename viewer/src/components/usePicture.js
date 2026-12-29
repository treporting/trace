import { useCallback, useState } from 'react';
import { flushSync } from 'react-dom';
import { useGenerateImage } from 'recharts-to-png';
import { FilterAllLabel, filterChosen } from '../filters';
import ChartTitle from './ChartTitle';

//	the picture of a chart, as the download button hands it out
//
//	Drawn once more before it is taken: headed by the scope the chart was drawn
//	for and without its zoom bar, and back to the screen's way once taken. A
//	saved png carries no band to say which organization, rproject, release,
//	lproject, library, platform, launch and stream it shows, and a zoom bar in
//	it does nothing. On the screen the band says the scope and the bar zooms,
//	so neither changes there.
//
//	picturing is true while the picture is drawn: a chart heads itself with
//	PictureHeading and leaves its zoom bar out while it is. take draws that at
//	once - flushSync, so it is on the page when recharts-to-png is asked for
//	the image - and not by waiting for an effect, which a test inside act
//	would only run after take had returned.
//
//	A chart draws its series without animation while picturing is true, by
//	animate: drawn
//	once more without its zoom bar, recharts would start the areas of the
//	states and the compliance chart from nothing again, and the picture was
//	taken before they had grown - an empty chart under the right heading.
//
// @implements SR_47@2.2.1
export default function usePicture() {

  const [getPng, { ref }] = useGenerateImage({ type: 'image/png' });
  const [picturing, setPicturing] = useState(false);
  const take = useCallback(async () => {
    flushSync(() => setPicturing(true));
    try {
      return await getPng();
    } finally {
      setPicturing(false);
    }
  }, [getPng]);

  //	the isAnimationActive of a series: off while the picture is drawn, and
  //	otherwise not given, so recharts keeps its own default
  const animate = picturing ? false : undefined;

  return { ref, picturing, animate, take };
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
