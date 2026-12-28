# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output and the hash of its code there. The columns of the coverage hold -, as no coverage
is measured on the object code; that of the source code is in coverage.md. It is written by
the tool objectcode (TOOL_35) and not edited by hand.

## Build

- Label: P053.0
- Commit: 8ecc302
- Date: 2026-12-28

## mcp-trace

- Binary: mcp-trace (mcp/cmd/mcp-trace)
- Go go1.25.0, linux/amd64, commit 8ecc302

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| mcp/cmd/mcp-trace/reporter.go@newReporter | - | no | - | - | - |
| mcp/cmd/mcp-trace/reporter.go@orAll | - | no | - | - | - |
| mcp/cmd/mcp-trace/reporter.go@reporter.configuration | main.(*reporter).configuration | yes | 7ece3cde | - | - |
| mcp/cmd/mcp-trace/reporter.go@reporter.do | main.(*reporter).do | yes | 83be8b92 | - | - |
| mcp/cmd/mcp-trace/reporter.go@reporter.get | main.(*reporter).get | yes | b4f22a8a | - | - |
| mcp/cmd/mcp-trace/reporter.go@reporter.version | main.(*reporter).version | yes | 86aebded | - | - |
| mcp/cmd/mcp-trace/reporter.go@reporterError.Error | main.(*reporterError).Error | yes | 06e6b436 | - | - |
| mcp/cmd/mcp-trace/server.go@httpHandler | main.httpHandler | yes | 320d10cf | - | - |
| mcp/cmd/mcp-trace/server.go@main | main.main | yes | 97652bf9 | - | - |
| mcp/cmd/mcp-trace/server.go@newServer | main.newServer | yes | 778daa3c | - | - |
| mcp/cmd/mcp-trace/server.go@parseOptions | main.parseOptions | yes | a9c1e148 | - | - |
| mcp/cmd/mcp-trace/tools.go@addTools | main.addTools | yes | 5f169baa | - | - |
| mcp/cmd/mcp-trace/tools.go@answer.limit | main.(*answer).limit | yes | c5636924 | - | - |
| mcp/cmd/mcp-trace/tools.go@answer.note | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@artifacts | main.artifacts | yes | e1e9526c | - | - |
| mcp/cmd/mcp-trace/tools.go@askAbove | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@askKey | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@askKeys | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@askTrace | main.askTrace | yes | dc1fbfb1 | - | - |
| mcp/cmd/mcp-trace/tools.go@baselines | main.baselines | yes | ab7b1960 | - | - |
| mcp/cmd/mcp-trace/tools.go@code | main.code | yes | ee7e68d5 | - | - |
| mcp/cmd/mcp-trace/tools.go@codeInput.maturityInput | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@columnsOf | main.columnsOf | yes | 6183b858 | - | - |
| mcp/cmd/mcp-trace/tools.go@compliance | main.compliance | yes | 1f230c2b | - | - |
| mcp/cmd/mcp-trace/tools.go@components | main.components | yes | 00fb433c | - | - |
| mcp/cmd/mcp-trace/tools.go@every | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@instructionsFor | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@levelOf | main.levelOf | yes | a57ab8b3 | - | - |
| mcp/cmd/mcp-trace/tools.go@maturity | main.maturity | yes | 5ea074bb | - | - |
| mcp/cmd/mcp-trace/tools.go@newAnswer | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@nonEmpty | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@projects | main.projects | yes | 0755b956 | - | - |
| mcp/cmd/mcp-trace/tools.go@requirements | main.requirements | yes | 3ffd9c34 | - | - |
| mcp/cmd/mcp-trace/tools.go@requirementsInput.maturityInput | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@resolve | main.resolve | yes | b74343f6 | - | - |
| mcp/cmd/mcp-trace/tools.go@runOf | main.runOf | yes | 838b7b1d | - | - |
| mcp/cmd/mcp-trace/tools.go@systems | main.systems | yes | 6fec4e3f | - | - |
| mcp/cmd/mcp-trace/tools.go@testColumnOf | main.testColumnOf | yes | ed03b464 | - | - |
| mcp/cmd/mcp-trace/tools.go@tests | main.tests | yes | e061ea15 | - | - |
| mcp/cmd/mcp-trace/tools.go@testsInput.maturityInput | - | no | - | - | - |
| mcp/cmd/mcp-trace/tools.go@traceAt | main.traceAt | yes | 0e2c020c | - | - |
| mcp/cmd/mcp-trace/tools.go@traceOf | main.traceOf | yes | 2b55c910 | - | - |
| mcp/cmd/mcp-trace/tools.go@viewOf | - | no | - | - | - |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-19 | P0511.0 | #336 | objectcode 0a6ca7c |
| 2.1.1 | 2026-12-21 | P052.0 | #380 | objectcode f7d0f1c |
| 3.1.1 | 2026-12-24 | P0521.0 | #445 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.0 | #546 | objectcode c0f21d6 |
