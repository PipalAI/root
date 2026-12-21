# What is proven

A feature is documented as working only when a test or a recorded run shows it. The table lists recorded runs. CI runs the Go tests on pushes and pull requests. Provisioning unit tests use a fake host. [Test layers](../testing.md#test-layers)

| What was shown | Where it ran | Date | Record |
| --- | --- | --- | --- |
| File-only approval and interruption, SSH allowances, live firewall policies, diagnostics and source-line accounting | Ubuntu 26.04.1 amd64 and arm64, Debian 13.8 arm64 test profile | 2026-12-21 | [Guarded apply and diagnostics](2026-12-21-guarded-apply.md) |
| Measured CLI cost, compared a local package and symlink check, tested structured change reports and exercised SSH, firewall and tuning on a Debian profile | Ubuntu 26.04 amd64 and experimental arm64, Debian 13 arm64 test build | 2026-12-21 | [Independent checks and limits](2026-12-21-review.md) |
| First implementation, now superseded. Each architecture passed 7/7 host, installer and CLI scenarios, 27/27 provisioning scenarios and 2/2 unsupported-release refusals. The stock-image runs included a second developer login and a reboot. | Local Ubuntu 26.04 guests, amd64 and experimental arm64, with Ubuntu 24.04 guests for refusals | 2026-12-09 | [Final totals](first-implementation.md#final-acceptance-totals-and-cleanup) |
| Core and Workbench passed 10/10 scenarios on each architecture. These covered read-only commands, account and tool setup, SSH login, preservation, repeat apply and refusals. | Local Ubuntu 26.04 guests and a 24.04 refusal guest on each architecture. Native arm64 used OrbStack. On amd64, cases 01–08 used full QEMU VMs and 09–10 used OrbStack. | 2026-12-09 | [Guest matrix](integration.md#guest-matrix) |
| A later build passed 6/6 fresh-account and 2/2 existing-account cases. | Local Ubuntu 26.04 guests, experimental arm64 | 2026-12-09 | [Fresh and existing accounts](integration.md#final-review-arm64-groups) |
| Developer first run with Node, plugin sync, Lua and Bash parsers and an active highlighter. On amd64 the original runner exited 1. The functional checks passed after parser retries. | Local Ubuntu 26.04 guests, native arm64 in OrbStack and amd64 in a full QEMU VM | Not recorded | [Developer first run](integration.md#developer-first-run-local-guests) |
| Core and Workbench passed install, plan, apply, status and repeat apply. A second developer SSH login worked, sudo was denied and the developer first run passed after a parser retry. | One Ubuntu 26.04 amd64 provider server | 2026-12-10 | [Core and Workbench](integration.md#provider-server-real-amd64) |
| An early Build on Root webapp installed PostgreSQL and Redis after the stock built-ins. Plan, apply, status and repeat apply passed. | One local Ubuntu 26.04 guest, arm64 | 2026-12-10 | [First webapp example](integration.md#build-on-root-example-local-guest) |
| Two revisions of the webapp exercised compiled scripts, terminal confirmation, secret rotation, owned-file repair, stream handling, cancellation and a systemd timer. | Local Ubuntu 26.04 guest, arm64 | 2026-12-10 | [Compiled scripts in the guest](integration.md#b2-webapp-local-arm64-guest) |
| A later webapp build passed installation, file replacement, byte-for-byte streaming over SSH, contention, interruption, attempt reporting, timer execution and secret rotation. | Ubuntu 26.04 amd64 provider server | Not recorded | [Webapp on the provider server](integration.md#provider-server-step-2-and-b2-webapp) |
| Both vendor keys were checked by hand. Masking the system units before installation kept Docker's root daemon down. The developer's rootless setup passed after loading `nf_tables`. | Ubuntu 26.04 amd64 provider server | 2026-12-10 | [Baseline design checks](baseline-design.md#evidence-so-far) |
| A later build installed the Docker packages and Tailscale on the same server. Apt finished after the SSH session dropped. A new apply created the pending linger file. The developer completed rootless Docker setup. Tailscale's update origin was visible and the daemon remained logged out. | Ubuntu 26.04 amd64 provider server | 2026-12-10 | [Docker and Tailscale](integration.md#provider-server-rootless-docker-and-tailscale) |
| The design record reports that the SSH and firewall switches passed. The shared kernel prevented swap and sysctl checks in that guest. | Local arm64 guest | Not recorded | [Local baseline coverage](baseline-design.md#evidence-so-far) |
| A later build installed beside the earlier builds, applied all four pending SSH, firewall and tuning resources and passed repeat apply. The printed SSH undo restored the prior policy. A fresh key login worked after reapply. UFW blocked outside IPv4 access to a plain listener and a published rootless Docker port. The settings persisted after reboot and rootless Docker started before developer login. | Ubuntu 26.04 amd64 provider server | 2026-12-10 | [SSH, firewall and tuning](integration.md#provider-server-ssh-firewall-and-tuning) |
| A fresh agent prepared the personal server build. Installation and a reviewed apply converged on all 15 resources. The developer's terminal survived logout and the user manager started before login on the next boot. | Local Ubuntu 26.04.1 amd64 QEMU guest | 2026-12-14 | [Agent setup](2026-12-14-personal.md) |
| Component status matched full reports and ran fewer programs. All ten scenarios passed on each architecture. An upgrade kept Docker running, then a repair restored a stopped user manager and Docker. | Ubuntu 26.04.1 guests on amd64 and experimental arm64. Discourse example on arm64 | 2026-12-21 | [Inspection and installation](2026-12-21-inspection.md) |

## Not proven yet

- An arm64 provider run or a run on a second provider. Arm64 remains experimental. The early webapp example has only a local arm64 result. The later webapp has an amd64 provider result.
- A baseline provider run with multiple SSH ports, an existing developer without a subordinate ID range, or Docker or Tailscale installed independently of Root. The Docker and Tailscale installation run predates the wider checks for existing setups.
- First apply on a host with pre-existing active swap or an already-enabled firewall has unit coverage only. Tailscale enrolment needs the owner's account and remains unverified.
- Interactive editor use and vendor sign-in. The first-run checks used headless editor and parser commands.
- The full amd64 integration suite in a VM in CI, an upgrade from a previous supported release with health and drift checks, and a restore to a fresh host with representative data and integrity checks.
- Signed public installation. The release builder produces checksums. Signing and a public install command are planned. [Release archives](../testing.md#release-archives)

## Reading the records

The records were written while the work happened and keep the working names of the time. Each result applies to the build and environment described. The stock-image measurements and release-builder checks have their own records. [Toolchain and PATH measurements](toolchain.txt) · [Release controls](integration.md#host-controls) · [Size accounting](size-accounting.md)

Before compiled scripts, the author guide at `8ba5cd9` reported a local arm64 run covering developer commands, secret storage, owned-file repair and repeat apply. It gives no run date or binary digest.

| Working name | Meaning |
| --- | --- |
| M0, M1, M0/M1, historical builds | The first implementation. The Core and Workbench design superseded its approach to inspection and provisioning. |
| M2, lean | Core and Workbench |
| M2b, Step 2, Build on Root primitives | Build on Root |
| B2 | Compiled scripts |
| M3 | The host baseline for SSH, firewall, tuning, Tailscale and Docker |
| M4 | Planned lifecycle work and the first public release |
| Build labels such as `0.1.0-dev.m3b` and commit hashes | The particular build or source revision named in a record |
| Founder | The owner. The decision status **Owner** records the owner's decision. |
| Lead | The maintainer. The decision status **Reviewed** records approval in design review. |
| Worker, Phase, candidate, frozen working tree | A contributor, a stage of the work, a build under test, or the particular source tree used for a run or measurement |
