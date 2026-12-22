# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output, the hash of its code there and its coverage by the tests. It is written by the tool
objectcode (TOOL_35) and not edited by hand.

## Build

- Label: P052.0
- Commit: d2adf62
- Date: 2026-12-21

## mcp-trace

- Binary: mcp-trace (mcp/cmd/mcp-trace)
- Go go1.25.0, linux/amd64, commit d2adf62

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| mcp/cmd/mcp-trace/reporter.go@newReporter | - | no | - | yes | 1/1 |
| mcp/cmd/mcp-trace/reporter.go@orAll | - | no | - | yes | 3/3 |
| mcp/cmd/mcp-trace/reporter.go@reporter.configuration | main.(*reporter).configuration | yes | 7ece3cde | yes | 9/11 |
| mcp/cmd/mcp-trace/reporter.go@reporter.do | main.(*reporter).do | yes | 83be8b92 | yes | 10/11 |
| mcp/cmd/mcp-trace/reporter.go@reporter.get | main.(*reporter).get | yes | b4f22a8a | yes | 5/6 |
| mcp/cmd/mcp-trace/reporter.go@reporter.version | main.(*reporter).version | yes | 86aebded | yes | 5/6 |
| mcp/cmd/mcp-trace/reporter.go@reporterError.Error | main.(*reporterError).Error | yes | 06e6b436 | yes | 1/1 |
| mcp/cmd/mcp-trace/server.go@httpHandler | main.httpHandler | yes | 320d10cf | yes | 2/2 |
| mcp/cmd/mcp-trace/server.go@main | main.main | yes | 97652bf9 | no | 0/14 |
| mcp/cmd/mcp-trace/server.go@newServer | main.newServer | yes | 778daa3c | yes | 3/3 |
| mcp/cmd/mcp-trace/server.go@parseOptions | main.parseOptions | yes | a9c1e148 | yes | 12/12 |
| mcp/cmd/mcp-trace/tools.go@addTools | main.addTools | yes | e372fed0 | yes | 33/33 |
| mcp/cmd/mcp-trace/tools.go@answer.limit | main.(*answer).limit | yes | c5636924 | yes | 8/8 |
| mcp/cmd/mcp-trace/tools.go@answer.note | - | no | - | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@artifacts | main.artifacts | yes | e1e9526c | yes | 36/36 |
| mcp/cmd/mcp-trace/tools.go@askAbove | - | no | - | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@askKey | - | no | - | yes | 12/12 |
| mcp/cmd/mcp-trace/tools.go@askKeys | - | no | - | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@askTrace | main.askTrace | yes | dc1fbfb1 | yes | 12/14 |
| mcp/cmd/mcp-trace/tools.go@baselines | main.baselines | yes | ab7b1960 | yes | 9/10 |
| mcp/cmd/mcp-trace/tools.go@code | main.code | yes | ee7e68d5 | yes | 32/33 |
| mcp/cmd/mcp-trace/tools.go@codeInput.maturityInput | - | no | - | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@columnsOf | main.columnsOf | yes | 6183b858 | yes | 8/8 |
| mcp/cmd/mcp-trace/tools.go@compliance | main.compliance | yes | 1f230c2b | yes | 27/34 |
| mcp/cmd/mcp-trace/tools.go@components | main.components | yes | 00fb433c | yes | 23/27 |
| mcp/cmd/mcp-trace/tools.go@instructionsFor | - | no | - | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@levelOf | main.levelOf | yes | a57ab8b3 | yes | 11/12 |
| mcp/cmd/mcp-trace/tools.go@maturity | main.maturity | yes | 5ea074bb | yes | 10/11 |
| mcp/cmd/mcp-trace/tools.go@newAnswer | - | no | - | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@nonEmpty | - | no | - | yes | 5/5 |
| mcp/cmd/mcp-trace/tools.go@pick | - | no | - | yes | 4/4 |
| mcp/cmd/mcp-trace/tools.go@projects | main.projects | yes | 0755b956 | yes | 7/9 |
| mcp/cmd/mcp-trace/tools.go@requirements | main.requirements | yes | 3ffd9c34 | yes | 37/39 |
| mcp/cmd/mcp-trace/tools.go@requirementsInput.maturityInput | - | no | - | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@resolve | main.resolve | yes | b74343f6 | yes | 9/10 |
| mcp/cmd/mcp-trace/tools.go@runOf | main.runOf | yes | 390c566d | yes | 15/15 |
| mcp/cmd/mcp-trace/tools.go@systems | main.systems | yes | 6fec4e3f | yes | 14/15 |
| mcp/cmd/mcp-trace/tools.go@testColumnOf | main.testColumnOf | yes | ed03b464 | yes | 24/31 |
| mcp/cmd/mcp-trace/tools.go@tests | main.tests | yes | e061ea15 | yes | 28/30 |
| mcp/cmd/mcp-trace/tools.go@testsInput.maturityInput | - | no | - | yes | 1/1 |
| mcp/cmd/mcp-trace/tools.go@traceAt | main.traceAt | yes | 14e9d102 | yes | 31/34 |
| mcp/cmd/mcp-trace/tools.go@traceOf | main.traceOf | yes | 2b55c910 | yes | 3/3 |
| mcp/cmd/mcp-trace/tools.go@viewOf | - | no | - | yes | 3/4 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-19 | P0511.0 | #336 | objectcode 0a6ca7c |
| 2.1.1 | 2026-12-21 | P052.0 | #380 | objectcode f7d0f1c |
