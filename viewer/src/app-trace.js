import ReactDOM from 'react-dom/client';
import React, { Component } from 'react';
import { Navbar, Nav, Form, Dropdown, Button, Offcanvas } from 'react-bootstrap';
import { Spinner } from 'react-bootstrap';
import 'bootstrap/dist/css/bootstrap.css';

import { BsMenuButton } from "react-icons/bs";
import { BsXLg } from "react-icons/bs";
import { BsDownload } from 'react-icons/bs';
import { BsSearch } from 'react-icons/bs';
import { BsTable } from "react-icons/bs";
import { BsGraphUp } from "react-icons/bs";

import TableArtifacts from './components/TableArtifacts';
import TableMaturity, { markedColumns } from './components/TableMaturity';
import TableBaselines from './components/TableBaselines';
import ChartStates from './components/ChartStates';
import TableComponents from './components/TableComponents';
import ChartComponents from './components/ChartComponents';
import TableProjects from './components/TableProjects';
import ChartProjects, { projectCounts } from './components/ChartProjects';
import TableSystems from './components/TableSystems';
import ChartSystems from './components/ChartSystems';
import ChartBaselines from './components/ChartBaselines';
import ChartArtifacts from './components/ChartArtifacts';
import ChartFeatureTree from './components/ChartFeatureTree';
import TableCompliance from './components/TableCompliance';
import ChartCompliance from './components/ChartCompliance';
import * as d3 from 'd3v4';
import StatusBar from './components/StatusBar';
import BuildMark from './components/BuildMark';
import Rail from './components/Rail';
import { navTabs, downloadable, chartable, tabLabel, appliedFilters, testKinds, testKindIn, testColumnOf,
	componentKinds, componentColumnOf, codeKinds, codeColumnOf, unitsOfComponent, viewsOfTab, viewOnTab,
	loadKeyOf, loadedAt, needsLoad, hintOf, entriesLevelOf, fileName } from './tabs';
import { FilterAll, FilterAllLabel, keptOrAll, keptOrFirst, standsInView, platformChoices, launchChoices,
	launchAfter, platformAfter, choicesOf } from './filters';
import { countsLines } from './counts';
import { isConfiguration, awayReason, refusalReason } from './configuration';
import { versionOf } from './version';
import { logError, logWarning } from './log';
import { apiBase, maturityUrl, requirementsUrl, statesUrl, featureTreeUrl, versionUrl,
	projectsUrl, systemsUrl, baselinesUrl, componentsUrl, artifactsUrl,
	complianceUrl, complianceStatesUrl, componentListUrl, entriesListUrl } from './urls';
import picture from './treporting.png';
import iconRequirements from './icon-requirements.svg';
import iconTestprocedures from './icon-testprocedures.svg';
import iconTestcases from './icon-testcases.svg';
import iconTestresults from './icon-testresults.svg';
import iconBaselines from './icon-baselines.svg';
import iconArtifacts from './icon-artifacts.svg';
import iconSourcecode from './icon-sourcecode.svg';
import iconObjectcode from './icon-objectcode.svg';

//	the version, in one place
//
//	The mark at the left of the band and the group at the foot both say it, so
//	a second spelling would be a second truth.
//
//	From the build since 2026-10-10, not by hand. It stood at v94 and was
//	raised in the same commit as the change it named, which worked as long as
//	nobody forgot - and the number it was compared against, the api's
//	revision, had already shown that a hand-set stamp can be wrong without
//	anyone noticing. VIEWER_BUILD is `git rev-list --count HEAD`, a counter
//	that only grows and that nobody has to remember: the Dockerfile takes it
//	as a build arg and webpack replaces the name with a literal.
//
//	The number jumped from 94 to 687 with the change, which is the count of
//	commits rather than of releases of this page. It only grows, so the served
//	page never appears to go backwards.
//
//	"unknown" where the build did not pass one - a plain `npm run dev`. The
//	api says the same for an unstamped build, for the same reason.
//
//	The leading 2 is gone. It counted nothing - the number beside it is what
//	moved on every change - and the band had no room for a part that says
//	nothing.
/* global VIEWER_BUILD */
const viewerBuild = VIEWER_BUILD;

//	the line that says the backend is away
//
//	Red, because it is the one state of this page where what is on screen is
//	not what the service holds. The band and the tables keep their content, so
//	without a colour it would read as a note rather than as a warning.
//	the hint under the band: what to do, in words
//
//	The feedback of 2026-10-22: a first look at the page did not say what to
//	do, and that the band's filters are fetched by the magnifier was not
//	clear. A strip in the colours of an info note, quieter than the backend
//	notice beside it.
const hintStyle = {
	background: '#e7f1ff',
	color: '#084298',
	border: '1px solid #b6d4fe',
	borderRadius: '4px',
	padding: '0.4rem 0.75rem',
	margin: '0.5rem',
	fontSize: '0.9rem',
};

//	the filters of the offcanvas, one table of two columns
//
//	The name left, the select or the switch right, every name in one style -
//	the user's call of 2026-11-19.
const filterGridStyle = {
	display: 'grid',
	gridTemplateColumns: 'max-content max-content',
	columnGap: '1rem',
	rowGap: '0.75rem',
	alignItems: 'center',
};

const filterLabelStyle = {
	margin: 0,
};

//	the switches, sized to the buttons above them
//
//	bootstrap draws a switch 2em by 1em, a third of the height of a button;
//	the user asked for it to fit them, 2026-11-19. No padding and no negative
//	margin, which bootstrap gives it for a label of its own beside it.
const switchStyle = {
	paddingLeft: 0,
	margin: 0,
	minHeight: 0,
};

const switchInputStyle = {
	width: '3rem',
	height: '1.5rem',
	float: 'none',
	marginLeft: 0,
	marginTop: 0,
	cursor: 'pointer',
};

const backendAwayStyle = {
	background: '#f8d7da',
	color: '#842029',
	border: '1px solid #f1aeb5',
	borderRadius: '4px',
	padding: '0.5rem 0.75rem',
	margin: '0.5rem',
	fontSize: '0.9rem',
};

//	the build, as one identification of what is running: this viewer's counter,
//	then the revision the api reports of itself
//
//	One string and no further claim. The api contributes its revision alone and
//	no counter of its own - a second counter would be a second thing to keep,
//	and the pair v86.c5fdbfe already says which build this is.
//
//	The api reports none yet, so the dot and the revision are left off rather
//	than filled with a placeholder. One line here completes it when
//	/api/v1/version answers.
//
//	When it was built is not part of the identification and hangs under the
//	mark instead, for the same reason: the foot carries what one reads at a
//	glance, the mark what one goes looking for.
//
// @implements SR_41@2.1.1, SR_42@2.1.1, SR_69@1.2.1
function buildVersion(apiRevision) {
  return versionOf(viewerBuild, apiRevision);
}

// app
export default class App extends Component {
	/** @implements SR_78@3.1.1 */
	constructor(props) {
		super(props);
		this.state = { 
			//	what the api says about itself, for the foot and the mark
			//
			//	Empty until there is a route that answers. buildVersion then
			//	leaves the dot off, and BuildMark drops a row with no value,
			//	so neither shows a placeholder.
			apiRevision: '',
			builtAt: '',
			//	which data the api answers from: mem=medium, file=... or
			//	db:branch
			//
			//	Not part of the version and not in the foot. Two reporters of
			//	the same build answer the same tables from a generated tree and
			//	from a gel branch - they were held to that on 2026-10-12 - so
			//	nothing on the page says which one is being asked, and the
			//	difference is four seconds a request against forty
			//	milliseconds. It belongs where one goes looking for it.
			apiData: '',
			//	how many objects of each type the api holds - see counts.js
			apiCounts: null,
			isLoading: false, 
			//	the filters each tab's view was last fetched with, by
			//	loadedAt - what needsLoad and the hint under the band read
			loaded: {},
			//	the level each tab's table was last fetched with, by loadedAt
			//
			//	What the frame of SR_83@2.1.1 marks: the level of the rows on
			//	screen, and not the one the select holds - chosen and not
			//	loaded yet, the frame would stand over a column the rows
			//	were not asked for.
			loadedLevel: {},
			//	the backend is not answering yet, and the page says so
			//
			//	The reporter generates its data at startup. It opens its port
			//	first and answers 503 while it builds, but a render instance
			//	woken from sleep is not there at all for a moment - so both a
			//	503 and a failed fetch land here. Until 2026-10-14 the page
			//	caught the failure, wrote a line to the console, switched the
			//	spinner off and showed its initial state: a band offering "*",
			//	empty tables. It looked finished, and a reload was the fix
			//	nobody knew about.
			backendPending: false,
			//	what was seen, for the line on screen
			backendSaid: '',
			//	the request the reporter refused, with its reason - see ask
			refused: null,
			isDownloading: false, 
			//	the two bands the page is framed by, in px, and the window
			//
			//	Measured and not written down: the navbar moves with the font
			//	size, with what the band carries on the tab in view and with it
			//	folding away on a narrow window; the status band wraps its
			//	filters as soon as the window is narrow. The three decide where
			//	Rail begins and ends, how much room is kept for the band, and
			//	how tall a table is.
			//
			//	px and not rem, so the arithmetic is arithmetic. A
			//	calc(100vh - A - B) was correct and unverifiable: jsdom's css
			//	serializer reads it back with a sign flipped, which is where
			//	these are checked.
			//
			//	56 and 34 are bootstrap's own heights for an unwrapped band -
			//	0.5rem padding twice around a 2.5rem nav row, and 4px twice
			//	around a 0.78rem line at 1.5 - and stand only until the first
			//	measurement, which is one frame.
			navbarHeight: 56,
			statusHeight: 34,
			viewport: window.innerHeight,
			sidebarOpen: false,
			selectedMode: "brand",
			// from options
			selectedOrganization: "*",
			selectedRProject: "*",
			selectedRelease: "*",
			selectedLProject: "",
			//	"" for none chosen, the newest - "*" is every lproject since
			//	2026-11-25, each in its newest library, see the handlers below
			selectedLibrary: "",
			//	the requirement column the requirements tab asks about, by key
			//
			//	Empty until /configuration answers, like selectedTestedLevel
			//	below: the head says which columns there are. It was "SYS.1",
			//	a name, until 2026-10-15 - the select shows the name and sends
			//	the key.
			selectedLevel: "",
			//	the key the requirements tab shows the row of, "" for none,
			//	and what the field holds before Enter asks for it
			selectedKey: "",
			keyInput: "",
			//	how much of the trace the tables show, and how wide the
			//	functions and features are read
			//
			//	"SYS+SWE" and not "SYS" since 2026-10-14. It reaches further
			//	than the name suggests: three tables take it as showLevel,
			//	and the requirements csv goes out with it. The function and
			//	feature lists were handed it as their level until 2026-11-12,
			//	which the reporter never read - see entriesLevelOf. So the first screen
			//	shows the whole trace rather than its upper half, and a reader
			//	who wants less narrows it in the offcanvas.
			selectedLevelToShow: "SYS+SWE",
			//	the testcases tab has a level of its own
			//
			//	Its six are the TC levels and none of them is in the list the
			//	requirements tab offers, so sharing selectedLevel would make
			//	switching tabs leave a level behind that the other route
			//	answers 422 for.
			//	the requirement level the tests tab asks about
			//
			//	One and not two. It used to hold a TC level and a TR level in
			//	two fields, out of two lists of names the viewer carried. The
			//	level is the same question for cases and for results - which
			//	of the paired columns is sent is what the TC/TR switch
			//	decides, see testLevel.
			//
			//	Empty until /configuration answers: the head says which levels
			//	have tests, and until then there is nothing to offer.
			selectedTestedLevel: "",
			//	and the same again for the results of those tests
			//
			//	A second piece of state and not one shared with the line
			//	above, for the reason that line gives: neither list holds a
			//	level of the other, so one field would carry a level the
			//	other side refuses. Switching TC/TR leaves each where it was.
			//	which kind of test the tab is of: TP, TC or TR
			//
			//	TP and TC in both views, TR in the chart alone: the table of
			//	this tab is a table of testcases and GetRequirements refuses a
			//	TR level with 422 - routers/level_test.go holds that on
			//	purpose, because a testresult has no object in the requirement
			//	tree. testKindIn is where that is enforced rather than here.
			selectedTestKind: "TC",
			//	what the components chart counts: R, TP, TC or TR
			//
			//	The table counts R whatever is chosen here. componentsKind is
			//	what the components in the state were loaded for, so a switch
			//	that has not been fetched yet does not put the new kind's words
			//	over the old kind's numbers.
			selectedComponentKind: "R",
			componentsKind: "R",
			//	what the projects chart counts, baselines or artifacts - both
			//	are columns of the table it draws, so the switch draws at once
			selectedProjectCount: "baselines",
			//	what the code tab shows: SC, and later sc2 and the object code
			selectedCodeKind: "SC",
			//	the component and the unit the code tab narrows to, a star for
			//	every one, and the components with their units to choose from
			selectedComponent: "*",
			selectedUnit: "*",
			componentList: [],
			// from navbar
			//
			//	Empty, because the first answer of /configuration names them.
			//	They stood at "platform-1", "1_branch-1" and "stream-1" until
			//	2026-10-10 - names out of the generated data, which only ever
			//	fitted the generated data. Nothing asks for a table before that
			//	answer arrives, so there is no request that could carry an empty
			//	one and be refused with 422.
			selectedPlatform: "",
			selectedLaunch: "",
			selectedStream: "",
			//	a star is every priority, the way it is every library
			//
			//	The filter keeps an object that carries no priority whatever is
			//	asked for, because the priority does not have to be set at all:
			//	it comes down from SYS.1 in the generated data, and the real
			//	data sets it where it sets it.
			selectedPriority: "*",
			//	a star is every safety class, as it is every priority
			selectedSafety: "*",
			//	the levels above each row on the requirements and the tests
			//	tab, off until switched on - see aboveFilter in urls.js
			showAbove: false,
			//	the keys in the cells instead of their count, on the
			//	requirements, the tests and the code tab - see keysFilter
			showKeys: false,
			//	the process the reporter reads generated data as, and the ones it
			//	offers - both out of /configuration, and empty where the reporter
			//	holds a branch: there each project carries its own head and there
			//	is nothing to choose. See Processes in storage.
			selectedProcess: "",
			processes: [],
			//	no function and no feature chosen, which is every one of them
			//
			//	"function-1" stood here, and with the band showing a feature select
			//	on the requirements and the testcases tab there is no longer any
			//	tab where a filter nobody set is harmless. The star of the band's
			//	all entry, which is what goes on the wire - see FilterAll.
			selectedFunction: FilterAll,
			selectedFeature: FilterAll,
			// from server
			artifacts: [],
			baselines: [],
			states: [],
			components: [],
			projects: [],
			systems: [],
			compliance: [],
			complianceStates: [],
			featureTree: null,
			selectedView: "table",
			maturityFeatures: {
				header: [], 
				rows: [], 
			},
			maturityRequirements: {
				header: [], 
				rows: [], 
			},
			//	the testcases tab draws the maturity table and the states chart
			//
			//	Its own two slots and not those of the requirements tab: both
			//	tabs ask the same two routes with a different level, and one
			//	slot for both would leave a tab showing the other's rows until
			//	its own answer arrived.
			maturityTestcases: {
				header: [], 
				rows: [], 
			},
			//	what the rows of the tests table were loaded for, TP or TC
			//
			//	The heading of their first column, so a switch that has not
			//	been fetched yet does not put the new kind's name over the old
			//	kind's rows - see componentsKind.
			maturityTestcasesKind: "TC",
			testcaseStates: [],
			//	the code tab, its table and its chart - slots of its own, for
			//	the reason the testcases tab has its own
			maturityCode: {
				header: [],
				rows: [],
			},
			codeStates: [],
			configuration: { 
				organization: "*",
				header: "*",
				//	the head's columns, as /configuration answers them
				//
				//	Each one says its name, the key its cell travels under and
				//	the views it stands in. The table held that list itself
				//	until 2026-10-14 - twenty entries, of which it overwrote
				//	the names from "header" and kept the rest.
				headerColumns: [],
				organizations: ["*"],
				rproject: "*",
				rprojects: ["*"],
				release: "",
				releases: ["*"],
				lproject: "",
				lprojects: [],
				library: "",
				libraries: ["*"],
			},
			functions: [],	
			features: [],
			//	the priorities the objects of the scope carry, from
			//	/configuration/priorities in the order of the project - see
			//	loadEntries. A fixed high, medium and low until 2026-12-10.
			priorities: [],
			//	the safety classes the data carries, from /configuration/safety
			//
			//	The select offers what the release carries, in the order the
			//	reporter answers - nothing but the star while no data sets one.
			safeties: [],
			//	which launches each platform has, and the streams
			//
			//	A launch belongs to one platform - it is the right half of a
			//	pair whose left half is the platform - so it hangs under it.
			//	A stream does not: every platform is tested in every stream,
			//	so the two selects are n by m and the streams stand on their
			//	own.
			//
			//	Empty until /configuration answers: these were written out
			//	here until 2026-10-10 - two platforms with three launches
			//	each and two streams, which was true of the generated data
			//	and of nothing else. loadConfiguration adopts what comes
			//	back, the same way it adopts the five scope names.
			platforms: [],
			streams: []
		};
		
		// used to pass as call-back-reference to chart for export
		this.currentChart = React.createRef();
		
		this.onSetSidebarOpen = this.onSetSidebarOpen.bind(this);
		this.handleButtonSidebar = this.handleButtonSidebar.bind(this);
		
		this.handleSelectNavItem = this.handleSelectNavItem.bind(this);
		this.handleButtonGet = this.handleButtonGet.bind(this);
		this.handleSelectHome = this.handleSelectHome.bind(this);
		this.loadSystems = this.loadSystems.bind(this);
		this.downloadSystems = this.downloadSystems.bind(this);
		this.handleButtonDownload = this.handleButtonDownload.bind(this);
		this.handleChangeSelectedOrganization = this.handleChangeSelectedOrganization.bind(this);
		this.handleChangeSelectedProcess = this.handleChangeSelectedProcess.bind(this);
		this.handleChangeSelectedRProject = this.handleChangeSelectedRProject.bind(this);
		this.handleChangeSelectedRelease = this.handleChangeSelectedRelease.bind(this);
		this.handleChangeSelectedLProject = this.handleChangeSelectedLProject.bind(this);
		this.handleChangeSelectedLibrary = this.handleChangeSelectedLibrary.bind(this);
		this.handleChangeSelectedView = this.handleChangeSelectedView.bind(this);
		this.handleChangeSelectedLevel = this.handleChangeSelectedLevel.bind(this);
		this.handleChangeKeyInput = this.handleChangeKeyInput.bind(this);
		this.handleSubmitKey = this.handleSubmitKey.bind(this);
		this.handleClearKey = this.handleClearKey.bind(this);
		this.handleChangeSelectedTestedLevel = this.handleChangeSelectedTestedLevel.bind(this);
		this.handleChangeSelectedTestKind = this.handleChangeSelectedTestKind.bind(this);
		this.handleChangeSelectedComponentKind = this.handleChangeSelectedComponentKind.bind(this);
		this.handleChangeSelectedProjectCount = this.handleChangeSelectedProjectCount.bind(this);
		this.handleChangeSelectedCodeKind = this.handleChangeSelectedCodeKind.bind(this);
		this.handleChangeSelectedComponent = this.handleChangeSelectedComponent.bind(this);
		this.handleChangeSelectedUnit = this.handleChangeSelectedUnit.bind(this);
		this.handleChangeSelectedLevelToView = this.handleChangeSelectedLevelToView.bind(this);
		this.handleChangeSelectedPlatform = this.handleChangeSelectedPlatform.bind(this);
		this.handleChangeSelectedLaunch = this.handleChangeSelectedLaunch.bind(this);
		this.handleChangeSelectedStream = this.handleChangeSelectedStream.bind(this);
		this.handleChangeSelectedPriority = this.handleChangeSelectedPriority.bind(this);
		this.handleChangeSelectedSafety = this.handleChangeSelectedSafety.bind(this);
		this.handleChangeShowAbove = this.handleChangeShowAbove.bind(this);
		this.handleChangeShowKeys = this.handleChangeShowKeys.bind(this);
		this.handleChangeSelectedFunction = this.handleChangeSelectedFunction.bind(this);
		this.handleChangeSelectedFeature = this.handleChangeSelectedFeature.bind(this);
		// eventHandler at backend
		// functions to load data
		this.loadArtifacts = this.loadArtifacts.bind(this);
		this.loadMaturity = this.loadMaturity.bind(this);
		this.downloadMaturity = this.downloadMaturity.bind(this);
		this.loadRequirements = this.loadRequirements.bind(this);
		this.downloadRequirements = this.downloadRequirements.bind(this);
		this.loadTestcases = this.loadTestcases.bind(this);
		this.loadTestcaseStates = this.loadTestcaseStates.bind(this);
		this.downloadTestcases = this.downloadTestcases.bind(this);
		this.loadCode = this.loadCode.bind(this);
		this.loadCodeStates = this.loadCodeStates.bind(this);
		this.downloadCode = this.downloadCode.bind(this);
	}
	//	what the api says about its own build, for the foot and the mark
	//
	//	It does not block anything and it does not set isLoading: the page is
	//	usable without it, and a reporter too old to know the route answers
	//	404. The two fields then stay empty and both places leave them out,
	//	which is what they did before this route existed.
	//
	// @implements SR_41@2.1.1, SR_44@1.2.1, SR_69@1.2.1
	async loadVersion() {
		try {
			const response = await this.ask(versionUrl(apiBase(window.location)));
			if (!response.ok) {
				return;
			}
			const json = await response.json();
			this.setState({
				apiRevision: json.revision || '',
				builtAt: json.built || '',
				apiData: json.data || '',
				apiCounts: json.counts || null,
			});
		} catch {
			//	no version, no identification - nothing else depends on it
		}
	}
	//	the two bands Rail has to meet, for their heights
	navbarRef = React.createRef();
	statusRef = React.createRef();

	//	what each band measures, whenever it changes
	//
	//	ResizeObserver and not a resize listener: both change height without
	//	the window changing. The navbar grows when the collapse opens, when a
	//	tab brings a different set of selects and when a spinner replaces an
	//	icon; the status band grows when its filters wrap, which depends on the
	//	same things. Where it is missing the measurement is taken once and on
	//	resize, which is the old behaviour under a longer name.
	//
	//	One function for both, keyed by the state it writes. Two copies of this
	//	would be two places to remember when one of them has to change.
	measured = [
		{ ref: () => this.navbarRef, key: 'navbarHeight' },
		{ ref: () => this.statusRef, key: 'statusHeight' },
	];

	measureBands = () => {
		const heights = {};
		for (const band of this.measured) {
			const el = band.ref().current;
			if (!el) {
				continue;
			}
			const bandHeight = el.offsetHeight;
			if (bandHeight > 0 && bandHeight !== this.state[band.key]) {
				heights[band.key] = bandHeight;
			}
		}

		//	the window too, and here rather than on a resize listener of its
		//	own: a window that changes height changes the navbar's width as
		//	well, so the observer above has already fired.
		if (window.innerHeight !== this.state.viewport) {
			heights.viewport = window.innerHeight;
		}

		if (Object.keys(heights).length > 0) {
			this.setState(heights);
		}
	};

	//	where the picture of the model starts on the page
	//
	//	Below the navbar and below whatever stands between: the hint and the
	//	band of a backend away come and go, so the picture's own top is read
	//	after every render and not the height of each band summed.
	pictureRef = React.createRef();

	measurePicture = () => {
		const el = this.pictureRef.current;
		if (!el) {
			return;
		}
		const top = Math.round(el.getBoundingClientRect().top + window.scrollY);
		if (top !== this.state.pictureTop) {
			this.setState({ pictureTop: top });
		}
	};

	componentDidMount() {
		this.measureBands();
		this.measurePicture();
		if (typeof ResizeObserver === 'function') {
			this.bandWatch = new ResizeObserver(this.measureBands);
			for (const band of this.measured) {
				if (band.ref().current) {
					this.bandWatch.observe(band.ref().current);
				}
			}
		} else {
			window.addEventListener('resize', this.measureBands);
		}

		this.setState({ isLoading: true });
		this.loadVersion();
		this.loadConfiguration(this.state.selectedOrganization, this.state.selectedRProject, this.state.selectedRelease, this.state.selectedLProject, this.state.selectedLibrary);
	}
	componentWillUnmount() {
		if (this.bandWatch) {
			this.bandWatch.disconnect();
		} else {
			window.removeEventListener('resize', this.measureBands);
		}
		this.stopWaitingForBackend();
	}
	//	ask again every five seconds until the backend answers
	//
	//	One timer, started when the first call fails and stopped by the call
	//	that succeeds - not an interval that runs for the life of the page. It
	//	asks for the scope that is on screen, which is the one the band offers,
	//	so the answer can be adopted as it always is.
	backendTimer = null;
	/** @implements SR_55@1.2.1 */
	waitForBackend() {
		if (this.backendTimer !== null) {
			return;
		}
		this.backendTimer = setInterval(() => {
			this.loadVersion();
			this.loadConfiguration(this.state.selectedOrganization, this.state.selectedRProject,
				this.state.selectedRelease, this.state.selectedLProject, this.state.selectedLibrary);
		}, 5000);
	}
	stopWaitingForBackend() {
		if (this.backendTimer !== null) {
			clearInterval(this.backendTimer);
			this.backendTimer = null;
		}
	}
	//	the backend is away: say so, keep what is on screen, and keep asking
	//
	// @implements SR_55@1.2.1, SR_56@1.2.1
	backendIsAway(said) {
		this.setState({ backendPending: true, backendSaid: said });
		this.waitForBackend();
	}
	//	every request to the reporter, so every view says when it is away
	//
	//	A fetch that throws, or an answer awayReason reads as the reporter not
	//	being there, sets the band and the asking again; the answer is handed
	//	on as it came, and a throw thrown on, so each caller goes on as before.
	//	Until 2026-12-09 only the configuration did this, and only for 503.
	//
	//	And each failure is written to the console with its time and its cause
	//	- what was asked, the status and what the reporter said. A caller that
	//	read a 422 as json threw "Unexpected token" before, and the console
	//	said that and not why.
	//
	// @implements SR_56@1.2.1, SR_57@1.2.1, SR_63@2.1.1
	async ask(url, init) {
		const asked = ((init && init.method) || 'GET') + ' ' + url;
		let response;
		try {
			response = await fetch(url, init);
		} catch (err) {
			logError(asked + ' - ' + err);
			this.backendIsAway('it cannot be reached');
			throw err;
		}
		const text = response.ok ? '' : await response.clone().text();
		if (!response.ok) {
			logError(asked + ' - ' + response.status + ' ' + response.statusText +
				(text ? ': ' + text : ''));
		}
		const said = awayReason(response.status, response.statusText,
			response.status === 503 ? text : '');
		if (said !== null) {
			this.backendIsAway(said);
		}
		//	a refusal is shown in place of the view it was asked for, until the
		//	same route answers again - see refusalReason
		const route = new URL(url, window.location.href).pathname;
		const refused = refusalReason(response.status, response.statusText, text);
		if (refused !== null) {
			this.setState({ refused: { reason: refused, route: route, mode: this.state.selectedMode } });
		} else if (response.ok && this.state.refused && this.state.refused.route === route) {
			this.setState({ refused: null });
		}
		return response;
	}
	//	whether the reporter refused the view on screen - its reason is shown
	//	in its place, see ask
	//
	// @implements SR_57@1.2.1
	refusedHere() {
		return this.state.refused !== null && this.state.refused.mode === this.state.selectedMode;
	}
	//	and it is back
	//
	//	And the tab on screen is fetched where it never was: a tab chosen while
	//	the backend was away fetched nothing, and would have stood empty with
	//	no hint - see loadIfNeeded.
	//
	// @implements SR_55@1.2.1
	backendIsBack() {
		this.stopWaitingForBackend();
		if (this.state.backendPending) {
			this.setState({ backendPending: false, backendSaid: '' }, () => this.loadIfNeeded());
			//	and what it holds, which it could not say while it was filling
			this.loadVersion();
		}
	}
	onSetSidebarOpen(open) {
		this.setState({ sidebarOpen: open });
	}
	handleButtonSidebar() {
		if (!this.state.sidebarOpen) {
			this.onSetSidebarOpen(true)
		}
	}
	//	the one request the shown view needs
	//
	//	Three tabs draw a chart or a table out of two different answers, and
	//	handleButtonGet asked for both of them while the render shows one. Half
	//	of every click was thrown away - and on the requirements tab that half
	//	is a trace table: 37 MB of allocation and 75 ms, measured.
	//
	//	The other four tabs read one answer for both views, so there is nothing
	//	to choose: the chart and the table of baselines both read
	//	this.state.baselines.
	//
	//	Asked from the magnifier alone. Nothing but what the configuration
	//	needs is fetched on its own here, so a view switch shows an empty
	//	chart or table until it is pressed again.
	//	Returns what it started, so the caller can wait for it: the spinner is
	//	stopped in one place rather than at the end of every loader.
	//
	//	urlOfView in tabs.js names the url each branch here asks, so the status
	//	band can mark the filters it carries. A tab that changes the url it
	//	asks changes there as well.
	loadForView(mode, view) {
		const chart = view === "chart";

		if (mode === "features") {
			if (!chart) {
				return this.loadMaturity();
			}
			//	nothing to fetch without a chosen feature
			//
			//	The tree of every feature is the tree of the release, which is
			//	the request this does not make - the view says there is no data
			//	instead. loadForView has to answer with a promise either way,
			//	or handleButtonGet awaits undefined and the spinner stops on
			//	its own schedule.
			if (!chartable(mode, this.state.selectedFeature)) {
				return Promise.resolve();
			}
			return this.loadFeatureTree();
		} else if (mode === "requirements") {
			return chart ? this.loadStates() : this.loadRequirements();
		} else if (mode === "testcases") {
			return chart ? this.loadTestcaseStates() : this.loadTestcases();
		} else if (mode === "code") {
			return chart ? this.loadCodeStates() : this.loadCode();
		} else if (mode === "baselines") {
			return this.loadBaselines();
		} else if (mode === "artifacts") {
			return this.loadArtifacts();
		} else if (mode === "projects") {
			return this.loadProjects();
		} else if (mode === "systems") {
			return this.loadSystems();
		} else if (mode === "components") {
			return this.loadComponents();
		} else if (mode === "compliance") {
			return chart ? this.loadComplianceStates() : this.loadCompliance();
		}

		//	a tab with nothing to fetch
		return Promise.resolve();
	}
	//	the magnifier, and the only place the spinner is switched off
	//
	//	Each loader used to clear isLoading at its own end, and two of the ten
	//	did not: the chart of requirements and the chart of testcases spun on
	//	for ever, where their tables stopped. A line that has to be repeated
	//	ten times is a line that gets left out, and nothing says so - the
	//	request had been answered and the view was drawn, only the button kept
	//	blinking.
	//
	//	finally rather than after the await, so a request that throws - no
	//	network, a reporter that is not up - stops the spinner too. That was
	//	the same symptom from a second cause.
	//
	// @implements SR_54@1.2.1
	async handleButtonGet() {
		this.setState({ isLoading: true });

		//	the filters this load is made with, kept for the view once it is
		//	done - so a tab chosen again with the same filters is not fetched
		//	again, and one whose filters changed says so (hintOf)
		const at = loadedAt(this.state.selectedMode, this.state.selectedView);
		const key = loadKeyOf(this.state);
		const level = this.state.selectedMode === "testcases" ? this.state.selectedTestedLevel : this.state.selectedLevel;
		try {
			//	the level the answer named, where a key was asked for - see
			//	loadRequirements
			const answered = await this.loadForView(this.state.selectedMode, this.state.selectedView);
			this.setState((state) => ({
				loaded: { ...state.loaded, [at]: key },
				loadedLevel: { ...state.loadedLevel, [at]: typeof answered === "string" && answered ? answered : level },
			}));
		} catch (err) {
			//	a load that failed: written to the console, and the view not
			//	marked loaded, so it is asked again when the reporter is back
			//
			//	A 503 is plain text, which the loaders read as json and throw on.
			//	Nobody awaits this when a tab is chosen, so the throw went out
			//	as an unhandled rejection.
			logError('loading ' + this.state.selectedMode + ' ' + this.state.selectedView + ' - ' + err);
		} finally {
			this.setState({ isLoading: false });
		}
	}
	//	fetch the view on show, where it was never fetched with these filters
	//
	//	A tab and the switch between chart and table fetched nothing until
	//	2026-10-22, and a first look found an empty table and no word on the
	//	magnifier - the feedback of that day. Now choosing either fetches what
	//	it shows, once for its filters; a change of the filters afterwards is
	//	the magnifier's, and the hint under the band says so.
	//
	// @implements SR_55@1.2.1
	loadIfNeeded() {
		if (needsLoad(this.state.loaded, this.state.selectedMode, this.state.selectedView, this.state)) {
			this.handleButtonGet();
		}
	}
	/** @implements SR_46@3.1.1, SR_47@1.2.1, SR_63@2.1.1 */
	handleButtonDownload() {
		this.setState({isDownloading: true});

		//	the chart saves itself as a png, the table asks the api for csv
		//
		//	The branches below read selectedMode, which holds the tab's name.
		//	They read a selectedNavItem holding "1" to "5" once, so the button
		//	did nothing at all for functions, feature and requirements - the
		//	numbers are gone now, see navTabs.
		if (this.state.selectedView === "chart" && chartable(this.state.selectedMode, this.state.selectedFeature) && this.chartSave) {

			//	waited for, not fired and forgotten
			//
			//	Taking the picture is asynchronous - it draws the chart onto a
			//	canvas - and clearing isDownloading right away re-rendered the
			//	chart while that was running. The spinner stops when the file
			//	is written, and an error says so rather than vanishing.
			if (!this.chartSave) {
				logWarning("the chart has not registered a save yet");
				this.setState({isDownloading: false});
				return;
			}

			Promise.resolve(this.chartSave())
				.catch((err) => logError("saving the chart failed: " + err))
				.finally(() => this.setState({isDownloading: false}));
			return;
		}

		if (this.state.selectedMode === "artifacts") {
			this.downloadArtifacts();
		} else if (this.state.selectedMode === "features") {
			this.downloadMaturity();
		} else if (this.state.selectedMode === "baselines") {
			this.downloadBaselines();
		} else if (this.state.selectedMode === "projects") {
			this.downloadProjects();
		} else if (this.state.selectedMode === "systems") {
			this.downloadSystems();
		} else if (this.state.selectedMode === "components") {
			this.downloadComponents();
		} else if (this.state.selectedMode === "requirements") {
			this.downloadRequirements();
		} else if (this.state.selectedMode === "testcases") {
			//	the level the table was drawn with, not the SYS/SWE view
			//
			//	The requirements tab hands its csv selectedLevelToShow where it
			//	hands its table selectedLevel, so the two disagree whenever the
			//	level is not the first of its part. Here both get the same one.
			this.downloadTestcases();
		} else if (this.state.selectedMode === "code") {
			this.downloadCode();
		} else if (this.state.selectedMode === "compliance") {
			this.downloadCompliance();
		}
	}
	// from sidebar
	//	another process reads the same data under another head: the columns,
	//	the levels and the kinds of test change with it, so the configuration
	//	is asked again - and nothing else, like every switch here
	//
	// @implements SR_33@1.2.1
	handleChangeSelectedProcess(eventkey) {
		this.setState({selectedProcess: eventkey});
		this.loadConfiguration(this.state.selectedOrganization, this.state.selectedRProject,
			this.state.selectedRelease, this.state.selectedLProject, this.state.selectedLibrary, eventkey);
	}
	/** @implements SR_15@1.2.1 */
	handleChangeSelectedOrganization(eventkey) { 
		this.setState({selectedOrganization: eventkey});
		this.loadConfiguration(eventkey, "*", "*", "", "");
	}
	//	a wider choice clears the narrower ones, in the state as well
	//
	//	Each of these already told loadConfiguration that everything below it
	//	goes back to "*" - to "" for the lproject, the first one, and for the
	//	library, the newest: the reporter offers a star beside two or more
	//	lprojects since 2026-11-25, and a star on the library is a star on
	//	the lproject with it, so "*" no longer means "none chosen" - and none of them
	//	wrote that into the state the next
	//	request is built from. Pick an rproject and the lproject from
	//	before stayed: the components call went out with an lproject of the
	//	project you just left and answered null, or with one lproject of three
	//	and no sign that the other two had been filtered away. The dropdown
	//	showed the stale name, which is the only place it was visible at all.
	//
	// @implements SR_15@1.2.1
	handleChangeSelectedRProject(eventkey) {
		this.setState({selectedRProject: eventkey, selectedRelease: "*", selectedLProject: "", selectedLibrary: ""});
		this.loadConfiguration(this.state.selectedOrganization, eventkey, "*", "", "");
	}
	/** @implements SR_15@1.2.1 */
	handleChangeSelectedLProject(eventkey) {
		this.setState({selectedLProject: eventkey, selectedLibrary: ""});
		this.loadConfiguration(this.state.selectedOrganization, this.state.selectedRProject, this.state.selectedRelease, eventkey, "");
	}
	/** @implements SR_15@1.2.1 */
	handleChangeSelectedRelease(eventkey) {
		this.setState({selectedRelease: eventkey, selectedLProject: "", selectedLibrary: ""});
		this.loadConfiguration(this.state.selectedOrganization, this.state.selectedRProject, eventkey, "", "");
	}
	/** @implements SR_15@1.2.1 */
	handleChangeSelectedLibrary(eventkey) {
		this.setState({selectedLibrary: eventkey});
		this.loadConfiguration(this.state.selectedOrganization, this.state.selectedRProject, this.state.selectedRelease, this.state.selectedLProject, eventkey);
	}
	//	the switch between the chart and the table, which fetches nothing
	//
	//	Nothing but what the configuration needs is fetched on its own in this
	//	viewer: data comes when the magnifier is pressed and not before. So a
	//	switch sets the view and leaves it empty until then, which is the
	//	other half of loadForView only asking for the view it shows.
	handleChangeSelectedView(eventkey) {
		this.setState({selectedView: eventkey}, () => this.loadIfNeeded());
	}
	handleChangeSelectedLevelToView(eventkey) {
		this.setState({selectedLevelToShow: eventkey});
	}
	// from main frame
	//	choosing a platform narrows the launches, and nothing else
	//
	//	A launch belongs to one platform, so one the chosen platform does not
	//	have falls back to its first - leaving it offered a launch of another
	//	platform, which selects nothing. Every platform takes every launch, and
	//	nothing else, since 2026-12-10 - see launchAfter. The stream stays:
	//	every platform is tested in every stream, so the choice made there
	//	still holds.
	//
	//	These three sit in the sidebar with the other filters, so they are
	//	handed the eventKey like their neighbours, not a change event.
	//
	// @implements SR_18@3.1.1
	handleChangeSelectedPlatform(eventkey) {

		this.setState((state) => ({
			selectedPlatform: eventkey,
			selectedLaunch: launchAfter(state.platforms, eventkey, state.selectedLaunch),
		}));
	}
	/** @implements SR_18@3.1.1 */
	handleChangeSelectedLaunch(eventkey) {
		this.setState({selectedLaunch: eventkey});
	}
	/** @implements SR_18@3.1.1 */
	handleChangeSelectedStream(eventkey) {
		this.setState({selectedStream: eventkey});
	}
	//	the event and not an eventKey: the band's select replaced the sidebar's
	//	dropdown, and the other selects of the band are read this way
	//
	// @implements SR_19@2.1.1, SR_77@1.1.1
	handleChangeSelectedPriority(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var value = e.nativeEvent.target[index].value;

		this.setState({selectedPriority: value});
	}
	/** @implements SR_19@2.1.1, SR_77@1.1.1 */
	handleChangeSelectedSafety(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var value = e.nativeEvent.target[index].value;

		this.setState({selectedSafety: value});
	}
	/** @implements SR_4@1.2.1 */
	handleChangeShowAbove(e) {
		this.setState({showAbove: e.target.checked});
	}
	//	what the requirements and the tests tab send for the switch
	//
	// @implements SR_4@1.2.1
	aboveQuery() {
		return this.state.showAbove ? "true" : undefined;
	}
	/** @implements SR_5@1.2.1 */
	handleChangeShowKeys(e) {
		this.setState({showKeys: e.target.checked});
	}
	//	what the requirements, the tests and the code tab send for the switch
	//
	// @implements SR_5@1.2.1
	keysQuery() {
		return this.state.showKeys ? "true" : undefined;
	}
	/** @implements SR_77@1.1.1 */
	handleChangeSelectedFunction(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var value = e.nativeEvent.target[index].value;
		
		this.setState({selectedFunction: value});
	}
	/** @implements SR_19@2.1.1, SR_77@1.1.1 */
	handleChangeSelectedFeature(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var value = e.nativeEvent.target[index].value;
		
		this.setState({selectedFeature: value});
	}
	//	a level chosen leaves the key: the table is of the level again
	//
	// @implements SR_2@1.2.1, SR_96@1.1.1
	handleChangeSelectedLevel(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var value = e.nativeEvent.target[index].value;
		
		this.setState({selectedLevel: value, selectedKey: "", keyInput: ""});
	}
	handleChangeKeyInput(e) {
		this.setState({keyInput: e.target.value});
	}
	//	Enter in the key field: the row of that key, at the level that holds
	//	it - and an empty field is the table of the level again
	//
	// @implements SR_96@1.1.1
	handleSubmitKey(e) {
		e.preventDefault();
		const key = this.state.keyInput.trim();
		if (!key) {
			this.handleClearKey();
			return;
		}
		this.setState({selectedKey: key, keyInput: key}, () => this.handleButtonGet());
	}
	//	the key cleared: the table of the level the key was found at
	//
	// @implements SR_96@1.1.1
	handleClearKey() {
		this.setState({selectedKey: "", keyInput: ""}, () => this.loadIfNeeded());
	}
	//	the tests tab reads its own level
	//
	//	Its own and not selectedLevel: the requirement levels that have tests
	//	are a part of the ones the requirements tab offers, and one field for
	//	both would carry a level without tests into a route that answers
	//	nothing for it.
	//
	// @implements SR_2@1.2.1
	handleChangeSelectedTestedLevel(e) {
		var index = e.nativeEvent.target.selectedIndex;
		var value = e.nativeEvent.target[index].value;

		this.setState({selectedTestedLevel: value});
	}
	/** @implements SR_11@1.2.1 */
	handleChangeSelectedTestKind(eventkey) {
		this.setState({selectedTestKind: eventkey});
	}
	//	like every switch here it fetches nothing: the magnifier does
	handleChangeSelectedComponentKind(eventkey) {
		this.setState({selectedComponentKind: eventkey});
	}
	//	nothing to fetch: the rows on screen carry both counts
	//
	// @implements SR_26@1.2.1
	handleChangeSelectedProjectCount(eventkey) {
		this.setState({selectedProjectCount: eventkey});
	}
	handleChangeSelectedCodeKind(eventkey) {
		this.setState({selectedCodeKind: eventkey});
	}
	//	a component chosen keeps the unit only where it is one of its units
	//
	// @implements SR_27@1.2.1
	handleChangeSelectedComponent(e) {
		const value = e.target.value;
		this.setState((state) => ({
			selectedComponent: value,
			selectedUnit: unitsOfComponent(state.componentList, value).includes(state.selectedUnit)
				? state.selectedUnit : "*",
		}));
	}
	/** @implements SR_27@1.2.1 */
	handleChangeSelectedUnit(e) {
		this.setState({selectedUnit: e.target.value});
	}
	//	the column the code tab asks about, SC or OC - "" where the head
	//	has none, which the route refuses
	codeColumn() {
		return codeColumnOf(this.headColumns(), this.state.selectedCodeKind);
	}
	codeLevel() {
		const column = this.codeColumn();
		return column ? column.key : "";
	}
	//	the kind the components tab counts in its view, and the key of it
	//
	//	What the switch says, in the chart and in the table alike since
	//	2026-12-09 (SR_26): the table counted the requirements whatever the
	//	chart counted.
	//
	// @implements SR_26@1.2.1
	componentKindIn() {
		return this.state.selectedComponentKind;
	}
	//	the columns of the head, as /configuration answered them
	headColumns() {
		return this.state.configuration.headerColumns || [];
	}
	//	the column of the head with this key
	headColumn(key) {
		return this.headColumns().find((column) => column.key === key);
	}
	//	the requirement columns, which is what the requirements tab offers
	//
	//	The columns and not their names: the select shows the name and sends
	//	the key, because a name is what a project calls a level and the key
	//	is the column - the server resolves its data to the key.
	//
	//	The hazard columns too since 2026-10-18, h1 and h2: a trace starts at r1
	//	or at h1, and both are levels of this select - in the order of the head.
	//
	// @implements SR_2@1.2.1, SR_28@2.1.1
	requirementLevels() {
		return this.headColumns()
			.filter((column) => column.kind === 'requirement' || column.kind === 'hazard');
	}
	//	the requirement levels that something verifies, for the tests tab
	//
	//	Not every requirement level has tests - SYS.3=SWE.1 is the system
	//	requirement that becomes the software one and is tested on that side -
	//	and offering one that has none is a select that answers an empty
	//	table.
	//
	// @implements SR_2@1.2.1
	testedLevels() {
		const columns = this.headColumns();
		const verified = new Set(columns.filter((c) => c.verifies).map((c) => c.verifies));

		return columns
			.filter((column) => column.kind === 'requirement' && verified.has(column.key));
	}
	//	where the features tab enters the trace
	//
	//	The topmost requirement column the head has in the chosen view - SYS,
	//	SWE, or both. The view is not a level: it says which side of the V the
	//	columns stand on, and the trace starts at the top of that side. Until
	//	2026-10-15 the view itself went out as the level and the server
	//	turned SYS into SYS.1 and SWE into SWE.1 by name; read off the head,
	//	SWE starts at SYS.3=SWE.1, which stands in both views. The chosen
	//	parts since 2026-10-18 - RISK+SYS starts at SYS.1, a hazard being no
	//	requirement - see standsInView.
	entryLevel() {
		const first = this.headColumns().find((column) =>
			column.kind === 'requirement' &&
			standsInView(column.views, this.state.selectedLevelToShow));

		return first ? first.key : "";
	}
	//	the level the tests tab is asking about
	//
	//	The chosen requirement level resolved to the column of the kind the
	//	switch names: its test case, procedure or result, in the table and in
	//	the chart alike. The pairing is the server's - a column says which
	//	requirement column it verifies, see Verifies - so this does not take a
	//	key apart.
	//
	//	TC in the table whatever the switch said until 2026-12-09, as
	//	GetRequirements refused a TR level; it makes a row of each result
	//	since, and the table shows what the chart counts (SR_26).
	//
	// @implements SR_2@1.2.1, SR_3@1.2.1
	testLevel() {
		const found = this.testColumn();

		return found ? found.key : "";
	}
	//	the column testLevel sends, for what the chart names
	//
	// @implements SR_11@1.2.1
	testColumn() {
		const chosen = this.headColumn(this.state.selectedTestedLevel);
		if (!chosen) {
			return undefined;
		}
		const kind = testKindIn(this.state.selectedTestKind, this.state.selectedView);

		return testColumnOf(this.headColumns(), chosen.key, kind);
	}
	//	the tab that was clicked, by name
	//
	//	react-bootstrap hands onSelect (eventKey, event). The two parameters
	//	were named the other way round, so the body read the key out of a
	//	variable called event and the one called eventKey was never used -
	//	it worked, and said the opposite of what it did.
	handleSelectNavItem(mode) {

		const tab = navTabs.find((item) => item.mode === mode);
		if (!tab) {
			logError("handleSelectNavItem: unknown tab " + mode);
			return;
		}

		//	the chart of the tab we are leaving must not be saved under the name
		//	of the one we are going to
		//
		//	onSaver only ever set this and never cleared it, so the saver of the
		//	last chart drawn stayed registered - and functions draws no chart at
		//	all, so its download button would have written the previous tab's
		//	picture.
		this.chartSave = null;

		//	and the view the new tab offers - RISK on the requirements tab
		//	alone, see viewOnTab
		this.setState((state) => ({
			selectedMode: mode,
			selectedLevelToShow: viewOnTab(mode, state.selectedLevelToShow),
		}), () => this.loadIfNeeded());
	}
	//	back to the start: the picture of the model and the hint to choose a tab
	//
	//	The mark in the head of Rail, since 2026-10-22 - the user's wish: once a
	//	tab was chosen there was no way back. What the tabs fetched stays; a tab
	//	chosen again with the same filters shows it without fetching.
	//
	// @implements SR_53@1.2.1
	handleSelectHome() {
		this.chartSave = null;
		this.setState({ selectedMode: "brand" });
	}
	//	process is the one to read generated data as; the one chosen when the
	//	caller does not say, so a change of scope keeps it
	//
	// @implements SR_15@1.2.1, SR_16@2.1.1, SR_18@3.1.1, SR_22@3.1.1, SR_55@1.2.1, SR_56@1.2.1, SR_63@2.1.1
	async loadConfiguration(selOrganization, selRProject, selRelease, selLProject, selLibrary, process) {
		// using post
		
		const baseUrl = apiBase(window.location);
		
		var reqUrl = baseUrl + "/api/v1/configuration?format=json"
		
		const requestData = {
			organization: selOrganization,
			rproject: selRProject,
			release: selRelease,
			lproject: selLProject,
			library: selLibrary,
			process: process === undefined ? this.state.selectedProcess : process,
		}
		const message = {
			method: 'PUT',
			body: JSON.stringify(requestData),
			headers: {
			  'Accept': 'application/json',
			  'Content-Type': 'application/json',
			}
		}
		
		//	what this does when the answer is not one
		//
		//	It threw, three ways, and all three ended the same: the spinner
		//	stayed on, because the setState below never ran.
		//
		//	  not ok        threw Error(response.message), which a Response does
		//	                not have - so the error carried nothing, and it left
		//	                as an unhandled rejection because nobody awaits this
		//	  wrong shape   replaced the configuration, and the next render threw
		//	                on configuration.organizations.length. The page was
		//	                gone and the console was the only place that said so
		//	  anything else caught by "catch (err) { throw err }", which looks
		//	                like handling and is a rethrow
		//
		//	Now each one keeps the configuration that is on screen and says so,
		//	and the finally switches the spinner off whichever way it went. The
		//	band then still offers the scope it was offering, which is the one
		//	the tables were filled for - a narrowed band would be worse, because
		//	an empty select looks like a scope with nothing in it.
		try {
			const response = await this.ask(reqUrl, message);
			if (!response.ok) {
				logWarning('loadConfiguration: ' + response.status + ' ' +
					response.statusText + ', keeping the configuration on screen');

				//	503, 502 and 504 have set the band in ask, which keeps
				//	asking - see awayReason
				return;
			}

			const responseData = await response.json();

			if (!isConfiguration(responseData)) {
				logWarning('loadConfiguration: not a configuration, keeping the one ' +
					'on screen: ' + JSON.stringify(responseData).slice(0, 200));
				return;
			}

			//	the backend answered, and answered a configuration - so
			//	whatever the page was saying about it is over
			//
			//	Here and not at the end of the try: everything below is the
			//	adopting of the answer, and two of those are calls that start
			//	loads of their own. One of them throwing before its first await
			//	would skip this, and the page would say the backend is away
			//	while it is answering - and keep asking it every five seconds.
			this.backendIsBack();

			{
				
				this.setState(() => ({configuration: responseData}));
				//	what the reporter offers to read the data as, and the one it did
				this.setState(() => ({
					processes: responseData.processes || [],
					selectedProcess: responseData.process || "",
				}));
				this.setState(() => ({selectedOrganization: responseData.organization}));
				this.setState(() => ({selectedRProject: responseData.rproject}));
				this.setState(() => ({selectedRelease: responseData.release}));
				this.setState(() => ({selectedLProject: responseData.lproject}));
				this.setState(() => ({selectedLibrary: responseData.library}));

				//	the band's other three, out of the same answer
				//
				//	none of the three may be empty on the wire. The platform falls
				//	back to every one, which its list offers, and a first load
				//	holds every one; the launch follows it - see platformAfter
				//	and launchAfter. The stream has no every one and falls back
				//	to its first, keptOrFirst (SR_22).
				const platforms = responseData.platforms || [];
				const streams = responseData.streams || [];
				this.setState((state) => {
					const platform = platformAfter(platforms, state.selectedPlatform);
					return {
						platforms: platforms,
						streams: streams,
						selectedPlatform: platform,
						selectedLaunch: launchAfter(platforms, platform, state.selectedLaunch),
						selectedStream: keptOrFirst(streams, state.selectedStream),
					};
				});

				//	the two level selections, against the head that just arrived
				//
				//	keptOrFirst, as for the three above: a level the new head
				//	still has is kept, and otherwise the first it offers.
				//	Choosing another project may change which columns there
				//	are, and a selection the head does not name sends a level
				//	the route answers nothing for.
				{
					const columns = responseData.headerColumns || [];
					const verified = new Set(columns.filter((c) => c.verifies).map((c) => c.verifies));
					//	the requirement columns first, so a project that names
					//	hazards still opens at its first requirement - h1
					//	stands first in the head and is chosen, not defaulted to
					const levels = [
						...columns.filter((c) => c.kind === 'requirement'),
						...columns.filter((c) => c.kind === 'hazard'),
					].map((c) => c.key);
					const tested = columns
						.filter((c) => c.kind === 'requirement' && verified.has(c.key))
						.map((c) => c.key);

					this.setState((state) => ({
						selectedLevel: keptOrFirst(levels, state.selectedLevel),
						selectedTestedLevel: keptOrFirst(tested, state.selectedTestedLevel),
					}));
				}
				
				//	the lists the band offers, and nothing else
				//
				//	These two are what the configuration needs: the function and the
				//	feature select cannot offer a choice without them, and they cost
				//	48 and 233 bytes. loadArtifacts stood here with them until
				//	2026-10-10 and is not of that kind - it is the data of the
				//	artifacts tab, 1 700 897 bytes measured, fetched on every change
				//	of any of the five scope selects and whether or not anyone was
				//	looking at that tab. The magnifier fetches it, which is where
				//	data comes from here.
				//	the function and the feature lists are not asked here but by
				//	componentDidUpdate, see loadEntries: they follow the level of
				//	the tab as well, which this answer does not change
				this.loadSafety(responseData.organization, responseData.rproject, responseData.release, responseData.lproject, responseData.library);
				this.loadComponentList(responseData.organization, responseData.rproject, responseData.release, responseData.lproject);

			}
		} catch (err) {
			logWarning('loadConfiguration: ' + err + ', keeping the configuration on screen');

			//	a fetch throws when there is nothing to reach - the port is not
			//	open yet, or the instance is still waking. Indistinguishable
			//	from here and the same answer: wait and say so.
			this.backendIsAway('it cannot be reached');
		} finally {
			this.setState({ isLoading: false });
		}
	}
	//	the components of the subsystem with their units, for the code tab
	//
	//	A choice survives where the new list still holds it, as loadSafety
	//	keeps the class.
	//
	// @implements SR_22@3.1.1, SR_27@1.2.1
	async loadComponentList(selOrganization, selRProject, selRelease, selLProject) {

		const response = await this.ask(componentListUrl(apiBase(window.location), {
			organization: selOrganization, rproject: selRProject,
			release: selRelease, lproject: selLProject,
		}));
		const json = await response.json();

		if (Array.isArray(json)) {
			this.setState((state) => {
				const component = json.some((c) => c.name === state.selectedComponent) ? state.selectedComponent : "*";
				const unit = unitsOfComponent(json, component).includes(state.selectedUnit) ? state.selectedUnit : "*";
				return { componentList: json, selectedComponent: component, selectedUnit: unit };
			});
		}
	}
	//	the safety classes of the release, for the select
	//
	//	The choice survives a reload where the new list still holds it, and
	//	goes back to the star where it does not - see loadEntries.
	//
	// @implements SR_16@2.1.1, SR_22@3.1.1, SR_78@3.1.1
	async loadSafety(selOrganization, selRProject, selRelease, selLProject, selLibrary) {

		const baseUrl = apiBase(window.location);

		//	through entriesListUrl, which encodes each value: concatenated, an
		//	rproject "process & tools" split into a second key, which the
		//	reporter refuses since 2026-12-09 and read as "process " before
		var reqUrl = entriesListUrl(baseUrl, "safety", {
			organization: selOrganization, rproject: selRProject, release: selRelease,
			lproject: selLProject, library: selLibrary,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (Array.isArray(json)) {
			this.setState((state) => ({
				safeties: json,
				selectedSafety: json.includes(state.selectedSafety) ? state.selectedSafety : "*",
			}));
		}
	}
	//	the level the function and feature lists are asked for, see entriesLevelOf
	entriesLevel() {
		return entriesLevelOf(this.state.selectedMode, {
			requirements: this.state.selectedLevel,
			testcases: this.testLevel(),
			code: this.codeLevel(),
		});
	}
	//	what the two lists are asked with, as one value to compare
	entriesQuery() {
		return {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.entriesLevel(),
			process: this.state.selectedProcess,
		};
	}
	//	the two lists again, where what they are asked with changed
	//
	//	Asked from loadConfiguration until 2026-11-12, which ran on a change of
	//	the scope and not on one of the level or the tab - and the lists
	//	follow both since that day. So they are asked wherever the state ends
	//	up different, and only then. Not before the scope is complete: the
	//	routes refuse an empty one.
	componentDidUpdate() {
		this.measurePicture();
		const q = this.entriesQuery();
		if (!q.organization || !q.rproject || !q.release || !q.lproject || !q.library) {
			return;
		}
		const key = JSON.stringify(q);
		if (key !== this.entriesKey) {
			this.entriesKey = key;
			this.loadEntries(q, key);
		}
	}
	//	the functions, the features and the priorities for one query
	//
	//	An answer that arrives after another query was started is dropped: the
	//	configuration sets the five scope values one after the other, so the
	//	first requests go out with a half-new scope and may come back last.
	//
	// @implements SR_22@3.1.1, SR_78@3.1.1
	async loadEntries(q, key) {
		const base = apiBase(window.location);
		const [functions, features, priorities] = await Promise.all(["functions", "features", "priorities"].map((list) =>
			this.ask(entriesListUrl(base, list, q))
				.then((response) => response.ok ? response.json() : null)
				.catch(() => null)));
		if (key !== this.entriesKey) {
			return;
		}

		//	the choice survives a filter change
		//
		//	Both lines ran on every reload: the list, and the selection set
		//	to the first of it. Change the library and what you were looking
		//	at was replaced by json[0] without a word - and json[0] is
		//	"EMPTY", the bucket for the objects that carry none. Kept where
		//	the new list still holds it, and only then replaced.
		//
		//	One setState, and the functional form: the second call read a
		//	state the first had already queued to change.
		this.setState((state) => ({
			...(Array.isArray(functions) ? {
				functions: functions,
				selectedFunction: keptOrAll(functions, state.selectedFunction),
			} : {}),
			...(Array.isArray(features) ? {
				features: features,
				selectedFeature: keptOrAll(features, state.selectedFeature),
			} : {}),
			...(Array.isArray(priorities) ? {
				priorities: priorities,
				selectedPriority: keptOrAll(priorities, state.selectedPriority),
			} : {}),
		}));
	}

	//	the baselines of an rproject, its own and those of its subsystems
	//
	//	No release and no library in the request: a baseline is a span of one
	//	side or the other, and this is the list of the labels themselves.
	//	the states of a level over the libraries, for the chart
	//
	//	No release and no library: the picture is the whole way through, which
	//	is what the viewers for requirements and tests show over time.
	//
	// @implements SR_10@2.1.1, SR_25@1.2.1, SR_26@1.2.1
	async loadStates() {

		const baseUrl = apiBase(window.location);

		const reqUrl = statesUrl(baseUrl, {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			lproject: this.state.selectedLProject,
			launch: this.state.selectedLaunch,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			level: this.state.selectedLevel,
			feature: this.state.selectedFeature,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			process: this.state.selectedProcess,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			this.setState(() => ({states: json}));
		}
	}
	async loadFeatureTree() {

		const baseUrl = apiBase(window.location);

		const reqUrl = featureTreeUrl(baseUrl, {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			launch: this.state.selectedLaunch,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			function: this.state.selectedFunction,
			feature: this.state.selectedFeature,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			//	the api answers a requirement with its children under parentOf;
			//	d3 turns that into the hierarchy react-d3-tree draws, and the
			//	name of a node is the name of the object it stands for
			//	the name of a node is what the object is called
			//
			//	object_key - "SYS1:1" - and not name: a requirement has no name
			//	field, and reading one gave every node an empty label. The root
			//	is the feature itself and has only its key either.
			const nodes = d3.hierarchy(json, (d) => d.parentOf);
			nodes.each((d) => {
				d.name = d.data.name || d.data.object_key || d.data.level || '';
			});
			this.setState(() => ({featureTree: nodes}));
		} else {
			this.setState(() => ({featureTree: null}));
		}

	}
	//	the projects of the organization: the rprojects and the lprojects each
	//	is split into
	//
	//	Of the organization and of nothing narrower - a project is not inside a
	//	release, and the tree between the two kinds is what this tab shows.
	async loadProjects() {

		const baseUrl = apiBase(window.location);

		var reqUrl = projectsUrl(baseUrl, { organization: this.state.selectedOrganization });

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			this.setState(() => ({projects: json}));
		}
	}
	/** @implements SR_46@3.1.1 */
	async downloadProjects() {

		const baseUrl = apiBase(window.location);

		var reqUrl = projectsUrl(baseUrl, { format: "csv", organization: this.state.selectedOrganization });

		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("projects", "", "csv");
					a.click();
				});
		});

		this.setState({isDownloading: false});
	}
	async loadSystems() {

		const baseUrl = apiBase(window.location);

		var reqUrl = systemsUrl(baseUrl, { organization: this.state.selectedOrganization, process: this.state.selectedProcess });

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			this.setState(() => ({systems: json}));
		}
	}
	//	the clauses of the norm in the release chosen, and the bar per release
	//
	//	Since 2026-10-18 - see /maturity/compliance.
	complianceScope(format) {
		return {
			format,
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			process: this.state.selectedProcess,
		};
	}
	async loadCompliance() {
		const response = await this.ask(complianceUrl(apiBase(window.location), this.complianceScope("json")));
		const json = await response.json();
		if (json != null) {
			this.setState(() => ({compliance: json}));
		}
	}
	async loadComplianceStates() {
		const response = await this.ask(complianceStatesUrl(apiBase(window.location), this.complianceScope("json")));
		const json = await response.json();
		if (json != null) {
			this.setState(() => ({complianceStates: json}));
		}
	}
	/** @implements SR_46@3.1.1 */
	async downloadCompliance() {
		await this.ask(complianceUrl(apiBase(window.location), this.complianceScope("csv")))
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("compliance", "", "csv");
					a.click();
				});
		});

		this.setState({isDownloading: false});
	}
	/** @implements SR_46@3.1.1 */
	async downloadSystems() {

		const baseUrl = apiBase(window.location);

		var reqUrl = systemsUrl(baseUrl, { format: "csv", organization: this.state.selectedOrganization, process: this.state.selectedProcess });

		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("systems", "", "csv");
					a.click();
				});
		});

		this.setState({isDownloading: false});
	}
	//	the components of an rproject, in the release that is chosen
	//
	//	The chosen lproject and no library. It drew the subsystems beside each
	//	other with a star for the lproject until 2026-11-13, when the api began
	//	to refuse one: a subsystem is always chosen, so the picture is that
	//	subsystem's components. A library would narrow it to one delivery.
	//
	//	The release does belong here, and taking it out was too wide a cut.
	//	It is the same release the requirements tab filters on, and without it
	//	the two tabs answered differently about the same data: release 1 of
	//	rproject 1 is 80 percent draft and nothing approved, while the newest
	//	delivery of the same subsystem is 95 percent approved. Both numbers are
	//	right; only one of them answers what was asked.
	async loadComponents() {

		const baseUrl = apiBase(window.location);

		const kind = this.componentKindIn();
		var reqUrl = componentsUrl(baseUrl, {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			kind: kind,
			process: this.state.selectedProcess,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			//	the column counted goes with the rows, so the title names what
			//	they count - the reporter's choice, named in each row
			const counted = Array.isArray(json) && json.length > 0 ? json[0].counted : "";
			this.setState(() => ({components: json, componentsKind: kind,
				componentsLevel: counted || kind}));
		}
	}
	/** @implements SR_46@3.1.1 */
	async downloadComponents() {

		const baseUrl = apiBase(window.location);

		//	the same filter and the same count as the view, see loadComponents
		var reqUrl = componentsUrl(baseUrl, {
			format: "csv",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			kind: this.componentKindIn(),
			process: this.state.selectedProcess,
		});

		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("components", "", "csv");
					a.click();
				});
		});

		this.setState({isDownloading: false});
	}
	//
	//	The loaders below take no arguments and read what they need from the
	//	state.
	//
	//	They used to be handed every filter by position - loadMaturity took
	//	fourteen - and only the position connected the names in the signature
	//	to the ones at the call site. Nothing checked that the two lists
	//	agreed, and two of them had swapped there once without anything
	//	noticing. The state is where the values live and where the button
	//	reads them anyway, so handing them along was a second copy of the
	//	same thing with its own way of going wrong.
	//
	//	The one that stays parameterised is loadConfiguration: it is called
	//	with the answer of another request, not with the state. loadFeatures
	//	and loadFunctions were two more until 2026-11-12, when loadEntries
	//	took their place.
	//
	//	loadArtifacts was a fourth until 2026-10-10, when it stopped being
	//	called out of loadConfiguration - it fetched the artifacts tab's data
	//	on every scope change, 1.7 MB of it, and data comes from the
	//	magnifier here. It takes its five from the state at that one call
	//	site now and could lose them, which is a tidy-up of its own.
	//
	//	Two things turned up while they were taken apart. loadRequirements
	//	took a selMode it never read. And downloadRequirements was handed
	//	selectedLevelToShow where loadRequirements beside it was handed
	//	selectedLevel, so the csv of the requirements tab was of the SYS or
	//	SWE part while the table was of the one level chosen - they agreed
	//	only where the level is the first of its part. It reads selectedLevel
	//	now, which is the level the table was drawn with.
	async loadBaselines() {

		const baseUrl = apiBase(window.location);

		var reqUrl = baselinesUrl(baseUrl, {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			lproject: this.state.selectedLProject,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			this.setState(() => ({baselines: json}));
		}

	}
	//	the artifacts of the chosen scope, as csv
	//
	//	The same five keys loadArtifacts sends, read off the state rather than
	//	passed in: the call that stood here commented out handed in those five
	//	plus a stream the route does not read, and a download that takes its
	//	scope from somewhere other than the table above it is a download of
	//	something else.
	//
	// @implements SR_46@3.1.1
	async downloadArtifacts() {

		const baseUrl = apiBase(window.location);

		var reqUrl = artifactsUrl(baseUrl, {
			format: "csv",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			lproject: this.state.selectedLProject,
			process: this.state.selectedProcess,
		});

		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("artifacts", "", "csv");
					a.click();
				});
		});

		this.setState({isDownloading: false});
	}
	/** @implements SR_46@3.1.1 */
	async downloadBaselines() {

		const baseUrl = apiBase(window.location);

		var reqUrl = baselinesUrl(baseUrl, { format: "csv", organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject, lproject: this.state.selectedLProject });

		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("baselines", "", "csv");
					a.click();
				});
		});

		this.setState({isDownloading: false});
	}
	async loadArtifacts() {

		const baseUrl = apiBase(window.location);

		var reqUrl = artifactsUrl(baseUrl, {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			lproject: this.state.selectedLProject,
			process: this.state.selectedProcess,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
		
			this.setState(() => ({artifacts: json}));
		}
		
	}
	/** @implements SR_8@1.2.1, SR_9@1.2.1 */
	async loadMaturity() {
	
		const reqUrl = maturityUrl(apiBase(window.location), {
			format: "json",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.entryLevel(),
			launch: this.state.selectedLaunch,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			function: this.state.selectedFunction,
			feature: this.state.selectedFeature,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			//	the process, as the band says it applies - it did not go
			//	with this table and its csv until 2026-12-11 (SR_24, SR_33)
			process: this.state.selectedProcess,
		});
		
		const response = await this.ask(reqUrl);
		const json = await response.json();
	
		{
			if (json != null) {
				if (json.rows === undefined) {
					json.rows = [];
				}
				this.setState(() => ({ maturityFeatures: json }));
			} else {
				this.setState(() => ({ maturityFeatures: {
					header: [], 
					rows: [], 
				} }));
			}
		}
		
		
	}
	/** @implements SR_46@3.1.1 */
	async downloadMaturity() {
		
		const reqUrl = maturityUrl(apiBase(window.location), {
			format: "csv",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.entryLevel(),
			launch: this.state.selectedLaunch,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			function: this.state.selectedFunction,
			feature: this.state.selectedFeature,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			process: this.state.selectedProcess,
		});
		
		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName(this.state.selectedMode, "", "csv");
					a.click();
				});
				//window.location.href = response.url;
		});	
		
		this.setState({ isDownloading: false });
	}
	//	the rows of the chosen level, or the row of the key named
	//
	//	A key goes without a level: the reporter answers the level that holds
	//	it, which the tab takes over as if it had been chosen, and returns.
	//	Where none holds it the reporter answers 404 with its reason, which
	//	ask shows in place of the table; the view is not marked loaded then.
	//
	// @implements SR_96@1.1.1
	async loadRequirements() {
		
		const key = this.state.selectedKey;
		const reqUrl = requirementsUrl(apiBase(window.location), {
			format: "json",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: key ? undefined : this.state.selectedLevel,
			key: key,
			launch: this.state.selectedLaunch,
			feature: this.state.selectedFeature,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			above: this.aboveQuery(),
			keys: this.keysQuery(),
			process: this.state.selectedProcess,
		});
		
		const response = await this.ask(reqUrl);
		if (!response.ok) {
			throw new Error(response.status + ' ' + response.statusText);
		}
		const json = await response.json();

		if (json != null) {
			if (json.rows === undefined) {
					json.rows = [];
			}
			if (key && json.level) {
				this.setState(() => ({ maturityRequirements: json, selectedLevel: json.level }));
				return json.level;
			}
			this.setState(() => ({ maturityRequirements: json }));
		} else {
			this.setState(() => ({ maturityRequirements: {
				header: [], 
				rows: [], 
			} }));
		}
		
	}
	//	with the key, so the csv holds the row on screen
	//
	// @implements SR_46@3.1.1, SR_96@1.1.1
	async downloadRequirements() {
			
		const reqUrl = requirementsUrl(apiBase(window.location), {
			format: "csv",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.state.selectedLevel,
			key: this.state.selectedKey,
			launch: this.state.selectedLaunch,
			feature: this.state.selectedFeature,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			above: this.aboveQuery(),
			keys: this.keysQuery(),
			process: this.state.selectedProcess,
		});
		
		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName(this.state.selectedMode, "", "csv");
					a.click();
				});
				//window.location.href = response.url;
		});	
		
		this.setState({ isDownloading: false });
	}
	//	the testcases of the chosen level, each with its trace
	//
	//	The same route the requirements tab asks, with a TP or TC level instead
	//	of a requirement level: GetRequirements enters at the requirement the
	//	testcase was written for, so the whole chain from SYS.1 down stands
	//	beside it, and makes a row of each testcase - the route's "testcases"
	//	mode. So the first column names testcases, and its heading says which
	//	kind; it said "requirements" until 2026-10-17.
	//
	// @implements SR_13@1.2.1
	async loadTestcases() {

		const kind = testKindIn(this.state.selectedTestKind, "table");

		const reqUrl = requirementsUrl(apiBase(window.location), {
			format: "json",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.testLevel(),
			launch: this.state.selectedLaunch,
			feature: this.state.selectedFeature,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			above: this.aboveQuery(),
			keys: this.keysQuery(),
			process: this.state.selectedProcess,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			if (json.rows === undefined) {
				json.rows = [];
			}
			this.setState(() => ({ maturityTestcases: json, maturityTestcasesKind: kind }));
		} else {
			this.setState(() => ({ maturityTestcases: { header: [], rows: [] }, maturityTestcasesKind: kind }));
		}

	}
	//	the states of the chosen testcase level over the libraries
	//
	//	/maturity/states already walks the testcases and their results and
	//	takes any level, so there is nothing to add on the server: it answers
	//	draft, review and approved for a TC level the same way it answers draft,
	//	review and approved for a requirement level.
	//
	// @implements SR_11@1.2.1, SR_25@1.2.1
	async loadTestcaseStates() {

		const baseUrl = apiBase(window.location);

		const reqUrl = statesUrl(baseUrl, {
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			lproject: this.state.selectedLProject,
			launch: this.state.selectedLaunch,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			level: this.testLevel(),
			feature: this.state.selectedFeature,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			process: this.state.selectedProcess,
		});

		const response = await this.ask(reqUrl);
		const json = await response.json();

		if (json != null) {
			this.setState(() => ({ testcaseStates: json }));
		}
	}
	/** @implements SR_46@3.1.1 */
	async downloadTestcases() {

		const reqUrl = requirementsUrl(apiBase(window.location), {
			format: "csv",
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.testLevel(),
			launch: this.state.selectedLaunch,
			feature: this.state.selectedFeature,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			above: this.aboveQuery(),
			keys: this.keysQuery(),
			process: this.state.selectedProcess,
		});

		await this.ask(reqUrl)
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					//	the level is in the name, because the tab shows one at a time
					a.download = fileName("testcases", (this.testColumn() || {}).name, "csv");
					a.click();
				});
		});

		this.setState({ isDownloading: false });
	}
	//	the filters every request of the code tab carries
	//
	// @implements SR_25@1.2.1, SR_27@1.2.1
	codeQuery(format) {
		return {
			format: format,
			organization: this.state.selectedOrganization,
			rproject: this.state.selectedRProject,
			release: this.state.selectedRelease,
			lproject: this.state.selectedLProject,
			library: this.state.selectedLibrary,
			level: this.codeLevel(),
			launch: this.state.selectedLaunch,
			feature: this.state.selectedFeature,
			platform: this.state.selectedPlatform,
			stream: this.state.selectedStream,
			priority: this.state.selectedPriority,
			safety: this.state.selectedSafety,
			component: this.state.selectedComponent,
			unit: this.state.selectedUnit,
			process: this.state.selectedProcess,
			keys: this.keysQuery(),
		};
	}
	//	the functions of the library, each with the chain above it
	//
	//	The route of the requirements tab with the code column as the level:
	//	GetRequirements makes a row of each function, with the SWE.3 it
	//	implements, their tests and everything up to SYS.1 - see
	//	storage ProcessCode. The cell of SC is the change against the library
	//	before: new, changed or unchanged.
	// @implements SR_89@1.1.1
	async loadCode() {

		const response = await this.ask(requirementsUrl(apiBase(window.location), this.codeQuery("json")));
		const json = await response.json();

		if (json != null) {
			if (json.rows === undefined) {
				json.rows = [];
			}
			this.setState(() => ({ maturityCode: json }));
		} else {
			this.setState(() => ({ maturityCode: { header: [], rows: [] } }));
		}
	}
	//	the changes of the functions over the libraries
	//
	//	/maturity/states counts new, changed and unchanged for the code column
	//	the way it counts draft, review and approved for a requirement one.
	//
	// @implements SR_12@2.1.1, SR_76@1.1.1
	async loadCodeStates() {

		const response = await this.ask(statesUrl(apiBase(window.location), this.codeQuery("json")));
		const json = await response.json();

		if (json != null) {
			this.setState(() => ({ codeStates: json }));
		}
	}
	/** @implements SR_46@3.1.1 */
	async downloadCode() {

		await this.ask(requirementsUrl(apiBase(window.location), this.codeQuery("csv")))
			.then(response => {
				response.blob().then(blob => {
					let url = window.URL.createObjectURL(blob);
					let a = document.createElement('a');
					a.href = url;
					a.download = fileName("code", (this.codeColumn() || {}).name, "csv");
					a.click();
				});
		});

		this.setState({ isDownloading: false });
	}
	/** @implements SR_2@1.2.1, SR_3@1.2.1, SR_4@1.2.1, SR_5@1.2.1, SR_11@1.2.1, SR_15@1.2.1, SR_18@3.1.1, SR_19@2.1.1, SR_23@1.2.1, SR_24@1.2.1, SR_27@1.2.1, SR_41@2.1.1, SR_44@1.2.1, SR_52@2.1.1, SR_54@1.2.1, SR_56@1.2.1, SR_69@1.2.1, SR_77@1.1.1, SR_78@3.1.1, SR_96@1.1.1 */
	render() {

		const { configuration, platforms, streams, functions, features, priorities } = this.state;

		//	whether this tab has a chart to draw for this selection
		//
		//	The feature tab needs a chosen feature - see chartable in tabs.js.
		//	It does not decide the view: the chart is shown either way and says
		//	that there is no data, which is what the band cannot say.
		const chartAllowed = chartable(this.state.selectedMode, this.state.selectedFeature);

		//	the rail, wide enough for the names or only for the icons
		//	the rail, icons only
		//
		//	It was 5rem with the names of its tabs under them and 3.4rem
		//	without, following a matchMedia at 1100px. The names went on
		//	2026-10-11: everything in the band was in the eye the whole time
		//	one reads a table, and the name is in the title anyway, which is
		//	where it is on hover and to a reader. The matchMedia went with
		//	them - it answered nothing else.
		const railWidth = '3.4rem';

		//	the room a table has: the window less the two bands
		//
		//	Every table carried height: 800, which was the only height they
		//	ever had - so a window taller than that left the end of the table
		//	and the status band apart, and a shorter one scrolled where it did
		//	not have to. The two bands are measured already, for Rail to begin
		//	and end on, so the room is what is left between them.
		//
		//	A floor, because a window shorter than the two bands would ask for
		//	a negative height and react-data-grid draws nothing then.
		const tableHeight = Math.max(240,
			this.state.viewport - this.state.navbarHeight - this.state.statusHeight);

		//	the chosen entry of a navigation band, in grey
		const chosen = (yes) => (yes ? { backgroundColor: "#dee2e6", borderRadius: "4px" } : undefined);

		//	the two view toggles, the size of the three buttons at the other end
		//
		//	They are Nav.Links and those three are btn-sm, and bootstrap gives
		//	the two different measurements: .nav-link has padding 0.5rem 1rem at
		//	the band's own 1rem font, .btn-sm has 0.25rem 0.5rem at 0.875rem and
		//	a 1px border. So the same icon sat in a box 8px taller and 16px
		//	wider - invisible until one of them was chosen and the grey said so.
		//
		//	Written out here rather than left to bootstrap, because the two sets
		//	of variables do not meet: 1px + 4px + a 14px icon at line-height 1.5
		//	+ 4px + 1px is 31px either way.
		//	the gap the band leaves between groups: the view icons and the
		//	tab's title, and the selects and the icons on the right. One value,
		//	so the two cannot come to differ.
		const bandGap = '1rem';

		const viewStyle = (yes) => ({
			padding: '0.25rem 0.5rem',
			fontSize: '0.875rem',
			lineHeight: 1.5,
			border: '1px solid transparent',
			...(chosen(yes) || {}),
		});

		//	is there anything to download right now
		//
		//	Asked here rather than remembered in the state: it depends on the
		//	view as much as on the tab, and a second copy of the answer is the
		//	one that goes out of step.
		const canDownload = downloadable(this.state.selectedMode, this.state.selectedView, this.state.selectedFeature);

		//	the filters of the status band this tab applies in this view, which
		//	the band shows in blue - see appliedFilters
		const applied = appliedFilters(this.state.selectedMode, this.state.selectedView);

		let organizationList = configuration.organizations.length > 0 && configuration.organizations.map((item, i) => {
			return (
				<Dropdown.Item key={i} eventKey={item}>{item}</Dropdown.Item>
			)
		}, this);
		
		let rprojectList = configuration.rprojects.length > 0 && configuration.rprojects.map((item, i) => {
			return (
				<Dropdown.Item key={i} eventKey={item}>{item}</Dropdown.Item>
			)
		}, this);
		
		let lprojectList = configuration.lprojects.length > 0 && configuration.lprojects.map((item, i) => {
			return (
				<Dropdown.Item key={i} eventKey={item}>{item}</Dropdown.Item>
			)
		}, this);
		
		let releaseList = configuration.releases.length > 0 && configuration.releases.map((item, i) => {
			return (
				<Dropdown.Item key={i} eventKey={item}>{item}</Dropdown.Item>
			)
		}, this);
		
		let libraryList = configuration.libraries.length > 0 && configuration.libraries.map((item, i) => {
			return (
				<Dropdown.Item key={i} eventKey={item}>{item}</Dropdown.Item>
			)
		}, this);
		
		//	every platform first, then those the reporter answers
		let platformList = platforms.length > 0 && platformChoices(platforms).map((platform, i) => {
			return (
				<Dropdown.Item key={i} eventKey={platform}>{platform}</Dropdown.Item>
			)
		}, this);

		//	every launch alone where every platform is chosen, the launches of
		//	the platform where one is
		let launchList = platforms.length > 0 ? launchChoices(platforms, this.state.selectedPlatform).map((launch, j) => {
			return (
				<Dropdown.Item key={j} eventKey={launch}>{launch}</Dropdown.Item>
			)
		}) : [];

		//	and every stream, whichever platform is chosen
		let streamList = streams.map((stream, j) => {
			return (
				<Dropdown.Item key={j} eventKey={stream}>{stream}</Dropdown.Item>
			)
		});

		//	every one, then those the reporter answers, in its order
		let priorityList = choicesOf(priorities).map((item, i) => {
			return (
				<option key={i} value={item}>{item}</option>
			)
		});

		//	the star and then the classes the data carries, in the reporter's
		//	order
		let safetyList = choicesOf(this.state.safeties).map((item, i) => {
			return (
				<option key={i} value={item}>{item}</option>
			)
		});

		//	the entry that means every one of them, first in both lists
		//
		//	Its value is empty and it reads as a star, see filters.js. Not taken
		//	from the api: the api answers the names that exist, and "all" is not
		//	one of them.
		const allOption = <option key="all" value={FilterAll}>{FilterAllLabel}</option>;

		let functionList = [allOption].concat(functions.map((item, i) => {
			return (
				<option key={i} value={item}>{item}</option>
			)
		}, this));
				
		//	the components, and the units of the chosen one - of every one
		//	where none is chosen
		const componentOptions = ["*", ...this.state.componentList.map((c) => c.name)].map((item) => (
			<option key={item} value={item}>{item}</option>
		));
		const unitOptions = ["*", ...unitsOfComponent(this.state.componentList, this.state.selectedComponent)].map((item) => (
			<option key={item} value={item}>{item}</option>
		));

		let featureList = [allOption].concat(features.map((item, i) => {
			return (
				<option key={i} value={item}>{item}</option>
			)
		}, this));
		
		//	the two level lists, out of the head the server answered
		//
		//	Held as three arrays of names in this file until 2026-10-15 - the
		//	requirement levels, the TC levels and the TR levels - with a test
		//	in reporter-trace holding those names against the server so they
		//	could not drift. The head says which columns a project has and
		//	what each one is, so both lists fall out of it.
		const levels = this.requirementLevels();
		const testedLevels = this.testedLevels();

		let levelList = levels.length > 0 && levels.map((column) => {
			return (
				<option key={column.key} value={column.key}>{column.name}</option>
			)
		}, this);

		let testedLevelList = testedLevels.length > 0 && testedLevels.map((column) => {
			return (
				<option key={column.key} value={column.key}>{column.name}</option>
			)
		}, this);

		//	the selects of the band, and which tabs each one belongs to
		//
		//	Four near-identical blocks stood in the band, one per select, each
		//	asking whether its own tab was the chosen one. Showing the feature on
		//	two more tabs would have been two more copies of the same twelve
		//	lines, and the priority coming in from the sidebar a third - so this
		//	is the one list, the way navTabs is the one list of the tabs.
		//
		//	The order here is the order on screen: level, function, feature,
		//	priority. The level comes first because it is what the table is of -
		//	the other three narrow what the level answered. It stood behind the
		//	function until 2026-10-10.
		//
		//	Two entries for the level and not one: the requirements tab offers the
		//	requirement levels and the testcases tab the six TC levels, which are
		//	two selections of two different lists held in two pieces of state.
		//	They carry the same label because to the reader it is the same
		//	question - and they move together, so both tabs ask it in the same
		//	place.
		const bandSelects = [
			{
				name: "level", label: "level", tabs: ["requirements"],
				value: this.state.selectedLevel,
				onChange: this.handleChangeSelectedLevel, options: levelList,
			},
			{
				//	one entry, one list and one handler
				//
				//	It chose between a TC list and a TR list on the switch.
				//	The level is the same question for cases and for results -
				//	it is a requirement level either way - and which of the
				//	paired columns is sent is testLevel's business.
				name: "testedLevel", label: "level", tabs: ["testcases"],
				value: this.state.selectedTestedLevel,
				onChange: this.handleChangeSelectedTestedLevel,
				options: testedLevelList,
			},
			{
				//	the feature tab alone, the user's call of 2026-11-29: the
				//	requirements, tests and code tabs neither offer it nor send
				//	it, so a function chosen on the feature tab narrows nothing
				//	there that the band does not show
				name: "function", label: "function",
				tabs: ["features"],
				value: this.state.selectedFunction,
				onChange: this.handleChangeSelectedFunction, options: functionList,
			},
			{
				name: "feature", label: "feature", tabs: ["features", "requirements", "code", "testcases"],
				value: this.state.selectedFeature,
				onChange: this.handleChangeSelectedFeature, options: featureList,
			},
			{
				//	the feature tab too since 2026-12-09, SR_77
				name: "priority", label: "priority", tabs: ["features", "requirements", "code", "testcases"],
				value: this.state.selectedPriority,
				onChange: this.handleChangeSelectedPriority, options: priorityList,
			},
			{
				name: "safety", label: "safety", tabs: ["features", "requirements", "code", "testcases"],
				value: this.state.selectedSafety,
				onChange: this.handleChangeSelectedSafety, options: safetyList,
			},
			//	where the code is, since 2026-11-11: the component it carries
			//	and the unit of the design it implements
			{
				name: "component", label: "component", tabs: ["code"],
				value: this.state.selectedComponent,
				onChange: this.handleChangeSelectedComponent, options: componentOptions,
			},
			{
				name: "unit", label: "unit", tabs: ["code"],
				value: this.state.selectedUnit,
				onChange: this.handleChangeSelectedUnit, options: unitOptions,
			},
		];

		return (

			<div>
				{/*	the band along the left edge, which holds the tabs */}
				<Rail
					tabs={navTabs}
					chosen={this.state.selectedMode}
					onPick={this.handleSelectNavItem}
					onHome={this.handleSelectHome}
					width={railWidth}
					bottom={this.state.statusHeight}
					headHeight={this.state.navbarHeight}
					head={<BuildMark alarm={this.state.backendPending} />} />

				{/*	the band on the right, which holds the filters of the scope
					
					Offcanvas out of react-bootstrap, which the navbar, the selects
					and the buttons are already from. It is not in the document at
					all until it is opened, and the button that opens it is the one
					the navbar already had for the sidebar.
					
					scroll leaves the page usable behind it: the filters are read
					against what is on screen, so the screen has to stay there. */}
				<Offcanvas show={this.state.sidebarOpen} onHide={() => this.onSetSidebarOpen(false)}
					placement="end" scroll={true}>
	<Offcanvas.Header>
						<Offcanvas.Title>Filter</Offcanvas.Title>
						{/*	our own button and not closeButton
							
							bootstrap's .btn-close is a 1em image with 0.25em of
							padding, so about 24px against the 31px of the btn-sm
							buttons in the band - visibly smaller than the one
							that opened it. This is one of those buttons, so it is
							not about the same size, it is the same size. */}
						<Button size="sm" variant="light" title="close"
							onClick={() => this.onSetSidebarOpen(false)}><BsXLg /></Button>
					</Offcanvas.Header>
					<Offcanvas.Body>
						{/*	the heading of the old sidebar stood here - "options" in bold
							above the first select, with an empty paragraph on either side
							for spacing. Offcanvas.Title says it now, so it said it twice. */}
							{/*	one table: the name in the first column, the select or the
								switch in the second, every name in one style - the user's
								call of 2026-11-19. The selects had boxed input-group labels
								and the switches plain ones until then. */}
							<div style={filterGridStyle}>
								<span style={filterLabelStyle}>Organization</span>
								<Dropdown onSelect={this.handleChangeSelectedOrganization} size="sm" >
									<Dropdown.Toggle >{this.state.selectedOrganization}</Dropdown.Toggle>
									<Dropdown.Menu>
										{organizationList}
									</Dropdown.Menu>
								</Dropdown>
								<span style={filterLabelStyle}>RProject</span>
								<Dropdown onSelect={this.handleChangeSelectedRProject} size="sm" >
									<Dropdown.Toggle >{this.state.selectedRProject}</Dropdown.Toggle>
									<Dropdown.Menu>
										{rprojectList}
									</Dropdown.Menu>
								</Dropdown>
								<span style={filterLabelStyle}>LProject</span>
								<Dropdown onSelect={this.handleChangeSelectedLProject} size="sm" >
									<Dropdown.Toggle >{this.state.selectedLProject}</Dropdown.Toggle>
									<Dropdown.Menu>
										{lprojectList}
									</Dropdown.Menu>
								</Dropdown>
								<span style={filterLabelStyle}>Release</span>
								<Dropdown onSelect={this.handleChangeSelectedRelease} size="sm" >
									<Dropdown.Toggle >{this.state.selectedRelease}</Dropdown.Toggle>
									<Dropdown.Menu>
										{releaseList}
									</Dropdown.Menu>
								</Dropdown>
								<span style={filterLabelStyle}>Library</span>
								<Dropdown onSelect={this.handleChangeSelectedLibrary} size="sm" >
									<Dropdown.Toggle >{this.state.selectedLibrary}</Dropdown.Toggle>
									<Dropdown.Menu>
										{libraryList}
									</Dropdown.Menu>
								</Dropdown>
								{/*	platform, launch and stream, where the filters are kept

									They stood in the navbar beside the tabs, which is where the
									band ran out of room. They belong with their neighbours here:
									all of them narrow which data is asked for, and the status band
									along the bottom says what each is set to while the sidebar is
									folded away. */}
								<span style={filterLabelStyle}>platform</span>
								<Dropdown onSelect={this.handleChangeSelectedPlatform} size="sm" >
									<Dropdown.Toggle >{this.state.selectedPlatform}</Dropdown.Toggle>
									<Dropdown.Menu>
										{platformList}
									</Dropdown.Menu>
								</Dropdown>
								<span style={filterLabelStyle}>launch</span>
								<Dropdown onSelect={this.handleChangeSelectedLaunch} size="sm" >
									<Dropdown.Toggle >{this.state.selectedLaunch}</Dropdown.Toggle>
									<Dropdown.Menu>
										{launchList}
									</Dropdown.Menu>
								</Dropdown>
								<span style={filterLabelStyle}>stream</span>
								<Dropdown onSelect={this.handleChangeSelectedStream} size="sm" >
									<Dropdown.Toggle >{this.state.selectedStream}</Dropdown.Toggle>
									<Dropdown.Menu>
										{streamList}
									</Dropdown.Menu>
								</Dropdown>
								{/*	"view" and not "level"

									The band of the tab has a select called level as well, and
									that is a different question: which level the table is of,
									against how much of the trace is shown at all. Two of them
									under one word in one window was the fault; the status band
									said "viewLevel" for a day and this said "level".

									What the value is the tooltip says since 2026-11-19: it
									replaced the line "Show content for level=..." below the
									dropdown, the user's call. */}
								<span style={filterLabelStyle} title="the levels of the trace the tables show">view</span>
								<Dropdown onSelect={this.handleChangeSelectedLevelToView} size="sm" >
									<Dropdown.Toggle >{this.state.selectedLevelToShow}</Dropdown.Toggle>
									<Dropdown.Menu>
										{viewsOfTab(this.state.selectedMode).map((choice) => (
											<Dropdown.Item key={choice} eventKey={choice}>{choice}</Dropdown.Item>
										))}
									</Dropdown.Menu>
								</Dropdown>
								{/*	the levels above each row, which the reporter walks only when
									asked: off by default, and only where the two tables that send
									it are */}
								{["requirements", "testcases"].includes(this.state.selectedMode) && (<>
									<label htmlFor="show-above" style={{...filterLabelStyle, cursor: 'pointer'}}
										title="the levels above each row as well: what it is traced to">levels above</label>
									<Form.Check type="switch" id="show-above" style={switchStyle}>
										<Form.Check.Input style={switchInputStyle}
											checked={this.state.showAbove} onChange={this.handleChangeShowAbove} />
									</Form.Check>
								</>)}
								{/*	the keys in the cells, each with its state, instead of their
									count: off by default, one row per subject either way */}
								{["requirements", "code", "testcases"].includes(this.state.selectedMode) && (<>
									<label htmlFor="show-keys" style={{...filterLabelStyle, cursor: 'pointer'}}
										title="the keys in each cell, each with its state, instead of their count">keys</label>
									<Form.Check type="switch" id="show-keys" style={switchStyle}>
										<Form.Check.Input style={switchInputStyle}
											checked={this.state.showKeys} onChange={this.handleChangeShowKeys} />
									</Form.Check>
								</>)}
							</div>
					</Offcanvas.Body>
				</Offcanvas>

				<div style={{ marginLeft: railWidth }}>
				<div>
					{/*	paddingLeft, because bootstrap gives .navbar
						--bs-navbar-padding-x: 0 - so the first thing in the band
						began at its left edge, which is the right edge of Rail,
						and the grey box of a chosen view touched it */}
					<Navbar bg="light" expand="md" ref={this.navbarRef}
						style={{ paddingLeft: '0.5rem' }}>
						{/*	the mark sits in the head of Rail since 2026-10-11, where it
							is the one thing left when a narrow window folds the band
							away. It stood here as well for a commit, twice on screen. */}
						<Navbar.Toggle aria-controls="basic-navbar-nav" />
						<Navbar.Collapse id="basic-navbar-nav">
{/*	the view to the left, everything else to the right

	me-auto on this one, which is now the only group on the left: the tabs were
	the last group here until 2026-10-11 and carried it, so taking them to Rail
	left nothing pushing the selects and the buttons to the right edge.

	The view is two icons rather than the words "table" and "chart": the band
	needs the room, and a title says the word on hover and to a reader. The
	chosen one is grey, as the chosen tab was.

	viewStyle is where its size comes from. See the const. */}
<Nav onSelect={this.handleChangeSelectedView}>
	<Nav.Item>
		<Nav.Link eventKey="table" title="table"
			style={viewStyle(this.state.selectedView === "table")}><BsTable /></Nav.Link>
	</Nav.Item>
	<Nav.Item>
		<Nav.Link eventKey="chart" title="chart"
			style={viewStyle(this.state.selectedView === "chart")}><BsGraphUp /></Nav.Link>
	</Nav.Item>
</Nav>

{/*	the title of the chosen tab, right of the view icons

	What the table or the chart below is of, in words: the Rail says it with
	an icon, and its name only under the icon or on hover. bandGap from the
	icons, the same gap as between the selects and the icons on the right.

	me-auto here, the last thing on the left: it pushes everything after it
	to the right edge, which the view icons did until the title stood beside
	them. On the tests tab the switch of the test kinds stands behind it and
	takes me-auto over - as the switches of the code and components tabs do,
	and that of the projects tab in its chart view, the one view it has a
	switch in. Rendered when it is empty as well, on the brand screen, so the
	band keeps its shape. */}
<Navbar.Text className={this.state.selectedMode === "testcases" || this.state.selectedMode === "code" ||
		(this.state.selectedMode === "components") ||
		(this.state.selectedMode === "projects" && this.state.selectedView === "chart") ? "" : "me-auto"}
	style={{ marginLeft: bandGap, padding: 0, fontSize: '0.875rem', fontWeight: 600 }}>
	{tabLabel(this.state.selectedMode)}
</Navbar.Text>

{/*	the kind of test the tests tab shows: specified, implemented, run

	Behind the title, which names the tab it belongs to, at bandGap from it -
	the same gap the title keeps from the view icons. It carries me-auto when
	it is there, being the last thing on the left. TC, TP and TR in both views
	since 2026-12-09: the table makes a row of each object of the kind
	chosen, as the chart counts it. A kind the head has no column of
	for the chosen level is greyed out and cannot be picked - SWE.6 is the one
	level with a specification in the generated data.

	The marks are drawn for the trace types, as files: webpack hands an
	imported svg out as a url, so they arrive here as <img> and not inline.
	That is why their letters are outlines and not type - a webfont would not
	have loaded in an img. */}
{(this.state.selectedMode === "testcases")
	?
	<Nav className="me-auto" style={{ marginLeft: bandGap }} onSelect={this.handleChangeSelectedTestKind}>
		{testKinds
			.filter((entry) => this.state.selectedView === "chart" || entry.table)
			.map((entry) => {
				const chosen = this.headColumn(this.state.selectedTestedLevel);
				const there = chosen && testColumnOf(this.headColumns(), chosen.key, entry.kind);
				const icon = { TP: iconTestprocedures, TC: iconTestcases, TR: iconTestresults }[entry.kind];
				const on = testKindIn(this.state.selectedTestKind, this.state.selectedView) === entry.kind;
				return (
					<Nav.Item key={entry.kind}>
						<Nav.Link eventKey={entry.kind} disabled={!there}
							title={there ? entry.label : entry.label + " - none at this level"}
							style={{ ...viewStyle(on), opacity: there ? 1 : 0.35 }}>
							<img src={icon} alt={entry.label}
								style={{ width: '1.05rem', height: '1.05rem', verticalAlign: 'text-bottom' }} />
						</Nav.Link>
					</Nav.Item>
				);
			})}
	</Nav>
	:
	null
}

{/*	the kind of code the code tab shows: SC, later sc2 and the object code

	The place and the look of the switch on the tests tab. A kind the head has
	no column of is greyed out. */}
{(this.state.selectedMode === "code")
	?
	<Nav className="me-auto" style={{ marginLeft: bandGap }} onSelect={this.handleChangeSelectedCodeKind}>
		{codeKinds.map((entry) => {
			const there = codeColumnOf(this.headColumns(), entry.kind);
			const icon = { SC: iconSourcecode, OC: iconObjectcode }[entry.kind];
			const on = this.state.selectedCodeKind === entry.kind;
			return (
				<Nav.Item key={entry.kind}>
					<Nav.Link eventKey={entry.kind} disabled={!there}
						title={there ? entry.label : entry.label + " - none in this head"}
						style={{ ...viewStyle(on), opacity: there ? 1 : 0.35 }}>
						<img src={icon} alt={entry.label}
							style={{ width: '1.05rem', height: '1.05rem', verticalAlign: 'text-bottom' }} />
					</Nav.Link>
				</Nav.Item>
			);
		})}
	</Nav>
	:
	null
}

{/*	what the projects chart counts: the baselines of each project, or its
	artifacts - BL and A, marks of their own made as R, TC and TR are */}
{(this.state.selectedMode === "projects" && this.state.selectedView === "chart")
	?
	<Nav className="me-auto" style={{ marginLeft: bandGap }} onSelect={this.handleChangeSelectedProjectCount}>
		{projectCounts.map((entry) => {
			const icon = { baselines: iconBaselines, artifacts: iconArtifacts }[entry.key];
			return (
				<Nav.Item key={entry.key}>
					<Nav.Link eventKey={entry.key} title={"count the " + entry.label}
						style={viewStyle(this.state.selectedProjectCount === entry.key)}>
						<img src={icon} alt={entry.label}
							style={{ width: '1.05rem', height: '1.05rem', verticalAlign: 'text-bottom' }} />
					</Nav.Link>
				</Nav.Item>
			);
		})}
	</Nav>
	:
	null
}

{/*	what the components chart counts: the requirements, or their tests

	The same marks and the same place as on the tests tab, with R in front -
	the design is a requirement level, and its tests are what TP, TC and TR
	count. In both views since 2026-12-09: the table counts what the chart
	counts (SR_26). A kind the head has no column of is greyed out - SWE.4 has
	no specification in the generated data. */}
{(this.state.selectedMode === "components")
	?
	<Nav className="me-auto" style={{ marginLeft: bandGap }} onSelect={this.handleChangeSelectedComponentKind}>
		{componentKinds.map((entry) => {
			const there = componentColumnOf(this.headColumns(), entry.kind);
			const icon = { R: iconRequirements, SC: iconSourcecode, TP: iconTestprocedures, TC: iconTestcases, TR: iconTestresults }[entry.kind];
			const on = this.state.selectedComponentKind === entry.kind;
			return (
				<Nav.Item key={entry.kind}>
					<Nav.Link eventKey={entry.kind} disabled={!there}
						title={there ? entry.label : entry.label + " - none of the design"}
						style={{ ...viewStyle(on), opacity: there ? 1 : 0.35 }}>
						<img src={icon} alt={entry.label}
							style={{ width: '1.05rem', height: '1.05rem', verticalAlign: 'text-bottom' }} />
					</Nav.Link>
				</Nav.Item>
			);
		})}
	</Nav>
	:
	null
}



							{bandSelects
								.filter((item) => item.tabs.includes(this.state.selectedMode))
								.map((item) => (
									<Form inline="true" key={item.name}>
										<div className="input-group me-sm-2">
											<div className="input-group-prepend">
												<label className="input-group-text">{item.label}</label>
											</div>
											<select className="form-select form-select-sm"
												id={"bandSelect-" + item.name}
												value={item.value} onChange={item.onChange} >
												{item.options}
											</select>
										</div>
									</Form>
								))}

							{/*	a key, whose row the requirements table shows at the level
								that holds it: Enter asks, the cross or an empty field and
								Enter go back to the table of the level. The table alone -
								the chart counts a level and has no row to show. */}
							{(this.state.selectedMode === "requirements" && this.state.selectedView !== "chart") ?
								<Form inline="true" onSubmit={this.handleSubmitKey}>
									<div className="input-group me-sm-2">
										<div className="input-group-prepend">
											<label className="input-group-text" htmlFor="bandKey">key</label>
										</div>
										<input className="form-control form-control-sm" id="bandKey" type="text"
											style={{ width: '8rem' }}
											title="a key - Enter shows its row at the level that holds it"
											value={this.state.keyInput} onChange={this.handleChangeKeyInput} />
										{this.state.selectedKey ?
											<Button size="sm" variant="light" title="clear the key"
												onClick={this.handleClearKey}><BsXLg /></Button> :
											null}
									</div>
								</Form> :
								null}
							
							<div style={{ width: bandGap }} />

							{/*	title on all three, as the two view icons have had since they
								were icons: the band says nothing in words, so hovering is the
								only place the name of a control is - and to a reader it is the
								only place at all */}
							<Form inline="true">
								<div className="input-group me-sm-2">
									{/*	it blinks while the backend is away as well
										
										isLoading means a load is in flight and is
										cleared when one ends, which is right - the
										waiting is a state of its own and the blink
										is what says "something is going on" on this
										band. Or-ed here rather than by holding
										isLoading on, which would be a lie about a
										request that is not running. */}
									<Button size="sm" title="get - load with the filters"
										variant={hintOf(this.state.loaded, this.state.selectedMode, this.state.selectedView, this.state) === "stale" ? "primary" : "light"}
										onClick={this.handleButtonGet}>
										{(this.state.isLoading || this.state.backendPending) ? 
											<Spinner size="sm" animation="grow" /> : 
											<BsSearch />
										} 
									</Button>
									<Button size="sm" variant="light" title="download" disabled={!canDownload} onClick={this.handleButtonDownload}> 
										{this.state.isDownloading ? 
											<Spinner size="sm" animation="grow" /> : 
											<BsDownload />
										} 
									</Button>
									<Button size="sm" variant="light" title="filter" onClick={this.handleButtonSidebar}><BsMenuButton /></Button>
								</div>
							</Form>
							
						</Navbar.Collapse>
					</Navbar>		

					{/*	the backend is not answering, in words
						
						At the top of the content area, so it is on whatever tab
						the page is on. The tables below keep what they had -
						emptying them would be a second thing to explain, and a
						table with rows and a line saying the rows are old is
						honest about both.
						
						"do not reload" because that was the fix nobody knew
						about, and it is no longer needed: the page is asking
						again by itself. */}
					{/*	what to do, where it is not plain from the page - see hintOf */}
					{ (() => {
						const hint = hintOf(this.state.loaded, this.state.selectedMode, this.state.selectedView, this.state);
						if (hint === "start") {
							return <div style={hintStyle}>
								<strong>Choose a tab on the left.</strong>{' '}
								It loads with the filters shown at the bottom of the page. Change them
								behind <BsMenuButton /> or in the selects a tab shows in the band,
								then press <BsSearch /> to load again.
							</div>;
						}
						if (hint === "stale") {
							return <div style={hintStyle}>
								<strong>The filters changed.</strong>{' '}
								What you see was loaded with the ones before - press <BsSearch /> to
								load it with these.
							</div>;
						}
						return null;
					})() }

					{ this.state.backendPending ?
						<div style={backendAwayStyle}>
							{/*	the reason first, then that the page keeps asking: the
								reason is the backend's own text and was said a second
								time by a fixed sentence before it, the user's of
								2026-11-10 */}
							<strong>Waiting for the backend</strong>
							{ this.state.backendSaid ? ' - ' + this.state.backendSaid + '.' : '.' }
							{' '}This page is asking again every five seconds - no need to reload.
						</div> :
						null }

					{/*	the reason the reporter gave for refusing this view, in its
						place: the view before is hidden and not shown as the answer
						(SR_57) - see ask */}
					{ this.refusedHere() ?
						<div style={backendAwayStyle}>
							<strong>The reporter refused this view</strong>
							{' - ' + this.state.refused.reason + '.'}
							{' '}Change the filters, then press <BsSearch /> to load again.
						</div> :
						null }

					<div style={{ display: this.refusedHere() ? 'none' : undefined }}>
					{ 
						(this.state.selectedMode === "brand") ? 
							(this.state.artifacts) ? 
								<div>
									{/*	the picture of the model, the user's of 2026-10-22: the V of a
										safety-critical process beside ISTQB's levels and the split of
										hardware, software and model, with hazard and norm above it.
										1879 px wide, so it is held to the width and the height there is:
										from its own top to the status band, whole on the screen, with
										4.5rem - 72 px - left free above the band. */}
									<img src={picture} alt="Safety-critical V-Model vs. ISTQB vs. HW/SW/Model-Split"
										ref={this.pictureRef}
										style={{ maxWidth: '100%', width: 'auto', height: 'auto', display: 'block',
											maxHeight: Math.max(120, this.state.viewport - this.state.statusHeight
												- (this.state.pictureTop ?? this.state.navbarHeight) - 72) }} />
								</div> : 
								null : 
							null 
					}
					
					{ 
						(this.state.selectedMode === "baselines" && this.state.selectedView === "chart") 
						? 
							<ChartBaselines rows={this.state.baselines}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "baselines" && this.state.selectedView !== "chart") 
						? 
							<TableBaselines initialRows={this.state.baselines} height={tableHeight} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "artifacts" && this.state.selectedView === "chart") 
						? 
							<ChartArtifacts rows={this.state.artifacts}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "artifacts" && this.state.selectedView !== "chart") 
						? 
							<TableArtifacts initialRows={this.state.artifacts} height={tableHeight} /> 
						: 
						null 
					}
					
					{ 
						(this.state.selectedMode === "features" && this.state.selectedView === "chart") 
						? 
							//	no tree where there is no feature to draw one of
							//
							//	The tree of every feature is the tree of the
							//	release: drawn, large, and an answer to nothing
							//	anyone asked. So the chart is handed no tree,
							//	and it says what it says whenever it has none -
							//	one sentence in one place. A branch here with a
							//	sentence of its own gave two, for the same
							//	situation: a feature was not chosen yet.
							//
							//	Also not the tree of the feature chosen before:
							//	featureTree still holds it when the select goes
							//	back to every one, and drawing it would name a
							//	feature the band is not showing.
							<ChartFeatureTree tree={chartAllowed ? this.state.featureTree : null}
								feature={this.state.selectedFeature}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "features" && this.state.selectedView !== "chart") 
						? 
							<TableMaturity initialRows={this.state.maturityFeatures.rows} summary={this.state.maturityFeatures.summary} head={this.state.configuration.headerColumns} mode="feature" showLevel={this.state.selectedLevelToShow} height={tableHeight} /> 
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "projects" && this.state.selectedView !== "chart") 
						? 
							<TableProjects initialRows={this.state.projects} height={tableHeight} />
						: 
						null 
					}

					{ 
						/*	the rows of the table, drawn as rings - one load for
							both views */
						(this.state.selectedMode === "projects" && this.state.selectedView === "chart") 
						? 
							<ChartProjects rows={this.state.projects} counted={this.state.selectedProjectCount}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "compliance" && this.state.selectedView === "chart") 
						? 
							<ChartCompliance rows={this.state.complianceStates}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "compliance" && this.state.selectedView !== "chart") 
						? 
							<TableCompliance initialRows={this.state.compliance} height={tableHeight} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "systems" && this.state.selectedView === "chart") 
						? 
							<ChartSystems rows={this.state.systems}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "systems" && this.state.selectedView !== "chart") 
						? 
							<TableSystems initialRows={this.state.systems} height={tableHeight} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "components" && this.state.selectedView === "chart") 
						? 
							<ChartComponents rows={this.state.components} counted={this.state.componentsKind}
								level={this.state.componentsLevel}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "components" && this.state.selectedView !== "chart") 
						? 
							<TableComponents initialRows={this.state.components} height={tableHeight} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "requirements" && this.state.selectedView === "chart") 
						? 
							<ChartStates rows={this.state.states} column={this.headColumn(this.state.selectedLevel)}
								chosenFeature={this.state.selectedFeature}
								chosenPriority={this.state.selectedPriority}
								chosenSafety={this.state.selectedSafety}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "requirements" && this.state.selectedView !== "chart") 
						? 
							<TableMaturity initialRows={this.state.maturityRequirements.rows} summary={this.state.maturityRequirements.summary} head={this.state.configuration.headerColumns} mode="requirements" showLevel={this.state.selectedLevelToShow} marked={markedColumns(this.state.configuration.headerColumns, this.state.loadedLevel[loadedAt("requirements", "table")])} height={tableHeight} /> 
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "code" && this.state.selectedView === "chart") 
						? 
							<ChartStates rows={this.state.codeStates} tab="code" column={this.codeColumn()}
								chosenFeature={this.state.selectedFeature}
								chosenPriority={this.state.selectedPriority}
								chosenSafety={this.state.selectedSafety}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "code" && this.state.selectedView !== "chart") 
						? 
							<TableMaturity initialRows={this.state.maturityCode.rows} summary={this.state.maturityCode.summary} head={this.state.configuration.headerColumns} mode="functions" showLevel={this.state.selectedLevelToShow} height={tableHeight} /> 
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "testcases" && this.state.selectedView === "chart") 
						? 
							<ChartStates rows={this.state.testcaseStates} tab="testcases" column={this.testColumn()}
								chosenFeature={this.state.selectedFeature}
								chosenPriority={this.state.selectedPriority}
								chosenSafety={this.state.selectedSafety}
								onSaver={(fn) => { this.chartSave = fn; }} />
						: 
						null 
					}

					{ 
						(this.state.selectedMode === "testcases" && this.state.selectedView !== "chart") 
						? 
							<TableMaturity initialRows={this.state.maturityTestcases.rows} summary={this.state.maturityTestcases.summary} head={this.state.configuration.headerColumns} mode={(testKinds.find((k) => k.kind === this.state.maturityTestcasesKind) || testKinds.find((k) => k.kind === "TC")).label} showLevel={this.state.selectedLevelToShow} marked={markedColumns(this.state.configuration.headerColumns, this.state.loadedLevel[loadedAt("testcases", "table")])} height={tableHeight} /> 
						: 
						null 
					}
					</div>

				</div>

				{/*	room for the band, which is fixed and would otherwise cover the
					end of the table
					
					Its measured height and not 3.2rem. That was a guess at it and
					stood here while nothing knew better; since the band is
					measured for Rail to end on, the guess was 1.1rem too much and
					every tab had that much empty between its last row and the
					band. */}
				<div style={{ height: this.state.statusHeight }} />
				<StatusBar
					ref={this.statusRef}
					build={<BuildMark
						label={buildVersion(this.state.apiRevision)}
						entries={[
							{ name: 'version', value: buildVersion(this.state.apiRevision) },
							{ name: 'built', value: this.state.builtAt },
							{ name: 'data', value: this.state.apiData },
							{ name: 'objects', value: countsLines(this.state.apiCounts) },
						]} />}
					//	the process the data is read as - a choice where the
					//	reporter offers one, the name alone where it does not
					process={{
						value: this.state.selectedProcess,
						options: this.state.processes,
						onChange: this.handleChangeSelectedProcess,
						applied: applied.has('process'),
					}}
					items={[
					{ name: 'Organization', value: this.state.selectedOrganization },
					{ name: 'RProject', value: this.state.selectedRProject },
					{ name: 'Release', value: this.state.selectedRelease },
					{ name: 'LProject', value: this.state.selectedLProject },
					{ name: 'Library', value: this.state.selectedLibrary },
					{ name: 'platform', value: this.state.selectedPlatform },
					{ name: 'launch', value: this.state.selectedLaunch },
					{ name: 'stream', value: this.state.selectedStream },
					//	the level of the offcanvas, and not the one of the band
					//
					//	The band shows what is not on screen anyway. priority and
					//	the level select sit in the tab's own row, a glance away,
					//	and stood here as well until 2026-10-14; selectedLevelToShow
					//	is behind the offcanvas, shut, and is the one thing of the
					//	filter nothing else says once it is closed.
					{ name: 'view', value: this.state.selectedLevelToShow },
					{ name: 'above', value: this.state.showAbove ? 'on' : 'off' },
					{ name: 'keys', value: this.state.showKeys ? 'on' : 'off' },
				].map((entry) => ({ ...entry, applied: applied.has(entry.name) }))} />
				</div>
			</div>
		);
	}
}

// react v18
//
//	only where the page has its root: a test imports App and renders it
//	itself, into a document that has none
const root = document.getElementById("root");
if (root) {
	ReactDOM.createRoot(root)
	.render(
		<React.StrictMode>
			<App />
		</React.StrictMode>,
	);
}