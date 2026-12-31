//	what a chart of artifacts counts: per level or per category
//
//	The level is where the head puts an artifact, the category what it holds.
//	Extracted data puts every file on d1, the level of the documents, so per
//	level its chart is one bar; generated data gives each artifact the level
//	of what it holds. Per category the two can be read side by side.
//
//	The switch stands in the band, right of the name of the tab, as that of the
//	projects chart does (#626); it stood above the chart until then.
//
// @implements SR_36@3.1.1, SR_84@2.1.1
export const countedBys = [
  { key: 'level', label: 'level' },
  { key: 'category', label: 'category' },
];
