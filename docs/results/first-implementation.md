# Results from the first implementation

These measurements apply to the artifact hashes recorded below. The current suite has a [separate lean results record](integration.md).

## Phase 2a environment and harness checks

Tested on 2026-12-09 using fresh, isolated OrbStack Ubuntu 26.04.1 LTS guests.
Both facts runs used the regular `dev` account for apt queries. Both returned
exit 0 with an empty before/after snapshot diff. The amd64 guest ran under
emulation on Apple Silicon. The arm64 run used explicit experimental opt-in.

```sh
tests/integration/run.sh --arch amd64 00-machine-facts
tests/integration/run.sh --arch arm64 --allow-experimental-platform 00-machine-facts
```

The scenario used the image's existing package lists. For each package,
`apt-cache policy PACKAGE` supplied the candidate. The matching
`apt-cache show PACKAGE=VERSION` record supplied `Architecture` and `Filename`.
These observations establish candidate availability on the test date.
Package installation and the Go CLI acceptance matrix are separate tests.

### amd64

| Package | Apt candidate | Archive architecture | Repository filename |
| --- | --- | --- | --- |
| `git` | `1:2.53.0-1ubuntu1.2` | `amd64` | `pool/main/g/git/git_2.53.0-1ubuntu1.2_amd64.deb` |
| `curl` | `8.18.0-1ubuntu2.8` | `amd64` | `pool/main/c/curl/curl_8.18.0-1ubuntu2.8_amd64.deb` |
| `ca-certificates` | `20261130ubuntu0.26.04.1` | `all` | `pool/main/c/ca-certificates/ca-certificates_20261130ubuntu0.26.04.1_all.deb` |
| `jq` | `1.8.1-4ubuntu2.1` | `amd64` | `pool/main/j/jq/jq_1.8.1-4ubuntu2.1_amd64.deb` |
| `unzip` | `6.0-29ubuntu1` | `amd64` | `pool/main/u/unzip/unzip_6.0-29ubuntu1_amd64.deb` |
| `ripgrep` | `15.1.0-1ubuntu1` | `amd64` | `pool/universe/r/rust-ripgrep/ripgrep_15.1.0-1ubuntu1_amd64.deb` |
| `fd-find` | `10.3.0-2ubuntu1` | `amd64` | `pool/universe/r/rust-fd-find/fd-find_10.3.0-2ubuntu1_amd64.deb` |
| `fzf` | `0.67.0-1` | `amd64` | `pool/universe/f/fzf/fzf_0.67.0-1_amd64.deb` |
| `tmux` | `3.6a-2ubuntu0.2` | `amd64` | `pool/main/t/tmux/tmux_3.6a-2ubuntu0.2_amd64.deb` |
| `neovim` | `0.11.6-1` | `amd64` | `pool/universe/n/neovim/neovim_0.11.6-1_amd64.deb` |

### arm64

| Package | Apt candidate | Archive architecture | Repository filename |
| --- | --- | --- | --- |
| `git` | `1:2.53.0-1ubuntu1.2` | `arm64` | `pool/main/g/git/git_2.53.0-1ubuntu1.2_arm64.deb` |
| `curl` | `8.18.0-1ubuntu2.8` | `arm64` | `pool/main/c/curl/curl_8.18.0-1ubuntu2.8_arm64.deb` |
| `ca-certificates` | `20261130ubuntu0.26.04.1` | `all` | `pool/main/c/ca-certificates/ca-certificates_20261130ubuntu0.26.04.1_all.deb` |
| `jq` | `1.8.1-4ubuntu2.1` | `arm64` | `pool/main/j/jq/jq_1.8.1-4ubuntu2.1_arm64.deb` |
| `unzip` | `6.0-29ubuntu1` | `arm64` | `pool/main/u/unzip/unzip_6.0-29ubuntu1_arm64.deb` |
| `ripgrep` | `15.1.0-1ubuntu1` | `arm64` | `pool/universe/r/rust-ripgrep/ripgrep_15.1.0-1ubuntu1_arm64.deb` |
| `fd-find` | `10.3.0-2ubuntu1` | `arm64` | `pool/universe/r/rust-fd-find/fd-find_10.3.0-2ubuntu1_arm64.deb` |
| `fzf` | `0.67.0-1` | `arm64` | `pool/universe/f/fzf/fzf_0.67.0-1_arm64.deb` |
| `tmux` | `3.6a-2ubuntu0.2` | `arm64` | `pool/main/t/tmux/tmux_3.6a-2ubuntu0.2_arm64.deb` |
| `neovim` | `0.11.6-1` | `arm64` | `pool/universe/n/neovim/neovim_0.11.6-1_arm64.deb` |

### Other observations

- Both guests reported `degraded` from systemd and had no cloud-init package.
  The prepared doctor scenarios require a warning for degraded systemd and a
  skipped finding for absent cloud-init. Actual CLI output awaits phase 2b.
- A separate arm64 plumbing run created `ituser` as the default account.
  It had UID 501 and passwordless sudo, and `dev` was absent. A private passwd
  view hid the test login. The original lookup worked after the namespace
  exited. The encompassing facts snapshot diff was empty. An earlier test had
  stopped on an incorrect UID-at-least-1000 assumption. The corrected check
  verifies a non-root caller.
- ShellCheck and Bash syntax checks passed. Dry runs selected the appropriate
  image-specific scenarios. Synthetic JSON controls exercised exit/status
  agreement, both specified fresh-image statuses and seven config diagnostics.
- One amd64 creation attempt failed during OrbStack image provisioning with
  an apt index checksum error, before the guest scenario started. The retry
  on a fresh guest supplied the amd64 results above.
- Cleanup traps deleted all four successfully created guests, including the
  unsuccessful plumbing run. The final names-only inventory showed zero guests
  from these runs and one unrelated integration guest.
  The failed provisioning attempt also left no retained guest.

Phase 2a used the image tools and synthetic fixtures. The release results below
identify the binaries used for phase 2b.

### Doctor contract follow-up

`python3 -IB tests/integration/test_doctor_contract.py` passed all six synthetic
tests. They check exit 1 for invalid content, key-specific details in the failed
`config.file` finding, four simultaneous problems, and continued reporting of
every check seen with a valid control. Negative controls reject exit 2 for
invalid content, an omitted finding and diagnostics attached to the wrong check.
Other controls verify the missing-default skip and init guidance, trust warnings
and the effect of an unrelated failure on the final exit status.

The prepared guest scenario also checks exit 2 for explicitly missing paths
and root-owned files unreadable by the developer, at both the default path
and a custom path.
The separate M1 contract requires valid configuration for plan, apply and
status, with exit 2 for invalid configuration.

## OpenSSH connection context

On 2026-12-09, fresh isolated Ubuntu 26.04.1 LTS OrbStack guests on amd64 and
experimental arm64 ran `01-sshd-context`. Each had the Ubuntu
`openssh-server` and `openssh-client` packages at `1:10.2p1-2ubuntu3.8`.
The test started a controlled loopback daemon, authenticated with a disposable
root key and recorded the server-selected Match marker in that session.
These fixtures deliberately use a test configuration.

```sh
/usr/sbin/sshd -T -C 'user=root,host=127.0.0.1,addr=127.0.0.1,laddr=127.0.0.1,lport=22'
```

| Observed with `UseDNS no` | amd64 and arm64 |
| --- | --- |
| Actual authenticated session | Peer and local address both loopback, server port 22, marker `root-loopback`. The ephemeral client port is omitted from the query. |
| Complete root tuple | `pubkeyauthentication yes`, `permitrootlogin prohibit-password`, `authorizedkeysfile .ssh/authorized_keys .ssh/fixture-extra`, `authorizedkeyscommand /usr/bin/false`, `authorizedkeyscommanduser nobody`. |
| Change only host, peer address, local address or server port | Each selected `authorizedkeysfile .ssh/authorized_keys` and `authorizedkeyscommand none`. |
| Substitute only `user=ituser` | `pubkeyauthentication no`, `authorizedkeysfile /etc/ssh/fixture-keys/%u`. OpenSSH left the token literal. |
| Substitute server port 2222 or 2223 | `permitrootlogin forced-commands-only` or `permitrootlogin no`, respectively. Only port 22 actually listened. |
| Omit `-C`, or pass only `-C user=root` | Both exited 255 with `'Match LocalPort' in configuration but 'lport' not in connection test specification.` |
| Complete root query run as the unprivileged user | Exit 1 on both guests. |

A further arm64 run set `UseDNS yes` for a forward-confirmed synthetic loopback
peer. The authenticated session reported marker `named-peer`. With
`-C user=root,host=peer.example.com,addr=127.0.0.3,laddr=127.0.0.1,lport=22`,
the query included `.ssh/fixture-named-peer`. With the numeric peer substituted
for `host`, it returned the default file. All three successful runs deleted
their guests. Each used a private client identity and pinned the server key.

## Reviewed M0 release

Built `0.1.0-dev` on 2026-12-09 with Go 1.27.4 on darwin/arm64.
The frozen 45-file M0 source manifest SHA-256 was
`215bf16b57119e8eff045de9f3d1d35bcdf74fee2380fe68f32410bcaff555e0`.
Applying the reviewed six-file patch
`92e5fefaf08d4d255e834d5130fd0f9daacfd42965eb986b653689230d83b3d5`
to a separate copy produced source manifest
`9a5e8e6b532ae6dd9b6853bc29d5243f6f410ecafbb290139bba8c23940b9124`.
Each manifest hashes sorted lines of the form `SHA256(file)  relative/path\n`
over the core snapshot including its module, examples and license.

| linux target | Release tarball SHA-256 | Installed payload SHA-256 |
| --- | --- | --- |
| amd64 | `324df7c6ecdc9ea9ccba56852859c539e83b5108590dc38a21c7119a7aead9cc` | `266c0791dd75fbd3ba00b422ad5f2346e9765ca5690dff0be9a61f7d953c667e` |
| arm64 | `53263c922926cf5cfcebb020a4d1c5d0b67b89264e44fe4247e8ccb9fd3eff31` | `90b2867dd9a2693a8f44014e5e00808225cfd99f1952975ada3a135672a4b404` |

`go run ./packaging/build-release.go` recompiled and compressed each target
twice at epoch zero and compared the complete bytes. Both payloads matched the
independent corrected build. All six archive entries had sorted names,
normalized modes, zero IDs and mtimes and empty owner names. The gzip headers
had no stored filename or timestamp.

The original arm64 run exposed a harness mismatch. It expected a decoded key
path for an unterminated TOML string. The CLI identified line 3. The corrected
scenario requires that line, failed `config.file`, exit 1, continued execution
of all checks and omission of the synthetic input canary from both streams.
Parsed validation errors still require each problem's key path.

Both corrected-M0 releases in the table passed all seven checks on fresh
Resolute guests. The checks were machine facts, snapshot control, offline
installer, version, doctor, init and config validation. Both root and the
developer received exactly 28 doctor findings with `platform.python` absent.
The arm64 run used `--allow-experimental-platform` and also tested refusal
without it. Noble arm64 passed both unsupported-platform checks. Subsequent
installer tests added PID 1 and source-staging coverage.

## Stock Ubuntu cloud-image SSH evidence

On 2026-12-09 an isolated native arm64 OrbStack guest booted Canonical's
released amd64 Ubuntu 26.04 cloud disk under local QEMU/TCG and UEFI. The
published image serial was `20261129`. The signed SHA-256 for
`ubuntu-26.04-server-cloudimg-amd64.img` was
`28e6cfe70a195c262710462f8047639f7948b48adcb4a3f1417fe1a53850ab6d`.
The outer guest verified `SHA256SUMS.gpg` against Ubuntu's packaged cloud
image keyring, checked the disk and booted a writable overlay. The VM
identified Ubuntu 26.04.1 LTS, kernel `7.0.0-44-generic` and virtualization
`qemu`. OpenSSH server was `1:10.2p1-2ubuntu3.8` and cloud-init was
`26.2-0ubuntu1~26.04.2`. [Canonical release index](https://cloud-images.ubuntu.com/releases/resolute/release/)

The NoCloud seed supplied an ephemeral login key and the test sentinel.
Cloud-init reached `done` with no fatal errors and one category of recoverable
messages (status command exit 2). Before boot, the harness extracted the SSH
configuration from the verified disk. The complete postboot file inventory
matched it byte for byte.

| Daemon configuration | SHA-256 before and after boot |
| --- | --- |
| `sshd_config` | `f5f0b40412fd9a84b787d967efbcb576728d398e8d40d0d32c825004a04a4999` |
| `sshd_config.d/60-cloudimg-settings.conf` | `474ef6932d6b998ec97b122a9d86af024b988d64c243f3caf01dd9e5ed41618e` |

The test took peer, local address and server port from the image's default
Ubuntu user's authenticated connection through an outer-loopback-only SSH
forward. It ran the following query through sudo for the effective root
settings in that context. The client source port is excluded.

```sh
/usr/sbin/sshd -T -C "user=root,host=$peer,addr=$peer,laddr=$local_addr,lport=$port"
```

`usedns no`, `permitrootlogin prohibit-password`, `pubkeyauthentication yes`
and `authenticationmethods any` passed. ForceCommand, ChrootDirectory and
RevokedKeys each reported `none`. All four allow/deny user/group directives
were absent. Ed25519 and both RSA SHA-2 algorithms were present, and
`requiredrsasize` was 1024. Root's file sources included
`.ssh/authorized_keys`, with `authorizedkeyscommand none`. Root owned
`/root/.ssh` at 0700 and its regular `authorized_keys` at 0600. The
projection preserves the reported lines and their order, including the second
authorized file source. [Scrubbed effective settings](../../tests/integration/fixtures/ubuntu-26.04-stock-sshd-root.txt)

Two independent environment probes produced byte-identical projections and
matching SSH configuration hashes. Both removed the VM and outer guest.
One earlier harness attempt expected a generic partition type. Another
stopped on cloud-init's recoverable exit 2. Both guests were deleted. Actual
Pipal Root seeding and a second developer login remain M1 acceptance checks.

### Signed arm64 cloud-image SSH evidence

A separate disposable QEMU VM booted Canonical's signed arm64 disk on
2026-12-09. The image identified itself as server build `20261129`, Ubuntu
26.04.1 LTS. Its SHA-256 was
`acb311a9343b123eab094ffd2bc21ba29dea96a39d40f24f0aff3feef1492a89`.
It ran its own `7.0.0-44-generic` kernel, OpenSSH server
`1:10.2p1-2ubuntu3.8` and cloud-init `26.2-0ubuntu1~26.04.2`. The
network-restricted SSH probe completed cloud-init with one recoverable
message category and no fatal errors. The apt probe had outbound archive
access and completed cloud-init with exit 0.

Both SSH configuration files matched the arm64 disk before boot and had the
same hashes as the amd64 files above. All 12 exported effective root settings
also matched the existing fixture byte for byte. The qualifying plain key
policy passed. The root SSH directory and its regular source file were
root-owned, with modes 0700 and 0600. This probe inspected the stock daemon
over an authenticated session. First developer enrollment and subsequent
login still require the reviewed product. [Shared stock SSH fixture](../../tests/integration/fixtures/ubuntu-26.04-stock-sshd-root.txt)

## Final M0 installer acceptance

On 2026-12-09 the final release used the same corrected 45-file M0 source and
the two reviewed CLI payload hashes above. The final installer SHA-256 was
`fa2fc15567f9b8b808ff1ebc9d10faa40eecd2a204fbc4fca146fb930de3f888`.
The final `SHA256SUMS` manifest hashed to
`aafcf7c42c2c55f1609656738c035e0fc97324175fc1da464ea39faba44d1d60`.

| Final archive for `0.1.0-dev` | SHA-256 |
| --- | --- |
| `pipal-root-0.1.0-dev-linux-amd64.tar.gz` | `fdb660ac518a4c55e324f61e570d74d8336f9e8e3f3a193474e928fb80d04121` |
| `pipal-root-0.1.0-dev-linux-arm64.tar.gz` | `978e2dce3ae8ec767ad17eed17e2e373289e91e4fdef8faa7c780bca4ba5eb16` |

The final target runs used `--release-dir DIR --check-installer`. Each guest
verified the transferred manifest against the builder's digest, both selected
archive checksums, the six-entry layout and the static ELF architectures.
`version`, `doctor`, `init` and config validation used the installed binary.

| Actual check | Ubuntu 26.04.1 amd64, OrbStack | Ubuntu 26.04.1 arm64, OrbStack with experimental opt-in |
| --- | --- | --- |
| 00 machine facts, empty snapshot diff | Pass | Pass |
| Snapshot helper, negative and positive controls | Pass | Pass |
| Offline installer, refusal and repeat tests | Pass | Pass |
| 10 version, text and JSON as developer and root | Pass | Pass |
| 11 doctor, both roles and output modes, empty diffs | 28 findings, `platform.python` absent | 28 findings, `platform.python` absent |
| 12 init, preview and repeat behavior | Pass | Pass |
| 13 missing, malformed, invalid and untrusted config | Pass | Pass |
| **Harness total** | **7 passed, 0 failed** | **7 passed, 0 failed** |

The offline installation succeeded in a private network namespace with only
loopback. An identical reinstall exited 0 with an empty diff. Both
architectures rejected a real non-systemd PID 1 and an empty PID 1 evidence
file with exit 3. A writable staging ancestor, a group-writable binary and a
non-root-owned input each returned 1. Every refusal left the destination and
other snapshot surfaces unchanged. The same checks covered foreign
architecture, non-root installation, a foreign launcher and different bytes
at an existing version. Arm64 also required the experimental flag.

### Unsupported release and provisioning

| Ubuntu 24.04 guest | Result with final archive |
| --- | --- |
| OrbStack Noble arm64 | 2/2 checks passed. Installer, doctor and init exited 3. Version worked. All refusal diffs were empty. |
| Stock Ubuntu 24.04.5 Noble amd64 under local QEMU | The signed cloud VM passed the installer and `14-unsupported` checks (one outer scenario). Installer, doctor and init exited 3, version worked and the snapshots matched. |

Direct amd64 `orb create ubuntu:noble` attempts failed before test execution
because Ubuntu mirrors served indexes with unexpected sizes or hashes. For
the amd64 result above, a fresh isolated arm64 Orb guest booted Canonical's
Noble disk, serial `20261017`, signed image SHA-256
`04e8f2461a16a44e78a370284471f29616cdd9baf1893df25807b71f985b6c94`.
An initial fallback run rejected an incorrect pin before boot. The retry
verified the signed disk entry, completed cloud-init (exit 0), confirmed
`dpkg --print-architecture` returned `amd64` and exercised the unpacked
final binary. [Canonical Noble release index](https://cloud-images.ubuntu.com/releases/noble/release/)

### Earlier builds

| Build | amd64 archive SHA-256 | arm64 archive SHA-256 | Outcome |
| --- | --- | --- | --- |
| Original frozen M0 before removing the host Python probe | `a0f70671dd15616ccce9f5d8de007d105ea933eef566533c50b2aa15d069ee28` | `5103eee058750ca307455fed5f82461bf1223856b20a651bd841f3ec1d6db1b8` | Arm64 passed six checks, then exposed the TOML line diagnostic mismatch. The amd64 driver exited 127 before checks. Subsequent runs used fixed copies of the suite. |
| Corrected core before installer PID/staging review | `324df7c6ecdc9ea9ccba56852859c539e83b5108590dc38a21c7119a7aead9cc` | `53263c922926cf5cfcebb020a4d1c5d0b67b89264e44fe4247e8ccb9fd3eff31` | 7/7 on each supported test target, 2/2 on Noble arm64. |
| First installer with PID/staging checks | `b550183ca4e39a89ab53f72b1034a01b4ab92fb6f88d44db3284f895e3779134` | `7646dcdce98e9fff27556da628fe91d88ddcfb486141017e1ef887c1cdea6006` | 7/7 on each target, 2/2 on Noble arm64. The final installer separates the staged metadata and byte-comparison failure messages. |

The final builder compared independent recompilations at epoch 0 and also
passed with `SOURCE_DATE_EPOCH=123456789`. Independent inspection found the
requested tar mtime, modes, IDs, empty owner names, gzip header and reviewed
payload at both epochs on both architectures. Packaging passed `go vet`.
These builds used one Go toolchain on one Mac.

The two early M1 preview binaries were held. Subsequent M1 results apply to
the separately identified candidate below.

## Reviewed M1 diagnostic candidate

The integration run used one M1 source archive on 2026-12-09.
Its SHA-256 was `8033aaeb5db49d7b89fe19bb9fff9b932fa912d733fd26f3f5dc5046d8a0d3f9`.
The release builder used that archive in a separate tree. The snapshot omitted
`LICENSE`, so the packaging inputs include the reviewed M0 license and final
offline installer. The built payloads matched the reference binaries byte for
byte. The guest runner checks the supplied binary digest after installation
and before the first CLI command. M0 artifacts remain in their own directory.

| M1 target, version `0.1.0-dev` | Archive SHA-256 | Reviewed payload SHA-256 |
| --- | --- | --- |
| amd64 | `b5016f80e02e9d90e52abe24fb6cd774f8205faaa1d0017d00af4dee305564fc` | `3e18dedd445b6d0bd8dae629837ba9a48bb0a87323f495a79f182258dd7ae027` |
| arm64 | `9af18f8ab37e21db760ca87eae1bd91ea951effb1cf79b63d3fac7122c93d965` | `550a7a741c5b4196d8aff277515b550a26c38a76ff97d4a08945fb5d68d73905` |

### Fresh log directory metadata

On 2026-12-09 all four fresh environments returned the same direct `stat`
result for `/var/log`, before any product apply.

| Environment | Owner and group | Numeric IDs | Mode |
| --- | --- | --- | --- |
| OrbStack Ubuntu 26.04.1 LTS, native arm64 | root:syslog | 0:101 | 0775 |
| OrbStack Ubuntu 26.04.1 LTS, emulated amd64 | root:syslog | 0:101 | 0775 |
| Signed Canonical amd64 cloud disk, serial `20261129`, QEMU with its own kernel | root:syslog | 0:101 | 0775 |
| Signed Canonical arm64 cloud disk, serial `20261129`, QEMU with its own kernel | root:syslog | 0:101 | 0775 |

The exact line was `/var/log uid=0 gid=101 owner=root group=syslog mode=775 type=directory`.
`/var/lib` was root:root 0755 and `/run/lock` was root:root 1777.
The Pipal Root state directory, its journal and log directories, state file,
both lock locations and the historical separate log directory were absent.

### First M1 diagnostic runs

These runs used the reviewed payloads above on 2026-12-09. Each runner
verified the unpacked and installed binary before the first CLI invocation.

| Scenario and environment | Observation |
| --- | --- |
| `19-m1-inspect`, native arm64 and emulated amd64 OrbStack | Both passed. The root and developer inspections returned valid documents, and the before/after system snapshots matched. |
| `20-account-mixed`, native arm64 OrbStack | A real root SSH login worked. Plan selected two plain keys and counted two option-bearing entries, two malformed entries and one command source as skipped. The first apply exited 1. A fresh reproduction reported `unsafe directory /var/log`. |
| `20-account-mixed`, emulated amd64 OrbStack | A real root login worked. The key resource reported `unknown` and selected zero keys. The scenario stopped before apply. |
| `18-session-plan`, both OrbStack guests | The authenticated connection supplied a tuple and the direct effective-settings query worked on both. Native arm64 exposed three recognized SSH daemon ancestors, 12 socket descriptors and two matching established TCP rows. Plan selected the fixture key. Under amd64 emulation the three counts were zero. Plan reported `The current SSH connection endpoints could not be verified`. Both snapshot diffs were empty. |
| `29-stock-account`, signed amd64 cloud VM | Root authenticated to the untouched daemon with the plain fixture key. Plan selected that key, skipped one option-bearing entry and one absent or untrusted file source, and reported the core apt transaction as unknown. First apply failed. The captured diagnostic did not establish the precise failure site. |
| `17-stock-plan`, separate signed amd64 cloud VM | The initial inspection compared snapshots across three SSH sessions. The snapshots differed. The affected surface and cause were not captured. This run supplies no read-only pass for the stock plan. |

After the reproduced arm64 refusal, the old lock at
`/run/lock/pipal-root.lock` existed with root:root ownership and mode 0600.
The probe found `/var/lib/pipal-root/state.json` absent. It did not measure the
post-failure state or journal **directories**. The fresh directory observations
above were taken before apply on separate guests. The stock VM and emulated
OrbStack results describe different SSH environments.

The diagnostic guests were deleted. Full first apply, developer key login,
absence of sudo, installed core packages and kernel reboot still require a
reviewed replacement. The original diagnostic candidate predates the decision
to place logs and the lock under the trusted state directory.

### Stock apt candidates before and after refresh

On 2026-12-09 a disposable writable overlay of each signed Canonical image
ran the environment probe. Both were Ubuntu 26.04.1 LTS server build
`20261129`. On arm64 the installed `apt` version was `3.2.1ubuntu0.1`.
The enabled suites and binary indexes were identical across architectures.

| Configured suite | Enabled components | Native binary indexes at boot | After refreshing only configured sources |
| --- | --- | --- | --- |
| `resolute` | main, universe, restricted, multiverse | main, restricted | all four |
| `resolute-updates` | main, universe, restricted, multiverse | main, restricted | all four |
| `resolute-security` | main, universe, restricted, multiverse | main, restricted | all four |
| `resolute-backports` | main, universe, restricted, multiverse | none | universe |

The unprivileged stock login ran this read-only diagnostic separately for
each name. Both apt cache file options have empty values.

```sh
apt-cache -o Dir::Cache::pkgcache= -o Dir::Cache::srcpkgcache= policy -- NAME
```

All policy queries exited 0 with empty stderr. Unknown names (`ripgrep`,
`fd-find`, `fzf` and a synthetic absent name) also had empty stdout. For
`neovim` stdout showed `Installed: (none)`, `Candidate: (none)` and an empty
version table. For `unzip` it showed candidate `6.0-29ubuntu1` from main.
Before refresh the missing-only simulation exited 100 for root and the stock
login. It reported three unlocatable packages and no installation candidate
for neovim. It emitted no transaction summary, install or removal rows. The
unprivileged command also emitted apt's four-line simulation notice on stdout.

```sh
apt-get install --simulate --no-remove --no-install-recommends unzip ripgrep fd-find fzf neovim
apt-get -o Acquire::Retries=2 -o APT::Update::Error-Mode=any update
```

Both refreshes exited 0. The following observed candidate versions matched
on amd64 and arm64. The two fixtures preserve the native architecture on
each repository policy line. The refresh supplied the four missing candidates
without enabling any component or editing a source file.

| Package | Candidate at first boot | Candidate after refresh |
| --- | --- | --- |
| git | `1:2.53.0-1ubuntu1.1` | `1:2.53.0-1ubuntu1.2` |
| curl | `8.18.0-1ubuntu2.8` | `8.18.0-1ubuntu2.8` |
| ca-certificates | `20260816ubuntu0.26.04.2` | `20261130ubuntu0.26.04.1` |
| jq | `1.8.1-4ubuntu2` | `1.8.1-4ubuntu2.1` |
| unzip | `6.0-29ubuntu1` | `6.0-29ubuntu1` |
| ripgrep | empty stdout | `15.1.0-1ubuntu1` |
| fd-find | empty stdout | `10.3.0-2ubuntu1` |
| fzf | empty stdout | `0.67.0-1` |
| tmux | `3.6a-2ubuntu0.2` | `3.6a-2ubuntu0.2` |
| neovim | `(none)` | `0.11.6-1` |

For each image the source-file manifest SHA-256 was
`763627165160cc0740f4a1491a6296bb377333b51d7d8d844915d8cefbe89a6b`
before and after refresh. Each value covers the names and bytes of enabled
and disabled `.list` and `.sources` files in the standard source locations.
At both stages, metadata and byte comparisons of apt configuration, lists
and cache files around all policy and simulation commands were empty.

| Signed amd64 and arm64 VMs after refresh | Exit | Apt summary on each |
| --- | --- | --- |
| Five missing packages, root and stock login | 0 | `0 upgraded, 13 newly installed, 0 to remove and 73 not upgraded.` |
| All ten packages explicitly requested, root | 0 | `5 upgraded, 13 newly installed, 0 to remove and 68 not upgraded.` |

The second transaction included upgrades to ca-certificates, git-man, git,
jq and libjq1. Only the request for the five uninstalled packages met the
unattended install-only rule. The environment probes installed no core
packages. The fixtures preserve stdout, stderr and exit codes, including
blank lines, summaries, and every `Inst` and `Conf` row. It replaces archive
authorities with `<configured-archive>`. Labels and `(empty)` come from the
harness. [Complete amd64 apt transcript](../../tests/integration/fixtures/ubuntu-26.04-amd64-apt.txt) · [Complete arm64 apt transcript](../../tests/integration/fixtures/ubuntu-26.04-arm64-apt.txt)

### Infrastructure and cleanup

During arm64 bring-up, the PCI network device first requested an absent
PXE option ROM. Disabling the unused network boot ROM allowed QEMU to start.
With the `max` virtual CPU, the VM then stopped making progress after the
77-byte UEFI banner. Using a Cortex-A76 virtual CPU and the GICv3 machine
booted the same verified disk. These changes affected the outer emulator.
The guest used the image's original SSH and apt configuration. All attempts
deleted their guests, including the firmware-stalled one.

The two final `16-stock-apt-refresh` runs and the independent arm64
`02-stock-cloud` run each reported `1 passed, 0 failed`. The final
`orb list -q` inventory showed zero `pipal-root-it-*` guests and one
unrelated machine. Only the matching integration names were displayed.

Preparation for the replacement candidate passed ShellCheck and Bash syntax
checks, seven doctor contract tests and a synthetic stock-plan check with one
positive and six negative controls. All 24 environment and M1 scenario
selections passed dry-run routing for each architecture. Each rejected the
default `dev` provisioning account. Scenarios for the new state/lock tree,
one-time enrollment, recovery, revised transaction and post-reboot core
state await product execution.

## Replacement M1 acceptance

On 2026-12-09 the reviewed replacement source archive had SHA-256
`17858c4d75f5e68dedd19613a8be3eee667ac006f921ffd3556b46edf9a11ef1`.
Its source-file manifest hashed to
`2371490f719d4fb1ca561ed1f34af8f92de88017edc0e6ab6d5a9ef47d3ee29c`.
Every source entry verified in an independent temporary tree. Go 1.27.4
built each target twice at epoch zero and compared both archives. Both ELF
payloads also matched the supplied reviewed binaries byte for byte. The
release manifest SHA-256 was
`6cb314be4800868f2a04aa99b5b392a33766167c36d6a4a099da7a51e60e0605`.

| Version `0.1.0-dev` | Release archive SHA-256 | Verified installed ELF SHA-256 |
| --- | --- | --- |
| amd64 | `a0f5fb5b9f610de58a7621882f8735606e4aa1beee9181fe6505b95f632dc827` | `878c14a18de69885e4dd8251331be03489ad6d9325890d96382edae7b6e61603` |
| arm64 | `f8164d09ee70b7fcf0ff6fa8e1534648d8a0e9aad83542950cc3fe870726a720` | `81689f4bf0986e2cb130dc33d0abe763eed241ba1e0c4450b01ac5e1ab777e3b` |

### First signed stock provisioning attempts

Both first runs verified the installed digest, the original sshd configuration
and the real root SSH session. Plan selected the plain root fixture key and
reported the stock option-bearing entry separately. Both adjacent no-op
controls and plan snapshots, including the apt lists and caches, were equal.
The structured missing-candidate list and estimated install matched independent
apt and dpkg observations.

The first amd64 apply failed in package processing after creating the
developer and recording the key seed. The retained human diagnostic
identified an unestablished apt transaction. That run's export did not
preserve the failing command's exit, streams, elapsed time or exact phase.
The failure provides no basis to assign a timeout, stderr or summary cause.
The arm64 first run recorded a failed refresh with exit 100, one successful
retry, a successful post-refresh simulation and revised-transaction
confirmation. It installed all ten core packages and the fd link.
Replaying the simulation against the original dpkg status and refreshed
indexes verified all 13 new package versions. No existing package changed.
Both the printed and logged transaction contained the additions and versions.

The original no-sudo assertion interpreted `sudo -l -U dev` exit 0 as a
grant. A later policy check on these same stock guests established denial.
The original arm64 run stopped before its repeat and reboot checks.
While these first drivers were running, replacing the temporary driver file
caused a shell EOF during the summary. The guest scenario failures and
deletion records were preserved. Subsequent stock runs use independent
immutable suite copies and inspect the actual guest results.

### Effective sudo policy on the signed images

The two independently queried stock guests gave identical C-locale results
with `sudo-rs 0.2.13-0ubuntu1.2`. Root ran `sudo -n -l -U USER`.
Each account separately ran `sudo -n -u root -- /usr/bin/id -u`. Guest
hostnames in the listing are represented by `<guest>`.

| Account | UID, GID, groups | Full effective listing, exit 0 in all cases | Actual root probe |
| --- | --- | --- | --- |
| Provisioned stock login `ubuntu` | 1000, 1000, `1000 4 24 27 30 102` | `User ubuntu may run the following commands on <guest>:` followed by `(ALL : ALL) ALL` and `(ALL) NOPASSWD: ALL` | Exit 0, effective UID 0 |
| Negative control `nobody` | 65534, 65534, `65534` | `User nobody is not allowed to run sudo on <guest>.` | Exit 1, no root UID |
| Pipal Root-created `dev` | 1001, 1001, `1001` | `User dev is not allowed to run sudo on <guest>.` | Exit 1, no root UID |

An independent native arm64 OrbStack guest also compared its sudo-enabled
UID 501 default login with a newly created UID 1000 account. Both listings
returned 0. The new account's listing explicitly denied sudo and its root
probe exited 1. The updated harness accepts a negative result only with an
explicit complete policy denial and a denied operation. Restricted grants,
password-required grants and unrecognized listings cannot pass.

### Stock apt simulation timing under QEMU TCG

These measurements used the replacement payloads in the table above and the
15-second query deadline. Both outer OrbStack guests were native arm64 on
Apple Silicon. Both inner signed Canonical VMs ran QEMU **software translation**,
including the arm64 guest on a matching host ISA. Each VM had two virtual CPUs
and 2048 MiB of RAM. Other disposable VMs were running concurrently. The
measurements establish behavior on this topology. Native-server performance
remains unmeasured.

The immutable guest launcher SHA-256 was
`234ca6be0173d50b08a5e65e617400ffed8d74a4405e5981bc977e787bfa61ed`.
The outer runner hashed to
`a37a54e39536f23496dd98165b09bf4e29b48682ea0142442a0d5f2ff439fbf4`.
The launcher unconditionally selected these arguments. The arm64 invocation
was verified in the timed VM's live outer process. The timed amd64 VM had
already been deleted when checking live emulator argv. A separate controlled
amd64 VM corroborated its launcher selection. The two live processes
reported QEMU 10.2.1, Ubuntu package `1:10.2.1+ds-1ubuntu3.4`.

```text
qemu-system-x86_64  -accel tcg -machine q35 -cpu max -smp 2 -m 2048
qemu-system-aarch64 -accel tcg -machine virt,gic-version=3 -cpu cortex-a76 -smp 2 -m 2048
```

Both product audits recorded the same argv for every listed simulation.

```sh
apt-get install --simulate --no-remove --no-install-recommends -o Dir::Cache::pkgcache= -o Dir::Cache::srcpkgcache= -- unzip ripgrep fd-find fzf neovim
```

| Observed product step | Signed amd64 | Signed arm64 |
| --- | --- | --- |
| Standalone initial plan, process timing | 2.65 s | 3.05 s |
| Two initial apply inspections | 2.50 s, 3.28 s. Both exit 100. | 2.48 s, 2.53 s. Both exit 100. |
| Transient refresh unit | Exit 0, journal step done | Exit 0, journal step done |
| Post-refresh simulation | **15.11 s, exit 124**, stderr `command timed out`. No summary, zero recorded Inst/Conf/Remv. Journal step failed. | **12.27 s, exit 0**. Empty stderr, 13 Inst, 13 Conf, zero Remv. Journal step done. |
| Confirmation recheck | Unreached | **13.66 s, exit 0**. Empty stderr, 13 Inst, 13 Conf, zero Remv. |
| Transient install unit | Unreached | Exit 0, journal step done |

All four initial apply inspections emitted the three package lookup errors
and the no-candidate error for neovim recorded in the apt fixtures. Each had
zero Inst/Conf/Remv and no summary. Both successful arm64 simulations emitted
`0 upgraded, 13 newly installed, 0 to remove and 73 not upgraded.` The
amd64 journal recorded `apt simulation exited 124 without an established
transaction. Inspect apt sources and dependencies`. The earlier uninstrumented
amd64 failure remains unclassified.

Exit codes, stderr, row counts and summaries in the table came from the
product's JSON log. The log has no duration field. A read-only process sampler
used kernel process start ticks and the next disappearance observed on a
0.4-second sampling interval. Times are observed upper elapsed values in the
guest, including scheduling latency. The standalone plan has timing evidence
only. Source inspection establishes that this build sets `LANG=C.UTF-8`,
`LC_ALL=C.UTF-8` and `DEBIAN_FRONTEND=noninteractive` for apt. The first
sampler exported the frontend but its allowlist omitted the C.UTF-8 values.
Later probes also capture those locale values. Both guests had an
unattended-upgrades shutdown waiter using `--wait-for-signal`. The two
apt-daily service units were inactive when sampled.

**Independent amd64 check after failure.** On the same overlay the harness
ran the following read-only command with `LC_ALL=C` and no 15-second
product deadline. It exited 0. Its summary was `0 upgraded, 13 newly
installed, 0 to remove and 73 not upgraded.` The sampler observed its start.
Guest deletion ended the stream before its elapsed time was established.
The product did not retry the timed-out simulation or start an install.

```sh
apt-get -o Dir::Cache::pkgcache= -o Dir::Cache::srcpkgcache= install --simulate --no-remove --no-install-recommends unzip ripgrep fd-find fzf neovim
```

The machine-readable traces preserve observed command order, safe argument
and environment fields, process samples, unit results and journal transitions.
[amd64 product trace](../../tests/integration/fixtures/ubuntu-26.04-amd64-m1-apt.jsonl) · [arm64 product trace](../../tests/integration/fixtures/ubuntu-26.04-arm64-m1-apt.jsonl)

### Stock arm64 account, core and reboot

The instrumented `29-stock-account` passed 1/1 with the experimental arm64
opt-in. The installer copied the verified ELF. The two original daemon
configuration files still matched the signed disk. On the authenticated
root connection the reviewed tool selected and seeded the intended plain
key. A second independent session authenticated as the newly created
non-sudo developer before releasing the root connection. The full effective
policy and control checks above also passed in this run.

All ten requested packages were installed and `/usr/local/bin/fd` pointed to
`/usr/bin/fdfind`. The full dpkg inventory delta matched all 13
name/version pairs from an independent simulation using the original dpkg
status and refreshed indexes. No preexisting version changed and no package
was removed. Original apt configuration bytes, the emitted transaction and
the log transaction all verified. The canonical lock and log had root:root
ownership and modes 0600 and 0640, respectively.

The second plan offered zero actions. The repeat apply preserved the
developer file, original enrollment receipt and complete managed snapshot.
The inner VM then performed `systemctl reboot`. Its kernel boot ID changed.
The developer reauthenticated with the pinned host key, sudo remained
denied, status parsed, and core packages and the fd link survived. The
runner deleted the VM and its outer guest.

### Replacement scenario observations

| Scenario | Native arm64 OrbStack, experimental opt-in | Other observed coverage |
| --- | --- | --- |
| 19, read-only plan and status | Pass | Emulated amd64 OrbStack passed. |
| 20–22, mixed keys, no eligible keys and forced-command policy | All three passed, including real second login for the mixed case and full sudo policy controls. | Controlled amd64 VMs authenticated root. First applies stopped before state bootstrap. |
| 23, nonstandard developer destination | **Fail.** Account and core completed, no key was seeded and sudo was denied. The human follow-up omitted the observed `/etc/ssh/pipal-root-it-keys/%u` path and its expansion for dev. The path assertion is retained. | The amd64 controlled setup exited 100 before establishing this assertion. |
| 24, interactive confirmation | Pass. The key removed at the prompt stayed out and the replacement key was omitted. | Controlled amd64 did not complete interactive apply. |
| 25, conflict and lock resistance | Pass, including the trusted administrator's exit 4 and unprivileged refusal. | Emulated amd64 passed. |
| 26, interrupted apt | Pass. The real unit survived interruption and installed pending packages. Retry converged. Canonical lock access was denied before, during and after apply. | Emulated amd64 passed on a fresh retry after an Orb provisioning timeout. |
| 27, restart | Both pre- and post-restart checks passed. | Emulated amd64 passed both checks. These Orb restarts measured PID 1. The signed arm64 VM result above measured a kernel reboot. |
| 28, existing account | Pass. UID ≥1000, groups, sudo grants, original metadata and key bytes were preserved. Corrupting its actual prior journal produced a zero-change refusal. | Controlled amd64 failed after a verified root login. The trusted state directory and lock existed. The receipt, journal and log directories were absent. The exported record did not establish the cause. |
| 29, stock account and core | See the signed arm64 VM pass above. | Signed amd64 stopped at the post-refresh deadline. |
| 30–33, key eligibility, existing file and symlinks | All four passed. | Controlled amd64 policy case 30 passed. Cases 31–33 failed on their first apply with exit 1. State and receipt were absent in 31 and 33. Case 32 had a trusted state directory and no receipt. These captures did not identify the cause. |
| 34, UID below 1000 | Pass for both values of `create_developer`. Both named plan conflicts and complete refusal snapshots verified. | Emulated amd64 passed both variants. |
| 35, one-time enrollment | Pass. After the successful seed, editing, replacing, removing and disabling enrollment left the developer's bytes or absence and the original receipt intact. File-access monitoring found no product open. | The first controlled amd64 apply stopped before enrollment. |
| 36, unsafe paths | Pass with empty preflight snapshot diffs. | Emulated amd64 passed. |
| 37–39, interrupted enrollment | All three passed at observed process and durable journal boundaries, including revoking the ambiguously published key before recovery. | The controlled amd64 runs did not observe the required cut points. These are inconclusive. |

Earlier arm64 lock/interruption fixtures could not traverse their private
transfer directory. The corrected harness installs fixture code root-owned,
readable and non-writable to the developer. The original UID conflict
assertion required the account name in human stderr. The corrected check
requires the exact named resource, conflict and UID remedy in structured
plan output, plus exit 1 and unchanged preflight state for each apply.

The independent controlled amd64 `18-session-plan` diagnostic passed. The
authenticated root plan selected one key and reported changes for all four
resources. An independent apt simulation succeeded with 13 additions and
zero removals. This guest ran no product apply. It establishes an actionable
plan on that fresh overlay. The first-apply failures on the other controlled
overlays retain their own outcomes. The mixed/account, policy, interruption,
and read-only diagnostic batches each logged deletion of their outer guest.

## Final M1 candidate

On 2026-12-09, the source archive SHA-256 was
`4fd11cb0ed7d1af3159f716cee4355eb0d3e891d1027d7402741f3d29a76da93`.
The source manifest SHA-256 was
`a8ccf07135b8c437a9844df0ad450b8f9da8b91c5de40002d970ef80f1d27396`.
All 93 manifest entries verified after extraction. Go 1.27.4 on macOS arm64
used an independent temporary build tree, the offline module cache and epoch zero.
Two builds of each target produced identical archives, and the extracted
ELFs matched the separately supplied reviewed binaries byte for byte.
The release manifest SHA-256 was
`42acd58342e03462ac374cebaf21a51c183f560ccdcd0dca92afb5cb76439bce`.

| Final target, version 0.1.0-dev | Release archive SHA-256 | Reviewed ELF SHA-256 |
| --- | --- | --- |
| linux/amd64 | `a5eec34a25adc0638aca5a1436d3e8a1f31fc6b160d43a14f0cba65d35a42062` | `59cf282bdab99881ce6013193c730b59f95bfb5eab1c3191b281272f85cee52a` |
| linux/arm64, experimental opt-in | `624eceb0aea76d5b6c6fee5715d113650712a3b03d4b2cd6b7f28dc89a5d2d10` | `01b056f9f3867ab0bcd89b858d094c6ae0739aec91205070f33ba4b1a562b85d` |

Independent ELF inspection found 7,450,186 bytes and machine 62 on amd64,
and 6,939,373 bytes and machine 183 on arm64. Neither ELF contained a
`PT_INTERP` or `PT_DYNAMIC` program header.

The signed stock runs use a frozen fixture manifest with SHA-256
`a9d1fbfbe7965f566312ace533a2de5bc802b06bd86cafc9ced3865fe29dcc03`.
The stock runner hashes to
`fdce1678220a2256c13e1f452667dc4689d8a79974a575df95f4c60eaaf86f83`
and its QEMU launcher to
`8edd42bd3819dd80e8bd8333af76d009e6f5b315f0eeead458a41b208b532ea7`.
Both launchers verified their live emulator argv. Each guest uses two virtual
CPUs, 2048 MiB and software translation. Both acceptance jobs share host
capacity with other disposable runs. The remaining scenario runners use a
separate frozen fixture manifest with SHA-256
`eb6ff99cd4a29adb93b8ffa33366c711f325fb9291efef814d54a5fa1027f8f4`.
Each manifest lists the content digests of `guest/` and `scenarios/` files in
path order, followed by the digests of `lib.sh` and `run.sh`.

On macOS, `go test -count=1 -json ./internal/... ./cmd/...` against the
verified archive passed 81 top-level tests and 425 subtests. Ten packages
ran tests. Six packages had no tests. These include the fake-system checks
for exact timeout selection, progress ordering, incomplete refresh, removal
refusal, confirmation changes and sudo policy reporting. ShellCheck passed.
All 66 shell files passed Bash syntax checks, all 15 Python files parsed and
the seven synthetic doctor contract checks passed. Ruff was unavailable on
the build host.

### Final M0 and sudo regressions

| Final release tests | amd64 OrbStack | Experimental arm64 OrbStack |
| --- | --- | --- |
| Ubuntu 26.04 facts, snapshot control, offline installer, version, doctor, init and config validation | 7/7 passed | 7/7 passed |
| Ubuntu 24.04 installer and gated CLI refusal | 2/2 passed | 2/2 passed |
| Doctor sudo attribution, scenario 45 | Passed | Passed |

The supported-image installer checks verified the installed ELF digest before
the first version invocation. Refusals covered foreign architecture, staging
trust, a foreign launcher, and absent or incorrect PID 1 evidence. Noble
refused installation, so its CLI checks used the verified unpacked ELF.
Both final Noble OrbStack guests provisioned successfully. The earlier
amd64 provisioning failure remains in the M0 release record. Both final
Resolute doctor regressions verified 28 findings and the absence of
`platform.python`.

A separate signed Ubuntu 24.04 amd64 full VM passed `03-noble-cloud` 1/1.
Its verified unpacked ELF ran version. The installer, doctor and init
returned 3 on the gated paths with empty acceptance snapshot diffs. The
runner deleted the VM and its outer guest.

On both architectures the sudo-enabled image login ran the root UID probe
successfully. The ordinary account's full C-locale policy listing explicitly
denied access with exit 0, and its noninteractive root UID probe returned 1.
Root doctor warned about the image login's effective passwordless grant. With
the denied account selected, it warned about the separate image-default policy
entry and attributed it to the image login. Unprivileged doctor reported
unknown for both selections. All four doctor snapshots per image were equal.

### Final M1 guest matrix

Each result below uses the final ELF for that architecture. LXC used
OrbStack userland, native arm64 or emulated amd64. A controlled full VM
booted its own signed-image kernel with the fixture login. Stock VMs
used the signed Canonical image with its default login and daemon policy.

| Case | amd64 | Experimental arm64 |
| --- | --- | --- |
| 19, Read-only plan and status | Pass, LXC | Pass, LXC |
| 20, Mixed authorized keys and second login | Pass, full VM | Pass, LXC |
| 21, No eligible keys | Pass, full VM | Pass, LXC |
| 22, Root SSH policy | Pass, full VM | Pass, LXC |
| 23, Nonstandard developer key destination | Pass, full VM | Pass, LXC |
| 24, Interactive confirmation and revised transaction | Pass, full VM | Pass, LXC |
| 25, Lock contention and conflicts | Pass, LXC | Pass, LXC |
| 26, Interrupted apt transaction | Pass, LXC | Pass, LXC |
| 27, PID 1 restart | Pass, LXC | Pass, LXC |
| 28, Existing ordinary account | Pass, full VM | Pass, LXC |
| 29, Signed stock account, core and kernel reboot | Pass, stock VM | Pass, stock VM |
| 30, SSH key eligibility directives | Pass, full VM | Pass, LXC |
| 31, Existing authorized keys | Pass, full VM | Pass, LXC |
| 32, Linked SSH directory | Pass, full VM | Pass, LXC |
| 33, Linked authorized key file | Pass, full VM | Pass, LXC |
| 34, Sub-1000 UID conflict | Pass, LXC | Pass, LXC |
| 35, One-time enrollment receipt | Pass, full VM | Pass, LXC |
| 36, Unsafe path refusals | Pass, LXC | Pass, LXC |
| 37, Retry before publication | Pass, full VM | Pass, LXC |
| 38, Opt-out after interruption | Pass, full VM | Pass, LXC |
| 39, Ambiguous key publication | Pass, full VM with correlated SSH evidence | Pass, LXC with correlated SSH evidence |
| 40, Terminal and JSON progress | Pass, LXC | Pass, LXC |
| 41, Initial simulation timeout | Pass, LXC | Pass, LXC |
| 42, Post-refresh simulation timeout | Pass, LXC | Pass, LXC |
| 43, Confirmation recheck timeout | Pass, full VM after LXC exit 133 | Pass, LXC |
| 44, Doctor upgrade timeout | Pass, LXC | Pass, LXC |
| 45, Doctor sudo attribution | Pass, LXC | Pass, LXC |

Scenario 23 passed on both final ELFs. The arm64 fixture used native arm64
OrbStack. The amd64 fixture used an independent signed-base overlay with its
own amd64 kernel under QEMU TCG. Both held a real authenticated root session.
The developer-specific Match selected `/etc/ssh/pipal-root-it-keys/%u`. Apply
created the ordinary account, completed core and left both the standard and
nonstandard key destinations absent. Its named follow-up identified the
observed path, qualified it by connection context, and instructed the
operator to verify the intended second connection before editing.

All 26 controlled scenarios from 19 through 45 passed on experimental
arm64 OrbStack. Case 39 received credit after the private SSH evidence
review recorded below. The root-session cases
verified mixed and ineligible keys, suite-defined OpenSSH restrictions, the
effective destination, and the second login. The interactive apply showed
the revised transaction before asking again. It seeded only the still-eligible
confirmed key. The captured terminal had one progress line per audited
install simulation. Redirected human plan output and JSON on both a terminal
and pipe passed their checks.

The arm64 runs also verified recovery after interrupted apt, administrator
lock contention with exit 4, developer lock refusal before, during and
after apply, and zero-change preflight refusals. Existing ordinary and
sub-1000 accounts exercised preservation and refusal respectively. Editing,
replacing and removing a seeded file preserved the original receipt. The
three interrupted enrollment fixtures observed the intended durable
boundaries before checking retry, opt-out and ambiguous publication. Case
27 exercised a container PID 1 restart. Signed stock case 29 exercises a
separate kernel reboot.

The first amd64 OrbStack run of scenario 43 exited 133 after verifying the
final installed ELF. Rosetta reported an internal assertion while reading
the target of a process executable link. The test could not measure that
confirmation deadline. Its guest was deleted. The same scenario and child
assertions passed 1/1 on a fresh signed-base amd64 VM with its own kernel.
The confirmation simulation expired after 120.07 s, with no further query
or package install. The full VM and its outer guest were deleted.
The extended routing suite has manifest SHA-256
`21a37b828dc31bac94e073dce594c5465c669eab06cf789537d9c9912c88d901`.

| Induced real query deadline | Final amd64 | Final arm64 | Observed outcome |
| --- | ---: | ---: | --- |
| 41, initial install simulation | 120.02 s | 120.11 s | Named initial stage and two-minute limit. No estimate, bootstrap state, retry, or install. |
| 42, post-refresh install simulation | 119.99 s | 120.03 s | Named post-refresh stage and limit. No further simulation or install. |
| 43, confirmation recheck | 120.07 s, full VM | 120.00 s | Named confirmation stage and limit. No further simulation or install. |
| 44, doctor upgrade simulation | 15.03 s | 15.03 s | The pending-updates finding was unknown. The doctor snapshot was unchanged. |

The fixture held only the exact child process of its own CLI using a Linux
process descriptor. Each install case verified the package inventory after
expiry. The other amd64 observations in this table used OrbStack's emulated
userland. Scenario 40 passed on both targets. Human plans displayed a
progress line before the observed simulation finished. Redirected human
output and JSON on a terminal or pipe contained no progress line.

### Final signed stock provisioning and timing

The original immutable `29-stock-account` scripts each passed **1/1** on
the signed Canonical Ubuntu 26.04.1 image for their architecture. Both
started with daemon configuration matching the signed unbooted disk.
The fixture appended one ephemeral plain key to root's existing
`authorized_keys` after checking root ownership and write permissions on the
file and its ancestors. Each product run selected and seeded that key. A second connection
authenticated as the newly created `dev` while the original root connection
remained open. The complete effective sudo policy explicitly denied access.
The noninteractive root UID probe also failed.

One refresh of the original apt sources supplied every missing candidate.
The full dpkg delta matched the 13 name/version additions from the
independent simulation. All ten requested packages, the fd link, and both
the printed and logged transactions verified. The apt configuration retained
its pre-apply bytes. The second plans contained zero actions and repeat apply
preserved managed resources, the developer file and the enrollment receipt.

Both inner VMs performed a full kernel reboot. Each original driver required
a valid boot ID different from its pre-reboot ID over a pinned developer SSH
connection. After reboot the developer authenticated, sudo remained denied,
and status, packages and the fd link verified. Both scripts exited 0 and
deleted their guests. The arm64 SSH delay is recorded below.

| Original stock simulation | amd64 TCG, seconds | arm64 TCG, seconds |
| --- | ---: | ---: |
| Initial standalone plan | 3.11 | 2.03 |
| First apply inspection | 3.12 | 2.43 |
| Second apply inspection | 3.26 | 2.60 |
| After refresh | **18.98** | **13.97** |
| Confirmation recheck | **17.70** | **14.06** |

The four original and supplemental final traces contained 16 logged apply
simulations, each with this exact argv.

```sh
apt-get install --simulate --no-remove --no-install-recommends -o Dir::Cache::pkgcache= -o Dir::Cache::srcpkgcache= -- unzip ripgrep fd-find fzf neovim
```

The table reports upper elapsed measurements from the 0.4-second process sampler.
The product set `LANG=C.UTF-8`, `LC_ALL=C.UTF-8` and
`DEBIAN_FRONTEND=noninteractive` in the observed apt processes on both
architectures. Every initial apply inspection returned 100 with the four
verified missing-candidate errors, zero Inst/Conf/Remv and no summary.
Each post-refresh simulation and confirmation recheck returned 0 with
empty stderr, 13 Inst, 13 Conf and zero Remv. Each printed
`0 upgraded, 13 newly installed, 0 to remove and 73 not upgraded.`
Both refresh and install units returned 0 on both guests.
The redirected human apply transcripts included the full transaction and
zero terminal progress lines. Each JSON plan parsed as a single document
without a progress line. [Final amd64 apt trace](../../tests/integration/fixtures/ubuntu-26.04-amd64-m1-final-apt.jsonl) · [Final arm64 apt trace](../../tests/integration/fixtures/ubuntu-26.04-arm64-m1-final-apt.jsonl)

### Arm64 post-reboot SSH readiness

One original developer SSH boot-ID probe was still the same process at ages
801.7 s and 805.7 s, sleeping in `ppoll`. The original script eventually
completed unaided. Its connection timeout did not bound the whole command.
The original quiet client did not record the SSH protocol phase of the stall.

In the same running guest, `ssh -G` reported 3 seconds for the scripted
post-reboot probe. The 4-second setting belongs to initial VM bootstrap.
An independent 30-second probe differed in logging and path spellings.
Both resolved to the same identity and pinned known-hosts file. Both
default global known-hosts files were absent. A second comparison copied
the original developer argv and sentinel guard exactly. Its only effective
option difference was `ConnectTimeout`. Fresh 3- and 30-second probes both
returned a valid UUID and exited 0 in 5.97 s. Root independently compared
the previous boot journal's ID to the current procfs ID. They were valid
and unequal. Separate pinned probes verified developer identity and sudo
refusal, parsed status and checked the installed packages after reboot.

The revised fixture keeps the handshake timeout at 3 seconds and bounds
the whole SSH command at 30 seconds inside a ten-minute readiness window.
It allows two seconds to terminate a client still running at its deadline.
It retains the sentinel, developer identity, pinned host key and explicit
pre/post boot-ID comparison. It runs from a separate immutable suite whose
manifest SHA-256 is
`ac8181e4955d987f0c544cfe57ecf8d1c4a980a4a15c7980c95d7cc50bf2ba4c`.
Only `guest/cloud-vm.sh` differs from the original stock suite. Its revised
SHA-256 is `ce9f23f1d3c8f97b228640b70072e9307597372b250d2828f1c9bdc16fcd73df`.

The fresh arm64 run passed **1/1** and its guest was deleted. It made 20
pinned readiness probes. One actually reached the whole-command deadline.
A later probe authenticated as the original developer and returned a valid
boot ID unequal to the pre-reboot value. The original identity and host-key
pin passed all second-login, sudo, status and package checks.

On this overlay the standalone plan simulation took 1.93 s. The two
initial apply inspections took 1.75 s and 1.87 s, both returning 100 for
the four missing candidates. The post-refresh and confirmation simulations
took 12.62 s and 12.57 s. Each returned 0 with empty stderr, 13 Inst,
13 Conf, zero Remv and the original 13-install summary. Both transient
units returned 0. An independent read after package installation compared
both daemon configuration files to the signed unbooted disk and found
them byte-identical. [Bounded arm64 run trace](../../tests/integration/fixtures/ubuntu-26.04-arm64-m1-final-retry-apt.jsonl)

### Stock SSH configuration after apply

A fresh amd64 `29-stock-account` passed **1/1** with a fixture that also
compared the SSH daemon configuration after first apply, repeat apply and
kernel reboot. File names, regular-file bytes and link targets matched the
baseline taken after the daemon configuration matched the signed disk.
The suite manifest SHA-256 was
`4d7cda10a37cad22797cdad19b6898da596239e38b6d1a1d0e776ed78ece150a`.
It reused the bounded stock runner. The only changed fixture was
`guest/stock-core.py`, SHA-256
`11e7dc310ffa886fdf4571b1e84128df98b21e14f7f7fa292d10d857224bff26`.

The first configured-source refresh unit exited 100 and the journal marked
that step failed. The one permitted retry exited 0 before either fresh
simulation or the install ran. The exported error did not identify the
archive failure. The standalone plan took 2.49 s. The two initial apply
inspections took 2.27 s and 2.50 s with the four missing-candidate errors.
Post-refresh and confirmation took 19.06 s and 16.19 s, both with exit 0,
empty stderr, 13 Inst, 13 Conf, zero Remv and the original 13-install
summary. Install returned 0. On reboot one of 19 pinned probes reached the
whole-command deadline. A later probe verified unequal boot IDs, then the
postboot access and core checks passed. The fixture deleted its guest.
[Supplemental amd64 run trace](../../tests/integration/fixtures/ubuntu-26.04-amd64-m1-final-daemon-apt.jsonl)

### Final ambiguous SSH enrollment recovery

The first final-amd64 run of scenario 39 exited 1. Its exported journal
showed confirmation and account creation done, with the key step still
running. That observer gave its status subprocess ten seconds. The
exported evidence contained neither a timeout nor a status exit, so the
original exit 1 remains unclassified. The original arm64 OrbStack run
returned 0 and checked revocation and recovery. A shared shell loop
overwrote the fixture's mode before its last assertion. That run did
not establish the named follow-up.

The fresh amd64 observer suite has manifest SHA-256
`1e38b0a322704dff03a4a8101f247bea559169686b8c3fa76db3b2c0f01dbd25`.
The cut-point observer hashes to
`c16ebbf22398fd1bcce89aba16c51c74d8dbeb2f37d38ad54056c5beb7e00b32`.
The recovery file-access monitor hashes to
`c77e653ed740db3ba55dddec0cb6a189c32eb33b5c1c37ca312ee85c2cfcda27`.
Synthetic controls accepted the matching journal, state, unfinished step
and zero-action report. They rejected 33 invalid cases. Three additional
controls distinguished an observer timeout, a nonzero status exit and an
exit-zero status document that failed to corroborate the durable evidence.
On the disposable outer guest, the file monitor returned 0 for an idle
directory. It returned 125 when a fixture created and removed a file
within one command, and 125 when a fixture opened an existing file.

On the first fresh amd64 observer run both durable records contained
`publication-uncertain` for `account/authorized-keys:dev`. The regular
file, unfinished key step and absent success receipt were observed while
apply was stopped. Independent JSON and human status returned 0 after
15.36 s and 15.12 s. After the fixture revoked the key, the plan selected
zero keys and offered zero key actions. The monitored recovery apply
returned 0 and the destination stayed absent. The runner reported 1/1
and deleted its guest. The shared shell loop also skipped the final
follow-up assertion here. Both architectures require affirmative evidence
of that assertion and the second-login checks for full case 39 credit.

The caller audit found one skipped assertion, in case 39. Cases 37 and 38
selected their recovery branches before the shared log check. The other
shell scenario using a variable named `mode`, case 36, calls the refusal
checker and never invokes the log check. Other callers neither read nor
branch on that variable. The correction makes the log output format local
and the recovery choice read-only.

The corrected two-architecture suite has manifest SHA-256
`ddc0590c84affe2fdab91c0a9c50646380dd06d1de2c52045e6fdca96258a4a1`.
The scenario hashes to
`842866ac8580e0302ee3f31f0bf907702a99a203813a71c30285211f92e05dc2`.
Its completion marker requires four observations, each exactly once. The
developer first authenticates with the published key. Recovery offers zero
keys or key actions and leaves the file absent throughout apply. The named
follow-up gives the add-key and second-login instructions. The revoked key
then receives a public-key denial for the developer while root can still
authenticate. The marker check accepted one complete synthetic transcript
and rejected nine transcripts with missing or duplicate observations.

The first completion-gated arm64 run verified both publishing records and
the unfinished step. JSON and human status returned 0 after 1.45 s and
1.42 s. The developer's second login succeeded before revocation. The
recovery apply returned 0, the file monitor stayed clear, and the named
follow-up passed. The post-revocation SSH client returned 255. Its captured
output did not satisfy the diagnostic matcher. The case exited 1 and its
guest was deleted. That result leaves the SSH refusal unclassified.

A subsequent arm64 run before the attempt cap reported **1/1** with suite
`25f0c8e1fd89ed0b61a351d7920b67a430c668fe8b2309675c7c0db1b8ab6dbc`.
Its private client observed the host pin, offered key, server authentication
failure and explicit public-key denial. The denial line ended in CRLF.
The earlier matcher accepted a synthetic LF line and rejected the same
line with CRLF. JSON and human status took 1.28 s and 1.42 s. The
developer signed in before revocation, the named follow-up passed, and
both root controls succeeded afterward. This run had no correlated
daemon record. Its guest was deleted before the cap was issued.

#### Case 39 attempt budget and SSH evidence

Each architecture had a budget of two starts. All times are UTC
on 2026-12-09. The active amd64 run counted as its first start. No arm64
run was active then.

| Target | Attempt | Start | Verdict | Further starts available |
| --- | ---: | --- | --- | ---: |
| amd64 | 1 | 16:19:46 | Inconclusive, case exit 1. The named follow-up passed, but the post-revocation SSH assertion failed. The frozen output omitted the client diagnostic and the daemon window. Guest deleted. | 1 |
| arm64 | 1 | 16:32:29 | **Pass, 1/1.** Private records verified. Guest deleted by 16:33:42. | 1, unused |
| amd64 | 2 | 16:35:08 | **Pass, 1/1.** Private records verified. Full VM and outer guest deleted by 16:45:46. | 0 |

The amd64 in-flight suite verified the two durable records, the unfinished
step, the pre-revocation developer login, and zero key actions or publication
during recovery. JSON and human status returned 0 in 16.03 s and 15.37 s.
Its exported evidence does not classify the client failure.

The final observer suite manifest SHA-256 is
`dbb13ff552dbd755689f4a5876e6d1beb58401af0831df0d6369f8f31269df4c`.
The SSH observer hashes to
`064854ecde0af1a140fafa802d85525d2c0ecd0099cd55a072fddbc4772ad479`.
The clients used protocol debug logging against the existing fixture
daemon policy. Each opened a new connection with a strict host-key pin,
one identity, public-key authentication and batch mode. The client options
disabled the agent, certificates and connection multiplexing.
The offline review verified 24 private records per architecture. On each
target, all three fresh clients used the same host key, offered identity
and endpoint, with distinct source ports. The reviewer checked the journal
and the separate auth log for each connection's recorded account, socket
and time window. It found zero contradictory entries. Its controls select
the strongest matching line in either order and flag conflicting methods,
accounts, keys or outcomes.
[Historical offline SSH evidence reviewer](https://github.com/PipalAI/root/blob/0771b95e7099d3bcc0e384c73f93d2c844fdf80b/tests/integration/review-39.py)

| Final case 39 observation | amd64, full VM under QEMU TCG | Experimental arm64, OrbStack |
| --- | --- | --- |
| Independent status while apply was stopped | JSON exit 0 in 15.20 s, human exit 0 in 15.41 s | JSON exit 0 in 1.47 s, human exit 0 in 1.49 s |
| Fresh developer login before revocation | Exit 0, sshd accepted the expected key | Exit 0, sshd accepted the expected key |
| Fresh developer login after revocation | Exit 255, client received explicit authentication refusal. Journal matched a preauthentication close. | Exit 255, client received explicit authentication refusal. Journal matched a preauthentication close. |
| Fresh root login after the denied attempt | Exit 0, sshd accepted the expected key | Exit 0, sshd accepted the expected key |
| Separate auth log for the three captured windows | Readable, zero matching lines | Readable, zero matching lines |

On both architectures, the stopped process had published the complete
fixture key in a regular developer-owned 0600 file beneath a 0700 directory.
The journal's developer key step was still running. The journal and the
state file identified the same apply and both recorded
`account/authorized-keys:dev` as `publication-uncertain`, with no successful
seed receipt. After the fixture removed the file, the plan selected zero
keys and offered zero key actions. The monitored recovery apply returned
0 and left the destination absent throughout. Its named **Verify developer
SSH access** follow-up explained how to add the intended key from root and
test a second developer login before closing the original session.

On each denied connection the private client recorded the single key
offer, the authentication request, the server's failure packet and an
explicit public-key denial. The matching daemon entry records the
preauthentication close on that socket. Both original root control
sessions remained usable after the fresh login checks.

### Final acceptance totals and cleanup

| Final reviewed ELF | M1 scenarios 19–45 | M0 on Ubuntu 26.04 | Ubuntu 24.04 refusals |
| --- | ---: | ---: | ---: |
| amd64 | **27/27** | **7/7** | **2/2** |
| Experimental arm64 | **27/27** | **7/7** | **2/2** |

Each M1 total includes its signed stock scenario 29, with a real second
developer login, sudo denial, ten core packages, the fd link, repeat apply
and a full kernel reboot. A separate signed Noble amd64 VM also passed
1/1. Both signed stock topologies used QEMU software translation.

The final-artifact campaign recorded 57 distinct outer guest creations,
57 matching deletions and 23 inner VM launches. The overlays lived inside
the disposable outer guests. The closing `orb list -q` inventory contained
zero `pipal-root-it-*` guests and one unrelated machine. The two private
case 39 archives were retained outside the repository with mode 0600 in
0700 directories.

ShellCheck and `bash -n` passed on 67 scripts. All 17 integration Python
files parsed and all seven synthetic doctor tests passed. The original
amd64 case 39 exit 1 and the emulated LXC case 43 exit 133 remain in their
respective run histories.
