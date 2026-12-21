# Build on Root

Build on Root lets a separate Go module add components to Pipal Root. The module imports `github.com/PipalAI/root` as `root` and builds a static binary that runs all built-ins first, then the extra components in order. Before compiled scripts, the webapp lifecycle passed in a disposable Ubuntu arm64 guest, including developer execution through `gnuenv -C`, secret storage, owned-file repair and repeat apply. A later webapp build also passed on an amd64 provider server. [Webapp runs](results/README.md)

## Author guide

To share a component across builds, see [Recipes](recipes.md) for the author contract and the [Discourse example](../examples/discourse/README.md) for a working module.

1. Create a module. Until Root has a public release, point the module at a sibling checkout named `pipal-root`. For a new checkout, run `git clone https://github.com/PipalAI/root.git pipal-root` from the parent directory. Then run these commands in your module directory.

   ```sh
   go mod init example.com/webapp/pipal-root
   go mod edit -require=github.com/PipalAI/root@v0.0.0 -replace=github.com/PipalAI/root=../pipal-root
   ```

2. Call `root.Main(webapp)`, where `webapp` is a `func(root.Config) root.Component`. Give each component a stable, unique name. Use the constructors below or implement `ID`, `Inspect` and `Apply`. Inspect live state using `Facts` and declare the exact command vectors the resource needs. Run `go mod tidy` after adding your imports.
3. Use `testsupport.Workbench()` to test an extension on a fake Ubuntu 26.04 host where the minimal configuration has no pending changes. Start with `testsupport.Ubuntu()` to supply your own package, launcher and home fixtures. Both provide `root` and `dev`. Script results with `Script`, `OnQuery`, `OnExecute` and `OnDevExecute`. Use `testsupport.Run` to exercise the CLI and check `Mutations()` after plan and status. [Example tests](../examples/webapp/lifecycle_test.go)

### Component order

Use a short, printable component name that works as one literal `status` argument. Empty or duplicate names, leading hyphens, surrounding whitespace, nonprinting characters, `/`, `*`, `?`, `[`, `]` and names that change under redaction fail validation. Components that declare scripts also follow the stricter [script naming rules](#compiled-scripts).

If `webapp` needs `database` to come first, set `Requires: []string{"database"}` on the `webapp` component and call `root.Main(database, webapp)`. Declare the requirements even when the factory receives a zero `root.Config`. Root keeps the order you supply and never adds a missing component.

Check the order locally with `version`. If a required component is missing or comes later, Root names both components and exits 2 before inspecting the host.

`Requires` checks names and order only. A built-in counts even when its switches are off. If a resource needs `docker.rootless = true`, use `root.Unless` to skip it when `cfg.DockerRootless` is false.

### Validate a configuration locally

In a Go test, pass the TOML bytes and the same factories in the same order as the entry point. Repeat for each build that uses the file. [Personal starter test](../examples/personal/machines_test.go)

```go
if _, err := root.ValidateConfig(data, database, webapp); err != nil {
    t.Fatal(err)
}
```

Root accepts up to 8 MiB, parses the strict schema, checks names and requirements with both a zero and a parsed `Config`, then compares the two script catalogs. Omit unused entries from slices. Root rejects nil factories, missing resources and nil guards. Script declaration errors identify the field to fix. Keep factories free of host access. Validation runs no guards, probes or actions. Use a fake host to test resource behavior and machine claims. Only the installed build can check trust and live state on the target.

## Bind a build to a machine

For a build intended for one preclaimed machine, call `root.MainForMachine("example", webapp)`. The component list and resource IDs stay the same. The stock binary and builds using `root.Main` need no claim.

The provisioning owner creates the claim separately on a verified host. Use a stable build name of 1–63 lowercase ASCII letters, digits or hyphens, starting with a letter or digit. The complete contents of `/etc/pipal-root-machine` must be the name, one space and the exact contents of `/etc/machine-id`, including its single final LF. Root checks both files and their parents and never creates or repairs the claim. Keep machine IDs out of source, diagnostics and examples.

Help, `version` and `operations` work offline. All other commands, including `init --print`, check the claim before inspecting the host or accepting input. An invalid build name exits 2. An unsafe, absent or mismatched claim exits 1. Stop and verify the destination and build independently. [Trust checks](security.md#machine-claims)

In a Go test, call `host.ClaimMachine(name, strings.Repeat("1", 32))` on a `testsupport.Ubuntu()` or `testsupport.Workbench()` fixture. This sets both files in memory. Use `testsupport.RunForMachine(name, args, host, in, out, stderr, factories...)` to test a match. Try a different name and check that Root refuses before any mutation. [Starter tests](../examples/personal/machines_test.go)

## Choose the command name

The default command is `pipal-root`. In `examples/webapp`, the module path ends in `/pipal-root`, so `go build .` gives the executable that name. For an amd64 server, build from the module directory with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath .`. If your main package's import path ends in a different name, add `-o pipal-root` before the final dot.

If the stock launcher already occupies `/usr/local/bin/pipal-root`, leave it in place. To keep the earlier example name `webapp-root` or install alongside the stock build, set both the output filename and the compiled command name. The walkthrough uses this build.

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o webapp-root \
  -ldflags '-X github.com/PipalAI/root/internal/paths.Command=webapp-root' .
```

Use 1–63 lowercase ASCII letters, digits or hyphens, starting with a letter or digit. An invalid compiled name makes the CLI exit 2 before inspecting the host. Help, diagnostics and `root.CommandName()` use the compiled name even if you rename the file. The example uses it for the systemd unit, the helper and the secret hint. All builds share `/etc/pipal-root` and `/var/lib/pipal-root`, including secrets, the lock, logs, scripts and operation records.

For arm64 use `GOARCH=arm64` and pass `--allow-experimental-platform` to the installer and platform-gated commands below.

## Install a custom binary

Use [install-custom.sh](../packaging/install-custom.sh) for a Root binary you built from reviewed source. Record the revisions and the SHA-256 from your build computer, for example with `shasum -a 256 webapp-root`. Verify the destination and any required [machine claim](#bind-a-build-to-a-machine) before transferring anything. Copy the binary and the reviewed installer to a root-only staging directory on the server. Verify the installer against your checkout.

As root in that directory, set `digest` to the 64 lowercase hex digits from the build computer. Use the command name compiled into your binary. Choose an unused path on first install. The installer refuses stock launchers, existing commands and unrecorded files. Keep Root idle during installation, especially before the first apply creates the operation lock.

```sh
bash ./install-custom.sh webapp-root "$digest" < ./webapp-root
/usr/local/bin/webapp-root --help
/usr/local/bin/webapp-root version
```

The installer checks Ubuntu 26.04, systemd, the digest and the ELF architecture before running `version` and `version --json` on the staged binary as root. It checks the [compiled target](cli.md#version) in Root's compact schema 1 report against Ubuntu 26.04 with systemd, amd64 as stable and arm64 as experimental. A mismatch, invalid report or failed JSON probe exits 3 before the command, backup or receipt changes.

The installer accepts an older build without a target report only when `version` succeeds and `version --json` exits 2 with empty stdout. Verify that build's target from the reviewed source before installation.

Compare the installed command name and components with your build. Installation changes only files under `/usr/local/bin`. Run `webapp-root init` separately if you need a configuration. Review a fresh plan before applying anything.

### Update and recover

Repeat the install with a new build and its trusted digest. The installer verifies the existing executable and backup against `.webapp-root.pipal-root.sha256`, saves one root-only `webapp-root.previous` and switches the command with a rename. Installing the same build again preserves the backup. If interrupted, retry with the same bytes and digest. Exit 4 means another installer or Root operation holds a lock. On a receipt or file mismatch, stop and inspect the files.

To return to the saved executable, first verify that it matches the previous build's independently recorded checksum. With approval, set `previous_digest` to that checksum and run the same installer with the backup as input.

```sh
bash ./install-custom.sh webapp-root "$previous_digest" < /usr/local/bin/webapp-root.previous
/usr/local/bin/webapp-root version
/usr/local/bin/webapp-root plan --exit-code
```

This exchanges the two builds. Configuration, installed scripts and changes made by earlier applies stay in place. Check compatibility before any further changes.

## Webapp walkthrough

The walkthrough with compiled scripts passed in a disposable Ubuntu 26.04 arm64 guest. A later build passed on an amd64 provider server, including binary streaming over SSH. [Webapp runs](results/README.md)

The example installs PostgreSQL and Redis, preserves an existing `/etc/webapp.conf` and creates `~/projects/webapp`. The `webapp/git-init` setup checks for `.git/HEAD` and initializes the repository as the developer when needed. `webapp/health` checks the example-owned helper, `webapp/secret-ready` checks secret file and directory metadata, and `webapp/echo` runs as the developer and copies stdin to stdout. Inspect its declaration with `webapp-root operations webapp/echo` before supplying input. [Example component](../examples/webapp/main.go)

In the root administration session, plan and apply before supplying the secret. Once publication and setup converge, `plan --exit-code` returns 0. `status --exit-code` returns 10 and the `webapp/secret-ready` line shows how to provide the secret.

```sh
webapp-root plan
webapp-root apply
webapp-root status --exit-code
```

Redirect a protected input file or pipe the bytes from a process that can supply them securely. Avoid typing the value into an echoing terminal. The probe checks only the directory chain and file metadata. Try the echo operation with public sample input and inspect its recorded result.

```sh
webapp-root secret webapp-token < /root/webapp-token.input
printf 'hello\n' | webapp-root run webapp/echo
webapp-root status --exit-code
```

The example owns a oneshot `webapp.service` with `StandardInput=null` and `ExecStart=/usr/local/bin/webapp-root run webapp/echo --allow-experimental-platform`. It also owns `webapp.timer`, which targets that service hourly. The separate `webapp/verify-units` setup verifies both files and checks the loaded definitions. If a reload fails, the next plan can retry it without rewriting the units. The operator enables or starts the timer. [Example component](../examples/webapp/main.go)

## Public API

| API | Contract |
| --- | --- |
| `Main(extra ...func(Config) Component)` | Runs the CLI with ordered extra factories. |
| `MainForMachine(name, extra...)` | Runs the CLI with an existing [machine claim](#bind-a-build-to-a-machine). |
| `CommandName() string` | Returns the compiled command name. Use it for generated instructions and absolute launcher paths in units. |
| `Config`, `Resource` | Aliases for the config and resource types. |
| `ValidateConfig(data []byte, extra ...func(Config) Component) (Config, error)` | [Validate TOML and compiled declarations locally](#validate-a-configuration-locally). Returns a zero `Config` on error. |
| `Component` | Name, ordered resources, optional `Query` and `Execute` predicates. |
| `Component.Requires []string` | Each name must match a built-in or an earlier extra component. [Component order](#component-order) |
| `Facts`, `System`, `User`, `Result` | Host boundary and values. |
| `Tool`, `Asset` | Pinned tools and architecture-specific assets. |
| `AptPackages(names...)` | Local ID `apt-packages`. Requests missing packages. |
| `GNUCoreutilsPackage`, `WithGNUCoreutils(text)` | The target's apt package and an explicit template expansion for GNU commands. `root.WithGNUCoreutils("/usr/bin/@GNU@mv")` yields `/usr/bin/gnumv` on Ubuntu 26.04. Apply it to trusted compiled text before declaring a file or script. |
| `RootFile(path, content)` | Local ID `root-file:<path>`. Creates root:root `0644` at an absent path under existing trusted directories. |
| `ValidatedOwnedFile(path, content, mode, validation)` | Publish only after validating an identical candidate. A foreign destination stops inspection. |
| `OwnedFile(path, content, mode, then ...[]string)` | Local ID `file:<path>`. Creates or replaces an eligible root-owned file when bytes or permissions differ. Runs follow-up vectors in order after publication. |
| `Unless(resource, guard)` | A guard returning a reason marks the resource present with that reason. A guard error fails inspection. |
| `WaitFor(resource, guard)` | A reason marks the resource `waiting` until a new plan finds its prerequisite satisfied. A guard error fails inspection. |
| `NeedsRoot` | Pass to `Unless` to skip inspecting a protected resource in developer reports. Root still checks it. |
| `EmbeddedText(files)` | Returns a reader for text in an `embed.FS`. Declare it at package scope to reuse immutable text across factory passes. A missing file panics during declaration. |
| `SecretPath(name)` | Path for a name that meets the `secret NAME` validation rules. |
| `Script` | Compiled setup, operation or check declaration with ID `component/name`. |
| `DeveloperOperation(name, summary, timeout, body)` | An on-demand `Script` for the configured developer. |
| `RootOperation(name, summary, timeout, body)` | An on-demand `Script` for a task that requires root. |
| `DeveloperDir(dev, relative)` | Local ID `dev-dir:<relative>`. |
| `DeveloperFile(dev, relative, content)` | Local ID `dev-file:<relative>`. |
| `PinnedTool(tool)` | Local ID `tool:<tool.Name>`. Uses pinned downloads. If the asset for the selected architecture has no launchers, inspection fails with an error naming the tool and architecture. |
| `testsupport.InstalledFiles(host)` | After a successful fake apply, compare the ordered paths, owners, modes and content hashes with a reviewed fixture. Use synthetic inputs and reset `host.Calls` first. |
| `testsupport.FreshCloud()` | Start with a simulated root-only Ubuntu host, a synthetic SSH key and no Root configuration. The [coding box test](../examples/personal/machines_test.go) exercises creation of `dev` on both builds and verifies the next plan and status. The account lookup and the simulated `/etc/passwd` both reflect the new account. |
| `testsupport.New()`, `testsupport.Ubuntu()`, `testsupport.Workbench()`, `testsupport.Run(...)`, `testsupport.RunForMachine(...)` | Construct a fake host and run the CLI with or without a machine claim. |

Declare each fixed destination once, even across components and guards. Root checks declared root files, links, tool launchers for both architectures, script bodies and probes. A custom resource can expose `FilePaths() []string` for fixed destinations. The check cannot infer dynamic writes or developer home paths. Pass the apply context through custom resources. Hiding an owned file inside an opaque resource prevents the engine from approving replacement. Use the built-in guards or validated files for those updates.

For validation, declare an earlier `OwnedFile` with the same content and mode at a staging path. Pass `root.Validation{Candidate: staged, Command: []string{"/usr/bin/dash", "-n", staged}, Summary: "Check shell syntax"}` to `ValidatedOwnedFile`. The optional `Before` check receives read-only facts at apply. The fixed root command has one minute. A failure leaves the live file untouched and the candidate available for inspection.

Use `OwnedFile` for paths your component owns. It creates missing parent directories under trusted ancestors and defaults a zero mode to `0644`. The allowed mode bits are `0755`. Desired content may be at most 8 MiB. An eligible existing file larger than 8 MiB counts as different. A directory, symlink, non-root owner or group, or file with multiple links stays in place. Each follow-up has one minute. If a follow-up fails, apply stops and reports the failed and unrun vectors in order. The file is already in place and subsequent plans consider it present. Complete those vectors as root after correcting the failure.

For components with several files, use `//go:embed scripts files` on `var files embed.FS` and declare `var text = root.EmbeddedText(files)`. For example, `root.Unless(root.OwnedFile("/usr/local/sbin/webapp-sync", text("files/webapp-sync"), 0700), root.NeedsRoot)` keeps the developer report from reading a root-only helper. The guard only controls inspection. File permissions control access. Use fixed paths for embedded files and test the component factory so a missing asset fails before deployment.

## Command admission

A component's `Query` and `Execute` predicates continue to authorize exact vectors on their respective surfaces. Resources can also provide `Vectors() (root, dev [][]string)`. Root declarations admit `System.ExecuteContext` and developer declarations admit `System.DevExecute`. Each declaration is an exact argument vector. `OwnedFile` declares its follow-ups as root vectors. Component ID prefixes, `Unless` and `WaitFor` preserve declarations. The CLI installs the policy for one plan, apply, status or run invocation and clears it on return.

`DevExecute(ctx, user, argv, timeout)` requires the root administration session and a validated developer account with UID 1000 or higher. It runs the declared program as that developer, with the developer's home as its working directory and a fixed environment. Its program string must be nonempty and free of a leading hyphen or an equals sign. Use an absolute executable path for a fixed program. On timeout or cancellation, Root kills the foreground process group and waits for its direct child. Detached sessions are outside this contract.

## Compiled scripts

For a short command, add an operation to a component's resources. This factory needs `time` and the Root module.

```go
func tools(root.Config) root.Component {
    disk := root.DeveloperOperation("disk", "Show disk usage", 10*time.Second,
        "#!/bin/sh\nexec /usr/bin/df -h /\n")
    disk.Effect = "read-only"
    disk.Stdin = "none"
    disk.Output = "Disk usage on stdout."
    disk.Prerequisites = "Developer account."
    disk.Verify = "Check the mount point in the output."
    return root.Component{Name: "tools", Resources: []root.Resource{disk}}
}
```

Register `tools` with `root.Main`. For longer scripts, pass an embedded string as the body. Run `go run . operations tools/disk` locally to inspect that declaration or `go run . operations --json` for the complete catalog. Rebuild, install and review the plan after changing a declaration or its body. Apply publishes the operation. In a root administration session, use the installed binary's `run tools/disk` to invoke it as the developer. Repeat runs need no rebuild. Use `RootOperation` only when the work needs root.

Only operations accept these optional fields. Omitted values appear as `unknown`. Keep each note printable, on one line and safe for public display. The catalog never includes the script or probe body.

| Field | What to declare |
| --- | --- |
| `Effect` | Use `read-only` for an observational body, `changes` for a body that writes or changes state, `destructive` for possible data loss, or `unknown` when uncertain. Even an observational operation requires a root caller and records an attempt. |
| `Stdin` | Describe the input format and any sensitivity. Use `none` when the operation takes no input. |
| `Output` | Describe the output format and destination. Identify sensitive streams without giving sample values. |
| `Prerequisites` | State the additional conditions a caller needs to check before a run. |
| `Verify` | Explain how to confirm the result with an observation. |

Root displays these notes for operators and agents. They grant no privileges and do not change stream handling or enforce the stated behavior. Test the actual script against the declaration. Keep safety checks in the script or an `Unless` guard.

Declare a `root.Script` in the component's ordered resources. Set `Kind` to `"setup"`, `"operation"` or `"check"`. Provide `Name`, a printable one-line `Summary`, a compiled `Body`, `As` (`"root"` or `"developer"`) and a positive `Timeout`. A setup needs a separate nonempty `Check`. An operation may supply a `Check`, and a check-only declaration uses `Body` as the probe. Each body needs an absolute system-interpreter shebang, has an 8 MiB limit and rejects NUL bytes. The script-bearing component name and the script name follow the lowercase 1–63 character grammar used for secret names. The qualified ID is `component/name`. [Name rules](cli.md#secret)

Declare the same script IDs with the same fields when the factory receives a zero `root.Config` and when it receives the loaded configuration. Root uses the first pass for `operations` and `run --help`. If the second pass adds, drops or changes a script, including its notes, `plan`, `status`, `apply` and `run` name the affected ID and exit 2 before inspecting resources or taking the lock.

Use `root.Unless` to skip an optional script. Use `root.WaitFor` for a prerequisite the operator must supply separately, such as installing credentials. Both take a read-only `func(root.Facts) (string, error)`. Return an empty reason to proceed, a visible reason to defer, or an error to stop. The first guard to return a reason or error wins, starting at the outside. A named operation refuses to run while guarded. The guards can depend on configuration and may differ between passes. Configuration also selects the developer account for scripts with `As: "developer"`.

| Kind | Apply | Status and run |
| --- | --- | --- |
| Setup | Publish or repair bodies, then act only on known unmet state. A passing postcheck is required | Report convergence. The setup is outside the operation namespace |
| Operation | Publish or repair bodies | Report optional live health and last attempt. An explicit run invokes the operation even when its check is healthy |
| Check | Publish or repair the probe body | Report its live result when available. An unhealthy result does not schedule a repair |

In actions and probes with `As: "root"`, read the developer name from `"$PIPAL_ROOT_DEVELOPER"`. Root always sets it to the required, nonempty `machine.developer`. The variable name stays the same even if you change the command name at build time. Scripts with `As: "developer"` use `"$USER"`.

Root passes the name without looking up the account. If `machine.create_developer` is enabled, a probe can run before apply creates the account. Handle a missing account in the probe.

In tests, inspect `ScriptDeveloper` on the fake host's `Execute` and `ObserveScript` calls. It holds the name for root scripts and is empty for other commands. The argument vector stays in `Args`.

Check probes start with closed stdin. Keep them silent, noninteractive and observational, including their subprocesses. Exit 0 for healthy or satisfied, and 1 for a known unmet state. Unexpected exits and execution failures stop inspection. An unavailable developer cannot fall back to root. The framework tests its own routing and write boundary. The author tests what the check actually does. [Script safety](security.md#compiled-scripts)

Apply owns publication. Scripts run only from an exact owned-file match under trusted parents. Keep each action's work in the foreground, wait for its subprocesses and report the final result from the direct child. Setup and operation actions inherit raw stdin, stdout and stderr. The author defines any input format and keeps secrets out of output. Only `run` reserves stdout for the action. Apply retains confirmation and progress output. Plan and status display one report line per declaration. A failed or incomplete operation remains visible in `status --exit-code` until a later success, independently of apply convergence. [Run command](cli.md#run)

### Timers

Declare any service and timer units as owned files in the custom component. A oneshot service invokes the installed trusted custom binary with `run COMPONENT/NAME`. The unit runs that entry point in the root administration context, and Root dispatches the declared identity. Include the fixed `--allow-experimental-platform` flag for opted-in arm64 installs. A timer gets the same lock, trust checks, raw streams and last-attempt semantics as a manual run. Design the operation to handle closed stdin without prompting. Service contents, schedules and systemctl follow-ups belong to the custom module.

## Pre-1.0 stability

Pin Root when distributing a custom binary. Constructors, aliases and command policy may change before 1.0. Retest extensions on updates.
