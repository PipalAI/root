# Operations and recovery

These notes cover ordinary server operation and the planned Pipal Root lifecycle. See the [roadmap](roadmap.md) for the status of provisioning and backup features.

## Host sizing

Use these figures as starting estimates. Measure disk, memory and CPU under your workload before settling on a size.

| Workload | vCPU | RAM | Disk |
| --- | --- | --- | --- |
| Terminal and coding tools | 2 | 4 GB | 40–80 GB |
| Containers, several agents and databases | 4 | 8–16 GB | 80–160 GB |

Local model inference and large builds can need substantially different hardware. Optional services have their own resource needs.

## Install and upgrade

For a binary built from your own module, follow [Install a custom binary](build-on-root.md#install-a-custom-binary). The instructions below cover the stock release archive.

The [quick start](../README.md#quick-start) shows a first install. Run `install.sh` as root from the unpacked archive. It changes nothing until its checks pass. It needs Ubuntu 26.04 with systemd and a binary for this machine's architecture. Every unpacked file and every parent directory must be root-owned and not group- or world-writable, which rules out `/tmp`. `--dry-run` prints what it would do. It exits 3 on an unsupported platform, 2 for an unknown option or an empty or non-absolute source in `--activate=...`, and 1 for any other refusal.

The stock installer reads the ELF architecture without executing the binary. It cannot check the compiled distribution or release that way. Verify the archive against the trusted checksum for the reviewed Ubuntu build before installation or activation.

The installer copies the release to `/opt/pipal-root/<version>`, points `/opt/pipal-root/current` at it and links `/usr/local/bin/pipal-root` to `/opt/pipal-root/current/bin/pipal-root`. It refuses a different entry at that path.

To upgrade, verify and run the newer release's `install.sh` the same way. It adds the new version, checks that `current` names an installed release, and replaces that link with `mv -Tf`. Earlier version directories stay. A default reinstall of an identical version preserves an existing active selection. The installer refuses a differing version directory. Installed tools keep their versions. [Bumping a pin](workbench.md#bump-a-pin)

To select an already-installed version whose installer supports `--activate`, independently verify its archive and run `./install.sh --activate` as root from that unpacked archive. The installer requires an identical installed copy. Preview the selection with `./install.sh --dry-run --activate`. Use `--activate` to finish an upgrade interrupted after the version directory was published or to reselect an earlier installed version. If the older installer lacks `--activate`, run `./install.sh --activate=/absolute/source` as root from a verified newer unpacked release, with `/absolute/source` pointing to the independently verified older unpacked archive that matches the installed release byte for byte. To apply configuration changes, review `pipal-root plan` and run `pipal-root apply` separately.

## First run

As root, run `pipal-root doctor` and resolve any `fail` finding. Run `init`, read `/etc/pipal-root/config.toml`, then run `plan`. Each plan line names a resource and its state; see [reading a plan](cli.md#plan-and-status). Apply has no rollback, so on a server that already holds data, take a provider snapshot or a backup first. Run `apply`, note the log path it prints, and verify the developer's SSH login before you close the root session.

## First login as the developer

Start a fresh developer login after apply. If you opted into the Bash PATH block, this loads it. Run the first checks in your home directory.

1. `mise install` installs Node 26.15.0, as `~/.config/mise/config.toml` selects. Check the version with `mise exec -- node --version`. This works even with the PATH block off. With it on, a new Bash login also finds `node` directly. If Root preserved an existing mise configuration, check which runtimes it selects first.
2. `nvim` opens the LazyVim starter. The first launch downloads plugins and builds parsers, which needs network access. Let it finish before you quit. If a parser reports `Could not rename temp`, start `nvim` again; the provider run completed the parser checks on its second attempt. `:checkhealth lazy` reports LuaRocks as missing; no seeded plugin needs it.
3. `git config --global --edit` sets the name and email for your commits.
4. With `agents.codex = true`, check `command -v codex` and `codex --version` before signing in yourself with `codex login`. Keep login links and codes out of chat.
5. If Root prepared Docker and rootless setup is still needed, run `dockerd-rootless-setuptool.sh install` as the developer. A preserved vendor configuration needs its own review.

`gh`, `tree-sitter`, `hc` (herdr-core) and `codex` are in `/usr/local/bin`. On the provider server the pinned tools used about 750 MB in `/opt/pipal-root`, mostly Codex (467 MB) and mise (197 MB). Claude Code is a separate [vendor setup](https://code.claude.com/docs/en/setup).

### Reconnect to a coding session

After checking `hc --version`, run the following in an interactive developer login to open a shell named `work` in the projects directory. Use an unused name. If the terminal already exists, skip the first command.

```sh
cd ~/projects && hc run --bg --name work
hc attach work
```

Open a trusted repository in that shell and start your coding agent there. Press Ctrl+backslash to detach. On the next SSH login, use `hc attach work` to resume. `hc ls` lists the running terminals and can start the per-user service. A reboot ends the running shell.

## Daily workflow

Use separate SSH logins for administration and daily work. Log in as root to install Pipal Root and run `apply`. Connect from macOS or Linux as the non-root developer for code, terminals and agents. Pipal Root grants the developer no sudo. Keep provider console or rescue access. When `apply` creates the developer, verify that login from a second terminal before closing the root session. The optional Tailscale switch installs the package and leaves enrolment to you. Keep public SSH for recovery. [Tailscale setup](baseline.md#tailscale)

Use the persistent terminal to keep sessions alive through client disconnects. For jobs that should resume after reboot, configure systemd or another verified process manager. Commit source to version control and push it to a remote you control, or include uncommitted work in backups. Use SSH local forwarding for private web services.

Monitor disk space and security updates, including whether the host needs a reboot. Schedule reboots and OS maintenance explicitly. See the [security rules](security.md) before changing access or network policy.

## Check status

Check the installed build with `pipal-root version`. In a terminal, run `pipal-root status -i`, type `f` and press Enter to see findings. Open a row by number or search with `/mise`. Press Enter on an empty line to go back. Use `r` to refresh and `q` to quit. [All shortcuts](cli.md#interactive-status)

To check just the tools and home files, start with `pipal-root status workbench -i`. Now `r` checks only Workbench. If you opened Workbench from the full report, `r` checks the whole machine.

For automation, check `pipal-root version --json` for the expected build and supported [status selectors](cli.md#version). Use `pipal-root status workbench --exit-code --json` for that component or omit `workbench` for all configured resources. Check `complete` and the scope before reading the [summary](cli.md#json-reports). Exit 10 can mean a previous operation failed even when the current checks pass. Review unmet prerequisites even on exit 0.

## Inspect a named operation

Use the installed binary in the developer session. Check `version` for the expected extra components. The stock build has no named operations. In the [webapp example](build-on-root.md#webapp-walkthrough), the following commands show the list, one declaration and the complete machine-readable catalog.

```sh
webapp-root operations
webapp-root operations webapp/echo
webapp-root operations --json
```

Discovery reads the compiled declarations without loading configuration, evaluating guards, invoking scripts or recording an attempt. Older builds may only support `run --help`.

On the target, `webapp-root status webapp/echo -i` opens the operation guide and its status. For a structured report, use `webapp-root status webapp/echo --exit-code --json`. Check that `complete` is true and both `selector` and the one resource ID are `webapp/echo`. If the operation declares a probe, read `check` separately from `last`. A healthy probe can coexist with a failed attempt. On [older builds](cli.md#version) without script selection, find the same ID in full status.

Read the body effect, execution identity, input and output notes, prerequisites and verification steps. Treat `unknown` as unresolved and check the component guide or source. The author supplies these notes. A `read-only` effect applies to the script body alone.

Every [run](cli.md#run) requires a root caller, even when the script runs as the developer. Once it passes preflight and takes the lock, Root logs the run and records the attempt before checking the installed script. The child receives the original streams. Get authorization for the exact operation and protect any sensitive streams before invoking it. Afterward, check the exit code and verify the result as documented. A failed or incomplete attempt can leave partial changes. Inspect the current state before retrying.

## Upgrade one Workbench tool

Preview the latest stable release, then run the confirmed command in a root administration session. This works without a new Root binary. Omit `--latest` from both commands to select the compiled pin.

```sh
pipal-root upgrade codex --latest
pipal-root upgrade codex --latest --yes
```

Check `command -v codex` and `codex --version` in the developer session. A user installation earlier on PATH can hide `/usr/local/bin/codex`. An ordinary apply preserves existing tools. The [upgrade command](cli.md#upgrade) accepts one enabled Workbench tool and leaves the previous release on disk.

If an upgrade fails, inspect the launcher with `readlink /usr/local/bin/codex` before retrying. A failed download or checksum leaves the old link in place. An interruption after publication can leave a new directory with no launcher. Confirm that it is unused and move it aside before retrying. Root refuses to reuse an occupied directory, replace a foreign link or downgrade a newer release.

### Restore the previous Codex launcher

If the new executable has a regression, use the two exact paths printed by the completed upgrade. Set `previous` to its source and `current` to its destination. Inspect both with `namei -l`. Proceed only with the original trusted release trees under `/opt/pipal-root`, owned by root and writable only by root. Check the older executable's version as the developer. This manual switch affects new invocations and leaves both trees in place.

In a root Bash session, substitute the actual paths before running this example.

```bash
previous=/opt/pipal-root/codex-0.175.0/bin/codex
current=/opt/pipal-root/codex-0.177.3/bin/codex
(
  set -eu
  flock -n 9
  cd /usr/local/bin
  test "$(readlink codex)" = "$current"
  test "$(realpath -e "$previous")" = "$previous"
  test "$(stat -c '%u:%g:%a:%h' "$previous")" = 0:0:755:1
  stage=$(mktemp -d .codex-switch.XXXXXXXX)
  ln -s "$previous" "$stage/codex"
  mv -T "$stage/codex" codex
  rmdir "$stage"
) 9</var/lib/pipal-root/lock
```

Check `codex --version` as the developer afterwards. To return to the retained newer release, verify the same paths and swap the assignments. The switch leaves application data and running processes alone.

## Verify developer SSH access

Keep the current root session and rescue access open. The [account check](architecture.md#account-and-core) gives a manual SSH setup step when it cannot seed a new account or confirm that an existing account's default key file is nonempty. That file check alone does not establish that sshd uses the file or that the intended key works.

1. From the root session, identify the intended developer's effective sshd settings for the second connection. Use the actual user, source address and host context. If the effective file source is nonstandard, confirm its expanded path, ownership and access policy before editing. If the path is unknown, resolve it first. For command-only access, use the administrator's existing key enrollment process. Writing to the standard file only helps when sshd reads it.
2. Choose the public key for the client you intend to use. From the root session, add only that public key to the confirmed developer source. Preserve all existing entries and restrictions. For the standard developer-owned path, create `.ssh` with mode 0700 when needed and keep `authorized_keys` at 0600. Stop if the path traverses a symlink or ownership is unexpected. For a nonstandard source, retain the ownership and modes its access policy requires.
3. In a second client terminal, run `ssh -o IdentitiesOnly=yes -i KEY dev@example.com`, replacing `KEY` with the local private-key path and using the configured account, host and port. Check the account with `id -un` in that session. Close the original root session only after the developer login works. If it fails, keep root open and review the effective developer settings and the chosen key source.

## Apply the host baseline

- `baseline.ssh` checks the current root SSH settings and requires a qualifying root key before changing the policy. It adds an sshd drop-in with `PermitRootLogin prohibit-password`, `PasswordAuthentication no`, `KbdInteractiveAuthentication no` and `X11Forwarding no`. [SSH design](baseline.md#ssh)
- `baseline.firewall` checks defaults, saved rules and SSH ports before enabling UFW. It preserves an enabled firewall. Resolve a `waiting` result before continuing, even if the command exited successfully. [Firewall design](baseline.md#firewall)
- `baseline.tuning` creates and enables a 4 GiB swap file when swap is absent and the host meets the space and path checks. It sets `vm.swappiness` to `10` and turns off six IPv4 and IPv6 redirect settings. [Tuning design](baseline.md#tuning)

Before applying SSH or firewall changes, review the plan and keep the current root session and provider console or rescue access open. After apply, test a fresh root key login from a second terminal before closing the original session. With UFW enabled, verify the expected access to web services from outside the host. The provider run kept TCP 22 reachable. A plain listener and a rootless Docker published port answered locally, and outside IPv4 probes to both ports went unanswered. [Provider results](results/integration.md#provider-server-ssh-firewall-and-tuning)

### Undo the SSH change

To undo the SSH change from the retained root session, first verify that `/etc/ssh/sshd_config.d/10-pipal-root.conf` is the drop-in created by this apply. Then run the undo printed in the plan:

```sh
rm /etc/ssh/sshd_config.d/10-pipal-root.conf && systemctl try-reload-or-restart ssh
```

Check the effective SSH policy and test another fresh key login. This removes only the Pipal Root SSH drop-in. The provider run restored the pre-run policy, which already disabled password and keyboard-interactive authentication. With `baseline.ssh` still on and its prerequisites met, the next plan will show the drop-in as pending. Turn that switch off before another apply if you want to keep the restored policy. [Provider results](results/integration.md#provider-server-ssh-firewall-and-tuning)

## Reboot and verify

Schedule the reboot yourself and keep console or rescue access available. A pending kernel upgrade can take effect on reboot. Running terminal sessions and manually started listeners end at reboot. Restart any listeners you still need and verify their exposure from outside the host.

After reboot, use a fresh SSH session to run `pipal-root status --exit-code`, `pipal-root doctor` and `systemctl --failed`. Check the active SSH and UFW policies, swap and sysctl settings. The amd64 provider run kept all four settings, the Docker masks and `nf_tables`. Rootless Docker was active before the developer logged in, and `tailscaled` was active and logged out. Status showed no pending resources, doctor passed all 11 checks, and there were no failed units. [Provider reboot results](results/integration.md#provider-server-ssh-firewall-and-tuning)

## Backups and migration (planned)

Include desired configuration and dependency versions, repositories and uncommitted work, application and volume data, supported agent session state, and database-consistent dumps. Keep necessary credentials in a separately controlled, encrypted backup strategy. Version control covers tracked source. Uncommitted files and database state need their own backups.

Use application-consistent exports or dumps. A blind copy of a live database can miss writes. Encrypt off-host backups with restic or an equivalent tool, protect the repository credentials and recovery key, define retention, and test restore on another VM. Complete a restore drill on a fresh host before enabling scheduled backups. Pruning or deleting repository data requires an explicit retention policy and approval. Host snapshots can supplement off-host backups. A configuration rebuild recreates the environment. Application data needs a separate restore.

Follow this migration sequence once the lifecycle tools are available.

1. Create a fresh target on a validated platform and verify root SSH access.
2. Verify and install the same Pipal Root release and review and apply the validated configuration as root. Verify developer access in a second terminal before closing the root session.
3. Restore data into stopped services or a staging target. Check integrity and permissions before starting services.
4. Start and test the services. Switch DNS or private access only with explicit approval.
5. Keep the old host until the cutover is successful and retention requirements are met.

## Failure recovery

Keep an independent SSH session and console or rescue access before network changes. Read the [security limits](security.md#what-it-does-not-protect-against) first.

### Logs and the lock

Each apply that reaches the log step prints `Command log: PATH`, even when nothing is pending. Logs are root:root `0640` files in `/var/lib/pipal-root/logs`, named by UTC start time. `ls -t /var/lib/pipal-root/logs` lists the newest first. A log lists the commands apply ran, one per line, without their output. The terminal shows the error. Apply keeps every log. Delete old ones by hand. [Log contents](security.md#command-log-and-output)

`/var/lib/pipal-root/lock` is an empty file. Leave it in place: deleting it while apply runs would let a second apply start. The lock is released when the apply, confirmed upgrade or named run holding it exits.

### When a command stops

| Exit | Message includes | What to do |
| --- | --- | --- |
| 2 | `Cannot read the configuration` | Run `pipal-root init`, or pass a readable `--config` path |
| 2 | A key name, such as `machine.developer:` | Fix every listed key. All problems are listed at once |
| 3 | `Unsupported platform` | Nothing changed. Use Ubuntu 26.04 on amd64 with systemd, or add `--allow-experimental-platform` on arm64 |
| 4 | `Another apply, upgrade or run holds the lock` | Wait for the command holding the lock to finish, then retry |
| 1 | `apply requires the root administration session` | Run apply as root |
| 1 | `apply requires an installed executable` | Install with `install.sh`. Do not run apply from a checkout, `go run` or a home directory |
| 1 | `untrusted configuration:` | The message names a path. Make it `root:root` and remove group and world write access |
| 1 | `confirmation requires a terminal` | Use an interactive SSH session, or review `plan` and run `apply --yes` |
| 1 | `developer account NAME is missing` | Create the account, or set `machine.create_developer = true` |
| 1 | `the proposed home is occupied` | `/home/NAME` exists without the account. Move it aside or choose another name |
| 1 | `apt-get update failed`, `apt-get install failed` | Read the `E:` lines. Fix the source, network or lock, then run again |
| 1 | `cannot establish installed state` | Repair what `dpkg --audit` reports |
| 1 | `incomplete or unsafe managed installation at DIR` | A tool directory lacks its launcher. Remove DIR, then run again |
| 1 | `~/.bashrc edit stopped` | As the developer, check `~/.bashrc`, then remove the named staging directory |

`doctor` exits 1 when a finding fails; its message says what to fix. All codes are in the [CLI reference](cli.md#exit-codes).

### Run apply again

Each apply inspects the machine, shows finished items as `present` and retries pending work. Fix the cause, run `plan`, then `apply`. If a package step was interrupted, check the Apt and dpkg finding in `doctor` first.

Some partial changes need manual recovery. A partly seeded `~/.config/nvim` counts as present. Inspect it and move it aside before applying again to reseed it. If key seeding failed after account creation, add the key by hand as the plan describes. Keep the original SSH session open until developer access is verified. If an owned file was published before a follow-up failed, fix the cause and run the reported remaining commands as root in order. [Failure table](architecture.md#failure-and-recovery)

For a faulty release, follow its version-specific recovery procedure. To select an earlier installed Pipal Root version, use the activation steps under [Install and upgrade](#install-and-upgrade). Package downgrades and whole-machine rollback can be unsafe. Database schema reversals and replacing current data with older snapshots must never happen silently. Verify the recovery procedure and its data impact before relying on it.

## Remove by hand

There is no remove command. Run these steps as root, in order, and skip anything you want to keep. They follow the paths in the code; the project's tests do not run them.

1. **Developer home.** As the developer, delete the lines from `# >>> pipal-root PATH >>>` to `# <<< pipal-root PATH <<<` in `~/.bashrc`. Remove `~/.codex/AGENTS.md`, `~/.config/mise/config.toml` and `~/.config/nvim` only if you have not made them your own. `~/projects` holds your work.
2. **Tools.** Check that each launcher points into `/opt/pipal-root`, then remove the links and directories. Leave out `codex` if it was not installed.

   ```sh
   ls -l /usr/local/bin/mise /usr/local/bin/tree-sitter /usr/local/bin/gh /usr/local/bin/hc /usr/local/bin/codex
   rm /usr/local/bin/mise /usr/local/bin/tree-sitter /usr/local/bin/gh /usr/local/bin/hc /usr/local/bin/codex
   rm -r /opt/pipal-root/mise-2026.12.6 /opt/pipal-root/tree-sitter-0.27.2 /opt/pipal-root/gh-2.106.1 \
     /opt/pipal-root/herdr-core-0.1.23 /opt/pipal-root/codex-0.175.0
   ```

3. **fd link.** If `readlink /usr/local/bin/fd` prints `/usr/bin/fdfind`, run `rm /usr/local/bin/fd`.
4. **Packages.** `grep -h '"apt-get" "install"' /var/lib/pipal-root/logs/*.log` shows the packages apply requested. Apt may have added dependencies. Remove only what nothing else needs, with `apt-get remove NAME`.
5. **Account.** `userdel dev` removes the account and keeps `/home/dev`. **`userdel --remove dev` also deletes `/home/dev`, including repositories and uncommitted work.** Back it up first. `getent group dev` shows a leftover group.
6. **Configuration and logs.** `rm -r /etc/pipal-root /var/lib/pipal-root`.
7. **Pipal Root.** Check that `readlink /usr/local/bin/pipal-root` prints `/opt/pipal-root/current/bin/pipal-root`, then run `rm /usr/local/bin/pipal-root`. Remove `/opt/pipal-root/current` and each version directory, such as `/opt/pipal-root/<version>`, then `rmdir /opt/pipal-root`.

## What Pipal Root leaves to you

You choose whether to enable the SSH, firewall and tuning switches and verify access after apply. Tailscale enrolment and rootless Docker setup in the developer login are manual. You manage security updates and reboots, backups, disk space, runtimes beyond the seeded Node, sign-ins, Git identity, package upgrades, and removal of old releases and logs. `doctor` reports the host checks it knows. [Roadmap](roadmap.md)
