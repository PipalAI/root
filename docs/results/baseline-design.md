# Host baseline design record

These are the observations, safety rules, size estimate and acceptance checks for the five host baseline switches.

## Facts read before the design

Two fresh machines were read as root before any change.

| Fact | Canonical cloud image under QEMU (serial 20261129) | Provider server (2026-12-10) |
| --- | --- | --- |
| Kernel | 7.0.0-44 | 7.0.0-43 |
| `PermitRootLogin` | `prohibit-password` | `yes`, set in `sshd_config` after its `Include` line |
| Password and keyboard-interactive logins | off | off |
| `X11Forwarding` | `yes` | `yes` |
| sshd drop-ins | `60-cloudimg-settings.conf` | `50-cloud-init.conf`, `60-cloudimg-settings.conf` |
| ssh units | service and socket active, port 22 | socket enabled and active, service active, `CanReload=yes`, reload runs `sshd -t` first |
| `ufw` | installed, `ENABLED=no`, incoming `DROP` | installed (0.36.2), `ENABLED=no`, incoming `DROP`, `IPV6=yes` |
| Swap | none | none, 82 GiB free on ext4 |
| `vm.swappiness`, six redirect values | 60, all 1 | 60, all 1 |
| util-linux | 2.41.3 | 2.41.3 |
| `kernel.apparmor_restrict_unprivileged_userns` | 1 | 1, with Ubuntu's `rootlesskit` profile loaded |
| `nf_tables` module | not checked | not loaded |
| `/var/lib/systemd/linger` | not checked | exists, empty |

On the provider server the `ssh` switch changes two effective values: `PermitRootLogin` and `X11Forwarding`. The drop-in `10-pipal-root.conf` sorts before the shipped ones, and sshd keeps the first value it reads, so it wins there. A host that sets these values before its `Include` line keeps its own; apply detects that and says so.

## Evidence so far

The first three items were done by hand on the provider server on 2026-12-10, before any product code existed.

- **Keys.** Docker's key has primary fingerprint `9DC858229FC7DD38854AE2D88D81803C0EBFCD88` and Tailscale's `2596A99EAAB33821893C0A79458CA832957F5868`, both read with `gpg`. Apt 3.2.1 authenticated each source with only its inline key, and refused the Tailscale source when given Docker's key (`NO_PUBKEY`, exit 100). The two source files are embedded in the binary; a test pins their SHA-256.
- **Mask first.** With the three masks in place, the install command exited 0 in 12 s and added 10 packages. No root `dockerd` or `containerd` ran, no socket appeared under `/run`, nothing new was enabled, and `systemctl start docker.service` was refused as masked. The package scripts print harmless "preset failed" lines.
- **Rootless.** Before `nf_tables` was loaded the setup tool exited 1 and asked for `modprobe nf_tables`. After it was loaded, the check and the install both exited 0 without `--force`. Docker 29.10.1 ran with the overlayfs driver and cgroup v2. `hello-world` ran, and a container published on `127.0.0.1:18080` answered HTTP 200 through `rootlesskit`. AppArmor logged no denial: Ubuntu's own `rootlesskit` profile is enough. Every Docker process belonged to the developer.
- **Docker and Tailscale run.** The implemented switches then passed on the same server, including a session dropped during `apt-get install` and the developer's rootless setup. [Results](integration.md#provider-server-rootless-docker-and-tailscale)
- **SSH, firewall and tuning run.** On Ubuntu 26.04 amd64, `0.1.0-dev.m3b` applied the four planned resources and kept the original SSH session open. The printed SSH undo restored the pre-run policy, and a fresh key login passed after reapplying. SSH policy, firewall rules, swap and sysctl settings persisted after reboot. Rootless Docker was active before developer login, and `tailscaled` was active and logged out. [Results](integration.md#provider-server-ssh-firewall-and-tuning)
- **Remaining coverage.** Provider arm64, `tailscale up`, multiple SSH ports and an existing account without a subordinate ID range remain untested. Starting with existing swap or an already-enabled firewall has unit coverage only. SSH and firewall passed in a local arm64 guest. The local guests share one kernel, which prevents testing swap and sysctl there.

## Rule changes

M3 amends three safety sentences in `AGENTS.md` and their counterparts in the [security document](../security.md). They change in the same commit as the code.

- **Existing files.** The only existing-file edits are the opted-in Bash PATH block and, with the firewall switch, the rule and state files that `ufw` rewrites itself.
- **Downloads.** Vendor apt packages are verified by apt against a signing key embedded in Root. Root still runs no downloaded program itself. Package maintainer scripts run as root, as they do for Ubuntu's packages, and the Tailscale switch starts the vendor's `tailscaled` service.
- **Apt sources.** Root adds at most two source files, one per opted-in vendor, and never edits an existing source.

## Size

The original M3 design set a target of 300 added non-test Go lines and a ceiling of 360 for both components, the configuration keys and the vectors. It excluded the embedded source files as seeds. Those figures are historical. The current rule measures changes per requirement without a fixed line cap. [Source measurement](../../CONTRIBUTING.md#run-the-checks) · [Decision log](../decisions.md#compiled-scripts-and-line-accounting-2026-12-10)

## Acceptance

1. Local guest: every switch off leaves baseline resources alone; read-only commands stay read-only; occupied files are left alone; a repeat apply changes no resources and still opens a command log.
2. Local guest: a missing key skips SSH; a failed projection writes nothing; an existing Docker or Tailscale is left alone.
3. Provider server: the SSH change with the original session kept open, a fresh login, and the printed undo.
4. Provider server: the firewall in the same run, a denied inbound port and a published rootless Docker port closed from outside. A run starting with an already-enabled firewall remains open.
5. Provider server: swap and sysctl values, and all of it after a reboot, including rootless Docker starting without a login.
6. Provider server: the Tailscale install and its update origin. Enrolment needs the owner's account and stays untested.
