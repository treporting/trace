# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output, the hash of its code there and its coverage by the tests. It is written by the tool
objectcode (TOOL_35) and not edited by hand.

## Build

- Label: P052.0
- Commit: d2adf62
- Date: 2026-12-21

## gelinserts

- Binary: gelinserts (storage/cmd/gelinserts)
- Go go1.25.0, linux/amd64, commit d2adf62

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| storage/cmd/gelinserts/main.go@blockAfter | - | no | - | no | 0/8 |
| storage/cmd/gelinserts/main.go@emit | main.emit | yes | 2c3d46b3 | no | 0/59 |
| storage/cmd/gelinserts/main.go@fatal | main.fatal | yes | 89bf1df6 | no | 0/2 |
| storage/cmd/gelinserts/main.go@fieldsInModel | main.fieldsInModel | yes | 323f4f25 | no | 0/15 |
| storage/cmd/gelinserts/main.go@main | main.main | yes | 8be4ee36 | no | 0/61 |
| storage/cmd/gelinserts/main.go@readRooted | main.readRooted | yes | 1b45ffe2 | no | 0/4 |
| storage/cmd/gelinserts/main.go@sortedKeys | - | no | - | no | 0/5 |
| storage/cmd/gelinserts/main.go@typesInSchema | main.typesInSchema | yes | baf16edf | no | 0/25 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-19 | P0511.0 | #336 | objectcode 0a6ca7c |
| 2.1.1 | 2026-12-21 | P052.0 | #380 | objectcode f7d0f1c |
