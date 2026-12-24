# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output and the hash of its code there. The columns of the coverage hold -, as no coverage
is measured on the object code; that of the source code is in coverage.md. It is written by
the tool objectcode (TOOL_35) and not edited by hand.

## Build

- Label: P0521.0
- Commit: 3e24608
- Date: 2026-12-24

## gelinserts

- Binary: gelinserts (storage/cmd/gelinserts)
- Go go1.25.0, linux/amd64, commit 3e24608

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| storage/cmd/gelinserts/main.go@blockAfter | - | no | - | - | - |
| storage/cmd/gelinserts/main.go@emit | main.emit | yes | 2c3d46b3 | - | - |
| storage/cmd/gelinserts/main.go@fatal | main.fatal | yes | 89bf1df6 | - | - |
| storage/cmd/gelinserts/main.go@fieldsInModel | main.fieldsInModel | yes | 323f4f25 | - | - |
| storage/cmd/gelinserts/main.go@main | main.main | yes | 8be4ee36 | - | - |
| storage/cmd/gelinserts/main.go@readRooted | main.readRooted | yes | 1b45ffe2 | - | - |
| storage/cmd/gelinserts/main.go@sortedKeys | - | no | - | - | - |
| storage/cmd/gelinserts/main.go@typesInSchema | main.typesInSchema | yes | baf16edf | - | - |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-19 | P0511.0 | #336 | objectcode 0a6ca7c |
| 2.1.1 | 2026-12-21 | P052.0 | #380 | objectcode f7d0f1c |
| 3.1.1 | 2026-12-24 | P0521.0 | #445 | objectcode c0f21d6 |
