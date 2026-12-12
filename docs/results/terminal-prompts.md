# Terminal reports and compact output

On 2026-12-12, the working tree based on `b599a9c` passed local checks with Go 1.27.4 on macOS arm64. `gofmt -l .` printed nothing. Host vet, Linux amd64 and arm64 vet, `go test ./...`, `go test -race ./...` and the webapp module's vet and tests passed.

The fake host covered independent terminal color, redirected output, redaction, confirmation, lock contention, failed progress writes, replacement conflicts, script streams and pending operations with failed attempts. The full report still passed the plain transcript test. These checks used no guest or provider server. [Compact reports](../cli.md#compact-reports)

## Non-test Go lines

The [raw count](../../CONTRIBUTING.md#run-the-checks) rose from 6,417 to 6,504. Subtract the same 57 lines of Workbench pins on each side for 6,360 and 6,447 comparable lines. Embedded files contribute no Go lines. The example, fixtures and test helpers had zero change. All product changes belong to Core.

| Requirement | Estimated + / − / net | Added | Removed | Net | Net variance |
| --- | ---: | ---: | ---: | ---: | ---: |
| Terminal colors, redaction and stream checks | 48 / 15 / 33 | 36 | 20 | +16 | −52% |
| Doctor, plan and apply presentation | 12 / 10 / 2 | 12 | 11 | +1 | −50% |
| Compact CLI option and help | 17 / 6 / 11 | 30 | 10 | +20 | +82% |
| Compact plan, progress and script descriptions | 35 / 5 / 30 | 60 | 10 | +50 | +67% |
| **Total** | **112 / 36 / 76** | **138** | **51** | **+87** | **+14%** |

A shared color table and common line writer reduced rendering code. Moving row formatting into the writer saved one more line at the call sites. The CLI includes per-command help and retains the SSH safety reminder. Grouped progress still writes before each resource change and closes the line on error or before a setup action. Counting pending script files keeps partial installations and status history explicit.
