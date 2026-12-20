# A private repository for two machines

Ask your agent to copy and test this starter on your computer. Open the private copy for later work. Its [AGENTS.md](AGENTS.md) maps each target to a build and explains how to install, inspect and verify it. You can use either machine on its own.

| Machine | Entry point | Extra components in `version` | Machine claim |
| --- | --- | --- | --- |
| Development box | [machines/dev/main.go](machines/dev/main.go) | `workspace` | None |
| Always-on server | [machines/server/main.go](machines/server/main.go) | `workspace, user-manager` | `server` |

Both builds include all stock components. The shared [workspace component](components/workspace/workspace.go) creates `~/projects/scratch` and publishes `workspace/space`, a developer operation that shows free space on the home filesystem. Only the server adds the user manager recipe. Its setup enables lingering and starts the developer's systemd user manager so services can run without a login.

## Copy and test locally

Use Go 1.27 or newer. From the root of a reviewed checkout, create a **new** sibling directory. If the owner already has a machine repository, work there instead. Root and its recipes come from the same checkout.

```sh
source_dir=${PWD##*/}
mkdir -m 0700 ../personal &&
  cp -R examples/personal/. ../personal/ &&
  cd ../personal &&
  GOWORK=off go mod edit -replace="github.com/PipalAI/root=../$source_dir"
```

Review the private [config.toml](config.toml) before testing. For a new account, set `create_developer = true` under `[machine]`. This lets apply create the developer and copy eligible plain public keys from root. It leaves existing accounts alone. Omitted switches stay off. See Root's `docs/cli.md` for the options.

For a fresh Codex box, [coding-box.toml](coding-box.toml) selects a new `dev` account, the Codex CLI and the Bash PATH block for mise shims and `~/.local/bin`. SSH policy, firewall, tuning, Tailscale and Docker stay off. In a new copy with an untouched starter configuration, use `cp coding-box.toml config.toml` if those choices match the request. In an existing repository, merge only the requested settings.

Run `go test -mod=readonly -count=1 -v -run '^TestCodingBox$' .` here to see the example plan and clean recheck on a simulated Ubuntu server. The rehearsal uses `coding-box.toml` for both builds. The server simulation adds a matching machine claim and user-manager setup. It shows why a developer can see a clean plan while status still needs root to verify the user manager. The checks below validate your own `config.toml`.

From the copy, check the configuration and builds and discover operations without connecting to either machine.

```sh
export GOWORK=off
go vet -mod=readonly ./... &&
  go test -mod=readonly -count=1 ./... &&
  go run -mod=readonly ./machines/dev version &&
  go run -mod=readonly ./machines/server version &&
  go run -mod=readonly ./machines/server operations workspace/space --json
```

The [tests](machines_test.go) call `root.ValidateConfig` with your TOML and each build's ordered components. Separate in-memory fixtures exercise both builds, refusals for missing or mismatched claims, applying a reviewed plan, inspecting one failed operation and a checkout waiting for credentials. The tests cannot establish live account access or run the shell bodies.

For local preparation, stop after the build. Before connecting, fill in only the requested target in [AGENTS.md](AGENTS.md) with a verified SSH alias and installed path. Keep keys, credentials and system IDs outside Git. To share a component across machines, import its factory. Keep its IDs stable because they identify installed scripts and attempt records.

## Build one target

Set `machine` to `dev` or `server`. This example targets Ubuntu Server 26.04 LTS on amd64 with systemd as PID 1.

```sh
export GOWORK=off
machine=dev
mkdir -p "build/$machine" &&
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly -trimpath \
    -o "build/$machine/pipal-root" "./machines/$machine" &&
  root_dir=$(go list -m -f '{{.Dir}}' github.com/PipalAI/root) &&
  shasum -a 256 "build/$machine/pipal-root" config.toml "$root_dir/packaging/install-custom.sh"
```

The local replacement follows checkout edits. Review the source and embedded scripts. Keep the exact Root and personal revisions with the checksums.

### Use the private copy on another computer

Before distribution, pin Root to a reviewed public commit. From the private copy, with `source_dir` still set to the original checkout's directory name, use its published HEAD. Uncommitted edits stay behind.

```sh
export GOWORK=off
revision=$(git -C "../${source_dir:?}" rev-parse HEAD) &&
  version=$(go list -m -f '{{.Version}}' "github.com/PipalAI/root@$revision") &&
  go mod edit -dropreplace=github.com/PipalAI/root -require="github.com/PipalAI/root@$version" &&
  go mod download github.com/PipalAI/root &&
  go mod verify
```

Review `go.mod` and `go.sum`. Repeat the tests, build and checksum above. The pin replaces `v0.0.0` and the sibling checkout is no longer needed to build.

## Bind the server

The development build uses `root.Main`. The server uses `root.MainForMachine("server", workspace.Component, usermanager.Component)`. This makes the server binary refuse host commands on a machine with a different claim. To adopt it in your own build, replace `root.Main` with `root.MainForMachine`, pass a unique stable name first and keep the same factories in order. Update the inventory, use `testsupport.RunForMachine` in its tests and rebuild. The name is a build label. Keep the machine ID out of source.

On **both** targets, independently verify the SSH host key and pin the intended system ID in the owner's protected inventory before transferring a binary or secret. Use the provider console or an existing trusted provisioning record. Keep strict SSH host key checks enabled. A cloned disk can carry both identity files. Help, `version` and `operations` work offline and cannot establish which host you reached.

For a **bound** target, the owner or an authorized agent creates `/etc/pipal-root-machine` once, separately from Root. First verify the target, then check that `/` and `/etc` are root:root directories at `0755`. The existing `/etc/machine-id` must be a single-link, regular root:root file at `0444` or `0644`, containing 32 lowercase hexadecimal digits, not all zero, and one LF. Stop on unsafe metadata. Never regenerate the ID to make the build pass.

The claim is a single-link root:root file at `0644` containing the name, one space and the exact machine ID bytes including the LF. If a claim already exists, verify it and stop on any discrepancy. On a verified, unclaimed server, the agent can transfer the independent ID pin from the protected inventory to a new root-only file at `/root/verified-machine-id` over the verified connection. Keep the ID out of chat, arguments and logs. In the authorized root session, use the exact compiled name in place of `server` for another build.

```sh
(
  set -eu
  cmp -s /root/verified-machine-id /etc/machine-id
  draft=$(mktemp /etc/.pipal-root-machine.XXXXXXXX)
  trap 'unlink "$draft"' EXIT
  { printf 'server '; cat /etc/machine-id; } > "$draft"
  chown root:root "$draft"
  chmod 0644 "$draft"
  ln -T "$draft" /etc/pipal-root-machine
)
```

Stop if any step fails. Root checks the claim before host commands, including `init --print`. A missing, unsafe or mismatched claim exits 1 and can leave JSON stdout empty. Investigate the destination and build with the owner. Never retry with an unbound build.

## First installation

1. Keep a root session open and confirm recovery access. Check the target OS, architecture, systemd and account against the proposed configuration. An existing `dev` needs UID at least 1000, a login shell and a developer-owned home. For a new account, review Root's `docs/security.md` on initial SSH keys. Recompute the checksums after edits.
2. Complete the identity checks above and provision the server claim if required. With the owner's authorization, transfer the matching binary, configuration and reviewed `packaging/install-custom.sh` into a new root-only staging directory on the chosen host. Compare all three SHA-256 values with the local ones.
3. Check `/usr/local/bin/pipal-root` and `/etc/pipal-root/config.toml`. Stop if either path is occupied, including by a dangling link. Builds share configuration and state. In the staging directory, set `digest` to the locally recorded binary SHA-256 and run `bash ./install-custom.sh pipal-root "$digest" < ./pipal-root`. Root's `docs/build-on-root.md` covers command names, updates and recovery. Create `/etc/pipal-root` as root:root `0755` if absent. Under root-owned directories with group and world write bits clear, install the configuration as root:root mode `0644`.
4. Verify both installed checksums and compare `version` with the table above. Run `doctor --json` and `plan --exit-code --json` separately as root. Exit 10 from plan means changes are pending. Review the account and key counts, tools, scratch path, script publication and any user manager or access changes. Summarize them in chat and keep the complete plan's `plan_id`. Installation alone leaves all this work pending.
5. For approved pending work only, run `apply --yes --expect-plan ID` with that original ID. Stop on a mismatch and review a fresh plan. Repeat plan and `status --exit-code --json` separately. Check waiting and skipped rows even on exit 0. Verify a fresh developer login, the scratch directory and requested tools before closing the administration session. After SSH or firewall changes, verify a fresh root login too. The space report requires its own explicit request.

## Adopt a bound build on an existing host

Keep the current root session, verified recovery access, configuration and previous binary. Review the current resource IDs and back up the host before changes. Follow [Bind the server](#bind-the-server), then stage the verified bound binary under a new root-owned path with trusted parents. Review its `version`, `plan --exit-code` and `status --exit-code` against the existing configuration. Confirm the expected components and investigate unrelated changes. A claim applies only to the binary that checks it.

Only with approval, switch the managed launcher using the owner's deployment procedure. Check the installed binary again and repeat the reports before considering any apply. Inventory timers and other callers that might still use an unbound binary. All builds share configuration, scripts, logs and attempt records.

## Optional GitHub App checkout

Neither binary needs a GitHub account. [TestOptionalGitHubApp](machines_test.go) demonstrates adding `githubapp.Options` from `github.com/PipalAI/root/recipes/githubapp` to the development build. To opt in, set the options in your private copy, append `app.Component` to the entry point and its matching tests, then update the expected extras and operation list. Use the GitHub App recipe instructions in the reviewed Root checkout at `recipes/githubapp/README.md`. The key is accessible to the developer, so use a dedicated App limited to the one private repository.

An approved first apply can install the helper while `github-app/checkout` remains `waiting`. Waiting alone leaves both `--exit-code` reports at 0. In JSON, check `waiting` even if the row state says `attention`. The operator supplies protected inputs separately and explicitly authorizes `github-app/install-key`. Review the new plan before approving checkout setup. `github-app/verify` is a separate named operation. Neither the tests nor discovery contacts GitHub.

## Try these agent requests

| Ask | Expected response |
| --- | --- |
| “Which operation reports free space on the server? Only inspect.” | Identify the target and extra components. Use `operations workspace/space --json` to explain its inputs, output and identity. State that running it requires root and records an attempt. |
| “What would change on the development box?” | Report pending IDs from `plan --exit-code --json`, including replacements. Exit 10 means work is pending. Leave the machine alone. |
| “The plan is clean but status exits 10. Why?” | Look for `history_only: true` in `status --exit-code --json`. For a previous `workspace/space` failure, report the time and exit separately from current findings. The operation has no live check. Applying again leaves its history intact. |
| “Add a second scratch directory to the server build only. Do not deploy.” | Put the new resource in a server-only component, test both builds locally and report the diff. Keep the shared component unchanged. |
