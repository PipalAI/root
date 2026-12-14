# A private repository for two machines

Copy this module once, then point your agent at the copy. [AGENTS.md](AGENTS.md) tells it how to match a target to a build, inspect the machine and recognize when it needs the owner. Keep host details and machine-specific changes in the private copy.

| Machine | Entry point | Extra components in `version` | Machine claim |
| --- | --- | --- | --- |
| Development box | [machines/dev/main.go](machines/dev/main.go) | `workspace` | None |
| Always-on server | [machines/server/main.go](machines/server/main.go) | `workspace, user-manager` | `server` |

Both builds include all stock components. The shared [workspace component](components/workspace/workspace.go) creates `~/projects/scratch` and publishes `workspace/space`, a developer operation that shows free space on the home filesystem. Only the server adds the user manager recipe. Its setup enables lingering and starts the developer's systemd user manager so services can run without a login.

## Copy and test locally

Use Go 1.27 or newer. From a reviewed checkout named `pipal-root`, create a **new** sibling directory. Keep the local module path `example.com/personal` or update the imports to match your own module. Root and its recipes come from the same checkout.

```sh
mkdir ../personal &&
  cp -R examples/personal/. ../personal/ &&
  cd ../personal &&
  GOWORK=off go mod edit -replace=github.com/PipalAI/root=../pipal-root
```

From the copy, check the build and discover its operations without connecting to either machine.

```sh
export GOWORK=off
go vet -mod=readonly ./...
go test -mod=readonly -count=1 ./...
go run ./machines/dev version
go run ./machines/server version
go run ./machines/server operations workspace/space --json
```

The [tests](machines_test.go) use an in-memory Ubuntu host with its own minimal configuration and a `dev` account. They check read-only inspection for both builds, refusal of missing and mismatched server claims, a failed developer operation and an optional checkout waiting for credentials. They do not validate your deployment configuration, execute the shell body or prove a real installation.

Before giving an agent access, fill in the target mapping in [AGENTS.md](AGENTS.md) with your SSH aliases and installed paths. Keep keys and credentials outside Git. Use the same rules when adding another `machines/NAME/main.go`. Reuse a component by importing its factory. Keep its IDs stable because they identify installed scripts and attempt records.

## Build one target

Set `machine` to `dev` or `server`. This example targets Ubuntu Server 26.04 LTS on amd64 with systemd as PID 1.

```sh
machine=dev
mkdir -p "build/$machine"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly -trimpath \
  -o "build/$machine/pipal-root" "./machines/$machine"
shasum -a 256 "build/$machine/pipal-root" config.toml
```

The `v0.0.0` requirement is a placeholder. The local replacement follows checkout edits. Review the source and embedded scripts before building. Record the exact Root and personal revisions with the checksums. Before distribution, remove the replacement, pin a reachable, reviewed Root commit or release and repeat the tests and build.

## Bind the server

The development build uses `root.Main`. The server uses `root.MainForMachine("server", workspace.Component, usermanager.Component)`. This makes the server binary refuse host commands on a machine with a different claim. To adopt it in your own build, replace `root.Main` with `root.MainForMachine`, pass a unique stable name first and keep the same factories in order. Update the inventory, use `testsupport.RunForMachine` in its tests and rebuild. The name is a build label. Keep the machine ID out of source.

On **both** targets, independently verify the SSH host key and pin the intended system ID in the owner's protected inventory before transferring a binary or secret. Use the provider console or an existing trusted provisioning record. Keep strict SSH host key checks enabled. A cloned disk can carry both identity files. Help, `version` and `operations` work offline and cannot establish which host you reached.

For a **bound** target, the provisioning owner creates `/etc/pipal-root-machine` once, separately from Root. First verify the target, then check that `/` and `/etc` are root:root directories at `0755`. The existing `/etc/machine-id` must be a single-link, regular root:root file at `0444` or `0644`, containing 32 lowercase hexadecimal digits, not all zero, and one LF. Stop on unsafe metadata. Never regenerate the ID to make the build pass.

The claim is a single-link root:root file at `0644` containing the name, one space and the exact machine ID bytes including the LF. If a claim already exists, verify it and stop on any discrepancy. For a verified, unclaimed server, this example assumes the owner has provisioned an independent, protected ID pin at `/root/verified-machine-id`. Use the exact compiled name in place of `server` for another build. In the authorized root session, the following creates a new claim without printing the ID or replacing an existing path.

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

1. Review [config.toml](config.toml). It assumes an existing local `dev` account with UID at least 1000, a login shell and a developer-owned home. For a missing account, review the initial SSH key rules in Root's `docs/security.md` before explicitly opting into `create_developer = true` under `[machine]`. The other optional switches are off. Recompute the checksums after edits.
2. Complete the identity checks above and provision the server claim if required. With the owner's authorization, transfer the matching binary and configuration into a new root-only staging directory on the chosen host. Compare both SHA-256 values with the local ones.
3. Check `/usr/local/bin/pipal-root` and `/etc/pipal-root/config.toml`. Stop if either path is occupied, including by a dangling link. Root's `docs/build-on-root.md` explains how to choose a different launcher if needed. Builds share configuration and state. Create `/etc/pipal-root` as root:root `0755` if absent. Under root-owned directories with group and world write bits clear, install the binary as root:root mode `0755` and the configuration as root:root mode `0644`.
4. Check the installed `version` against the table above. Review `plan --exit-code` in the root session. Expect the stock resources first. Check the scratch path and script publication, and on the server, the user manager setup. Only after approval, use `apply` and confirm the same plan. It leaves the space report for an explicit run.
5. Repeat `plan --exit-code` and `status --exit-code` as root. Expect exit 0 when converged and healthy. Check for waiting rows even on exit 0. A developer report can show the root-only user manager check as unavailable. Verify a new developer login before closing the administration session.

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
| “The plan is clean but status exits 10. Why?” | Use `status --exit-code --json` to separate current checks from attempt history. A failed `workspace/space` needs investigation. Applying again cannot clear its history. |
| “Add a second scratch directory to the server build only. Do not deploy.” | Put the new resource in a server-only component, test both builds locally and report the diff. Keep the shared component unchanged. |
