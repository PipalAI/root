# Roadmap

## Working today

**Core and Workbench.** The first implementation passed local checks on 2026-12-09. Core and Workbench superseded it. Plan and status are read-only. Apply works from live state in account, core and workbench order. It installs pinned tools as root and creates missing home items as the developer. On 2026-12-10, one amd64 provider server passed provisioning, repeat apply and the developer first run. [First implementation](results/first-implementation.md#final-acceptance-totals-and-cleanup) · [Provider run](results/integration.md#provider-server-real-amd64) · [Guest runs](results/README.md) · [Workbench pins](workbench.md)

**Build on Root and compiled scripts.** A custom binary runs the stock components first, then its own resources with prefixed IDs and per-invocation command permissions. Authors use the public `root` package and the `testsupport` fake. The PostgreSQL and Redis example passed in a local arm64 guest. The compiled-script webapp passed in a local arm64 guest. A later build passed on an amd64 provider server, including a binary stream over SSH. [Author guide](build-on-root.md) · [Example](../examples/webapp) · [Webapp runs](results/README.md)

**Operating a personal build.** The [operator skill](../.agents/skills/pipal-root/SKILL.md) uses the installed CLI. Agents can read JSON reports from `doctor`, `plan`, `status` and `operations`. The [private repository starter](../examples/personal/README.md) shows two machines sharing a component. Its [fake tests](../examples/personal/machines_test.go) cover discovery, pending changes and a failed operation after setup. [A fresh agent](results/2026-12-14-personal.md) installed the server build and applied a reviewed plan in one disposable Ubuntu amd64 VM.

**Host baseline.** Five approved, unreleased switches cover SSH, firewall, tuning, Tailscale and rootless Docker. Omitted switches stay off. Each change appears in the plan before confirmation. On 2026-12-10, amd64 provider runs covered Docker and Tailscale installation, then SSH, firewall and tuning through a reboot. The stock image installs security updates automatically. `doctor` reports the update settings and reboot flag. The operator schedules reboots. [Switches](baseline.md#switches) · [Design decisions](decisions.md#host-baseline-2026-12-10) · [Provider runs](results/README.md)

## Before the first release

- The current development version is `0.1.0-dev`. Version `0.1.0` has yet to be tagged or published. Inspection and provisioning were planned together for that release. Build on Root is implemented and unreleased. Its separate release follows Workbench and is independent of Workbench acceptance. New configuration switches ship with their implementation and a decision log entry. [Decision log](decisions.md) · [CLI and configuration](cli.md)
- Run the amd64 integration scenarios in a full VM in CI. Provider arm64, multiple SSH ports and an existing account without a subordinate ID range still need coverage. First enabling the baseline on a host with active swap or an already-enabled firewall has unit coverage only. The provider run covered repeat apply and post-reboot inspection of the swap and firewall that Root had configured. Tailscale enrolment needs the owner's account. [Open coverage](results/README.md#not-proven-yet)
- Verify release updates and record an upgrade from a previous supported release, with health checks before and after. Never reboot as part of an update. Record how `status` reports drift in managed resources. Document migrations, incompatibilities, downgrade limits and recovery.
- Verify backup and restore end to end before scheduling backups. Record a restore to a fresh host with representative data and integrity checks. Document retention and keep recovery credentials separate.
- Sign the release artifacts and verify the artifacts and signatures before publishing an install command. Publish the provider guides, the actual test matrix and a private vulnerability reporting channel. There is no public release or install command yet.

## Later

The [GitHub App recipe](recipes.md#github-app-access) still needs a live trial. Possible additions include an optional loopback agent service at boot, tunnel ingress and adapters for Pipal and ZenNotes. Evaluate upstream APIs, packaging, licensing, authentication and access scope before designing adapters. Arm64 promotion, additional providers, advanced sandboxing and migration assistance are also open possibilities. None has a release commitment.
