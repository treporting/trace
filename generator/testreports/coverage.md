# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.0
- Commit: 8ecc302
- Date: 2026-12-28

## Go

| Function | Called by tests | Statements |
|---|---|---|
| generator/configuration/configuration.go@Configuration.LanguageOf | yes | 3/4 |
| generator/configuration/configuration.go@Current | yes | 7/8 |
| generator/configuration/configuration.go@Level.Stores | yes | 3/3 |
| generator/configuration/configuration.go@Read | yes | 30/34 |
| generator/configuration/configuration.go@UseDelivered | yes | 4/4 |
| generator/configuration/configuration.go@UseFile | yes | 9/10 |
| generator/configuration/configuration.go@checkLanguages | yes | 9/9 |
| generator/configuration/configuration.go@checkLevels | yes | 15/20 |
| generator/levels.go@Header | yes | 4/4 |
| generator/levels.go@Level.Category | yes | 1/1 |
| generator/levels.go@Level.GovernedByUnits | yes | 1/1 |
| generator/levels.go@Level.Key | yes | 1/1 |
| generator/levels.go@Level.Systems | yes | 4/5 |
| generator/levels.go@Level.categoryAmong | yes | 8/9 |
| generator/levels.go@Level.hasOwnProcedureAmong | yes | 4/4 |
| generator/levels.go@LevelByName | yes | 1/1 |
| generator/levels.go@LevelsBelow | yes | 4/4 |
| generator/levels.go@OrphanStartsBelow | yes | 6/6 |
| generator/levels.go@Stores | yes | 16/17 |
| generator/levels.go@UseConfiguration | yes | 6/6 |
| generator/levels.go@currentTables | yes | 7/7 |
| generator/levels.go@levelByName | yes | 1/1 |
| generator/levels.go@levelOf | yes | 32/36 |
| generator/levels.go@levelsOf | yes | 21/22 |
| generator/levels.go@levelsOfDelivered | yes | 3/4 |
| generator/rankings.go@HigherPriority | yes | 4/4 |
| generator/rankings.go@HigherSafety | yes | 1/1 |
| generator/synthetic.go@CreateSyntheticData | yes | 5/5 |
| generator/synthetic.go@CreateSyntheticDataWith | yes | 1/1 |
| generator/synthetic.go@addBaseline | yes | 8/8 |
| generator/synthetic.go@addProjectSystemBaselineArtifactFromObjects | yes | 41/41 |
| generator/synthetic.go@buildIndexes | yes | 12/16 |
| generator/synthetic.go@deliverInto | yes | 5/7 |
| generator/synthetic.go@generate | yes | 114/116 |
| generator/synthetic.go@launchesOf | yes | 3/3 |
| generator/synthetic.go@librariesEvenlyPerRelease | yes | 2/2 |
| generator/synthetic.go@librariesInEachRelease | yes | 18/20 |
| generator/synthetic.go@librariesOfRelease | yes | 5/5 |
| generator/synthetic.go@librariesPerRelease | yes | 5/6 |
| generator/synthetic.go@libraryName | yes | 1/1 |
| generator/synthetic.go@lprojectNames | yes | 4/4 |
| generator/synthetic.go@lprojectNumbers | yes | 1/1 |
| generator/synthetic.go@markRoots | yes | 6/6 |
| generator/synthetic.go@organizationName | yes | 1/1 |
| generator/synthetic.go@platformLaunchOf | yes | 7/7 |
| generator/synthetic.go@projectObject | yes | 2/2 |
| generator/synthetic.go@propagateToTestresults | yes | 11/13 |
| generator/synthetic.go@releaseName | yes | 1/1 |
| generator/synthetic.go@releaseOfDate | yes | 7/10 |
| generator/synthetic.go@rprojectName | yes | 1/1 |
| generator/synthetic.go@timeSpan | yes | 4/5 |
| generator/synthetic.go@versionOf | yes | 5/5 |
| generator/synthetic_configuration.go@PresetSizes | yes | 5/5 |
| generator/synthetic_configuration.go@RevisionAt | yes | 4/4 |
| generator/synthetic_configuration.go@TotalFeatures | yes | 4/4 |
| generator/synthetic_configuration.go@UseConfigurationFile | yes | 4/4 |
| generator/synthetic_configuration.go@configured | yes | 1/1 |
| generator/synthetic_configuration.go@configuredLevel | yes | 3/4 |
| generator/synthetic_configuration.go@featuresForFunction | yes | 1/1 |
| generator/synthetic_configuration.go@featuresWeighted | yes | 7/7 |
| generator/synthetic_faults.go@capitalized | yes | 2/3 |
| generator/synthetic_faults.go@levelBuilder.BuildFaults | yes | 4/4 |
| generator/synthetic_faults.go@levelBuilder.buildKeyGivenTwice | yes | 12/13 |
| generator/synthetic_faults.go@levelBuilder.buildMissingObject | yes | 25/26 |
| generator/synthetic_faults.go@levelBuilder.buildSpellingThatDiffers | yes | 37/39 |
| generator/synthetic_faults.go@levelBuilder.buildUnknownVerdict | yes | 20/20 |
| generator/synthetic_hazards.go@classOf | yes | 2/3 |
| generator/synthetic_hazards.go@controlledByMeasure | yes | 1/1 |
| generator/synthetic_hazards.go@hazardsOfFunction | yes | 1/1 |
| generator/synthetic_hazards.go@levelBuilder.BuildHazards | yes | 35/35 |
| generator/synthetic_hazards.go@levelBuilder.hazard | yes | 5/5 |
| generator/synthetic_hazards.go@levelBuilder.raiseSafety | yes | 12/13 |
| generator/synthetic_hazards.go@levelBuilder.registerOwn | yes | 8/9 |
| generator/synthetic_hazards.go@measuresOfHazard | yes | 1/1 |
| generator/synthetic_hazards.go@takeFromControlled | yes | 4/4 |
| generator/synthetic_hazards.go@takeFromHazards | yes | 4/4 |
| generator/synthetic_levels.go@BuildFromLevels | yes | 1/1 |
| generator/synthetic_levels.go@MappedVerdict | yes | 5/5 |
| generator/synthetic_levels.go@componentFor | yes | 10/11 |
| generator/synthetic_levels.go@componentNameFor | yes | 1/1 |
| generator/synthetic_levels.go@countOfFeatureTrees | yes | 3/4 |
| generator/synthetic_levels.go@deliveryOf | yes | 6/6 |
| generator/synthetic_levels.go@exactShare | yes | 3/4 |
| generator/synthetic_levels.go@fillIn | yes | 30/32 |
| generator/synthetic_levels.go@floorOf | yes | 1/1 |
| generator/synthetic_levels.go@inStream | yes | 12/12 |
| generator/synthetic_levels.go@languageOf | yes | 5/5 |
| generator/synthetic_levels.go@levelBuilder.BuildFromLevels | yes | 2/2 |
| generator/synthetic_levels.go@levelBuilder.BuildOrphans | yes | 16/16 |
| generator/synthetic_levels.go@levelBuilder.RememberHeld | yes | 3/3 |
| generator/synthetic_levels.go@levelBuilder.ShareSys2AcrossFunctions | yes | 25/25 |
| generator/synthetic_levels.go@levelBuilder.carryDown | yes | 23/25 |
| generator/synthetic_levels.go@levelBuilder.componentDescribedBy | yes | 10/11 |
| generator/synthetic_levels.go@levelBuilder.countFor | yes | 39/40 |
| generator/synthetic_levels.go@levelBuilder.emit | yes | 9/9 |
| generator/synthetic_levels.go@levelBuilder.emitN | yes | 55/57 |
| generator/synthetic_levels.go@levelBuilder.keyOf | yes | 7/7 |
| generator/synthetic_levels.go@levelBuilder.labelsFor | yes | 9/10 |
| generator/synthetic_levels.go@levelBuilder.librariesOfObject | yes | 16/18 |
| generator/synthetic_levels.go@levelBuilder.libraryOffset | yes | 6/7 |
| generator/synthetic_levels.go@levelBuilder.moduleFor | yes | 7/8 |
| generator/synthetic_levels.go@levelBuilder.moduleOf | yes | 2/3 |
| generator/synthetic_levels.go@levelBuilder.objectIDOf | yes | 10/10 |
| generator/synthetic_levels.go@levelBuilder.outcome | yes | 8/9 |
| generator/synthetic_levels.go@levelBuilder.procedureChange | yes | 11/11 |
| generator/synthetic_levels.go@levelBuilder.procedureEntries | yes | 31/33 |
| generator/synthetic_levels.go@levelBuilder.register | yes | 17/17 |
| generator/synthetic_levels.go@levelBuilder.requirement | yes | 22/22 |
| generator/synthetic_levels.go@levelBuilder.revisionOf | yes | 2/2 |
| generator/synthetic_levels.go@levelBuilder.serialOf | yes | 10/10 |
| generator/synthetic_levels.go@levelBuilder.serialOfRequirement | yes | 1/1 |
| generator/synthetic_levels.go@levelBuilder.snapshots | yes | 12/13 |
| generator/synthetic_levels.go@levelBuilder.spanOf | yes | 16/17 |
| generator/synthetic_levels.go@levelBuilder.stateOf | yes | 11/11 |
| generator/synthetic_levels.go@levelBuilder.testcase | yes | 27/27 |
| generator/synthetic_levels.go@levelBuilder.testresult | yes | 16/16 |
| generator/synthetic_levels.go@moduleOfFunction | yes | 7/7 |
| generator/synthetic_levels.go@moduleTagOf | yes | 14/15 |
| generator/synthetic_levels.go@newLevelBuilder | yes | 1/1 |
| generator/synthetic_levels.go@numberIn | yes | 6/7 |
| generator/synthetic_levels.go@onPlatform | yes | 2/2 |
| generator/synthetic_levels.go@pathOf | yes | 1/1 |
| generator/synthetic_levels.go@prefixOf | yes | 8/8 |
| generator/synthetic_levels.go@priorityOf | yes | 5/5 |
| generator/synthetic_levels.go@runOffset | yes | 3/3 |
| generator/synthetic_levels.go@shapeOfSubsystem | yes | 13/14 |
| generator/synthetic_levels.go@shareBetween | yes | 12/12 |
| generator/synthetic_levels.go@sharesFor | yes | 2/2 |
| generator/synthetic_levels.go@stateRun.next | yes | 9/9 |
| generator/synthetic_levels.go@streamNameOf | yes | 4/4 |
| generator/synthetic_levels.go@streamOf | yes | 2/3 |
| generator/synthetic_levels.go@streamsOf | yes | 3/3 |
| generator/synthetic_levels.go@unitFor | yes | 7/9 |
| generator/synthetic_levels.go@unitName | yes | 1/1 |
| generator/synthetic_levels.go@unitsOfComponent | yes | 3/4 |
| generator/synthetic_levels.go@unitsOfNthComponent | yes | 3/4 |
| generator/synthetic_levels.go@unitsOfSubsystem | yes | 5/5 |
| generator/synthetic_normatives.go@addressedByClause | yes | 1/1 |
| generator/synthetic_normatives.go@levelBuilder.BuildNormatives | yes | 36/37 |
| generator/synthetic_procedures.go@implementCases | yes | 52/52 |
| generator/synthetic_procedures.go@numberAfterDot | yes | 2/2 |
| generator/synthetic_procedures.go@testsOf | yes | 8/8 |
| generator/synthetic_sourcecode.go@coverageOf | yes | 8/8 |
| generator/synthetic_sourcecode.go@levelBuilder.BuildSourceCode | yes | 55/56 |
| generator/synthetic_sourcecode.go@levelBuilder.changeOf | yes | 14/14 |
| generator/synthetic_sourcecode.go@levelBuilder.function | yes | 18/18 |
| generator/synthetic_sourcecode.go@levelBuilder.libraryBefore | yes | 13/13 |
| Total | 147/147 | 1495/1574 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-24 | P0521.0 | #445 | objectcode c0f21d6 |
| 2.1.1 | 2026-12-28 | P053.0 | #546 | objectcode c0f21d6 |
