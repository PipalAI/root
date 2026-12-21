# File-only approval, firewall and diagnostics

On 21 December 2026 the working tree based on `2545fb3` passed `bash tests/check.sh`, `go test -race -count=1 ./...`, Darwin arm64 cross-vet and a dependent build. The checks used Go 1.27.5 and ShellCheck 0.12.0 on Linux arm64. Darwin tests were not run on a Mac.

## Disposable Ubuntu guests

Ubuntu 26.04.1 amd64 under emulation and experimental arm64 under KVM ran kernel 7.0.0-48, UFW 0.36.2-9build1 and APT 3.2.2ubuntu0.1. Each guest had two virtual CPUs and 1,800 MiB of RAM. A small integration build selected the account, firewall, two owned files and a setup script with a separate check. Its setup body would write a marker.

- A reviewed mixed plan with firewall activation and files failed with `--files-only`. The file, check and UFW state stayed unchanged. Ordinary reviewed apply saved TCP ports 22 and 2222 in both address families before activation. Both live INPUT policies were DROP.
- Changing a packaged rule or restricting an existing allow to a source network produced `waiting`. In a separate guest network check, both SSH ports returned banners after activation. A test HTTP listener still answered locally and stopped replying on its forwarded port. This did not test SSH authentication, a provider firewall or Internet reachability.
- With only files pending, a failing replacement check stopped publication after the first file and the check. The later file remained unchanged and the setup marker was absent. A new plan withheld file-only eligibility until the check passed. A fresh reviewed publication then left no managed changes. The empty test account still had a key warning. A pseudo-terminal on amd64 exercised both decline and acceptance.
- The default doctor returned 14 findings. A failed systemd unit and an IPv6 ACCEPT policy each produced a warning. Temporary mounts provided one APT candidate, an empty index, memory pressure at the warning thresholds and malformed pressure data. The results were one pending update, unknown update count, a pressure warning and unknown pressure. After removing the mounts the local candidate count was zero. No package index refresh was requested.
- On arm64 the argument-free iptables-nft queries left the ruleset unchanged and showed no write-capable file opens under `strace`, both in an empty network namespace and with active UFW rules. A host with `nft` uses one chain metadata query.

The stock stripped static binary grew from 7,991,420 to 8,036,476 bytes on amd64 and from 7,340,156 to 7,405,692 bytes on arm64. Builds used `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false` and `-ldflags="-buildid= -s -w -X github.com/PipalAI/root/internal/paths.Command=pipal-root"`. The changes add no dependency or resident process.

## Debian 13 with minimal UFW

An experimental build replaced only [the Go profile](../../internal/distro/ubuntu.go) with Debian 13 identifiers, `trixie`, `coreutils` and unprefixed GNU tools. The stock binary refused apply on Debian 13.8 arm64 with exit 3 even with experimental mode enabled. The profile build used an existing developer, Core, Workbench and UFW. It did not select the vendor repositories, Docker, Tailscale, Codex or SSH configuration.

Reviewed apply installed the missing resources and allowed TCP port 22. The guest had UFW 0.36.2-9 and iptables 1.8.11-2 without the `nft` program. A configuration-only check could not establish the live policies. After adding the read-only iptables-nft fallback, doctor reported two DROP policies and warned on an isolated IPv6 ACCEPT policy. Both SSH and UFW were active after a reboot. Plan and status had all 14 resources present before and after reboot. The final build also passed these reports and the watched filesystem metadata stayed unchanged.

This tests a nearby Linux profile. See [remaining porting work](../porting.md#debian-13-trial) before treating a distribution as supported.

## Change by requirement

The [line-count command](../../CONTRIBUTING.md#run-the-checks) gave 8,929 raw non-test Go lines before and 9,560 after. Subtract 57 unchanged pin lines from each to get 8,872 and 9,503. The command excludes test helpers and examples. There were no embedded seed changes. Go tests outside fixture directories changed by +1,064 and −49. Test helpers, sample profiles and transcript fixtures changed by +68 and −7. Example product code and the packaging tool did not change.

Counts below are added, removed and net physical lines. A zero estimate means no advance allocation was recorded for that work. Shared query admission goes with the diagnostics wiring. The file-only row includes alignment changes in the CLI report structs.

| Requirement | Estimated + / − / net | Actual + / − / net | Reason |
| --- | ---: | ---: | --- |
| UFW settings, templates and target paths | 85 / 0 / 85 | 165 / 0 / 165 | Check trusted files, package leftovers, stock rules and hooks, both address families and the exact saved SSH allowances. |
| Activation, SSH ports and configuration marker | 75 / 25 / 50 | 133 / 47 / 86 | Check effective listeners and the current connection, then recheck each command and expose positive configuration evidence. |
| UFW finding and live policy queries | 30 / 0 / 30 | 105 / 0 / 105 | The initial estimate covered configuration only. Live policy checks need two parsers, a kernel check and fixed query vectors. |
| Memory pressure | 39 / 0 / 39 | 36 / 0 / 36 | Parse both records, validate averages and totals, and retain the two 60-second percentages. |
| Failed system units | 20 / 0 / 20 | 23 / 0 / 23 | Request one systemd count without collecting unit names. |
| Opt-in APT count | 40 / 0 / 40 | 51 / 0 / 51 | Reject missing indexes, duplicates, malformed rows and incomplete responses. |
| Measurements and CLI wiring | 7 / 2 / 5 | 32 / 8 / 24 | Expose optional measurements with explicit zero values, route the new option and preserve the output contract. |
| Shared doctor package lookup | 0 / 0 / 0 | 19 / 11 / 8 | Added during review to keep a single normal doctor package query and retain independent fallback findings. |
| File-only approval, CLI and script execution | 0 / 0 / 0 | 98 / 37 / 61 | New approval mode with no separate advance estimate. Check the full pending set, reject wrappers, bind no setup action, keep checks and explain partial publication. |
| Developer path checks | 0 / 0 / 0 | 55 / 41 / 14 | Unbudgeted optimization. Combine access and absence checks, preserve denial errors and retain live apply checks. |
| Shared package queries in plan and status | 46 / 2 / 44 | 60 / 2 / 58 | Respect component selection, guards and architecture qualifiers. Preserve cancellation, per-resource fallback and one batch for a partly covered group. |
| **Total** | **342 / 29 / 313** | **777 / 146 / 631** | The largest increases came from validating saved rules and live filtering, and adding approval checks omitted from the initial allocation. |
