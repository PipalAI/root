# Size accounting

These measurements compare Build on Root with the addition of compiled scripts on 2026-12-10.

## Change by requirement

The raw command counted 4,246 physical lines at Step 2 (`8ba5cd9`), up 211 from the 4,035-line baseline. The frozen B2 working tree counts 4,685. Subtracting the unchanged 57-line inline `workbenchTools` pin table gives comparable product counts of 4,189 and 4,628, respectively. The example went from 232 to 87 non-test Go lines including its inline bodies and unit text. The fake grew by 29 non-test lines. The raw command already excludes both directories.

The original B2 estimate was 216 net product lines. The lean revision forecast 335. The table attributes each changed product line once by its primary source responsibility.

| B2 piece | Lean target | Added | Removed | Net | Variance | Explanation |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Declaration and binding | 55 | 116 | 5 | 111 | +102% | `BindScript` and `compose` validate and bind the declarations, keep the compiled catalog stable across configuration loading, and handle guarded scripts and ID collisions |
| Owned-file match and publication | 22 | 30 | 10 | 20 | −9% | |
| Setup and check lifecycle | 67 | 77 | 0 | 77 | +15% | `Script.inspect` shares inspection with publication and gates setup on the check before requiring a passing postcheck |
| Check dispatch and privilege | 40 | 79 | 2 | 77 | +93% | `BindCalls` and `BindIdentity` bind probes to the configured identity and distinguish unavailable privilege from an unhealthy result |
| CLI, lock and log orchestration | 57 | 107 | 74 | 33 | −42% | `engine.Apply` reuses the same lock, authorization and log lifecycle for both entry points |
| Raw streams and foreground result | 24 | 51 | 5 | 46 | +92% | The Linux runner passes raw streams for both identities and preserves foreground cancellation and the direct result without changing ordinary command capture |
| Last-attempt bookkeeping | 42 | 57 | 0 | 57 | +36% | `run` and `LastAttempt` preserve atomic start and exit records and validate public metadata and recording errors |
| Status rendering | 28 | 19 | 1 | 18 | −36% | `engine.Inspect` uses the same report for plan and status, with `Script.Attention` distinguishing status-only attention |
| **Total** | **335** | **536** | **97** | **439** | **+31%** | |

The 439-line delta exceeds the 350-line B2 review threshold. The owner reports that the variance was accepted when the change was committed. That commit (`b98c638`) also records the retirement of the fixed cap. [Decision log](../decisions.md#compiled-scripts-and-line-accounting-2026-12-10)

## Package counts

Non-test Go lines in the frozen B2 working tree on 2026-12-10, counted by package from tracked files and non-ignored untracked files. The `internal/system` count includes files for every build tag.

| Package | Lines | Responsibility | Main files and key identifiers |
| --- | ---: | --- | --- |
| `root` | 56 | Public Build on Root API | `root.go`: `Main`, `Script`, `AptPackages`, `PinnedTool`, `DeveloperDir`, `DeveloperFile`, `RootFile`, `OwnedFile`, `SecretPath`, `Unless` |
| `cmd/pipal-root` | 5 | Stock binary | `main.go` |
| `internal/cli` | 582 | Arguments, composition, dispatch, confirmation, `init`, secret storage | `cli.go`: `Run`, `MainInput`, `workbench`, `loadConfig`, `compose`, `storeSecret`; `args.go`: `parse`, `options`, `help`; `confirmation.go`: `confirm`; `init.go`: `initConfig`, `selectDeveloper` |
| `internal/engine` | 172 | Plan, status, apply and run | `plan.go`: `Inspect`; `apply.go`: `Apply`, `run` |
| `internal/components` | 777 | Built-in registry and workbench resources | `account.go`: `All`; `core.go`; `workbench.go`: `workbenchTools`, `pinnedTool`, `homeItem`, `pathBlock`, embedded `lazyvim/` |
| `internal/resources` | 878 | Resource interface and core resource types | `resource.go`: `Resource`, `Component`, `WithID`, `Unless`, `Vectors`, `RootFile`; `script.go`: `Script`, `BindScript`, `LastAttempt`; `account.go`: `Account`; `keys.go`: `RootSSHSettings`, `rootKeys`, `plainKey`; `packages.go`: `Packages`; `symlink.go`: `Symlink` |
| `internal/doctor` | 332 | Read-only health report | `doctor.go`: `Run`, `Diagnosis`, `Finding`; `access.go`; `health.go` |
| `internal/config` | 234 | Strict TOML schema 1 | `config.go`: `Config`, `Parse`, `Starter`, `DeveloperName`; `schema.go`: `Validate`, `Problems` |
| `internal/trust` | 63 | Ownership and mode checks on a resolved path | `trust.go`: `Check`, `Running` |
| `internal/platform` | 74 | Platform facts and gates | `platform.go`: `Inspect`, `Supported`, `RequireMutation` |
| `internal/output` | 89 | Plain text writer and redaction | `output.go`: `Writer`, `CommandLog`; `redact.go`: `Redact` |
| `internal/apperr` | 31 | Exit codes | `errors.go`: `Error`, `New`, `Code` |
| `internal/paths` | 30 | Shared host paths | `paths.go`: `Config`, `Secrets`, `StateDir`, `Scripts`, `Logs`, `ApplyLock`, `ValidName` |
| `internal/version` | 5 | Release identity | `Version` (`0.1.0-dev`), `ConfigSchemaVersion` (1) |
| `internal/system` | 1,197 | The only host boundary | `system.go`, `host.go`, `real_linux.go`, `write_linux.go`, `developer.go`, `developer_linux.go`, `download_linux.go`, `provision.go`, `audit.go`, `account.go`, `stub.go`, `terminal_*.go` |
| `internal/system/systemtest` | 759 | In-memory fake host (test helper) | `fake.go`: `Fake`, `Mutations`; `ubuntu.go`: `Ubuntu`; `workbench.go`: `Workbench` |
| `testsupport` | 20 | Public fake and CLI test entry point | `fake.go`: `New`, `Ubuntu`, `Run` |
| `packaging` | 160 | Reproducible release builder (`package main`) | `build-release.go` |

`examples/webapp` is a separate module (`example.com/webapp-root`, 87 non-test Go lines including inline bodies and unit text) that imports Root through `replace github.com/PipalAI/root => ../..`.
