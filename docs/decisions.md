# Decision log and references

**Owner** means the project owner decided. **Reviewed** means the design was approved in review. **Adopted** means the decision was made during implementation, has a rationale and remains open to review. **Proposed** means it awaits confirmation.

## Product

| Decision | Status | Rationale |
|---|---|---|
| The name is Pipal Root | Owner | Tree roots plus Unix `root@machine`; a memorable identity under the Pipal umbrella |
| Ubuntu is the base | Owner | A stable, conventional cloud foundation |
| Ubuntu Server 26.04 LTS only in v1 | Adopted | One OS keeps testing honest |
| Single user, SSH first, any provider | Owner | It is a personal, persistent development machine |
| No mandatory Pipal dependency | Adopted | Wider use and independence from Pipal |
| MIT license, with the owner as the copyright holder | Owner | Matches the umbrella project. The copyright line in `LICENSE` is the one place a personal name appears |

## Core and Workbench, 2026-12-09

| Decision | Status | Rationale |
| --- | --- | --- |
| Offer JSON for inspection and operation discovery | Adopted | 2026-12-14. This revisits the Core and Workbench decision to drop JSON. Agents can distinguish pending work, unavailable checks and incomplete attempts without parsing terminal prose. Schema 1 covers only `doctor`, `plan`, `status` and the compiled `operations` catalog. Discovery avoids the attempt record created by an actual `run`. [CLI](cli.md#json-reports) |
| Bind access inputs to review | Adopted | Initial account creation commits to the normalized eligible SSH keys without exposing them. Firewall activation uses only the reviewed SSH ports. Both require a new plan on drift. |
| Check a reviewed plan under the apply lock | Adopted | A noninteractive agent can carry the pending scope from review to [apply](cli.md#apply) without a saved plan file or an open prompt. The ID detects drift. Authorization stays with the operator. |
| Limit file-only approval to a complete eligible plan | Adopted | A replacement can change a setup check. Keep probes available, leave the setup action unbound and stop on any other pending work. [Apply](cli.md#apply) |
| Keep package candidate checks opt-in | Adopted | `doctor --updates` consults local APT lists. Routine inspection avoids loading the package index. [Doctor](cli.md#doctor) |
| Offer compact terminal reports | Adopted | 2026-12-12. Keep full reports by default so operators can review preserved items and manual steps. The optional shorter report keeps replacements and failures visible and checks progress output before every change. [CLI](cli.md#compact-reports) · [Local checks and line counts](results/terminal-prompts.md) |
| Upgrade one managed Workbench tool explicitly | Adopted | 2026-12-12. Ordinary apply keeps existing installations. `upgrade TOOL` previews the compiled pin and `--yes` switches a verified launcher under the existing lock. Keeping the old tree avoids overwriting running code. [CLI](cli.md#upgrade) |
| Resolve a newer release on request | Adopted | 2026-12-12. `upgrade TOOL --latest` uses fixed publisher metadata to pin a stable version and SHA-256 for one invocation. This keeps setup reproducible and lets the operator update an installed tool without shipping another Root binary. [Trust boundary](security.md#downloads) |
| Keep Core and Workbench small | Owner, size limits superseded 2026-12-10 | 2026-12-09. Cap non-test Go at 4,500 lines, aim for 4,000 including packaging, and exclude seeds, pins and test helpers. Inspect current facts, create absent items, and retry by running apply again |
| Use the Core and Workbench design | Reviewed | 2026-12-09. Ordered account/core/workbench, immediate flock and a plain command log, fixed developer runuser operations, root-owned verified tools, and one opted-in Bash edit. Drop persistent state, journals, JSON, schema export, `--offline`, and `--lock-timeout`. The maintainer accepted it on 2026-12-10 after the first provider run |
| Mask the value after a standalone sensitive option | Reviewed | 2026-12-11. Mask the complete next quoted value, including spaces, before applying the ordinary text filter to the line. Execution receives the original argument vector. [Command log and output](security.md#command-log-and-output) |
| Approve the Build on Root author experience | Owner | 2026-12-10. Authors call `root.Main` with ordered component factories and use the constructors in [Build on Root](build-on-root.md). Local resource IDs are prefixed with the component name |
| Extensions own their command predicates | Owner | 2026-12-10. A custom build admits only the exact query and execute vectors its predicates accept, for one invocation. The stock binary stays closed to them |
| The installer may repoint its own `current` link | Reviewed | 2026-12-10. On upgrade `install.sh` replaces `/opt/pipal-root/current` after checking that it names an installed release. The link is the installer's own pointer, so the create-only rule for the operator's files does not cover it |
| Install owner-built binaries separately | Adopted | [The custom installer](build-on-root.md#install-a-custom-binary) takes one trusted digest and one binary on stdin. A receipt protects existing files and permits retry after an interrupted switch. The caller owns target identity, transport and any later apply |
| Developer commands call GNU coreutils by their `gnu` names | Adopted | Ubuntu 26.04 ships both GNU and Rust coreutils, and either can provide `mv` or `test`. `/usr/bin/gnu<name>` is always the GNU tool, so the fixed vectors behave the same on every host |
| Fix the umask at `022` | Reviewed | 2026-12-11. A restrictive mask left a tool directory unreadable to the developer. A fixed mask makes creation modes independent of the caller's shell |
| Print the exact starter or refuse the preview | Reviewed | 2026-12-11. Operators can redirect `init --print` into a configuration file. If redaction would alter that file, exit 2 with an explanation on stderr and leave stdout empty. [Starter configuration](cli.md#init) |
| Ignore hangup during apply | Reviewed | 2026-12-10. Apply ignores `SIGHUP` and `SIGPIPE`. Ctrl-C or `SIGTERM` cancels the run. A child can still fail on disconnected I/O. In the provider run, `apt-get install` finished after the SSH session dropped. Apply stops if it cannot write its next progress line. The operator runs it again. This keeps the lesson from the owner's scripts without the transient systemd unit of the earlier design |

See [architecture](architecture.md), [CLI](cli.md), and [workbench pins](workbench.md).

## Build on Root, 2026-12-10

The maintainer approved owned files, declared command vectors and secret storage for Build on Root.

| Decision | Status | Rationale |
| --- | --- | --- |
| Require one owner per declared file path | Adopted | Competing writers can alternate contents on successive applies. Reject duplicate declarations before inspection, including guarded files. A validated replacement checks a separate staged candidate before publishing compiled content. |
| Validate TOML and declarations without a host | Adopted | 2026-12-14. [ValidateConfig](build-on-root.md#validate-a-configuration-locally) lets machine repositories test their actual file and both factory passes without simulating a doctor report. The CLI and the test share catalog checks. |
| Bind custom builds to an existing machine claim | Adopted | [MainForMachine](build-on-root.md#bind-a-build-to-a-machine) checks the claim before built-ins, operations and secret input. A guard on an extra resource would cover only commands that inspect that resource. Claim creation stays with the provisioning owner. |
| Show unmet prerequisites separately | Adopted | [WaitFor](cli.md#plan-and-status) distinguishes a blocked resource from an optional skip without scheduling work outside the confirmed plan. Existing guards keep their reporting and exit codes. |
| Offer single-repository GitHub App access as a recipe | Adopted | [The recipe](recipes.md#github-app-access) keeps repository policy in each build and leaves credential handling out of the stock binary. The operator controls key installation, checkout approval and access verification separately. |
| Update dv only by explicit developer operation | Adopted | 2026-12-13. [discourse-dev/update-dv](recipes.md#dv-and-mise) follows [Root’s release metadata checks](security.md#downloads) and uses the reviewed mise verifier. It publishes a verified version directory exclusively and checks a temporary copy of the accepted configuration against the real installation and PATH offline. Rechecking the live pin and replacing it last keeps the previous selection usable until the switch. Retry accepts an inactive directory only after comparison with a fresh verified download. Real mise resolution and interruption still need a guest. |
| Install the pinned dv CLI independently of Docker | Adopted | 2026-12-13. [discourse-dev/dv](recipes.md#dv-and-mise) stages one [explicit tool request](https://github.com/jdx/mise/blob/v2026.12.6/src/cli/install.rs#L655-L687) because mise can reuse or [clear a version directory](https://github.com/jdx/mise/blob/v2026.12.6/src/backend/mod.rs#L3714-L3729). The GitHub backend [checks the pinned archive before extraction](https://github.com/jdx/mise/blob/v2026.12.6/src/backend/github.rs#L2771-L2882). Linux `renameat2` with `RENAME_NOREPLACE` publishes single-link files. A pending copy of the pin survives interruption until resolution succeeds, even with an existing shim. The probe uses the [Linux install layout](https://github.com/jdx/mise/blob/v2026.12.6/src/toolset/tool_version.rs#L824-L841), [tool directory name](https://github.com/jdx/mise/blob/v2026.12.6/src/backend/mod.rs#L10205-L10215) and [dv release layout and version fields](https://github.com/discourse/dv/blob/v1.0.116/.goreleaser.yml#L2-L27) to check the CLI without running mise. The developer controls both the pin and executable. Live verification needs a disposable guest. |
| Keep the user manager in an optional recipe | Adopted | 2026-12-13. [user-manager/enable](../recipes/usermanager) requires a local developer so the probe can read `/etc/passwd` without activating NSS services. Inspection rejects NSS-only accounts, requires Root’s name and [reverse UID lookup](https://github.com/systemd/systemd/blob/v259.5/src/login/logind-dbus.c#L1630-L1666) to agree with the local account and refuses an unreadable or nonregular linger entry. On [Ubuntu 26.04](https://packages.ubuntu.com/resolute/amd64/systemd), systemd 259.5 derives [linger from a marker](https://github.com/systemd/systemd/blob/v259.5/src/login/logind-user.c#L662-L682). Inspection checks that file and [lists units in memory](https://www.freedesktop.org/software/systemd/man/259/systemctl.html). Calling `loginctl show-user` can [activate logind](https://github.com/systemd/systemd/blob/v259.5/src/login/org.freedesktop.login1.service) and [fail before login](https://github.com/systemd/systemd/blob/v259.5/src/login/logind-dbus.c#L202-L205). Setup [enables linger](https://www.freedesktop.org/software/systemd/man/259/loginctl.html) for boot without login and starts [`user@UID.service`](https://www.freedesktop.org/software/systemd/man/259/user@.service.html) even when stock provisioning already seeded the marker. No-login and reboot checks still need a disposable guest. |
| Check component order in custom builds | Adopted | 2026-12-13. Extra components name their prerequisites in `Requires`. Authors can catch missing or misplaced components locally with `version` while keeping control of the order passed to `root.Main`. [Component order](build-on-root.md#component-order) |
| Select the CLI name at build time | Adopted | 2026-12-12. Custom builds default to `pipal-root`. A linker override lets an author keep the stock launcher and use a distinct name consistently in help, diagnostics and generated units. Configuration and state stay shared. [Command name](build-on-root.md#choose-the-command-name) |
| Let custom builds update their own files | Adopted | `OwnedFile` plans content and mode changes at an explicit path and protects foreign occupants. It publishes atomically and reports failed and unrun follow-ups for manual recovery. Stock `RootFile` stays create-only. [File resources](architecture.md#resources) |
| Recheck owned-file replacement for each pending row | Reviewed | 2026-12-11. Apply requires a fresh plan if a still-pending row first needs a replacement at recheck. A script body and its companion check share one row. Fresh creates use exclusive publication. [Managed files](security.md#managed-files) |
| Limit a reviewed change to its files and direct package names | Adopted | 2026-12-21. Refines the earlier per-row check. Keep the intended action for each path, including the body and check of one script. A replacement can never authorize a different write. Package requests can shrink as dependencies arrive. Recheck them after refreshing apt lists. [Apply](cli.md#apply) |
| Admit exact vectors separately for root and developer | Adopted | Compiled resources declare their vectors, including owned-file follow-ups. Declarations stay local to the invocation and survive resource wrappers. Developer execution uses the validated account, a fixed environment and an isolated foreground process group. Existing component predicates still apply. [Command admission](build-on-root.md#command-admission) |
| Store secrets through `secret NAME` | Adopted | Operators supply protected stdin through the standard CLI after trust checks. Root stores the exact bytes in a `0600` file without an apply lock or command log. Extension guards can treat the absence of a secret as a reason to skip. [Secret command](cli.md#secret) · [Webapp secret check](build-on-root.md#webapp-walkthrough) |
| Keep rootless Docker setup separate from resource limits | Adopted | 2026-12-13. The optional [rootless-docker recipe](recipes.md#rootless-docker) requires user-manager and stock Docker preparation. It plans context selection, installs only when the user unit and rootless context are absent and resumes from a recognized user unit. Missing cgroup controls need operator attention in status. Reinstalling Docker would not repair delegation. |
| Check the system unit before querying the user manager | Adopted | 2026-12-13. [Stale sockets blocked repair](results/2026-12-13-discourse.md#repair-and-manual-recovery) after the manager stopped. [Rootless Docker](recipes.md#rootless-docker) leaves setup pending so the earlier manager step can run. The Docker socket can appear before the daemon is ready, so only setup waits for the verified unit’s start job. |

## Compiled scripts and line accounting, 2026-12-10

| Decision | Status | Rationale |
| --- | --- | --- |
| Inspect one compiled script by exact ID | Adopted | 2026-12-14. A single [status](cli.md#plan-and-status) request can check an operation after a failure without running every probe. JSON marks the scope with `selector`. Catalog validation, plan and apply still cover the full build. |
| Require the same script catalog in both factory passes | Adopted | 2026-12-13. Matching IDs and declarations keep `run --help` consistent with the operations available after configuration loads. Authors can still skip optional work with a configuration-dependent `Unless` guard. [Compiled scripts](build-on-root.md#compiled-scripts) |
| Pass the configured developer name to root scripts | Adopted | 2026-12-13. A compiled action or probe that runs as root reads `machine.developer` from `PIPAL_ROOT_DEVELOPER`. The same body works across accounts and command names. The environment keeps the logged vector fixed and lets a probe run before account creation. [Compiled scripts](build-on-root.md#compiled-scripts) |
| Retire fixed Go line caps and reserves | Owner | Require a named requirement for every non-test line. Estimate, measure and report each piece, excluding embedded seeds, pin data and test helpers. Explain variances greater than 20%. The maintainer rejects unnecessary code at any size. Estimate the update path separately. [Counting rule](../CONTRIBUTING.md#run-the-checks) |
| Allow scripts declared in compiled extensions | Reviewed | Setup, operation and check declarations own fixed script files and use reviewed vectors. Checks are observational by author contract. Stock inspection retains its existing read-only boundary. [Build on Root](build-on-root.md#compiled-scripts) |
| Dispatch named operations through the installed custom binary | Reviewed | An operator or timer calls `run COMPONENT/NAME`. It shares apply's lock and trust gates, passes the child raw streams and stores one last-attempt record. [Run command](cli.md#run) |

## Host baseline, 2026-12-10

The host baseline design is approved. The switches are implemented and unreleased. [How the baseline was verified](baseline.md#how-it-was-verified)

| Decision | Status | Rationale |
| --- | --- | --- |
| Use conditional wording for the rootless Docker reminder | Adopted | 2026-12-13. The developer or a custom build may have completed setup already. The full apply report keeps the reminder tied to `docker.rootless` without probing the developer's Docker configuration. [Docker](baseline.md#docker) |
| Tailscale is an opt-in switch | Owner | The owner approved installing it. `baseline.tailscale` adds the vendor's signed apt source with its key inline, installs the package and lets stable updates install automatically. Root never enrols the machine, and `init` writes the switch as false because enrolment needs the owner's account |
| Include rootless Docker in the host baseline | Owner | The owner asked for Docker in the default setup. Root masks the system units before any Docker package exists, installs from the vendor's signed apt source, keeps the `docker` group empty and leaves the rootless setup to the developer |
| Vendor apt sources replace the static Docker pins | Reviewed | The earlier proposal deferred Docker to static pins and a separate installer of about 210 lines. Masking first makes the vendor packages safe to install, needs no installer code, and lets apt verify every package against a key embedded in Root. Proven by hand on a provider server before approval |
| New configurations turn the baseline on | Reviewed | The owner left the defaults to the maintainer. `init` writes `ssh`, `firewall`, `tuning` and `docker.rootless` as true once each has passed on a provider server, and `tailscale` as false. An omitted key stays false, so an existing configuration changes nothing |
| The baseline disables no services | Reviewed | ModemManager, udisks2 and multipathd stay as the image ships them. Disabling them saves little and can break a host that uses them |
| The Docker switch loads `nf_tables` | Adopted | On a fresh provider server the rootless setup tool refused to run until the module was loaded, and an unprivileged user cannot load it. The switch adds one modules-load file and one `modprobe` vector. Local guests could not show this |
| Baseline files are created, never edited | Reviewed | The sshd drop-in, the sysctl file, the swap unit, the apt sources and the linger file are new files at fixed paths. An occupied path is left alone. Swap uses a systemd unit because `/etc/fstab` already exists. The one exception is `ufw`, which rewrites its own rule and state files when the firewall switch enables it |
| Skip a vendor group when its apt source path is occupied | Reviewed | 2026-12-11. Check the declared source in the vendor's skip predicate. A differing file or another occupant stays intact, and every resource for that vendor reports the reason. Package installation uses the ordinary `Packages` resource. [Shared rules](baseline.md#shared-rules) |
| Share the Docker conflict check with extensions | Adopted | 2026-12-13. `root.DockerConflict` returns the same skip reason or inspection error as the built-in Docker resources. Extensions can check for conflicts without duplicating the rules. They check `Config.DockerRootless` separately. [Docker](baseline.md#docker) |

## Inspection and host support, 2026-12-21

| Decision | Reason |
| --- | --- |
| Keep one [compiled distribution profile](porting.md) and a separate platform gate | Release names, GNU command names, packages and signed vendor sources can move together. The operator cannot bypass the gate with a configuration value. |
| Offer exact component and script selections on status | A narrow question can skip unrelated probes. The full catalog still validates names, order and permissions. Apply always reviews the complete plan. |
| Make interactive browsing explicit and read-only | Navigation uses the last snapshot. Only a refresh runs inspection again. No pager, service, automatic polling or new module is required. |
| Add selector discovery and status counts to schema 1 | Agents can check the build offline and distinguish current work, deferred resources and old attempts without parsing prose. |
| Omit debug data from release archives | Smaller static binaries reduce transfer and disk use. Ordinary development builds retain symbols. |

## Earlier engineering decisions

On 2026-12-10 this log retired the entries for apt simulation, receipts, transient units and automatic Claude Code downloads. The Core and Workbench design removed those mechanisms. The entries remain in Git history. Build on Root is implemented and unreleased.

| Decision | Status | Rationale |
|---|---|---|
| The stock binary contains opinionated built-ins | Owner | Pipal Root curates one setup with an immutable built-in list and fixed order |
| Build on Root extends the stock tool at compile time | Owner | A separate Go module imports Root, appends its components after the immutable built-ins, and compiles its own binary. It uses the same plan, confirmation, logging, and ownership rules. Use Go to express the extra resources without a configuration mini-language. Runtime plugins, disk-loaded component definitions, hooks, and template or variable languages are outside scope. This adds a build step and a small supported public API |
| Components are Go files with typed resources | Adopted | One file per component and fixed order make the plan and ownership legible. The docs registry follows that order |
| Schema 1 in the first implementation had only machine settings | Adopted | The first implementation accepted only developer identity and explicit account creation. Core and Workbench added optional switches under the same schema version |
| Mandatory core follows the owner's setup | Owner | Keep a consistent terminal baseline. Verify the required apt set on both architectures before claiming availability |
| herdr-core (`hc`) is the persistent terminal | Owner | Install herdr-core from a pinned, checksum-verified download. Core no longer requests tmux, and an installed tmux is preserved |
| Bash PATH uses config consent and normal confirmation | Reviewed | Approved 2026-12-09. Show the exact byte-zero block and target. Preserve other bytes and leave removal to the operator |
| Core and Workbench leave service PATH alone | Reviewed | Approved 2026-12-09. No environment.d, user-manager, unit or restart changes. Future Root-managed units set their own absolute PATH |
| Seed only the verified LazyVim starter | Reviewed | Approved 2026-12-09. Embed the licensed 11-blob tree only at an absent path. Verify networked startup, plugin revisions and parser loading on both architectures before editor acceptance |
| Core and Workbench added two optional switches to schema 1 | Reviewed | Approved 2026-12-09 and narrowed to these two switches in the Core and Workbench design. `shell.path_block` and `agents.codex` are false when omitted. A disabled switch leaves its resources out of the plan |
| New configs enable Codex | Owner | Confirmed 2026-12-09. `init` writes `agents.codex = true`. Omission still means false. Claude Code is a manual vendor setup |
| The plan for 0.1.0 combined inspection and provisioning from the first implementation | Adopted | Inspection and safe convergence belong in the first release |
| Workbench, then Build on Root, host baseline, and lifecycle | Owner | On 2026-12-09 the owner put Workbench developer tools before the host baseline. Build on Root has a separate release independent of Workbench acceptance. The host baseline includes provider verification. Updates, recovery and signing are planned for the first public release. Changes that could lock out an operator require prior use on real provider machines. `plan` and `status` report the configured baseline resources. `doctor` reports root SSH policy, automatic security update settings and the reboot flag. [Doctor findings](cli.md#doctor) |
| Go, shipped as one static binary, instead of Python | Owner | The original design proposed Python and a first version was started in it. Go was chosen before inspection in the first implementation was finished, when switching was cheap. Reasons: one self-contained file is the simplest thing to ship, verify and update; the compiler checks every path of a tool that runs as root; it does not depend on the Python of the system it manages; and it leaves room for a polished interactive terminal UI. What is given up: the code is no longer readable in place on the server, and a build step is needed. The apply log, the plan and reproducible builds have to carry that trust instead. Speed was not a reason; the tool mostly waits for apt and systemd. Rust was also considered and declined: its deliberately small standard library would mean many more third-party modules running as root, and slower builds and harder cross-compilation would slow the test loop, for strengths this tool does not need |
| Dependencies: the standard library plus one TOML parser | Adopted | Every module is third-party code that runs as root on someone's server. Anything further needs a row in this log |
| Only `internal/system` touches the OS; read-only commands get a wrapper that refuses mutations | Adopted | "Read-only" becomes something a test can prove rather than a promise |
| Commands are argument vectors; no shell | Adopted | Passing arguments directly keeps them out of shell parsing |
| `apply` trusts only root-owned inputs: the configuration and its own executable | Adopted | A privileged run must not read anything a non-root user can change |
| apt never removes packages and never restarts services by surprise (`--no-remove`, `NEEDRESTART_MODE=l`) | Adopted | A change that is not in the plan must not happen |
| Select the account creation rule by command name | Reviewed | 2026-12-11. A three-package apt install and the fixed `useradd` vector both have 11 arguments. Checking the program name lets the install use the same option and package checks as any other apt install. [Command registries](architecture.md#command-registries) |
| The configuration accepts only keys the release implements | Adopted | The original samples listed future features as `false`. Accepting keys that do nothing misleads, and it freezes their shape before they are designed. Unknown keys use one validation rule with a key path and a close suggestion when available |
| Pipal Root can create the developer account, when asked | Owner | The operator opts into creation and reviews it in the plan. Existing accounts are preserved |
| Developer key seeding uses a closed eligibility policy | Adopted | Use effective sshd output and qualifying plain keys from trusted root files. [Key rules](security.md#initial-ssh-keys) |
| Developer key enrollment is one-time | Adopted | Keys are copied only in the apply that creates the account. The developer controls additions and revocations afterwards. Plan and status do not reconcile the file, and a failed seed becomes a manual step |
| Apply logs and lock live in the trusted state tree | Adopted | Use `/var/lib/pipal-root/logs/apply-<id>.log` at root:root 0640 and `/var/lib/pipal-root/lock` at root:root 0600. Apply checks the executable, configuration and state path before taking the lock. It inspects the resources under the lock and checks each pending resource again before applying it. On 2026-12-09, fresh pre-apply `stat` checks agreed on the signed Canonical Ubuntu 26.04.1 amd64 and arm64 cloud images in QEMU (serial `20261129`) and on the separate native arm64 and emulated amd64 OrbStack guests. `/var/log` was root:syslog (0:101) 0775, `/var/lib` was root:root 0755, and `/run/lock` was root:root 1777. The product state tree and old product log directory were absent. [Fresh baseline evidence](results/first-implementation.md#fresh-log-directory-metadata) |
| Two doors: root administers, the developer works, and the developer gets no sudo | Adopted | Daily work and agents have no sudo path granted by Pipal Root. It also avoids the choice between a password and passwordless sudo on a key-only account |
| `/usr/local/bin/fd` links to `fdfind` as part of core | Adopted | Ubuntu installs `fd` under another name. It is one small managed file that exercises the ownership model. It is shown in the plan and never overwrites an existing file |
| arm64 is experimental and needs an explicit flag | Owner | The original plan put amd64 first and arm64 after testing. It stays behind the flag until a real arm64 cloud server has been tested. The decision called for another look when Core and Workbench introduced architecture-specific tool downloads |
| Releases are one tarball per architecture with a checksum list and an offline installer | Adopted | Nothing is fetched at install time, and releases sit side by side under `/opt/pipal-root/`. Signing is planned before the first public release. An apt repository remains an open question |
| Exit codes 0, 1, 2, 3, 4 and 10 as listed in the CLI contract | Adopted | Distinguishes "never going to work here" (3) and "try again later" (4) from an ordinary failure |
| Provisioning unit tests use a fake system | Adopted | A contributor can exercise provisioning with `go test` on a local machine. Separate system tests cover the host boundary. [Test layers](testing.md#test-layers) |
| Disposable local Ubuntu 26.04 machines for integration tests of the first implementation | Adopted | These tests used real systemd and apt on both architectures. SSH, firewall and reboot behavior needed separate provider verification. The host baseline has a recorded run on one amd64 provider server. [Provider run](results/integration.md#provider-server-ssh-firewall-and-tuning) |

## Brand

| Decision | Status | Rationale |
|---|---|---|
| The identity follows the existing Pipal family: its sage greens, warm paper and earth tones, and its typefaces | Adopted | The original design proposed a new concept without access to the Pipal identity. A sub-brand should look related to its parent |
| The original mark (heart leaf on stick roots) is replaced | Owner | The owner rejected it. See `branding/BRAND.md` for the replacement |
| The mark is a root cut into a rounded square, with an all-ink wordmark | Owner | Chosen from four refinements of the direction the owner preferred, and confirmed by the owner on 2026-12-09. One shape serves as mark, app icon and favicon, and the root stays legible at 16 px |
| Wordmarks are outlines, not live text | Adopted | An SVG that depends on installed fonts renders differently on every machine |

## Identifiers

| Decision | Status | Rationale |
|---|---|---|
| CLI and package name `pipal-root` | Proposed | Not `root`, which would be confusing and unsafe to type |
| The repository is `PipalAI/root` and the module path is `github.com/PipalAI/root` | Owner | The module path matches its repository, so fetching the module depends on one host |
| Website name | Proposed | The umbrella site is `pipalai.org`. No subdomain has been reserved or checked |

## Open questions

Claude Code is a manual vendor setup in the current design. The terms question matters if automatic installation is reconsidered.

- Confirm the website name and a private channel for security reports.
- Do the vendor terms allow the opt-in, direct developer download of Claude Code in a future release? Use the vendor setup in the current build.
- Which Pipal and ZenNotes installation paths are canonical for the optional adapters?

## Practices from the owner's server scripts

The owner's private provisioning scripts were read, not copied. These practices proved themselves there and are adopted or planned here:

- Run apt where a lost connection cannot interrupt it, and wait for the dpkg lock rather than failing.
- Validate before reloading (`sshd -t`), and allow SSH through a firewall before enabling it. Both apply to the host baseline.
- Pin every downloaded tool to a version and a SHA-256 digest.
- Add third-party apt repositories with a pinned signing-key fingerprint.
- Run Docker rootless, with the system-wide daemon masked and nobody in the `docker` group.
- Enroll Tailscale without taking over DNS, routes or SSH.
- Keep a read-only audit and status command, with exit codes that separate "healthy", "needs attention" and "failed".
- Test scripts for safety properties with disposable fixtures, never against the server.

## Upstream reference points

- Ubuntu cloud images: https://cloud-images.ubuntu.com/
- Ubuntu Server documentation: https://documentation.ubuntu.com/server/
- Omarchy: https://omarchy.org/ — inspiration, not a dependency.
- NixOS: https://nixos.org/ — declarative inspiration, not a dependency.
- mise: https://mise.jdx.dev/ ; uv: https://docs.astral.sh/uv/
- Tailscale: https://tailscale.com/kb/ ; Docker: https://docs.docker.com/ ; Caddy: https://caddyserver.com/docs/ ; restic: https://restic.readthedocs.io/
- Pipal: https://www.pipalai.org/

These links are orientation, not a completed dependency or license audit. Verify specific install commands, versions and signatures when implementing.
