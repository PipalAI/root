# Contributing

Start with the [code tour](docs/code-tour.md), [architecture](docs/architecture.md), [CLI and configuration contract](docs/cli.md), and [security rules](docs/security.md). Check the [roadmap](docs/roadmap.md) for scope.

## Run the checks

From the repository root, use Go 1.27 or newer. Unit tests sit next to the code and use a fake system.

```sh
gofmt -l .
go vet ./...
GOOS=linux GOARCH=amd64 go vet ./...
GOOS=linux GOARCH=arm64 go vet ./...
go test ./...
for example in personal discourse webapp; do
  (cd "examples/$example" && go vet ./... && go test ./...) || exit 1
done
```

Use Go for component and CLI tests against the in-memory host. Check command arguments and exit codes in Bash with fake commands. Reuse Python’s standard library for structured fixtures such as release archives. Run [the relevant checks](docs/testing.md#test-layers) before review.

`gofmt -l .` should print nothing. CI also vets and cross-builds for Linux amd64 and arm64, runs unit tests on macOS and Linux, and runs ShellCheck on tracked shell scripts. Run integration tests only through [the runner](tests/integration/README.md), which creates and deletes its own guests. Never run `apply` on this machine or a real server.

Estimate and report non-test Go lines for each named requirement across Core, Workbench, Build on Root and packaging. The command counts physical lines in tracked and non-ignored untracked Go files, including `root.go` and the release builder. It excludes Go tests, the example module and the test-helper directories.

```sh
git ls-files -co --exclude-standard '*.go' | grep -v '_test\.go$' \
  | grep -Ev '^(examples|testsupport|internal/system/systemtest)/' | xargs cat | wc -l
```

Report the raw count and each subtraction. Exclude embedded seeds, pin data and test helpers from the comparable product count. Count examples and fixtures separately. Attribute each added or removed product line once and compare the net change with the estimate for each piece and for the total. Explain variances greater than 20% and any growth against a zero estimate. Prefer removing unnecessary code. The fixed line cap was retired on 2026-12-10. [Decision](docs/decisions.md#compiled-scripts-and-line-accounting-2026-12-10) · [Recorded measurements](docs/results/size-accounting.md#change-by-requirement)

## Repository rules

The project owner makes commits and tags.

- Use the Go standard library and one TOML parser. Adding a module needs the maintainer's approval and a decision log entry.
- Put OS interactions in `internal/system`. Use fixed argument vectors. A custom build can execute scripts compiled into its binary after apply installs them as owned files. Keep runtime input out of shell source. [System boundary](docs/architecture.md#platform-and-boundary) · [Compiled scripts](docs/build-on-root.md#compiled-scripts)
- Build and test on macOS and Linux. Keep Linux-only code behind build tags. Do not install tools globally.
- Keep `version`, `doctor`, `plan`, and `status` read-only. Test the absence of mutations with the recording fake.
- Keep real servers and the development host out of mutating tests. Tear down each disposable integration machine after the run.
- Keep personal data and secrets out of the repository. Use `dev`, `example.com`, and addresses from `203.0.113.0/24` in examples.
- Update tests and docs with code changes. Describe a command as available only when a test proves it works. Verify upstream names, versions and checksums before use.

## Components

Add one Go file in `internal/components`, colocate embedded files, and add tests and a [registry row](docs/architecture.md#component-registry). Keep its order in sync with `components.All(cfg)` and use stable `<component>/<type>:<key>` IDs.

## Writing style

Use short, direct sentences. Say what a command or change does, then why. Report actual results and mark planned work clearly. Avoid hype and unsupported guarantees.
