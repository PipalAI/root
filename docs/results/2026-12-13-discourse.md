# Discourse example on Ubuntu 26.04 amd64, 2026-12-13

The Discourse preview returned HTTP 200 over SSH after an out-of-memory kill and the addition of temporary swap. `dv extract` copied one untracked file byte for byte into a fresh clone.

After reboot, rootless Docker was running before any developer login. `apply` repaired a stopped Docker user unit. A stopped user manager required a manual restart.

## Build and guest

The guest ran the [Discourse example](../../examples/discourse/) built at public revision `32f1c9a`. The later revision `e7cd03d` changed only a test fixture. The isolated module used `github.com/PipalAI/root v0.0.0-20261213080616-32f1c9a12249` after removal of the local `replace` directive. Go checksum database verification, `go mod verify`, vet and tests passed.

| Build detail | Value |
| --- | --- |
| Environment | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` |
| Flags | `-mod=readonly -trimpath -buildvcs=false -ldflags '-X github.com/PipalAI/root/internal/paths.Command=discourse-root'` |
| Binary SHA-256 | `dfa166d167637b9e3a712f8c21129527a25aca35869b3ad5d955f99ff376996f` |

The clean guest ran systemd with 2 CPUs and 3910 MiB of RAM. The operator created the locked account with `useradd -m -U -s /bin/bash dev`. The account had no SSH keys and had never logged in.

After checking that both paths were vacant, the operator installed `/usr/local/bin/discourse-root` as root:root `0755` and the unchanged [example configuration](../../examples/discourse/config.toml) at `/etc/pipal-root/config.toml` with mode `0644`.

## Setup and reboot

`discourse-root version` listed the three expected components, `user-manager`, `rootless-docker` and `discourse-dev`. All plan and status results below use `--exit-code`.

The first plan exited 10 with 24 pending resources. `apply --yes` exited 0. Plan and status then both exited 0. The sampled mise files, Docker contexts and configuration, and user unit showed no changes in metadata or content across those checks.

After reboot, root checked the guest before any developer login. The linger marker was present, the user manager was active and the user bus was available. The developer's `dockerd` process and socket were present. The system Docker units were masked and inactive. Plan and status as root both exited 0.

The operator used `runuser` as `dev` with a clean `PATH` listing `~/.local/bin`, mise shims and system paths in that order. Docker CE 29.10.2 used the `rootless` context and the expected user socket. Docker reported the systemd cgroup driver and cgroup v2. There were no images or containers. `dv version` through the shim reported 1.0.116.

As `dev`, plan exited 0 and status exited 10. The only finding was that the user manager probe requires root.

## Repair and manual recovery

**Stopped Docker user unit.** Plan and status both exited 10. The daemon stayed down during inspection. `apply` repaired the unit and the next plan exited 0.

**Stopped user manager.** After the operator stopped `user@UID.service`, linger remained enabled. The runtime directory, user bus socket and `systemd/private` socket were still present, but the manager was inactive. The setup probe exited 2 during inspection. Plan, status and apply each exited 1 before repair. The operator manually restarted only the user manager. Plan and status then both exited 0.

## Installed dv probe

The operator ran the installed `dv.check` twice per case using disposable copies of the tool paths from the developer's home.

| Case | Exit on both runs |
| --- | --- |
| Missing dv | 1 |
| Cold start with cache and state absent | 0 |
| Warm cache and state | 0 |
| Stale state with regular files aged 30 days | 0 |
| Another executable shadowed dv | 2 |
| Modified installed dv binary | 2 |

Every run was silent. `strace -f` traced `connect` and `execve`. It recorded no `AF_INET` or `AF_INET6` connection attempts. A dv child ran only when the probe succeeded.

Home snapshots taken immediately after each run and two seconds later matched the pre-run snapshot for paths, types, modes, ownership, sizes, modification times, link targets and file digests.

## Discourse preview over SSH

`dv pull discourse` fetched the stock image `discourse/dv@sha256:c87ff257b6c33fb5f4fdb1f9ea526c0019f60a1a8123ab6ad0af4f3db3878b8e` (15,934,633,582 bytes).

The developer started the container without agent sign-ins or SSH forwarding. It had no mounts and published only port 3000 on loopback.

```sh
DV_NO_HOOKS=1 DV_SKIP_UPDATE_CHECK=1 dv start trial --image discourse --no-remap --host-starting-port 3000 --container-port 3000
```

With 3910 MiB of RAM and no swap, the first request over SSH returned HTTP 503. The kernel killed `node-MainThread` when it ran out of memory. The operator activated 4 GiB of temporary swap without changing persistent configuration. Further requests returned 503 during startup.

The operator kept the request stream open until the response arrived on a direct TCP channel over SSH. The preview returned HTTP 200 with Discourse in the HTML title. `/latest.json` returned valid JSON with a `topic_list.topics` array. No browser was used.

One sample showed 2895 MiB of swap in use. The kernel recorded one out-of-memory kill in total. This guest size is not recommended. Under load, repeat plan and status checks as root both exited 0.

## Extracting a change

The container's checkout was clean at `500c2690b450fecc389b4144f1adf8fa546b66ae`. Its origin was the public `discourse/discourse` repository over HTTPS. The developer used `dv run --name trial` to write one untracked file, `root-trial.txt`.

The developer made a fresh, disposable shallow clone of the public repository over HTTPS and explicitly fetched the container's commit. `dv extract --name trial` with `--dir` pointing to that clone exited 0. The clone's HEAD matched the container's HEAD. Its only untracked file was `root-trial.txt`, which matched the container copy byte for byte. Nothing was pushed.
