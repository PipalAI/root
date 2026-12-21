# Host baseline, private access and containers

The host baseline has five opt-in switches for Ubuntu Server 26.04. All five are implemented and unreleased. Each change appears in the plan and needs confirmation before apply. The owner approved Tailscale and Docker on 2026-12-10. [Design decisions](decisions.md#host-baseline-2026-12-10)

## Switches

| Key | When omitted | `init` writes | What apply does |
| --- | --- | --- | --- |
| `baseline.ssh` | `false` | `true` | Add one sshd drop-in: root by key only, no password logins, no X11 forwarding |
| `baseline.firewall` | `false` | `true` | Allow the detected SSH ports, then enable `ufw` with a default deny policy for incoming traffic. Existing allow rules still apply |
| `baseline.tuning` | `false` | `true` | Create a 4 GiB swap file and a small sysctl file |
| `baseline.tailscale` | `false` | `false` | Add Tailscale's signed apt source and install `tailscale`. Enrolment stays manual |
| `docker.rootless` | `false` | `true` | Mask the system Docker units, install Docker from its signed apt source, and prepare rootless mode for the developer |

`init` writes a switch as `true` only after that item has passed on a real provider server. The starter keeps Tailscale off. The `baseline` and `docker` components follow `workbench`, in that order. Account creation and any eligible initial key seeding come first.

## Shared rules

- **Create only what is absent.** Root creates its configuration files with exclusive writes at mode `0644`. An identical file is present. Root leaves a different file or another existing entry at that path unchanged. The swap file has a separate creation step. [Tuning](#tuning)
- **Preserve recognized setups.** Root checks specific paths for Docker and checks paths and package state for Tailscale. Each vendor's skip predicate uses one check of its declared apt source to detect a conflict. If a different file or another entry occupies that path, Root leaves it intact. As with a recognized setup, every resource in the vendor group reports `present` with the reason. A repeat plan skips the same group while the conflict remains.
- **Follow-up commands are fixed vectors.** A failed follow-up stops apply and names a manual next step. A follow-up is not retried once its file exists, so the message says what to run by hand.
- **No removal.** Root never deletes what it created. The plan prints the undo command for the SSH change.
- **Inspection.** `plan` and `status` show each configured baseline resource. Enabling a switch leaves the set of `doctor` findings unchanged. Those findings include root SSH policy, firewall state, automatic security updates and the reboot flag.

## SSH

- **Inspect.** If `/etc/ssh/sshd_config.d/10-pipal-root.conf` is absent, Root checks the current settings and keys. `PermitRootLogin` must allow key access, public-key authentication must be on and a trusted root key file must contain a qualifying plain key. Root uses the initial key checks. If they fail, the resource reports present with the reason and leaves SSH unchanged. This preserves a host policy that already forbids root logins. The switch requires a qualifying root key even when an existing developer already has sudo. Without sshd, do nothing.
- **Apply.** First run the projection query in [command vectors](#command-vectors). It must exit 0 and report public-key logins on. Create the drop-in with `PermitRootLogin prohibit-password`, `PasswordAuthentication no`, `KbdInteractiveAuthentication no` and `X11Forwarding no` on separate lines. Reload with `systemctl try-reload-or-restart ssh.service`. The stock unit validates the configuration before it reloads, and an inactive service stays inactive.
- **Verify.** An earlier setting can override the drop-in. After a successful reload, Root runs `sshd -T -C user=root`. All four settings must match and `PubkeyAuthentication` must be `yes`. Root accepts both `prohibit-password` and `without-password` for `PermitRootLogin`. This checks the configuration for root. A new login still needs a separate test.
- **Review.** When run as root, `plan`, `status` and `apply` repeat this check if the existing drop-in matches. A failed query, a missing setting or a mismatch stops inspection with an error. A developer sees a reminder to verify as root. Root leaves other entries at the path alone and never rewrites the file or retries the reload.
- **Recovery.** The plan tells the operator to keep the session open and test a new login from a second terminal. It prints `rm /etc/ssh/sshd_config.d/10-pipal-root.conf && systemctl try-reload-or-restart ssh` to undo the change. If reload or verification fails just after creating the file, apply stops and prints the same undo command.

## Firewall

- **Inspect.** Request a missing `ufw` package only after checking for leftover settings, rule files and hooks. Read trusted, root-owned settings directly. Root never uses `ufw status` for inspection. Leave enabled installations alone. Report a `waiting` row when prerequisites for safe automation are unclear, even in compact output. Waiting alone can exit 0.
- **Review.** Require `DEFAULT_INPUT_POLICY=DROP`, `IPV6=yes`, outbound `ACCEPT`, `MANAGE_BUILTINS=no`, and restrictive forward and application defaults. For a disabled firewall, compare the before and after rules and init hooks to [UFW’s packaged templates](https://manpages.ubuntu.com/manpages/jammy/man8/ufw-framework.8.html). Only plain inbound TCP allows for reviewed SSH ports qualify as saved user rules. Source restrictions, unrelated rules, unexpected formats and unreadable files require manual review. Never reset a custom firewall to clear the finding.
- **Apply.** Review every port from `sshd -T -C user=root` and the server port from `SSH_CONNECTION` when set. Explicit listener ports must agree with the configured ports. Root rechecks the list, settings and saved rules before each `ufw allow PORT/tcp` and before `ufw --force enable`. Each completed rule must be saved for both address families. Root checks the resulting configuration. A failure can leave earlier allows in place. Keep the current session and console access open, then test a separate SSH login.
- **Verify.** `firewall_configured: true` confirms enablement and the checked settings. As root, `doctor` can verify the IPv4 and IPv6 `filter` table INPUT policies using `nft --json list chains` when `nf_tables` is loaded. Without the `nft` executable it reads both [live iptables-nft policies](security.md) instead. Missing or ambiguous evidence gives `unknown`. A [base chain policy](https://wiki.netfilter.org/wiki-nftables/index.php/Configuring_chains) describes the default verdict. Inspect individual allows, provider rules, other network managers and external reachability separately.
- **Report.** The plan lists the ports it will allow. A rootless Docker published port uses an ordinary listener and follows the incoming firewall policy. In the amd64 provider run, both a plain listener and a rootless Docker published port still answered locally after UFW was enabled. Outside IPv4 probes to both ports stopped receiving replies, and both ports remained blocked from outside over IPv4 after reboot. SSH stayed reachable. [Provider results](results/integration.md#provider-server-ssh-firewall-and-tuning)

## Tuning

- **Swap, inspect.** Any entry in `/proc/swaps` means present. Otherwise `/swapfile` and `/etc/systemd/system/swapfile.swap` must both be absent and `/` must have 8 GiB free. An occupied path or too little space is reported as present with the reason.
- **Swap, apply.** Run `mkswap --file --size 4G /swapfile`. The file is opened nonexclusively. Apply re-inspects immediately before the command, leaving a race only with another root process. Create the unit file with `[Swap]`, `What=/swapfile`, `[Install]` and `WantedBy=swap.target`. Run `systemctl enable --now swapfile.swap`. The unit lets swap start at boot without editing `/etc/fstab`.
- **Sysctl.** Create `/etc/sysctl.d/60-pipal-root.conf` with `vm.swappiness = 10` and six zeros: `accept_redirects` and `send_redirects` under `net.ipv4.conf.all` and `net.ipv4.conf.default`, and `accept_redirects` under `net.ipv6.conf.all` and `net.ipv6.conf.default`. Load only this file with `sysctl -e -p`. The `-e` skips keys a host does not have.

## Tailscale

- **Inspect.** While Root's source file is absent, an installed `tailscale` package or the vendor's own `/etc/apt/sources.list.d/tailscale.list` means the host has its own setup: report present and do nothing. Two sources for one repository with different keys would break every `apt-get update`.
- **Apply.** Create `/etc/apt/sources.list.d/pipal-root-tailscale.sources`, a deb822 file for `https://pkgs.tailscale.com/stable/ubuntu`, suite `resolute`, component `main`, with the vendor's public key inline in `Signed-By`. Create `/etc/apt/apt.conf.d/52pipal-root-tailscale` with exactly `Unattended-Upgrade::Origins-Pattern { "site=pkgs.tailscale.com"; };` so stable updates install automatically. Install `tailscale` through the existing package resource.
- **Report.** Root does not enrol the machine. The next step for the operator is `tailscale up --accept-dns=false --accept-routes=false --ssh=false`. Public SSH stays as the recovery path. The vendor's daemon runs as root and listens on UDP port 41641.

## Docker

Docker runs rootless only. The vendor packages ship system units that would start a root daemon during installation, so Root masks them before any Docker package exists.

- **Inspect.** The host has its own Docker if any of the three unit paths holds something other than Root's mask. It also does if a mask is missing and any of these exists: `/usr/bin/docker`, `/usr/bin/containerd`, or the vendor's own `docker.list` or `docker.sources` under `/etc/apt/sources.list.d`. Then every resource reports present and nothing changes.
- **Apply, in order.**
  1. Link `/etc/systemd/system/docker.service`, `docker.socket` and `containerd.service` to `/dev/null`.
  2. Create `/etc/modules-load.d/pipal-root-docker.conf` with `nf_tables`, then run `modprobe nf_tables`. The rootless setup tool refuses to run without that module, and an unprivileged user cannot load it.
  3. Create `/etc/apt/sources.list.d/pipal-root-docker.sources` for `https://download.docker.com/linux/ubuntu`, suite `resolute`, component `stable`, with the vendor's key inline.
  4. Install `docker-ce`, `docker-ce-cli`, `containerd.io`, `docker-buildx-plugin`, `docker-compose-plugin`, `docker-ce-rootless-extras`, `uidmap` and `slirp4netns`. After refreshing the apt lists and before requesting packages, Root verifies that all three mask links still point to `/dev/null`. A missing or changed mask stops the install.
  5. Create the empty file `/var/lib/systemd/linger/<developer>`, so the developer's services keep running after logout and start at boot.
- **Report.** With `docker.rootless = true`, the full apply report reminds the developer to finish setup in their own login. If preparation succeeded and rootless setup is still needed, run `dockerd-rootless-setuptool.sh install`. Review any skipped vendor setup first. The stock build neither checks the developer's rootless setup nor runs the installer. The compact report omits this reminder.
- **Limits.** The `docker` group stays empty. An existing account without a subordinate ID range needs one first. `useradd` adds it for new accounts. Docker packages are not added to automatic updates. CPU set and block I/O limits are not delegated to rootless containers, and Root does not change that.

## Command vectors

Root checks the projected SSH settings with this query.

- `sshd -T -C user=root -o PermitRootLogin=prohibit-password -o PasswordAuthentication=no -o KbdInteractiveAuthentication=no -o X11Forwarding=no`. On the provider server it exited 0 and printed the projected values; a bad value exited 255.

The switches admit these command vectors.

- `systemctl try-reload-or-restart ssh.service`
- `ufw allow PORT/tcp`, with PORT a decimal from 1 to 65535, and `ufw --force enable`
- `mkswap --file --size 4G /swapfile` and `systemctl enable --now swapfile.swap`
- `sysctl -e -p /etc/sysctl.d/60-pipal-root.conf`
- `modprobe nf_tables`

`ufw`, `mkswap`, `sysctl` and `modprobe` live in `/usr/sbin` and are called by absolute path. The sysctl and modules-load files declare their own follow-up commands. The baseline component uses predicates for the other optional commands. Only enabled switches contribute to the [command policy](build-on-root.md#command-admission). Package steps reuse `dpkg-query`, `apt-get --error-on=any update` and the existing install vector.

## How it was verified

On one amd64 provider server, the Docker and Tailscale installation passed, followed by SSH, firewall and tuning checks through a reboot. The design record preserves the observations from the fresh machines, the tests run by hand and the acceptance criteria. [Design record](results/baseline-design.md) · [Recorded runs and remaining coverage](results/README.md)

## References

1. [Canonical Resolute cloud images](https://cloud-images.ubuntu.com/releases/resolute/release/)
2. [Ubuntu OpenSSH service and configuration](https://archive.ubuntu.com/ubuntu/pool/main/o/openssh/openssh-server_10.2p1-2ubuntu3.8_amd64.deb)
3. [Ubuntu UFW status and lock implementation](https://archive.ubuntu.com/ubuntu/pool/main/u/ufw/ufw_0.36.2-9build1_all.deb)
4. [util-linux mkswap source](https://github.com/util-linux/util-linux/blob/v2.41.3/disk-utils/mkswap.c)
5. [procps sysctl manual](https://manpages.ubuntu.com/manpages/resolute/man8/sysctl.8.html)
6. [Tailscale stable source](https://pkgs.tailscale.com/stable/ubuntu/resolute.tailscale-keyring.list) and [public key](https://pkgs.tailscale.com/stable/ubuntu/resolute.asc)
7. [Docker signed Resolute archive](https://download.docker.com/linux/ubuntu/dists/resolute/InRelease) and [public key](https://download.docker.com/linux/ubuntu/gpg)
8. [Docker rootless mode](https://docs.docker.com/engine/security/rootless/)
