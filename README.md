<picture>
  <source media="(prefers-color-scheme: dark)" srcset="branding/svg/lockup-dark.svg">
  <img src="branding/svg/lockup-light.svg" alt="Pipal Root" width="420">
</picture>

# Pipal Root

**Your machine. Always on.**

Pipal takes its name from the [*peepal*](https://en.wikipedia.org/wiki/Ficus_religiosa) (पीपल), the Hindi name for the sacred fig tree. Root is the part of that tree you never see. Roots hold the trunk up and feed every branch. A development server does that for your work. It holds the repositories, the terminal sessions and the jobs that keep running after you disconnect, and every other machine you use is a window onto it.

The name is also the first thing a new server says to you: `root@machine`. Root's first job is to get you out of that account. It creates a developer with no sudo, and from then on the machine has two doors. Root administers. The developer works.

Pipal Root is one static binary for a fresh Ubuntu Server 26.04 LTS machine. You describe the machine in a short TOML file. `plan` shows what would change. `apply` makes the changes you approve. `doctor` checks the host's health. `status` shows how the machine compares with your configuration. Root needs no Pipal account, sends no telemetry and leaves no resident process of its own.

```text
$ pipal-root plan
account
  pending  account/user-account:dev  Create dev with a private primary group, a locked password and /bin/bash. Copy plain root SSH keys into the new developer's default authorized_keys (1 ssh-ed25519). Test a second SSH login.
core
  pending  core/apt-packages:tools  Refresh apt lists and request missing packages: jq, ripgrep, fd-find, fzf, neovim, gcc, g++, make. Apt resolves dependencies and refuses any package removal.
  pending  core/symlink:/usr/local/bin/fd  Link /usr/local/bin/fd to /usr/bin/fdfind.
workbench
  pending  workbench/tool:mise  Install mise 2026.12.6 (amd64) in /opt/pipal-root/mise-2026.12.6 and link /usr/local/bin/mise.
           https://github.com/jdx/mise/releases/download/v2026.12.6/mise-v2026.12.6-linux-x64
           SHA-256 78c52668fc94bc7e4b82a902f9a192f80296edd7a04990c4ff4da47d174ccdef
…
  pending  workbench/home:projects  Create ~/projects after the developer account exists.
…
26 pending.
```

That is a first plan, shortened. Root is pre-release: there is nothing to download yet, and you build it from a checkout. [Status](#status)

## Ask an agent

Point Codex or Claude Code at this checkout and name the machine. The [operator skill](.agents/skills/pipal-root/SKILL.md) works with the installed binary in an authorized session. Use `$pipal-root` in Codex or `/pipal-root` in Claude Code. [Use the skill from other projects](docs/workbench.md#publication-and-setup)

| Ask | What the agent checks |
| --- | --- |
| “Is this machine healthy?” | `doctor --json` for host health and `status --exit-code --json` for drift, live checks and failed attempts |
| “What would apply change?” | `plan --exit-code --json` for pending work, replacements and access changes |
| “What can this build run?” | `operations --json` for compiled operations. The stock list is empty |
| “Is a newer Codex available?” | `upgrade codex --latest` for a preview |

The public checkout keeps live inspections read-only. The developer can inspect and preview. Use your own operator instructions and an authorized administration session for explicitly requested changes. Even a named operation that only prints a report records an attempt.

For your own machines, [copy the private repository starter](examples/personal/README.md). Test two builds locally before connecting. The development box uses the ordinary entry point. The server checks an [owner-provisioned machine claim](examples/personal/README.md#bind-the-server) before inspecting or changing a host. Always verify the SSH destination independently.

## Opinions

Root is opinionated on purpose. It does not try to fit every server. It tries to be one good answer for a personal one.

- **Two doors.** Root administers. The developer works. Root grants no sudo and leaves an existing account's privileges alone.
- **Plan, ask, log.** Apply shows the plan first. Pending changes wait for your yes, at the prompt or with `--yes`. Apply then logs the commands it runs.
- **Keep what is already there.** The built-ins create what is missing and leave existing files alone. Apt may not remove a package. The two edits to existing files, the Bash PATH block and UFW's own rules, each need a switch and appear in the plan.
- **Keys only.** The SSH switch turns off password logins, and only when root already has a key in place. The firewall switch allows the SSH ports first, then enables UFW with incoming connections denied by default.
- **Pin and verify.** Setup uses the version and SHA-256 in the source. An explicit `upgrade --latest` looks up a release and digest from the publisher. Apt verifies packages against signed repository metadata. Nothing is piped into a shell.
- **Containers without a root daemon.** Root masks the system units before installing Docker. The developer finishes the rootless setup.
- **A private network is a wire.** The Tailscale switch installs the package from the vendor's signed apt source and does not join the machine. Joining is your command, and public SSH stays as the way back in.
- **Terminal first.** Bash, Neovim with the LazyVim starter, ripgrep, fd, fzf, jq, Git, and `hc` as the persistent terminal.
- **Name the next human step.** Sign-ins and identities are yours. Apply ends with the exact commands to run.
- **Show the evidence.** A feature is called working only when a test or a recorded run shows it.

[All fifteen, with their limits](docs/product.md#opinions)

## What apply puts on the machine

`apply` shows the plan, asks for confirmation when changes are pending, then checks each pending item again before changing it. Its built-in components run in this order.

| Component | What it puts on the machine |
| --- | --- |
| **account** | When the developer account is missing and `machine.create_developer = true`, Root creates it with a home under `/home`, a private group, a locked password and `/bin/bash`. During creation it copies qualifying plain public keys from root's configured `authorized_keys` or `authorized_keys2`. Existing accounts keep their keys and privileges. [Key rules](docs/security.md#initial-ssh-keys) |
| **core** | Any missing Ubuntu packages from `git`, `curl`, `ca-certificates`, `jq`, `unzip`, `ripgrep`, `fd-find`, `fzf`, `neovim`, `gcc`, `g++` and `make`, and a link from `/usr/local/bin/fd` to `/usr/bin/fdfind` when that path is free. |
| **workbench** | Pinned, checksum-verified mise, Tree-sitter CLI, GitHub CLI (`gh`) and herdr-core (`hc`) under `/opt/pipal-root`, with launchers in `/usr/local/bin`, and Codex when `agents.codex = true`. In the developer's home: `~/projects`, `~/.local/bin`, `~/.config`, a mise config that selects Node, the LazyVim starter in `~/.config/nvim` and, with Codex, `~/.codex/AGENTS.md`. [Pins and home items](docs/workbench.md) |
| **baseline** | Four switches. `ssh` adds an sshd drop-in with `PermitRootLogin prohibit-password` and turns off password authentication, keyboard-interactive authentication and X11 forwarding in that file. `firewall` allows the detected SSH ports before enabling UFW and leaves an enabled firewall alone. `tuning` adds a sysctl file for swappiness and redirects. It adds 4 GiB of swap when none is active, the paths are free and `/` has at least 8 GiB available. `tailscale` adds the vendor's apt source and update origin and installs the package. Joining stays manual. [Design](docs/baseline.md) |
| **docker** | When `docker.rootless = true`, Root masks the system Docker and containerd units before installing Docker from its signed apt source. It enables lingering so the developer's services can outlive a logout. The developer finishes with `dockerd-rootless-setuptool.sh install`. [Design](docs/baseline.md#docker) |

`init` writes a starting configuration with SSH, the firewall, tuning, rootless Docker, Codex and the PATH block turned on, and Tailscale off. Read it before you apply. A switch you omit stays off. The Docker and Tailscale switches skip installations they recognize as the host's own.

Two switches can edit existing configuration files. With `shell.path_block`, apply adds a marked block to the top of a suitable developer-owned `~/.bashrc` and publishes the edit with mode `0600`. With `baseline.firewall`, UFW writes its own rule and state files. DNS, sudoers and group membership of existing accounts stay under operator control. For Claude Code, use the [vendor setup](https://code.claude.com/docs/en/setup).

## Status

Pipal Root is pre-release (`0.1.0-dev`). Until the first public release, build the archive from a checkout and use the offline installer it contains.

Core and Workbench have passed in disposable local guests on amd64 and arm64. On one amd64 provider server every built-in has run, and the SSH, firewall and tuning switches held through a reboot. A second provider, vendor sign-ins and an upgrade between releases are not proven yet. [What is proven](docs/results/README.md)

The supported platform is Ubuntu Server 26.04 LTS on amd64. Installation and commands that write to the host require systemd as PID 1. Arm64 is experimental. Pass `--allow-experimental-platform` to the installer and each platform-gated command on arm64. The platform gate exits 3 on unsupported hosts. Help, `version`, `operations` and `init --print` work without that gate.

## Quick start

You need a new Ubuntu Server 26.04 machine, root SSH access by key, and console or rescue access from your provider. On your local machine you need Go 1.27 or newer and a checkout you trust. The examples use an amd64 server at `203.0.113.10` and `dev` for the developer. Verify the SSH host key through an independent trusted channel before transferring files. This walkthrough installs the stock build, which needs no machine claim.

1. Build both release archives. Keep the checksums the command prints.

   ```sh
   go run ./packaging/build-release.go -out dist
   ```

2. Copy the archive for the server's architecture into a new root-only directory.

   ```sh
   ssh root@203.0.113.10 'install -d -m 0700 /root/pipal-root-release'
   scp dist/pipal-root-0.1.0-dev-linux-amd64.tar.gz root@203.0.113.10:/root/pipal-root-release/
   ```

3. As root on the server, compare the archive's checksum with the one printed in step 1. A checksum file copied next to the archive proves nothing on its own. Then unpack, preview and install.

   ```sh
   cd /root/pipal-root-release
   sha256sum pipal-root-0.1.0-dev-linux-amd64.tar.gz
   tar -xzf pipal-root-0.1.0-dev-linux-amd64.tar.gz
   cd pipal-root-0.1.0-dev-linux-amd64
   ./install.sh --dry-run
   ./install.sh
   ```

4. Create the configuration, read it, then plan and apply.

   ```sh
   pipal-root init --developer dev
   cat /etc/pipal-root/config.toml
   pipal-root plan
   pipal-root apply
   ```

   Keep `create_developer = true` only if you want apply to create the account. Apply has no rollback, so on a server that already holds data, take a provider snapshot or a backup first. [Configuration](docs/cli.md#configuration)

5. Keep the root session open. From a second local terminal, log in as the developer with the key you intend to use.

   ```sh
   ssh dev@203.0.113.10 id -un
   ```

   Keep the original session open until this prints `dev`. If apply changed SSH or the firewall, verify a fresh root key login too. [Verify developer SSH access](docs/operations.md#verify-developer-ssh-access) · [Verify the host baseline](docs/operations.md#apply-the-host-baseline)

## First login as the developer

Apply ends by listing these steps. If apply added the PATH block, start a new Bash login so it takes effect.

```sh
mise install                 # install Node from ~/.config/mise/config.toml
nvim                         # first launch downloads the LazyVim plugins
git config --global --edit   # set your Git identity
codex login                  # only when Codex is enabled
dockerd-rootless-setuptool.sh install   # only when rootless Docker is enabled
```

[What to expect on first login](docs/operations.md#first-login-as-the-developer)

## Upgrade a Workbench tool

Preview the latest stable Codex release with `pipal-root upgrade codex --latest`. Run `pipal-root upgrade codex --latest --yes` as root to verify and switch the launcher without rebuilding Root. The previous release stays available. Omit `--latest` to target the compiled pin. Ordinary apply leaves existing launchers in place. [Supported tools and checks](docs/cli.md#upgrade)

## Make it yours

The built-ins are fixed. Root loads no runtime plugins, and the configuration runs no scripts or hooks. To add your own packages, files, services and scripts, write a small Go module that imports Root and compile your own binary. It runs the built-ins first, then your components, through the same plan, apply and status. Your scripts are compiled into the binary, installed as root-owned files and run as fixed commands. Use `operations` to list the compiled operations and `operations COMPONENT/NAME` for details. `status` reports the checks you declare and the latest attempt for each named operation. [Build on Root](docs/build-on-root.md) · [Recipes](docs/recipes.md) · [Webapp](examples/webapp) · [Discourse](examples/discourse)

An optional component can report `waiting` when it needs a separate step. Waiting alone leaves `plan --exit-code` and `status --exit-code` at 0. For example, the [GitHub App recipe](recipes/githubapp/README.md) waits for a developer credential before setting up a checkout. Review the reason and plan again after the prerequisite is met.

Custom builds default to `pipal-root`. If the stock launcher is already installed, [choose another command name at build time](docs/build-on-root.md#choose-the-command-name) and leave the launcher in place. Both builds share the same configuration and state.

`pipal-root secret NAME` stores or rotates a root-only file from standard input, so a token stays out of the configuration, the command line and the logs. [Secret command](docs/cli.md#secret)

## What Root leaves to you

Root sets a machine up and tells you its state. Running the machine stays with you.

- **Undo.** Apply has no rollback, and there is no remove command. [Manual removal steps](docs/operations.md#remove-by-hand).
- **Reboots and updates.** Ubuntu handles unattended security updates. `doctor` checks the update settings and reports whether the host has requested a reboot. When to reboot is your decision.
- **Backups.** Root does not back anything up yet. Push your work to a remote you control, or include it in your own backups.
- **Sign-ins.** Git identity, the Codex sign-in, the rootless Docker setup and joining Tailscale are yours. Apply prints the steps for your configuration.

[Everything that stays with you](docs/operations.md#what-pipal-root-leaves-to-you)

## Documentation

- **Use it.** [Operations and recovery](docs/operations.md) · [CLI and configuration](docs/cli.md)
- **Understand it.** [Product and scope](docs/product.md) · [Security and trust](docs/security.md) · [Code tour](docs/code-tour.md) · [Architecture](docs/architecture.md) · [Decisions](docs/decisions.md)
- **The parts.** [Workbench pins](docs/workbench.md) · [Host baseline, private access and containers](docs/baseline.md) · [Build on Root](docs/build-on-root.md)
- **The project.** [Roadmap](docs/roadmap.md) · [Testing and release](docs/testing.md) · [What is proven](docs/results/README.md) · [Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md) · [Identity](branding/BRAND.md)

## Develop

Run `go test ./...` from a checkout. The CLI builds on macOS. Provisioning unit tests use a fake system. Integration scenarios run only in disposable Ubuntu guests. [Contributing](CONTRIBUTING.md) · [Repository guidelines](AGENTS.md)
