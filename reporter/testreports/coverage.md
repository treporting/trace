# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P0521.0
- Commit: 3e24608
- Date: 2026-12-24

## Go

| Function | Called by tests | Statements |
|---|---|---|
| reporter/cmd/reporter-trace/server.go@WaitForData | yes | 1/1 |
| reporter/cmd/reporter-trace/server.go@alreadyFilled | yes | 3/3 |
| reporter/cmd/reporter-trace/server.go@applyDefaultLogLevel | yes | 2/2 |
| reporter/cmd/reporter-trace/server.go@applyLogLevel | yes | 6/6 |
| reporter/cmd/reporter-trace/server.go@getIpAndPort | yes | 4/4 |
| reporter/cmd/reporter-trace/server.go@main | yes | 3/3 |
| reporter/cmd/reporter-trace/server.go@newRouter | yes | 28/28 |
| reporter/cmd/reporter-trace/server.go@parseOptions | yes | 23/24 |
| reporter/cmd/reporter-trace/server.go@prepareData | yes | 23/27 |
| reporter/cmd/reporter-trace/server.go@prepareEdgedbData | no | 0/10 |
| reporter/cmd/reporter-trace/server.go@prepareSqliteData | no | 0/10 |
| reporter/cmd/reporter-trace/server.go@reportUnmappedLevels | yes | 13/21 |
| reporter/cmd/reporter-trace/server.go@run | yes | 20/20 |
| reporter/cmd/swaggerkeys/api.go@againstAPI | yes | 47/49 |
| reporter/cmd/swaggerkeys/api.go@operationsOf | yes | 28/32 |
| reporter/cmd/swaggerkeys/api.go@pathPattern | yes | 4/4 |
| reporter/cmd/swaggerkeys/main.go@acceptedBy | yes | 43/53 |
| reporter/cmd/swaggerkeys/main.go@describedBy | yes | 15/16 |
| reporter/cmd/swaggerkeys/main.go@directoryHere | yes | 6/7 |
| reporter/cmd/swaggerkeys/main.go@documentedBy | yes | 31/32 |
| reporter/cmd/swaggerkeys/main.go@handlersOf | no | 0/23 |
| reporter/cmd/swaggerkeys/main.go@isHandler | yes | 8/10 |
| reporter/cmd/swaggerkeys/main.go@keysOf | yes | 42/45 |
| reporter/cmd/swaggerkeys/main.go@main | no | 0/116 |
| reporter/cmd/swaggerkeys/main.go@missingFrom | yes | 8/8 |
| reporter/cmd/swaggerkeys/main.go@modelsOf | yes | 20/23 |
| reporter/cmd/swaggerkeys/main.go@refusedBy | yes | 23/25 |
| reporter/cmd/swaggerkeys/main.go@reporters | no | 0/9 |
| reporter/cmd/swaggerkeys/main.go@routesOf | yes | 29/32 |
| reporter/cmd/swaggerkeys/main.go@sortedCopy | no | 0/3 |
| reporter/cmd/swaggerkeys/main.go@sortedKeys | yes | 5/5 |
| reporter/model/compliance.go@GetCompliance | yes | 53/58 |
| reporter/model/compliance.go@GetComplianceStates | yes | 19/24 |
| reporter/model/compliance.go@passed | yes | 5/5 |
| reporter/model/compliance.go@standardOf | yes | 2/3 |
| reporter/model/definitions.go@GetArtifacts | yes | 34/38 |
| reporter/model/definitions.go@GetBaselines | yes | 33/39 |
| reporter/model/definitions.go@GetCodeTrace | yes | 24/26 |
| reporter/model/definitions.go@GetComponentList | yes | 27/31 |
| reporter/model/definitions.go@GetComponentStates | yes | 123/132 |
| reporter/model/definitions.go@GetConfiguration | yes | 90/94 |
| reporter/model/definitions.go@GetFeatures | yes | 2/2 |
| reporter/model/definitions.go@GetFunctions | yes | 2/2 |
| reporter/model/definitions.go@GetHazardTrace | yes | 9/11 |
| reporter/model/definitions.go@GetPriorities | yes | 6/8 |
| reporter/model/definitions.go@GetProjects | yes | 26/30 |
| reporter/model/definitions.go@GetRequirements | yes | 4/4 |
| reporter/model/definitions.go@GetRequirementsForTrace | yes | 12/13 |
| reporter/model/definitions.go@GetSafetyClasses | yes | 8/10 |
| reporter/model/definitions.go@GetStates | yes | 72/79 |
| reporter/model/definitions.go@GetSystems | yes | 36/42 |
| reporter/model/definitions.go@HazardsAbove | yes | 3/4 |
| reporter/model/definitions.go@LevelOfKey | yes | 16/17 |
| reporter/model/definitions.go@RequirementsAbove | no | 0/4 |
| reporter/model/definitions.go@ResolveLibraryStar | yes | 10/11 |
| reporter/model/definitions.go@allLProjects | yes | 3/3 |
| reporter/model/definitions.go@assignedProjectsOf | yes | 5/5 |
| reporter/model/definitions.go@countOfKind | yes | 5/6 |
| reporter/model/definitions.go@countedStates.add | yes | 8/8 |
| reporter/model/definitions.go@counts | yes | 1/1 |
| reporter/model/definitions.go@entriesOfScope | yes | 33/34 |
| reporter/model/definitions.go@keptBy | yes | 7/7 |
| reporter/model/definitions.go@keptForLProject | yes | 15/15 |
| reporter/model/definitions.go@librariesOfRelease | yes | 10/10 |
| reporter/model/definitions.go@listColumn | yes | 1/1 |
| reporter/model/definitions.go@namesOfSystems | yes | 5/5 |
| reporter/model/definitions.go@newestLibraries | yes | 16/16 |
| reporter/model/definitions.go@requirementsOfRelease | yes | 5/5 |
| reporter/model/definitions.go@sortKeyOfComponent | yes | 4/5 |
| reporter/model/definitions.go@stateOfComponent | yes | 8/9 |
| reporter/model/definitions.go@stateOfShares | yes | 7/7 |
| reporter/model/definitions.go@unitsOfRequirement | yes | 5/5 |
| reporter/model/featuretree.go@GetFeatureTree | yes | 11/11 |
| reporter/model/featuretree.go@keptByPriority | yes | 7/7 |
| reporter/model/platforms.go@platformsOfScope | yes | 4/4 |
| reporter/model/platforms.go@releaseBaseline | yes | 4/4 |
| reporter/model/platforms.go@streamsOfScope | yes | 15/15 |
| reporter/model/process.go@HeadOf | yes | 1/1 |
| reporter/model/process.go@ProcessKnown | yes | 4/4 |
| reporter/model/process.go@ProcessNames | yes | 6/6 |
| reporter/model/process.go@ProcessOfHead | yes | 15/15 |
| reporter/model/process.go@Switchable | yes | 2/2 |
| reporter/model/process.go@headsOf | yes | 13/14 |
| reporter/model/process.go@levelAs | yes | 5/6 |
| reporter/model/rankings.go@rankingsOf | yes | 9/11 |
| reporter/model/statestable.go@StatesPerLibrary.add | yes | 11/11 |
| reporter/routers/compliance.go@GetCompliance | yes | 11/14 |
| reporter/routers/compliance.go@GetComplianceStates | yes | 10/14 |
| reporter/routers/configuration.go@GetArtefacts | yes | 16/18 |
| reporter/routers/configuration.go@GetBaselines | yes | 15/16 |
| reporter/routers/configuration.go@GetComponentList | yes | 15/16 |
| reporter/routers/configuration.go@GetConfiguration | yes | 12/14 |
| reporter/routers/configuration.go@GetFeatures | yes | 22/26 |
| reporter/routers/configuration.go@GetFunctions | yes | 20/26 |
| reporter/routers/configuration.go@GetPriorities | yes | 21/25 |
| reporter/routers/configuration.go@GetProjects | yes | 13/14 |
| reporter/routers/configuration.go@GetSafety | yes | 17/19 |
| reporter/routers/configuration.go@GetSystems | yes | 15/17 |
| reporter/routers/csv.go@allScalar | yes | 4/4 |
| reporter/routers/csv.go@answerCsv | yes | 3/4 |
| reporter/routers/csv.go@answerTable | yes | 5/6 |
| reporter/routers/csv.go@cellOf | yes | 12/14 |
| reporter/routers/csv.go@csvOf | yes | 18/24 |
| reporter/routers/csv.go@flattened | yes | 15/15 |
| reporter/routers/csv.go@ordered.get | yes | 2/2 |
| reporter/routers/csv.go@plain | yes | 10/10 |
| reporter/routers/csv.go@readOrdered | yes | 4/5 |
| reporter/routers/csv.go@sheetOf | yes | 18/20 |
| reporter/routers/csv.go@tableCsv | yes | 22/25 |
| reporter/routers/csv.go@valueOf | yes | 25/32 |
| reporter/routers/features.go@GetRequirementsForFeature | yes | 26/28 |
| reporter/routers/health.go@GetHealth | yes | 2/2 |
| reporter/routers/import.go@RouteImport | yes | 52/52 |
| reporter/routers/import.go@SetImportStore | yes | 1/1 |
| reporter/routers/import.go@counted | yes | 1/1 |
| reporter/routers/import.go@eachOf | yes | 4/5 |
| reporter/routers/import.go@filtersOf | yes | 2/4 |
| reporter/routers/import.go@foundAll | yes | 4/5 |
| reporter/routers/import.go@linked | yes | 10/12 |
| reporter/routers/import.go@projectsOf | yes | 6/6 |
| reporter/routers/import.go@refusal.Error | no | 0/1 |
| reporter/routers/import.go@testsOf | yes | 6/6 |
| reporter/routers/import.go@withStore | yes | 13/15 |
| reporter/routers/import.go@writeHead | yes | 8/9 |
| reporter/routers/import.go@written | yes | 7/7 |
| reporter/routers/import_routes.go@DeleteImportArtifacts | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportBaselines | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportCode | yes | 2/2 |
| reporter/routers/import_routes.go@DeleteImportComponents | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportHazards | yes | 2/2 |
| reporter/routers/import_routes.go@DeleteImportHead | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportProjects | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportRequirements | yes | 2/2 |
| reporter/routers/import_routes.go@DeleteImportSystems | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportTestcases | no | 0/2 |
| reporter/routers/import_routes.go@DeleteImportTestprocedures | yes | 2/2 |
| reporter/routers/import_routes.go@DeleteImportTestresults | no | 0/2 |
| reporter/routers/import_routes.go@FindImportArtifacts | yes | 3/3 |
| reporter/routers/import_routes.go@FindImportBaselines | yes | 3/3 |
| reporter/routers/import_routes.go@FindImportCode | yes | 6/6 |
| reporter/routers/import_routes.go@FindImportComponents | yes | 3/3 |
| reporter/routers/import_routes.go@FindImportHazards | yes | 6/6 |
| reporter/routers/import_routes.go@FindImportHead | yes | 3/3 |
| reporter/routers/import_routes.go@FindImportProjects | yes | 2/2 |
| reporter/routers/import_routes.go@FindImportRequirements | yes | 6/6 |
| reporter/routers/import_routes.go@FindImportSystems | yes | 2/2 |
| reporter/routers/import_routes.go@FindImportTestcases | yes | 6/6 |
| reporter/routers/import_routes.go@FindImportTestprocedures | yes | 6/6 |
| reporter/routers/import_routes.go@FindImportTestresults | yes | 6/6 |
| reporter/routers/import_routes.go@WriteImportArtifacts | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportBaselineFilters | yes | 11/13 |
| reporter/routers/import_routes.go@WriteImportBaselines | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportCode | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportComponents | no | 0/1 |
| reporter/routers/import_routes.go@WriteImportHazards | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportHead | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksArtifactBaseline | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksArtifactSystem | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksBaselineBaseline | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksBaselineProject | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksComponentComponent | no | 0/1 |
| reporter/routers/import_routes.go@WriteImportLinksHazardHazard | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksHazardRequirement | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksObjectCodeSourceCode | no | 0/1 |
| reporter/routers/import_routes.go@WriteImportLinksProjectProject | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksRequirementCode | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksRequirementRequirement | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksRequirementTestcase | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksSystemProject | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksTestcaseTestresult | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportLinksTestprocedureTestcase | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportProjects | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportRequirements | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportSystems | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportTestcases | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportTestprocedures | yes | 1/1 |
| reporter/routers/import_routes.go@WriteImportTestresults | yes | 1/1 |
| reporter/routers/log.go@AccessLogHandler | yes | 3/5 |
| reporter/routers/maturity.go@GetComponentStates | yes | 32/36 |
| reporter/routers/maturity.go@GetMaturity | yes | 40/45 |
| reporter/routers/maturity.go@GetStates | yes | 34/36 |
| reporter/routers/maturity.go@componentColumn | yes | 10/10 |
| reporter/routers/pending.go@RefuseWhileDataIsPending | yes | 5/5 |
| reporter/routers/query.go@missingQuery | yes | 4/4 |
| reporter/routers/refused.go@LogRefusals | yes | 4/4 |
| reporter/routers/release.go@RefuseAStarRelease | yes | 3/3 |
| reporter/routers/release.go@isStar | yes | 1/1 |
| reporter/routers/requirements.go@GetRequirements | yes | 87/103 |
| reporter/routers/requirements.go@answerLevel | yes | 3/3 |
| reporter/routers/requirements.go@answersLevel | yes | 6/6 |
| reporter/routers/requirements.go@ofKey | yes | 5/5 |
| reporter/routers/source.go@readFailed | yes | 4/5 |
| reporter/routers/source.go@sourceGone | yes | 2/2 |
| reporter/routers/unknownkeys.go@Operations | yes | 5/5 |
| reporter/routers/unknownkeys.go@RefuseAnUnknownKey | yes | 10/10 |
| reporter/routers/version.go@BuildLine | yes | 1/1 |
| reporter/routers/version.go@GetVersion | yes | 6/6 |
| reporter/routers/version.go@objectCounts | yes | 6/6 |
| reporter/routers/version.go@stamped | yes | 3/3 |
| Total | 180/199 | 2132/2545 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-24 | P0521.0 | #445 | objectcode c0f21d6 |
