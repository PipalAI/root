<picture>
  <source media="(prefers-color-scheme: dark)" srcset="branding/svg/lockup-dark.svg">
  <img src="branding/svg/lockup-light.svg" alt="Pipal Root" width="420">
</picture>

# Pipal Root

> **Deprecated.** Development continues in [Starbay Outpost](https://github.com/starbayhq/outpost). Visit [the Outpost website](https://outpost.starbayhq.com/) or read [Outpost’s Handbook](https://outpost.starbayhq.com/handbook/). The instructions below describe Pipal Root.

**Your machine. Always on.**

Point your coding agent at this repository and tell it what you want to do on your Ubuntu server. Pipal Root gives it a way to set up a development environment, check a running machine and upgrade individual tools. You choose the server and approve changes in chat.

Root is one static Go binary. Your projects and tools live on the server. A terminal session in herdr-core (`hc`) survives an SSH disconnect, so you can close your laptop and pick up the same shell later. A reboot ends that shell.

[Try it locally](#try-a-coding-box-locally) · [Website](https://root.pipalai.org/) · [Agent guide](https://root.pipalai.org/docs/agents/) · [Install from source](#quick-start) · [CLI reference](docs/cli.md) · [Test results](docs/results/README.md)

## Try a coding box locally

From this checkout with Go 1.27 or newer, run a first setup on an in-memory Ubuntu server. You need no VPS, SSH key or administrator access.

```sh
go -C examples/personal test -mod=readonly -count=1 -v -run '^TestCodingBox$' .
```

The [example configuration](examples/personal/coding-box.toml) selects a new `dev` account, Codex and a Bash PATH block. The plan shows tools, project directories and files, including the Node configuration. The test applies each build’s reviewed plan to an in-memory host, checks that the developer received a login key and verifies the next plan and status as root. The server build also demonstrates how the developer sees a check that needs root. All package, account and file changes are simulated. To use these choices on a real host, [prepare a private copy](examples/personal/README.md#copy-and-test-locally) and review that host's own plan.

## Ask an agent

Start with Codex or Claude Code on your computer. You can ask for a proposal before you rent a server.

> Use https://github.com/PipalAI/root to prepare a coding box with Codex, Git, Node.js and a terminal I can reconnect to. Start from the personal starter's coding-box.toml with a new dev account. Build and test it locally. Show me the proposed access and shell changes, then wait for approval before connecting.

1. **Prepare locally.** The agent follows [AGENTS.md](AGENTS.md), reuses your private machine repository or copies the [personal starter](examples/personal/README.md), and builds your chosen configuration with Go 1.27 or newer. It can do this without server access.
2. **Approve installation.** Choose a fresh Ubuntu Server 26.04 LTS machine on amd64 with systemd. Keep console or rescue access and verify the SSH host key independently. With your approval and root SSH access by key, the agent installs the verified binary and configuration, then reads the live plan.
3. **Review the plan.** Check the account, SSH key counts, tools, network changes and any file replacements. If you approve, the agent applies that plan, repeats the checks and verifies a fresh developer login before closing the administration session. You handle personal sign-ins. Keep credentials out of chat.

For a machine you already manage, open your private checkout or use the [operator skill](.agents/skills/pipal-root/SKILL.md) with the installed binary. In the checkout, invoke it with `$pipal-root` in Codex or `/pipal-root` in Claude Code. You can also [link the skill from other projects](docs/workbench.md#publication-and-setup). The public checkout limits live work to inspection. Your [private instructions](examples/personal/AGENTS.md) identify the machines and govern changes.

| Try asking | What the agent can check |
| --- | --- |
| “Check my servers. Tell me what needs attention on each and what you couldn't verify.” | Host health, reboot requests, configuration drift and checks that need more access |
| “Why is the plan clean but status still needs attention?” | Current service checks, unavailable probes and the last recorded operation attempt |
| “Is there a newer Codex? Preview the upgrade only.” | The installed launcher and the latest stable release from the publisher |
| “Prepare the Discourse build locally. Show me what it adds.” | [Three recipes](examples/discourse/README.md) for the user manager, rootless Docker and the `dv` CLI |

## Choose a starting point

| Start with | What you get |
| --- | --- |
| [Personal starter](examples/personal/README.md) | Both builds include the five built-ins and a workspace. The `server` build also requires a [machine claim](docs/build-on-root.md#bind-a-build-to-a-machine) and starts the developer's systemd manager without a login. The `dev` build needs no claim. The [sample configuration](examples/personal/config.toml) leaves optional switches off. For a new account, set `create_developer = true` under `[machine]`. |
| [Stock CLI](#quick-start) | The five built-in components. `pipal-root init` writes a [configuration](examples/minimal.toml) that enables Codex, the Bash PATH block, key-only SSH, UFW, tuning and rootless Docker. It enables account creation if the chosen account is missing. Tailscale stays off. |

Both paths use the same engine. A switch you omit stays off. To use a private build on another computer, [pin Root to a reviewed commit](examples/personal/README.md#use-the-private-copy-on-another-computer).

## Use the CLI

Check the installed build with `pipal-root version`. On a configured machine, run `pipal-root status -i` in a terminal to [browse status](docs/cli.md#interactive-status). Type `f` and press Enter to see findings, or open a component by number. Use `q` and Enter to quit.

For a quick check, try `pipal-root status workbench`. Agents can read these reports directly with `--json`.

| Command | What it tells you |
| --- | --- |
| `pipal-root version --json` | Release, extra components, target platform and supported status selectors, all offline |
| `pipal-root doctor --json` | Host health, including firewall policies, memory pressure and failed units. Add `--updates` for pending packages in local APT lists |
| `pipal-root plan --exit-code --json` | What apply would change, including replacements |
| `pipal-root status --exit-code --json` | All configured resources, current checks and previous operation attempts |
| `pipal-root status workbench --exit-code --json` | Just the Workbench tools and home files |
| `pipal-root status COMPONENT/NAME --exit-code --json` | One setup, check or operation in a custom build |
| `pipal-root operations --json` | Available operations, who runs them, their effects, inputs and verification steps. The stock list is empty. |

Omit `--json` for text. With `--exit-code`, 10 means pending work or, for status, a check or attempt that needs attention. The status summary and exit code cover only the resources you asked about. Review `waiting` even on exit 0. [Reading JSON reports](docs/cli.md#json-reports) · [Older builds](docs/cli.md#version)

A complete, trusted root plan with pending changes includes a `plan_id`. For an approved noninteractive change, the agent keeps that ID and uses `pipal-root apply --yes --expect-plan ID`. Root refuses a different build, parsed configuration or set of pending changes. On refusal, review a fresh plan. [What the ID covers](docs/cli.md#apply)

For approval limited to managed files, check `files_only_eligible: true`, review every path and use `pipal-root apply --files-only --yes --expect-plan ID`. A mixed plan is refused. Checks still run. If one fails, setup stays blocked and already published files remain.

## What apply puts on the machine

Apply checks each pending item again before changing it. Built-ins run in this order.

| Component | What it does |
| --- | --- |
| **account** | With `machine.create_developer = true`, creates a missing developer with a private group, Bash, a locked password and [eligible public keys](docs/security.md#initial-ssh-keys) from root. Grants no sudo. Preserves existing accounts. |
| **core** | Installs missing Ubuntu packages including Git, curl, jq, ripgrep, fd, fzf, Neovim, GCC, G++ and Make. |
| **workbench** | Installs pinned, checksum-verified mise, Tree-sitter CLI, GitHub CLI, herdr-core and optional Codex. Creates missing home items including `~/projects`, a mise configuration for Node and the LazyVim starter. [Tools and pins](docs/workbench.md) |
| **baseline** | Offers separate switches for key-only SSH, UFW with detected SSH ports allowed, kernel and swap tuning, and Tailscale installation. You choose when to join the network. [Host settings](docs/baseline.md) |
| **docker** | With `docker.rootless = true`, prepares rootless Docker with the system daemons disabled and enables lingering. Finish setup in the developer session. [Docker](docs/baseline.md#docker) |

The built-ins preserve existing configuration files except for two opt-in edits. The PATH block updates a suitable developer-owned `~/.bashrc`. UFW writes its own rule and state files. [Defaults and limits](docs/product.md#opinions)

## Status

Pipal Root `0.1.0-dev` is a pre-release. Build from a reviewed checkout. Ubuntu Server 26.04 LTS on amd64 is the supported target. Arm64 is experimental and needs `--allow-experimental-platform` on the installer and platform-gated commands. [Platform details](docs/architecture.md#platform-gate)

In a [disposable amd64 VM](docs/results/2026-12-14-personal.md), a fresh agent prepared the personal server build and installed it with operator approval. All 15 planned resources were present after apply and again after reboot. The developer reconnected to the same shell after logout. The user manager started before login on the next boot.

The [provider tests](docs/results/README.md) cover the built-ins on one amd64 server. A second provider, vendor sign-ins and upgrades between supported releases remain unverified.

## Quick start

This walkthrough installs the stock build from source. Start in a trusted checkout with Go 1.27 or newer. Replace `203.0.113.10` with your fresh amd64 server's address. Verify its SSH host key independently, use root SSH access by key and keep rescue access available.

1. Build both release archives on your computer. Keep the checksums the command prints.

   ```sh
   go run ./packaging/build-release.go -out dist
   ```

2. Copy the archive for the server's architecture into a new root-only directory.

   ```sh
   ssh root@203.0.113.10 'mkdir -m 0700 /root/pipal-root-release' &&
   scp dist/pipal-root-0.1.0-dev-linux-amd64.tar.gz root@203.0.113.10:/root/pipal-root-release/
   ```

3. As root on the server, run `cd /root/pipal-root-release` and `sha256sum pipal-root-0.1.0-dev-linux-amd64.tar.gz`. Compare with the checksum from step 1. Only if they match, unpack and preview the installation.

   ```sh
   tar -xzf pipal-root-0.1.0-dev-linux-amd64.tar.gz &&
   cd pipal-root-0.1.0-dev-linux-amd64 &&
   ./install.sh --dry-run
   ```

4. If the preview succeeds and the paths look right, run `./install.sh`. Check the installation and review the configuration and plan as root. Resolve any failed health checks before proceeding.

   ```sh
   pipal-root version
   pipal-root init --developer dev
   cat /etc/pipal-root/config.toml
   pipal-root doctor
   pipal-root plan
   ```

   Keep `create_developer = true` only if you want apply to create the account. Apply has no rollback, so on a server that already holds data, take a provider snapshot or a backup first. [Configuration](docs/cli.md#configuration)

5. Run `pipal-root apply` as root and confirm the changes at the prompt. Repeat `pipal-root plan` and `pipal-root status`. Keep the root session open. From a second local terminal, log in as the developer with the key you intend to use.

   ```sh
   ssh dev@203.0.113.10 id -un
   ```

   Keep the original session open until this prints `dev`. If apply changed SSH or the firewall, verify a fresh root key login too. [Verify developer SSH access](docs/operations.md#verify-developer-ssh-access) · [Verify the host baseline](docs/operations.md#apply-the-host-baseline)

## First login as the developer

Follow the steps apply prints for your configuration. If apply added the PATH block, start a new Bash login so it takes effect.

```sh
mise install                 # install runtimes from your mise configuration
mise exec -- node --version  # check the starter Node runtime even without the PATH block
nvim                         # first launch downloads the LazyVim plugins
git config --global --edit   # set your Git identity
codex --version              # check the launcher when Codex is enabled
codex login                  # sign in yourself if needed
dockerd-rootless-setuptool.sh install   # only after Docker preparation, if still needed
```

Run `hc` in `~/projects` to open a terminal or return to a running one. [First login checks](docs/operations.md#first-login-as-the-developer) · [Reconnect to a coding session](docs/operations.md#reconnect-to-a-coding-session)

## Upgrade a Workbench tool

With Codex enabled, preview the pinned version with `pipal-root upgrade codex` or look up the latest stable release with `pipal-root upgrade codex --latest`. With approval, run `pipal-root upgrade codex --latest --yes` as root. Each `--latest` call resolves the release again. Verify `codex --version` as the developer. The previous version stays on disk. [Other tools and checks](docs/cli.md#upgrade)

## Make it yours

Compile your own packages, files, services and scripts into a Go binary that imports Root. Your components run after the built-ins and use the same plan, apply and status. Root loads no runtime plugins or configuration hooks. [Build on Root](docs/build-on-root.md) · [Install or update a custom binary](docs/build-on-root.md#install-a-custom-binary) · [Recipes](docs/recipes.md) · [Webapp example](examples/webapp)

Use `operations COMPONENT/NAME` to inspect a declaration. A separate `run COMPONENT/NAME` requires root and records an attempt even for a read-only action. The [GitHub App recipe](recipes/githubapp/README.md) shows how a checkout can wait for credentials. Supply protected inputs to `pipal-root secret NAME` on standard input. [Secret storage](docs/cli.md#secret)

## What Root leaves to you

Root runs on demand, sends no telemetry and needs no Pipal account or resident Root process. You control backups, reboot timing, Git identity, personal sign-ins and network enrolment. Ubuntu handles unattended security updates when configured. Root has no built-in backup, automatic rollback or remove command. [Operations and recovery](docs/operations.md)

## Documentation

- **Use it.** [Operations and recovery](docs/operations.md) · [CLI and configuration](docs/cli.md)
- **Understand it.** [Product and scope](docs/product.md) · [Security and trust](docs/security.md) · [Code tour](docs/code-tour.md) · [Architecture](docs/architecture.md) · [Decisions](docs/decisions.md)
- **The parts.** [Workbench pins](docs/workbench.md) · [Host baseline, private access and containers](docs/baseline.md) · [Build on Root](docs/build-on-root.md)
- **The project.** [Roadmap](docs/roadmap.md) · [Testing and release](docs/testing.md) · [What is proven](docs/results/README.md) · [Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md) · [Identity](branding/BRAND.md)

## Why Root?

Pipal takes its name from the [*peepal*](https://en.wikipedia.org/wiki/Ficus_religiosa) (पीपल), the Hindi name for the sacred fig tree. Roots hold the trunk up and feed every branch. A development server does that for your work.

The name is also the first thing a new server says to you, `root@machine`. Root's first job is to get you out of that account. It can create a developer account for daily work while root handles administration.

## Develop

Run `go test ./...` from a checkout. The CLI builds on macOS. Provisioning unit tests use a fake system. Integration scenarios run only in disposable Ubuntu guests. [Contributing](CONTRIBUTING.md) · [Repository guidelines](AGENTS.md)
