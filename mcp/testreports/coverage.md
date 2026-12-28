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
| mcp/cmd/mcp-trace/reporter.go@newReporter | yes | 1/1 |
| mcp/cmd/mcp-trace/reporter.go@orAll | yes | 3/3 |
| mcp/cmd/mcp-trace/reporter.go@reporter.configuration | yes | 9/11 |
| mcp/cmd/mcp-trace/reporter.go@reporter.do | yes | 10/11 |
| mcp/cmd/mcp-trace/reporter.go@reporter.get | yes | 5/6 |
| mcp/cmd/mcp-trace/reporter.go@reporter.version | yes | 5/6 |
| mcp/cmd/mcp-trace/reporter.go@reporterError.Error | yes | 1/1 |
| mcp/cmd/mcp-trace/server.go@httpHandler | yes | 2/2 |
| mcp/cmd/mcp-trace/server.go@main | no | 0/14 |
| mcp/cmd/mcp-trace/server.go@newServer | yes | 3/3 |
| mcp/cmd/mcp-trace/server.go@parseOptions | yes | 12/12 |
| mcp/cmd/mcp-trace/tools.go@addTools | yes | 33/33 |
| mcp/cmd/mcp-trace/tools.go@answer.limit | yes | 8/8 |
| mcp/cmd/mcp-trace/tools.go@answer.note | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@artifacts | yes | 36/36 |
| mcp/cmd/mcp-trace/tools.go@askAbove | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@askKey | yes | 12/12 |
| mcp/cmd/mcp-trace/tools.go@askKeys | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@askTrace | yes | 12/14 |
| mcp/cmd/mcp-trace/tools.go@baselines | yes | 9/10 |
| mcp/cmd/mcp-trace/tools.go@code | yes | 32/33 |
| mcp/cmd/mcp-trace/tools.go@codeInput.maturityInput | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@columnsOf | yes | 8/8 |
| mcp/cmd/mcp-trace/tools.go@compliance | yes | 27/34 |
| mcp/cmd/mcp-trace/tools.go@components | yes | 23/27 |
| mcp/cmd/mcp-trace/tools.go@every | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@instructionsFor | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@levelOf | yes | 11/12 |
| mcp/cmd/mcp-trace/tools.go@maturity | yes | 10/11 |
| mcp/cmd/mcp-trace/tools.go@newAnswer | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@nonEmpty | yes | 5/5 |
| mcp/cmd/mcp-trace/tools.go@projects | yes | 7/9 |
| mcp/cmd/mcp-trace/tools.go@requirements | yes | 37/39 |
| mcp/cmd/mcp-trace/tools.go@requirementsInput.maturityInput | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@resolve | yes | 9/10 |
| mcp/cmd/mcp-trace/tools.go@runOf | yes | 22/22 |
| mcp/cmd/mcp-trace/tools.go@systems | yes | 14/15 |
| mcp/cmd/mcp-trace/tools.go@testColumnOf | yes | 24/31 |
| mcp/cmd/mcp-trace/tools.go@tests | yes | 28/30 |
| mcp/cmd/mcp-trace/tools.go@testsInput.maturityInput | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@traceAt | yes | 31/34 |
| mcp/cmd/mcp-trace/tools.go@traceOf | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@viewOf | yes | 3/4 |
| Total | 42/43 | 470/525 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-24 | P0521.0 | #445 | objectcode c0f21d6 |
| 2.1.1 | 2026-12-28 | P053.0 | #546 | objectcode c0f21d6 |
