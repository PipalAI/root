# Integration tests

The suite has ten scenarios in four independent guest groups. Each group creates an isolated OrbStack machine with a synthetic default login. A failure stops later scenarios that depend on that guest. The remaining groups still run. [Integration results](../../docs/results/integration.md) · [First implementation](../../docs/results/first-implementation.md) · [Stock toolchain and PATH checks](../../docs/results/toolchain.txt)

## Run the suite

Use Bash, Go 1.27 or newer, `shasum` and OrbStack on the host. Provide both the release directory and the independently reviewed SHA-256 of the **ELF** for that target. The checkout must contain the corresponding project installer and third-party notice. The runner checks the archive manifest, static ELF, installer bytes, starter attribution, and normalized archive headers before creating a guest.

```sh
bash tests/integration/run.sh --arch amd64 --dry-run
bash tests/integration/run.sh --arch arm64 --allow-experimental-platform --dry-run
bash tests/integration/run.sh --arch amd64 --release-dir "$release_dir" --expect-binary-sha256 "$amd64_elf"
bash tests/integration/run.sh --arch arm64 --allow-experimental-platform --release-dir "$release_dir" --expect-binary-sha256 "$arm64_elf"
```

`--dry-run` only prints the groups and cases each run would use. To produce the expected ELF digest independently, compile `./cmd/pipal-root` with the flags in `packaging/build-release.go`, as `test-release.sh` does, and hash the result. Exit code 2 means invalid runner arguments.

Append a group name to select it. The default is `all`. Each live group uses Ubuntu 26.04 except `platform`, which uses Ubuntu 24.04. The host cross-builds a static [Go helper](guest/check.go) for the guest. Root copies the helper and suite into fresh staging and checks both SHA-256 values before executing the helper. It checks the release archive digest again before extraction. The helper creates only new directories and regular files under staging and refuses links. The guest needs no Go toolchain. Supported guests use the project's offline `install.sh` and verify the installed executable before the first product command. On Ubuntu 24.04, guest preparation checks that the installer exits 3 and that the before and after snapshots match. The scenario then uses the verified unpacked binary.

On Apple Silicon, GNU tar can fail in translated amd64 guests. Cases 01–08 passed on Canonical’s signed amd64 image with its own kernel under QEMU TCG, using scripts outside this repository.

| Group | Scenarios | Guest assertions |
| --- | --- | --- |
| `fresh` | 01 read-only, 02 config, 03 first apply, 04 workbench, 05 PATH, 06 repeat | Config ownership, explicit-file diagnostics, read-only snapshots, account creation, plain-key-only seeding, unchanged apt sources, packages and pinned tool layout, starter tree identity, actual second SSH login and effective sudo denial, PATH, repeat apply and key removal |
| `existing` | 07 preserve, 08 developer writes | Preserve an ordinary account, its groups, keys, editor directory, foreign launchers and files. Exercise omitted switches and opt-in Bash replacement. Check that developer-owned paths can be created when the root caller lacks DAC bypass and that a protected destination stays empty |
| `refusals` | 09 lock and conflict | A held canonical lock returns 4. Once released, a config that names a missing account and disables creation fails with that account still absent |
| `platform` | 10 unsupported | On Ubuntu 24.04, `version` exits 0. With `--allow-experimental-platform`, `doctor`, `plan`, `status`, `init` and `apply --yes` each exit 3. Snapshots match before and after these CLI checks. The fresh arm64 group also checks the opt-in gate |

The fresh guest installs Ubuntu's OpenSSH server package for its stock `sshd -T` settings when the image omits it. The login control uses an ephemeral key, a separate loopback-only sshd, a pinned guest host key and a fresh public-key connection. Effective sudo policy and a harmless denied root command are separate checks. The suite never authenticates to an agent or launches a vendor installer. It reads the published workbench files and verifies the editor's eleven-file Git tree as the developer. The [log checker](guest/commands.go) reads Go-quoted vectors from the ordinary apply log to verify apt requests, developer identity, GNU coreutils paths and argument order. No syscall observer is used.

Read-only snapshots cover installed packages, systemd unit-file states, listening sockets, apt lists/cache, and filesystem contents and metadata under `/etc`, `/opt`, `/usr/local`, the developer home, root SSH directory, and product state. The repeated-apply check permits the documented new command log. When a scenario fails, the runner keeps the last merged CLI output in a private, mode-0600 file under a temporary host directory before deleting the guest. Review it locally and publish only scrubbed observations. SSH fixture keys stay inside the guest.

## Isolation and local checks

Every named OrbStack operation checks the `pipal-root-it-` prefix. Operations on a running machine additionally require this invocation's creation record. The runner refuses to reuse an existing name and uses `--isolated --isolate-network -u ituser`. The first guest write sets the Linux sentinel. All scenarios require it before setup. A trap deletes the machine and lists any remaining integration machines. Unrelated machines are never selected.

OrbStack guests supply Ubuntu userland, apt and systemd. On Apple Silicon, arm64 uses the shared OrbStack kernel directly and amd64 userland runs under emulation. This suite supplies local userland coverage. Signed full-VM and provider results are recorded separately when measured.

```sh
go test ./tests/integration/...
bash tests/integration/test-release.sh
shellcheck -x packaging/install.sh tests/integration/*.sh tests/integration/guest/*.sh tests/integration/scenarios/*.sh
```

Offline Go tests exercise ELF program headers, extraction refusals, starter and home files, and command vectors using synthetic inputs. The release control compiles a tiny synthetic Go input in a temporary directory and compares two independent builds for both targets. It checks the extracted bytes against separately compiled ELFs, both copies of the notice, the starter attribution and the configured archive epoch. Release integrity and vendor download integrity have separate checks. The Linux unit `TestToolPublication/mismatch` supplies a synthetic wrong download digest and requires the staging directory to be empty after refusal. [Release checker](check-release.go) · [Download unit controls](../../internal/system/download_linux_test.go)
