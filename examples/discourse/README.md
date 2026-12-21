# A Discourse development machine

This standalone Go module adds a systemd user manager, rootless Docker and the Discourse dv CLI to Pipal Root. [main.go](main.go) and the [fake tests](main_test.go) use the same ordered factories. The recipes take no options. In a separate build for just dv alongside the built-ins, call `root.Main(discoursedev.Component)` and omit the Docker switch. Arrange Docker independently for container work.

## Review before building

Review Root, the Go dependencies, the recipes and their embedded scripts. Compiled code has the privileges of the process. Root checks files and command vectors but cannot sandbox authors or guarantee that probes and their children are observational. The Docker switch adds a signed vendor apt source. Package maintainer scripts run as root. Setup and operation streams pass through unredacted.

Use Go 1.27 or newer. [go.mod](go.mod) has one direct requirement, `github.com/PipalAI/root`. The local replacement supplies Root and all three recipes from the same reviewed checkout. The version `v0.0.0` is a placeholder. From the checkout root, try the consumer in a fresh directory outside the checkout.

```sh
(
  set -e
  export GOWORK=off
  checkout=$PWD
  work=$(mktemp -d)
  cp -R examples/discourse "$work/discourse"
  cd "$work/discourse"
  go mod edit -replace="github.com/PipalAI/root=$checkout"
  go vet -mod=readonly ./...
  go test -mod=readonly -count=1 ./...
  flags='-X github.com/PipalAI/root/internal/paths.Command=discourse-root'
  for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -trimpath \
      -ldflags "$flags" -o "$work/discourse-root-$arch" .
  done
  printf 'Build output in %s\n' "$work"
)
```

**Before distribution**, remove the replacement and pin Root to a reviewed, reachable public commit's Go pseudo-version or a published tag containing the recipes. Refresh and review `go.mod` and `go.sum`. Repeat vet, tests and both static builds outside the checkout with `GOWORK=off` and no replacement. Retest every upgrade.

## Prepare a disposable guest

Use an authorized Ubuntu Server 26.04 amd64 guest with systemd as PID 1. Arm64 is experimental and needs `--allow-experimental-platform` on platform-gated commands. Allow for apt, Workbench and GitHub downloads.

- [config.toml](config.toml) expects an existing local `dev` with UID at least 1000, matching forward and reverse lookups, a login shell and a developer-owned home. For an absent account, review the initial access plan and explicitly add `create_developer = true` under `[machine]` to permit creation and eligible initial SSH key seeding.
- Keep `docker.rootless = true` for this composition. Docker needs the map helpers, at least 65,536 subordinate UIDs and GIDs each, a writable runtime directory and a working user bus. Stock preparation installs the packages. Check existing allocations and resolve shortages manually in `/etc/subuid` and `/etc/subgid`.
- dv needs Python 3.11+ at `/usr/bin/python3` and Linux exclusive rename support (`renameat2` with `RENAME_NOREPLACE`). Setup and updates require `/usr/local/bin/mise` to point to `/opt/pipal-root/mise-2026.12.6/mise` with the reviewed Workbench SHA-256 for the architecture. Workbench can preserve another release. Resolve a mismatch manually.
- Keep the Workbench Node seed. In `~/.config/mise/conf.d/`, additional TOML fragments must each contain just `[tools]` and one distinct short tool name with a quoted three-part numeric version. Resolve links, hooks, other overrides and a shadowing `~/.local/bin/dv` manually.

Transfer the matching build and reviewed configuration to a root-only staging directory. Verify the binary's SHA-256 against your build. Install it as root:root mode `0755` at the unused path `/usr/local/bin/discourse-root`. If occupied, including by a dangling link, stop and rebuild with another unused filename and compiled command name.

All builds share state under `/var/lib/pipal-root` and the default configuration at `/etc/pipal-root/config.toml`. **If anything occupies that path, including a dangling link, stop. Never overwrite it.** Proceed with an existing configuration only if you have independently reviewed and deliberately selected it. The commands below use that configuration, including its access settings. If the path is vacant, install the reviewed configuration as root:root mode `0644`. Both files and all parent directories must be root-owned with group and world write bits clear.

## Read the plan

As root, run `discourse-root plan --exit-code`. Expect exit 10 for pending work. Review the account, Core, Workbench and stock Docker rows first. Docker masks the system units, prepares `nf_tables`, adds its apt source, installs packages and seeds linger. A disabled switch or stock Docker conflict stops inspection.

| ID in plan order | Role and identity | Expected work |
| --- | --- | --- |
| `user-manager/enable` | Setup as root | Enable linger if needed and start `user@UID.service` |
| `rootless-docker/setup` | Setup as developer | Install or repair the user service, enable and start it and select the `rootless` context |
| `rootless-docker/cgroup-driver` | Check as developer | Report the systemd cgroup driver in status |
| `rootless-docker/cgroup-v2` | Check as developer | Check for cgroup v2 in status |
| `discourse-dev/dv` | Setup as developer | Install only dv through mise, starting at 1.0.116, and create `~/.config/mise/conf.d/dv.toml` if absent |
| `discourse-dev/update-dv` | Operation as developer | Install the operation body for explicit updates |

On a fresh plan the script files are pending and checks can be unavailable. After review, run `discourse-root apply` as root and confirm the printed plan. Apply installs the scripts, runs unmet setup actions and rechecks them. It never runs the dv updater.

Repeat `discourse-root plan --exit-code` and `discourse-root status --exit-code` as root. Expect 0 from both when converged and healthy. Status also returns 10 for attention, including missing cgroup controls. The developer's status cannot run the root manager probe and can report 10 even on a healthy machine.

## First login and updates

In a fresh developer login, check the actual PATH. The sample leaves shell startup alone. Include `$HOME/.local/bin` and `$HOME/.local/share/mise/shims` in the session PATH. Verify that `docker` resolves to `/usr/bin/docker` and `dv` to the mise shim. Check for Docker overrides and confirm the selected context is `rootless` at `unix://$XDG_RUNTIME_DIR/docker.sock` before contacting the engine.

```sh
export PATH="$HOME/.local/share/mise/shims:$HOME/.local/bin:$PATH"
command -v docker
command -v dv
docker context inspect --format '{{.Name}}|{{.Endpoints.docker.Host}}'
```

Once those match, check rootless mode with plain `docker info`. The stock install reminder is conditional. Skip the installer when setup already succeeded. Compare `mise which dv` and `DV_SKIP_UPDATE_CHECK=1 dv version` with the managed pin. Leave images, containers, repository access, forwarding and sign-ins to the developer.

As root, `discourse-root run --help` lists the sole operation. After setup, `discourse-root run discourse-dev/update-dv` runs immediately without confirmation. It trusts GitHub's latest stable release metadata and checks the archive digest through the reviewed mise release. It verifies resolution before switching the pin and rejects downgrades. Avoid dv's in-place updater.

## Recovery and evidence

Apply stops on failure and leaves earlier changes in place. Read the reported ID and command log, fix the cause, plan again and retry apply. With a recognized Docker unit, apply can finish enabling or starting it and selecting the context. Resolve foreign units, contexts, endpoints and configuration manually. Never force installation. Cgroup warnings need separate investigation.

After an interrupted dv update check status and the active pin, finish any pending setup and retry the explicit operation with other writers stopped. Apply preserves managed versions. A successful operation clears attention from a failed attempt.

The [Ubuntu 26.04 amd64 trial at `32f1c9a`](../../docs/results/2026-12-13-discourse.md) covered setup and reboot before developer login, repair of a stopped Docker user unit and cold, warm and stale dv checks. The preview returned HTTP 200 over SSH after an out-of-memory kill and the addition of temporary swap. Extraction copied one file byte for byte into a fresh clone.

A stopped user manager required a manual restart in that trial. In [two recovery trials with the fix](../../docs/results/2026-12-13-manager-recovery.md), inspection left the manager stopped and one apply restored the manager and Docker each time. An [arm64 guest trial](../../docs/results/2026-12-21-inspection.md#rootless-docker-upgrade-and-recovery) verified a fresh login after reboot. Plain Docker used the rootless context. The session PATH above exposed the dv shim. Archive checksum rejection, live dv updates and interrupted updates remain untested. Use a disposable clone for extraction. It can reset branches and discard local changes.
