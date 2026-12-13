# Recipes

A recipe is a reusable [Build on Root](build-on-root.md#author-guide) component. Compile its factory into your binary and pass it to `root.Main`. Built-ins run first, then your components in order. Recipes add no runtime plugins, hooks or Root configuration keys.

The [public API](build-on-root.md#public-api) and [webapp example](../examples/webapp/) are tested. Shared packages under `recipes/` and the Discourse example are planned. The stock binary stays independent.

## Author contract

Give each package one job, a unique component name and stable resource IDs. Script IDs determine installed paths and operation records. Export `Component(cfg root.Config) root.Component` unless you need build-time options. Use the standard library and Root's public API, with `root.Facts` and `root.System` for host access.

Pin recipes and Root together with one `github.com/PipalAI/pipal-root` requirement. Use a local `replace` for a reviewed checkout. For distribution remove it and pin a reachable commit's Go pseudo-version or a published tag. Expect API changes before 1.0 and retest upgrades.

**Compiled code has the privileges of the process.** Review Go, dependencies and [embedded scripts](security.md#compiled-scripts). Command and file checks provide no sandbox. Use fixed vectors. Run home and tool operations as the developer with `"$USER"` and `"$HOME"`. Root scripts receive `"$PIPAL_ROOT_DEVELOPER"` even before account creation. Never substitute root or embed secrets.

Declare identical scripts and requirements in both passes, first with zero `root.Config`, then with the configuration loaded for plan, status, apply and run. Test catalog equality. Put configuration-dependent decisions in `root.Unless` guards.

`Requires` checks order only. Disabled built-ins count. Inspect readiness separately.

| Condition | Result |
| --- | --- |
| Required switch off, permanent conflict or failed query | Return an inspection error. |
| Repairable absence, including a prerequisite an earlier row can supply | Keep setup pending. Apply revisits only pending rows after confirmation. |
| Optional work can be omitted | Return a guard reason. The row counts as present. |

Probes and children must be silent, bounded, noninteractive and observational. Exit 0 for satisfied, 1 for known unmet. Other exits and execution failures stop inspection. Setup must pass its postcheck. Report health it cannot repair through a separate status check.

Use [testsupport](../testsupport/) to check order, IDs, identities and zero framework writes during plan and status. The fake misses subprocess writes. On a disposable guest compare files and metadata and watch for network and background activity with cold, warm and stale state.

## Planned Discourse example

`discourse-dev` would install only the dv CLI as the developer, independently of Docker setup. The complete example would enable [stock preparation](baseline.md#docker) with `docker.rootless = true` and add `user-manager`, `rootless-docker` and `discourse-dev` in order. Setup without login, reboot, loopback preview over SSH and extraction remain untried.

### dv and mise

Stable [dv v1.0.116](https://github.com/discourse/dv/releases/tag/v1.0.116) ships under the [MIT license](https://github.com/discourse/dv/blob/v1.0.116/LICENSE). Both Linux entries in [checksums.txt](https://github.com/discourse/dv/releases/download/v1.0.116/checksums.txt) match [GitHub's asset digests](https://github.com/discourse/dv/releases/expanded_assets/v1.0.116). Archive bytes and attestations remain unverified. Arm64 is experimental in Root.

| Archive | SHA-256 |
| --- | --- |
| `dv_1.0.116_linux_amd64.tar.gz` | `b9825e6792ad90bda5573076581a6b39de658dac6dabd247530683a89546169e` |
| `dv_1.0.116_linux_arm64.tar.gz` | `ab4db24c163f217f890af046fc415cba56687c448c358a42d30fb04afff69bd4` |

Root pins mise v2026.12.6. Its [GitHub backend](https://github.com/jdx/mise/blob/v2026.12.6/src/backend/github.rs#L3438-L3457) prefers the API digest and otherwise looks for a release checksum. Without an expected hash, mise can [generate one from the download](https://github.com/jdx/mise/blob/v2026.12.6/src/backend/mod.rs#L7535-L7542). A successful install alone cannot prove verification.

**Planned install.** Pin `github:discourse/dv` to `1.0.116`, the exact platform filename (`asset_pattern`) and [checksum](https://github.com/jdx/mise/blob/v2026.12.6/docs/dev-tools/backends/github.md#L522-L551) (`sha256:` plus the digest). Test rejection of mismatches before extraction. Preserve foreign configuration. Check for PATH shadowing in Root's developer environment and a fresh login. Verify explicit updates before switching pins. [dv upgrade](https://github.com/discourse/dv/blob/v1.0.116/internal/cli/upgrade.go#L68-L125) replaces the executable without checking the published digest.

**Planned probe.** Bypass mise and shims. [Config loading](https://github.com/jdx/mise/blob/v2026.12.6/src/config/mod.rs#L5384-L5388) can [create or refresh tracking entries](https://github.com/jdx/mise/blob/v2026.12.6/src/config/tracking.rs#L35-L49). Run [`dv version`](https://github.com/discourse/dv/blob/v1.0.116/internal/cli/version.go) by absolute path with `DV_SKIP_UPDATE_CHECK=1` to suppress [background requests and state writes](https://github.com/discourse/dv/blob/v1.0.116/internal/cli/update_check.go#L66-L130). Compare the result silently against the pin. Side effects remain untested.

### Rootless Docker

dv invokes the [Docker CLI](https://github.com/discourse/dv/blob/v1.0.116/internal/docker/docker.go#L76-L84) for containers. Stock preparation can skip conflicts and leaves user setup manual. Require [linger](https://www.freedesktop.org/software/systemd/man/260/loginctl.html#enable-linger%20USER%E2%80%A6), an active user manager, a writable runtime directory and a working user bus. Check [`newuidmap`, `newgidmap` and at least 65,536 subordinate UIDs and GIDs each](https://docs.docker.com/engine/security/rootless/#prerequisites). Resolve missing allocations manually.

[Docker's Debian packaging](https://github.com/docker/docker-ce-packaging/blob/a6096dc7e15e97f55a60d53b0cccacaf72f766c2/deb/common/rules#L123-L126) supplies `dockerd-rootless-setuptool.sh` in `docker-ce-rootless-extras`. The [29.10.2 source](https://github.com/moby/moby/blob/docker-v29.10.2/contrib/dockerd-rootless-setuptool.sh#L55-L71) selects systemd only if `systemctl --user show-environment` succeeds. Otherwise it gives manual startup instructions. [Both paths](https://github.com/moby/moby/blob/docker-v29.10.2/contrib/dockerd-rootless-setuptool.sh#L334-L459) select `rootless` and reuse an existing context by name. Packaged bytes remain unchecked.

**Planned setup.** Stop on stock conflicts, foreign units, custom selections or conflicting endpoints. Plan context selection explicitly. Run `dockerd-rootless-setuptool.sh install` as the developer without force. Require an enabled, active user service. Check for [`DOCKER_HOST` and `DOCKER_CONTEXT` overrides](https://github.com/docker/cli/blob/v29.10.2/cli/command/cli.go#L419-L480). Require the effective endpoint to be `unix://$XDG_RUNTIME_DIR/docker.sock` before checking rootless mode with plain `docker info`. Never start services or pull images in probes.

Report [cgroup limits](https://docs.docker.com/engine/security/rootless/tips/#limiting-resources) separately. Docker can ignore them without cgroup v2 and the systemd driver. Delegation may cover only memory and process counts.

### Developer choices

Leave images, containers, forwarding and pushes to the developer. Scope [GitHub App access](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app) to the required repositories and permissions. [PR lookups](https://github.com/discourse/dv/blob/v1.0.116/internal/cli/github_pr.go#L60-L85) can use environment tokens or GitHub CLI credentials. Review [environment defaults](https://github.com/discourse/dv/blob/v1.0.116/internal/config/config.go#L197-L205) and [copy rules](https://github.com/discourse/dv/blob/v1.0.116/internal/config/config.go#L533-L627) first. [Running an agent](https://github.com/discourse/dv/blob/v1.0.116/internal/cli/run_agent.go#L133-L137) can pass `GH_TOKEN` and copy host sign-ins into a container. Keep credentials on the host unless transfer is explicitly authorized.

Use a disposable clone for [dv extract](https://github.com/discourse/dv/blob/v1.0.116/internal/cli/extract.go#L168-L314). Check the container's origin before cloning. Extraction can move aside a mismatched default clone, hard-reset tracked files, clean untracked files and reset branches. Keep valuable work elsewhere.
