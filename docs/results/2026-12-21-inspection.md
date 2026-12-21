# Inspection, installation and portability checks

On 2026-12-21 the working tree based on `4625fe3` added component status, an interactive status view, version discovery and a compiled [Linux target profile](../porting.md). The supported platform remains Ubuntu Server 26.04 amd64. All arm64 platform checks used the experimental opt-in except tests of its refusal.

## Release artifacts

Go 1.27.5 built each Linux archive twice with CGO off. The release builder compared the two results and [check-release.py](../../tests/integration/check-release.py) checked the archive layout, installer, notices, architecture, static ELF and digest against a separate build. The byte counts compare identical source with and without `-s -w` in the linker flags. Both used `-trimpath -buildvcs=false` and an empty build ID. Ordinary development builds retain debug data.

| Target | ELF with debug data | Release ELF | Release archive |
| --- | ---: | ---: | ---: |
| linux/amd64 | 11,623,314 | 7,954,556 | 3,490,245 |
| linux/arm64 | 10,751,966 | 7,340,156 | 3,159,856 |

These SHA-256 values identify locally tested `0.1.0-dev` files. They carry no public signature or release approval.

| Target | Archive | ELF |
| --- | --- | --- |
| linux/amd64 | `7b18d2bae797f99fc627ec6d29a4d31a2953d9df43c297c3ed29fe3f673a36d1` | `26a1b5ad7bf621d15224ad886f1dcff22c683d1c1a539ef233c7ade689dc6b70` |
| linux/arm64 | `c0e583879365b691b46713ce449b59ec044c0e3a5b59ffea6b32600eda52c7e4` | `45ed9068a8a848f1a60c07dee31c2699c36a022c569e1428493a28b93105389c` |

## Offline checks

`bash tests/check.sh` passed for Root and all three example modules, including Linux vetting, script checks and installer tests. `bash tests/integration/test-release.sh` passed for both targets with disposable signing fixtures. `go test -race -count=1` passed for `internal/cli`, `internal/output`, `internal/engine`, `internal/system`, `internal/components` and `internal/resources`. The [alternate profile test](../porting.md#test-the-profile-offline) passed with a fictitious release, unprefixed GNU utilities, alternate package names and separate apt directories. Four separate negative controls replaced the reported release ID, OpenSSH package, Docker packages or Tailscale policy directory with an Ubuntu value. Each made the test fail. Cross-vetting passed for Darwin on amd64 and arm64. There was no native macOS run.

## Guest checks

The controller used disposable QEMU guests and a serial console on Linux. It used the repository's guest sentinel, [installer checks](../../tests/integration/guest/prepare-releases.sh), [scenarios](../../tests/integration/scenarios/) and [snapshots](../../tests/integration/guest/snapshot.sh). The macOS OrbStack controller was not exercised. Ubuntu images matched the signed cloud-image checksum lists. Each guest had two virtual CPUs and systemd as PID 1. Ubuntu 26.04.1 used kernel `7.0.0-48-generic`. AMD64 used CPU emulation and arm64 used KVM.

The release command was `go run ./packaging/build-release.go -out "$dist"`. For each guest the console ran `bash guest/prepare-releases.sh ARCHIVE ARCHIVE_SHA256 ELF_SHA256 GROUP` in the test directory. Each scenario ran with `PIPAL_IT_ARCH` and `PIPAL_IT_IMAGE` set for that guest. The test harness asserts each command's expected exit code. Plan and status used `--exit-code --json` for comparisons. Changes to the example used `apply --yes --expect-plan PLAN_ID` after reviewing the complete plan. All commands on experimental arm64 used `--allow-experimental-platform` where required.

| Ubuntu cloud image | SHA-256 |
| --- | --- |
| `ubuntu-26.04-server-cloudimg-amd64.img` | `3deac6366b7ab3a2f0c60e96292362ec707ea245c8a5d3cbdff02f5afaa6f1c0` |
| `ubuntu-26.04-server-cloudimg-arm64.img` | `7fd0f52ad740e2ab1b174b3019eded655ed9334a5815098eb0e8c0056b9ee950` |
| `ubuntu-24.04-server-cloudimg-amd64.img` | `ce8aacfc51dca2628edf87901336f21d0443bb9961d8523e727f33d76c2c77e2` |
| `ubuntu-24.04-server-cloudimg-arm64.img` | `ea34206e23c020547e9545654f3ac9369bfd6e02b5d29e0686b143a14cbe73a7` |

Both archives passed all ten scenarios on their respective architectures. The fresh install covered inspection, configuration, account creation with selective key seeding, Workbench, login and repeat apply. Separate guests covered existing accounts and developer writes, lock contention and conflicts, and refusal on Ubuntu 24.04 with kernel `6.8.0-155-generic`. The six fresh-install scenarios on amd64 ran without any platform flag. Both fresh machines installed eight missing core packages. The installer also exercised a synthetic upgrade and activation of the earlier payload.

For scenarios 01–04 and 06–10 the controller ran `bash scenarios/NN-*.sh` with the respective scenario number. Each script exited 0. Scenario 05 used the separate login check described below. The lock test observed exit 4 during contention and exit 1 on the subsequent account conflict. The unsupported release test observed exit 3, including with the experimental flag.

In a separate arm64 refusal test, adding indented duplicate `ID` and `VERSION_ID` fields made `doctor`, `plan`, `status`, `apply` and both installers exit 3. The host snapshot stayed identical. Offline tests exercise single and double quotes, whitespace, malformed assignments, missing values and failed architecture queries.

On the converged arm64 guest, `status -i --exit-code` showed three components and 15 resources. A search for `/tree-sitter`, opening result 1 and refreshing kept the selected tool visible. Quitting returned 0 and left the snapshot unchanged.

The login check used a fresh guest-only key, a pinned guest host key, a loopback-only SSH listener and a direct client under the unprivileged fixture account. The scenario's login and UID assertions ran separately from the setup and sudo checks. Read-only snapshots cover package state, unit files, listeners and the specified filesystem trees. Repeat apply permits its new command log and the log directory metadata.

## Cost of inspection

The stock benchmark used an arm64 KVM guest with 2 GiB of memory after a clean installation, with 15 resources present. It compared `4625fe3` with the working tree, both stripped and built with the same Go toolchain. The earlier ELF SHA-256 was `71630a220fbb87338df20acdc72ab0a22f1017edd4cbdb9acc4aeb1d07a9c6fc`. The new ELF matched the arm64 release digest above. For each comparison there was one warm-up per binary followed by ten pairs in alternating order. Timings include process startup and captured output. CPU is the difference in child user plus system time via `getrusage`. The developer command includes `runuser`. Values are medians in milliseconds.

| Command | Earlier elapsed | Updated elapsed | Earlier CPU | Updated CPU |
| --- | ---: | ---: | ---: | ---: |
| Root status | 90.23 | 64.08 | 92.52 | 62.45 |
| Root plan | 97.70 | 63.39 | 100.61 | 64.98 |
| Developer status | 29.11 | 25.70 | 30.29 | 27.88 |

Each `--exit-code --json` report was complete and matched its process exit code. After removing the additive status summary and any binary-bound plan ID, the JSON matched across versions. A separate series with the new binary took 64.17 ms for full status and 5.65 ms for `status core`. Both core rows matched the full report exactly. The scoped exit code covers only those two rows.

Tracing successful `execve` calls including the initial program gave 135 for the earlier full status, 87 for the new one and three for core. The full report used 19 `runuser` invocations, down from 31. Eight separate samples with `/usr/bin/time -f %M` gave median peak RSS values of 8,448, 8,360 and 7,912 KiB respectively. These peaks describe individual invocations. The smaller release files mainly save disk space. Root adds no background service for inspection.

The [Workbench fixture](../../internal/components/workbench_test.go) checks the number of developer queries for six create-only home items. Running the same counter on both revisions showed that populated reports went from 23 to 12 queries. Fresh apply made 96 queries on both revisions and checked paths again before writes. In the single-context Docker trial below, the three healthy probes made 12 GNU stat calls, down from 18.

## Rootless Docker upgrade and recovery

A separate Ubuntu 26.04.1 arm64 KVM guest with 3 GiB ran the [Discourse example](../../examples/discourse/README.md). The starting and candidate binaries came from the same toolchain, with the command named `discourse-root`. Their SHA-256 digests were `523c8ae3f37eb943e88f5584888b656ebe0844b13b79f949c7c532dee7bc7e48` and `2a63ea01329193ee32702dc9fa3bab052e308cdc550df1c9f6399902bf44e110`.

1. The guest had a local `dev` account and the example configuration. The starting build applied its reviewed plan. The next plan returned 0. Docker CE 29.10.2 ran as the developer with the systemd cgroup driver and cgroup v2. The three system units were masked.
2. The custom installer saved an exact copy of the earlier binary. The new plan selected only `rootless-docker/setup`, `rootless-docker/cgroup-driver` and `rootless-docker/cgroup-v2`. Applying the plan ID replaced four installed files. The running Docker daemon kept its PID. A further apply passed the repeat snapshot check.
3. With the Docker user service stopped, scoped status returned 10 with one pending setup and two checks needing attention. The interactive view agreed and returned 10. Inspection left the service inactive. The reviewed plan ran only setup. All three checks then reported healthy.
4. With the user manager stopped, inspection left it inactive. The plan selected `user-manager/enable` and `rootless-docker/setup`. One apply restored both. All 25 rows were present again.
5. After a new boot, the user was lingering with only a manager session. Docker ran before a developer login. Both full reports returned 0 and preserved the snapshot. On a further boot, a fresh loopback SSH login resolved Docker at `/usr/bin/docker` without overrides. Plain `docker info` used the rootless context and the developer data directory. The sample leaves the shell unchanged. Adding the mise shims and local bin directories to this session's PATH made `dv` resolve to the shim and report version 1.0.116. Node reported v26.15.0 after a separate developer invocation of mise.

The example ran one warm-up and ten measured reports on each side of the upgrade, in successive batches. The complete 25-row reports matched after omitting the new status summary. The three developer Docker rows also matched root. Times include all configured probes in the requested scope.

| Command | Earlier elapsed ms | Updated elapsed ms | Earlier CPU ms | Updated CPU ms | Successful execs, earlier / updated |
| --- | ---: | ---: | ---: | ---: | ---: |
| Root status | 324.61 | 285.23 | 337.06 | 295.18 | 168 / 125 |
| Root plan | 187.19 | 150.44 | 191.88 | 153.08 | 124 / 84 |

The three Docker probes alone took 201.80 ms elapsed and 216.50 ms CPU in the updated build. Each checks the live user manager, context and engine independently. This trial did not start an application container, update dv, enroll a network or exercise a provider firewall.

## Debian profile experiment

The Debian 13 arm64 guest used kernel `6.12.122+deb13-arm64`, systemd and GNU coreutils 9.7. The image was `debian-13-generic-arm64.qcow2` with SHA-512 `659b0c994ed75fc74aeeb1b199b25c584caac2128726546343165e9b5bf5598f838cd6ed72c0a8114498722b796bb5cb3b39fce2a7c435f7f431b3ba03b10a9d`. Its digest matched the Debian cloud image checksum list retrieved over HTTPS. The Ubuntu arm64 ELF listed above rejected `init`, `doctor`, `plan`, `status` and `apply` with exit 3 on this host, including with the experimental opt-in. Both Ubuntu installers returned 3. The snapshot was unchanged.

These development builds used Go's `-overlay` to replace only `internal/distro/ubuntu.go`. They were staged directly in disposable guests. Both Ubuntu installers retained their platform checks. The substitutions set `ID` to `debian`, the name to `Debian`, `VERSION_ID` to `13`, the suite to `trixie`, the GNU package to `coreutils` and the command prefix to an empty string. Unused vendor source functions returned empty strings. For a tested vendor, the temporary profile supplied the Debian URL and suite with the existing embedded signing key. Apt checked the signed repository metadata and package digests.

- An earlier base trial used the stock command and no vendor sources. Account creation, Workbench, Codex and a clean second plan passed. See the [porting guide](../porting.md#debian-13-trial).
- A clean guest with an existing local `dev` used `examples/discourse/config.toml` and the Docker source `https://download.docker.com/linux/debian`. The example ELF SHA-256 was `af98c47152202d7b2bb277cf346bb2e46c2685b10692bddbbadff58dee4e0540`. The initial 25-row plan returned 10. A reviewed apply added 80 packages and removed none. Debian's existing source file kept its checksum. The three system Docker units were masked and inactive. Docker CE 29.10.2 reported rootless mode with the systemd cgroup driver and version 2. The developer resolved dv 1.0.116 through mise.
- Status and plan both returned 0 with all 25 resources present. The three Docker rows matched between developer and root. Read-only and repeat-apply snapshots passed. After reboot the user manager was lingering and both reports returned 0 again.
- A further build supplied `https://pkgs.tailscale.com/stable/debian` as well. Its ELF SHA-256 was `b01a7f95ddfc7294547718e1e8c909c364a51bb166e478f49deb45a3a521a805`. With `baseline.tailscale = true` in the test configuration the only pending rows were the source, update policy and package. The reviewed apply installed Tailscale 1.106.6. The daemon reported `NeedsLogin`. There was no enrollment. The Docker PID was unchanged. Status and plan returned 0 for all 28 resources and both snapshot checks passed. Doctor returned 0 with warnings for experimental arm64 and systemd still starting while the test console held the final cloud-init service open.

The experiments exercised package installation and the named services on a fresh guest. They provide no qualification of SSH policy changes, firewall or kernel tuning, network membership, upgrade across distribution releases or migration of application data.

## Guest cleanup

All disposable guests were powered down. Their copy-on-write disks, fixture media and guest keys were removed. No QEMU guest process remained.

## Limits

The [Debian 13 trials](../porting.md#debian-13-trial) used temporary development builds. These results do not certify a Debian release, a new provider, unattended migration, remote access recovery or a production deployment. The timings depend on guest state, CPU, storage and enabled resources.

## Change by requirement

These are physical Go lines relative to `4625fe3`, using the [counting rule](../../CONTRIBUTING.md#run-the-checks). The raw count rose from 8,066 to 8,666. Subtract 57 unchanged data lines in `internal/components/pins.go` from each side for 8,009 and 8,609 comparable product lines. Embedded seed files contribute zero Go lines. The raw count already excludes test helpers, tests and examples. The release builder is included.

The estimates combine the individual change estimates, including follow-up corrections. Some passes estimated only net lines. The table gives their combined net estimates and assigns each changed line to its primary requirement once. It counts a file moved to a different package as a removal and an addition.

| Requirement | Estimate net | Added | Removed | Net | Main reason for the difference |
| --- | ---: | ---: | ---: | ---: | --- |
| Target data, callers, host checks and release identity | 64 | 138 | 73 | 65 | Shared release constants and early refusal |
| Package vectors, admission and status decoding | 15 | 159 | 137 | 22 | Reject ambiguous replies and handle duplicate requests |
| Package health checks | 0 | 91 | 91 | 0 | Moved together |
| GNU tool paths and developer environment | 3 | 26 | 22 | 4 | Separate profile import |
| Protected home entry and occupied leaf observations | 51 | 54 | 10 | 44 | Existing read-only boundary handles both |
| Home path validation | 10 | 19 | 2 | 17 | Validate every component before both provisional planning and direct application |
| Public GNU package and script helpers, recipe consumers | 15 | 22 | 5 | 17 | One expansion at each template boundary |
| Component selection and declaration checks | 21 | 47 | 24 | 23 | Retain a complete guard policy |
| JSON status summary | 35 | 38 | 0 | 38 | Reuse the counters for terminal navigation |
| Interactive status, operation details and refresh | 311 | 344 | 12 | 332 | Scoped refresh, safe selection and cancellation |
| Control character and credential handling | 12 | 25 | 10 | 15 | Preserve credential boundaries across escape sequences |
| Offline JSON version discovery | 21 | 31 | 8 | 23 | Expose the compiled target and supported selectors |
| Release build flags | 0 | 1 | 1 | 0 | Strip release artifacts only |
| **Total** | **558** | **995** | **395** | **600** | **7.5% above the combined estimate** |

Outside the product count, test helpers went from 1,147 to 1,162 lines (+27, −12), Go tests from 9,859 to 10,993 (+1,172, −38) and the example trees stayed at 939 (+7, −7). These counts include non-ignored untracked Go files.
