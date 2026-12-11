# Integration results

## Host controls

The release builder used Go 1.27.4 on macOS arm64 with an inert local module and `SOURCE_DATE_EPOCH=946684800`. Two complete builder invocations produced identical archive bytes and checksum lists. Each builder invocation also rebuilt both targets twice. The independently compiled ELFs matched the extracted payloads. The archive checker verified static linking, architecture, modes, ownership, timestamps, project installer bytes and the root notice for LazyVim starter commit `803bc181d7c0d6d5eeba9274d9be49b287294d99`. The wrong-notice and wrong-ELF-digest controls both failed as expected. [Reproduction](../../tests/integration/test-release.sh)

| Synthetic archive | SHA-256 |
| --- | --- |
| amd64 | `39048fa1463b14a6b4583404702a490cacbe2332c85efaf48ffe5c43762711e3` |
| arm64 | `bbbb512d7e8882bfe7c5aafe52646b2c091c49be5f115465c34580b7fff089f7` |

All 18 shell scripts passed Bash syntax checks and ShellCheck. The offline installer also passed POSIX shell syntax checking. Both Python checkers compiled. Both architecture dry runs routed all ten cases, and four invalid runner invocations returned 2. The frozen starter source independently reproduced the expected eleven-file Git tree.

## Guest matrix

Recorded 2026-12-09 UTC. The final source manifest had SHA-256 `25c1c488b06818c9d2658279cb376ea911dd5a5209676f7eae768606d40456a3`. All 163 entries matched. The final release checksum list had SHA-256 `1f438427b352a17250ca3e048759ac190f5818a47e7186a930cb1278e78160e9`. For supported runs, the runner checked the archive and extracted ELF in root-controlled staging, invoked the source-reviewed project installer, and checked the ELF again through `/usr/local/bin/pipal-root` before using it. The Noble group used the verified unpacked executable after installer refusal.

| Final target | Archive SHA-256 | ELF SHA-256 | Complete scenario results |
| --- | --- | --- | --- |
| Experimental arm64 | `c2aeca7f769c88fc97bea3fb0d8f57e069f3d9cda9ea7d02ec3b3aa5a1eb6e32` | `fae8112364c36503190831c6e86dfb31004ab12a5824adb165188572e1bb1f98` | **10/10 passed**, cases 01–10 |
| amd64 | `e1fe51c3a31dab070dc70b74534e6afcad61c6f1e03ec47a2558d1baf66ffd5a` | `ee8d4c3933991d63c095cf5d69b5444139a0dc9e3e62e70083f08d8f685cf633` | **10/10 passed**, cases 01–08 on signed full amd64 overlays and 09–10 on OrbStack |

An independent build of the final immutable source used Go 1.27.4 on macOS arm64, a new Go cache, a local file-based module proxy and `SOURCE_DATE_EPOCH=0`. The project builder compiled each target twice. Both resulting tarballs and the complete `SHA256SUMS` matched the supplied final files byte for byte.

### Experimental arm64

The supported guest reported Ubuntu 26.04, dpkg `arm64`, `aarch64`, `systemd` PID 1 and `lxc` with kernel `7.2.12-orbstack-00394-gbecdd6130068`. Noble reported Ubuntu 24.04 on the same kernel. These were isolated OrbStack userlands running directly on the arm64 host architecture.

| Completed cases | Observed result |
| --- | --- |
| 01–02 read-only and config | Read-only snapshots matched. The arm64 gate refused without the flag. The starter, repeated init, absent implicit config, bad content, missing and unreadable explicit config, and pending exit codes passed. |
| 03–04 first apply and workbench | The plain fixture key alone reached the new account. All twelve required packages were present after apply, no previously installed package disappeared, and apt source bytes matched. All five reviewed tool launchers resolved into the expected root-owned version directories. The developer's Neovim seed matched the eleven-file Git tree `40894316c01237389aab089ca65cd8ec1b27500b`. |
| 05–06 PATH, login and repeat | Interactive and noninteractive Bash preserved the original startup content after the top-of-file edit, mode 0600. A fresh public-key-only SSH connection pinned to the fixture host returned the developer UID and expected PATH. The effective sudo policy denied all commands and the root UID probe exited 1. Repeat apply preserved the managed snapshot. After the developer removed the seeded key file, a further apply left it absent and named the key destination. |
| 07–08 existing account and developer writes | Foreign launchers, existing key and config bytes, the empty editor directory, and account membership survived apply. Both omitted switches stayed off. The developer wrote inside its home while the root caller lacked DAC bypass. A destination writable only to root remained empty after the refused write. |
| 09–10 lock, conflict and platform | Held-lock apply exited 4. After release, a missing account with creation disabled exited 1. The Noble installer and five gated commands exited 3 with identical snapshots. Version worked. |

The ordinary apply log recorded `/usr/sbin/runuser -u dev -- /usr/bin/gnuenv -i`, `/usr/bin/gnutest`, `/usr/bin/gnucat --` and `/usr/bin/gnumkdir -p --`. The key publication used `/usr/bin/gnudd` with `of=… conv=excl status=none` followed by `/usr/bin/gnuchmod 0600 --`. For the existing Bash file, the ordered log showed `gnumkdir -m 0700 --`, exclusive `gnudd`, `gnuchmod 0600 --`, `gnumv -T --` and `gnurmdir --`. The successful case verified that the unique stage was gone. The test inspected file ownership, permissions and the log without launching the downloaded tools. [Command assertions](../../tests/integration/guest/check-commands.py)

**First fixture attempt.** Cases 01–04 passed. Both local Bash checks ran. Case 05 then exited 1 on its first read of the new sshd pidfile, before a second login. Case 06 did not run in that guest. The corrected fixture starts sshd as a foreground child in the background and waits up to ten seconds for its loopback listener. The new guest passed all six fresh cases with the same final ELF, pinned host key, UID, PATH and sudo assertions. The initial suite manifest was `65e5e6201371643f73d46633c1d47f2aae71da8e41367d9ba1850fdb4fc47895`. The corrected suite manifest was `c620868995d11523da0dec55215c5afee5dc1d143c10946c2529a31849d4b337`. All **five** arm64 guests reported deletion, including the initial attempt.

### amd64

On Apple Silicon, the first amd64 Resolute fixture stopped before product invocation. Ubuntu tar returned `Cannot open: Function not implemented` while extracting the checked harness. The second suite used Python's data-filtered tarfile reader only for fixture transport. The product continued to use its own stock tar and gzip commands. Both suite hashes appear above.

The revised emulated Resolute guest reported Ubuntu 26.04, dpkg `amd64`, `x86_64`, `systemd` PID 1 and `lxc` on shared kernel `7.2.12-orbstack-00394-gbecdd6130068`. Cases 01, 02 and 09 passed. Case 10 passed in the Ubuntu 24.04 guest, including the installer refusal. In case 03, public first apply exited 1. A sample before failure showed `apt-get install` and active dpkg processes. The terminal error was unavailable, so its cause remains unclassified. Cases 04–06 did not start in that guest. In case 07 the foreign-launcher plan check passed, then public apply exited 1. The terminal error was unavailable, the preservation comparison had not run and 08 did not start there.

**Matching amd64 kernel.** Two independent overlays used Canonical's server disk `ubuntu-26.04-server-cloudimg-amd64.img`, SHA-256 `28e6cfe70a195c262710462f8047639f7948b48adcb4a3f1417fe1a53850ab6d`. Each verified the Ubuntu image manifest signature and the downloaded disk. This is the same Ubuntu 26.04.1 image identified as serial `20261129` in Phase A. Each boot reported `x86_64`, kernel `7.0.0-44-generic`, QEMU and systemd PID 1. The observed launcher used `qemu-system-x86_64 -accel tcg -machine q35 -cpu max -smp 2 -m 2048` inside an isolated arm64 OrbStack guest. The target kernel matched the amd64 userland. CPU execution used software emulation.

| Group and topology | Completed checks on the final ELF |
| --- | --- |
| Fresh signed amd64 overlay | **6/6**, cases 01–06. Offline install, dry run, foreign launcher refusal and identical reinstall passed. First apply installed core and workbench with the expected source, package, key, tool and starter checks. The normal command log passed the same GNU argv assertions as arm64. The pinned second SSH session returned the developer UID and expected PATH. The effective sudo denial and harmless root probe passed. Repeat apply preserved the managed snapshot, and the removed key stayed absent. |
| Separate signed amd64 overlay with an existing account | **2/2**, cases 07–08. The exact same foreign-file, inode, permissions, membership and empty-directory comparisons completed. The developer-only write controls and protected destination check passed. |
| Emulated amd64 OrbStack Resolute and Noble | **2/2**, cases 09–10. Immediate contention returned 4, the missing-account conflict returned 1, and Noble refusal returned 3 with matching snapshots. |

**Cleanup.** The two full VMs stopped and their private overlays were discarded. Trap records showed deletion of all **15/15** outer machines created by this campaign. Five served the arm64 target and ten served the amd64 target, including both full-VM hosts. A final `orb list -q` exited 0 and contained **zero** of those fifteen names. These results cover local guest provisioning and preservation. Provider behavior, vendor authentication and first editor/plugin launch remain untested by this suite.

### Linux system unit controls

These are additional tests in the same refusals guest. Each invocation uses the reviewed Linux `system.test` and the matching unit source, with SHA-256 verified in the guest. The command runs as the unprivileged fixture login from `source/internal/system` with `-test.v -test.count=1 -test.timeout=3m`. The source manifest of this independently identified unit build was `911c4d63f5df44d7225a71d7aabfac9b444b87660e43bdd05217d936e1df4b06`.

| Guest | Unit ELF SHA-256 | Top-level | Subtests | Skipped |
| --- | --- | --- | --- | --- |
| arm64 | `1da0727b588773a43348843e91b3052630efa199eeae901e206e72df5b8121bd` | 12/12 passed | 4/4 passed | 0 |
| amd64 | `f47b08d97df52a9aeedbb0f5b334a8d9e49fec6d2378ba2d9a4b511dd40070af` | 12/12 passed | 4/4 passed | 0 |

The four `TestToolPublication` fixtures are `mismatch`, `foreign_launcher`, `valid` and `partial_directory`. The mismatch test rejects the incorrect download digest and verifies empty staging. The other top-level tests cover mutation and developer command policies, quoted audit arguments, command boundaries, flock contention/release, exclusive rename, the host-access boundary and its scanner controls, the checked-in example, read-only operation and registry order. Both unit guests reported deletion.

### Earlier artifacts

The previous candidate (archive SHA-256 amd64 `ce177a596e83f2c0bf4174f6da8dfc781f68750a0957d0783cdfc96553c32778`, arm64 `4f42af8584ed9799b0837f02b8b540d91582667b13e591155c77e27318817db4`) passed local archive and ELF identity checks. It was superseded before guest execution. Its product guest counts are 0/10 run on each architecture.

The earlier M0/M1 campaigns and M2 Phase A measurements retain their original artifact and topology scope. [Historical M0/M1 results](first-implementation.md) · [Phase A record](toolchain.txt)

## Final-review arm64 groups

On 2026-12-09 UTC, the rebuilt `0.1.0-dev` candidate passed both assigned groups on experimental arm64. Each ran in a fresh, isolated OrbStack guest with Ubuntu 26.04, dpkg `arm64`, `aarch64`, systemd PID 1 and the shared `7.2.12-orbstack-00394-gbecdd6130068` kernel. The earlier ten-case matrices and Linux unit controls identify their own binaries. [Earlier guest matrix](#guest-matrix)

| Group | Cases completed | Result |
| --- | --- | --- |
| Fresh | `01-readonly`, `02-config`, `03-first-apply`, `04-workbench`, `05-path`, `06-repeat` | **6/6 passed** |
| Existing | `07-preserve`, `08-developer-writes` | **2/2 passed** |

**Fresh.** The offline installer passed its dry run, occupied-launcher refusal and identical reinstall checks. The ordinary first-apply log showed `apt-get --error-on=any update` followed by `apt-get install -o DPkg::Lock::Timeout=300 --assume-yes --no-install-recommends --no-remove --` with ten missing core packages. All twelve core packages were installed afterwards, the pre-existing package set was preserved, and the free `fd` launcher linked to `/usr/bin/fdfind`. The workbench and starter checks passed. A separate host-key-pinned SSH login verified the developer UID and PATH. Both sudo-denial controls passed. Repeat apply preserved the managed snapshot and left the developer’s removed key file absent.

**Existing.** Apply preserved the foreign `/usr/local/bin/fd` link, the other occupied launchers, account, groups, key file and editor directory, and created `~/projects`. The opted-in edit of a regular `.bashrc` passed with mode `0600` while the root caller lacked DAC bypass. With a symlinked `.bashrc`, plan and status both displayed the manual PATH block and exited 0 with `--exit-code`. Confirmed apply preserved the link, its target and the repeat snapshot, which excludes command logs. A separate write into a root-owned, developer-unwritable directory failed and left the destination absent.

| Verified input | SHA-256 |
| --- | --- |
| `pipal-root-0.1.0-dev-linux-arm64.tar.gz` | `9bf19de33fdd595fa9b185bcde37b5f52e50fa017531154357dd758a4ee39386` |
| Extracted and installed arm64 ELF in each guest | `666a209b25e900d162dcd29e3ce2c06cc0c496ff9d07377ced96749ad70f2cc7` |
| Release `SHA256SUMS` | `36c307d786a70074937316a1b7a4f2ebd6ec05857e4c321897bb769cdf8275c5` |
| Frozen `SOURCE.sha256` (165 entries verified) | `0bbc2fd4c42c8f28d8d3ddbf9eba5a45546c3ba85707429d87db46cc38c30d86` |
| Integration input manifest (20 files) | `cbe605e88c558cbea79a8fb0e5a107a3bfffa4a2817f9e3b280cbc19e95022cd` |

**Cleanup.** Both runners exited 0 and recorded deletion of their own guest. A final `orb list -q` confirmed **0 of the 2 assignment guests remaining**.

## Developer first run (local guests)

The installed ELFs matched the accepted review hashes. Checks ran in login Bash as `dev` on Ubuntu 26.04.1 amd64 and Ubuntu 26.04 arm64. No vendor sign-in was used.

| Target | Result |
| --- | --- |
| Native arm64, OrbStack | **Functional pass.** First run (122 s) verified PATH, Node v26.15.0, plugin sync, Lua and Bash parser builds, and an active Lua highlighter. After a fresh apply, the version and sudo checks passed (97 s run). |
| Signed amd64 cloud image, own x86_64 kernel under QEMU TCG | **Functional checks passed after parser retries.** Install/init/apply took 3/2/263 s. Mise installed Node v26.15.0 in 23 s. First headless plugin sync passed in 119 s. The initial parser check exited 1 after 55 s with stale-lock diagnostics. |
| Unmodified `run.sh --arch amd64` fresh group on Apple Silicon | Uses translated OrbStack. Cases 01–02 passed. Case 03 failed extracting gh (tar exit 2, 398 s run). A separate archive replay returned “Function not implemented”. The same gh archive extracted in the full VM. |

On amd64, further parser checks exited 1 after 64 s and 70 s. No lock was moved. The compile logs and final 5 s check verified both parsers and their highlight queries. A Lua buffer had an active highlighter and a parsed tree. The original runner exit was 1. Both targets used stock Neovim 0.11.6 and Tree-sitter CLI 0.27.2. Health is informational: Lazy reported missing LuaRocks. The starter was unchanged and no seeded plugin needed it.

On both targets `hc`, `gh`, `tree-sitter` and `codex` returned 0 for `--version` (0.1.23, 2.106.1, 0.27.2 and 0.175.0). `sudo -n true` was denied (exit 1). The full-VM campaign finished cleanup within 23 min 59 s of the original 90 min cap. All first-run, diagnostic and follow-up guests and both full-VM overlays were removed.

## Build on Root example (local guest)

On 2026-12-10 a static linux/arm64 build of `examples/webapp` (SHA-256 `699c793ae9bd57bd0c1bd29d1cb040c1a28e888c5e33f365140837b0e6cef6d1`) ran as root:root 0755 `/usr/local/bin/webapp-root` in one isolated OrbStack guest, Ubuntu 26.04.1 arm64. Exits: `version` 0, `doctor` 0, `init` 0, `plan` 0, `plan --exit-code` 10, `apply --yes` 0 (87 s), `status --exit-code` 0, repeat `apply --yes` 0 (1 s), `status --exit-code` 0.
- `version` and `doctor` listed `Extra components: webapp`. Plan showed the stock account, core and workbench IDs first, then four `webapp/` IDs.
- Apply installed postgresql and redis-server and created `/etc/webapp.conf` (root:root 0644, `mode=dev`), `~dev/projects/webapp` (dev) and `/var/lib/webapp-spool` (root:root 0755). The apply log holds the example's `gnumkdir` vector.
- Built-ins acted as in a stock run: `dev` created without sudo, core packages, fd link and five workbench tools. The repeat apply logged no commands; snapshots matched.
- The guest was deleted. Not covered: amd64, a real provider, and SSH login.

## Provider server (real amd64)

On 2026-12-10 the release built from commit `fa64097` ran on one fresh provider virtual server supplied by the owner: Ubuntu 26.04.1 LTS, amd64, kernel 7.0.0-43, 2 CPUs, 2 GB memory. Its address is not recorded. The lead ran every step by hand over SSH. Archive SHA-256 `580a46e386d6d6bd4a465d93d162c1bd66e81432fc9bc2920c7cc4058a9f07fb`, binary `47f704c2e175a3b63b173d550de51fdc74806caec358674d8c8d0f4bba303b2c`.

| Step | Exit | Result |
| --- | --- | --- |
| `install.sh --dry-run`, `install.sh`, repeat | 0, 0, 0 | The dry run created nothing. The repeat reported an identical version |
| `doctor` before | 0 | 7 pass, 1 warn (`PermitRootLogin yes`), 3 skip |
| `init --developer dev`, repeat | 0, 0 | The repeat left the file unchanged |
| `plan`, `plan --exit-code` | 0, 10 | 15 pending. No account and no state directory afterwards |
| `apply` without a terminal | 1 | Asked for `--yes`. Created only the state directory and lock file |
| `apply --yes` | 0 | 15 resources in 29 s |
| `status --exit-code` | 0 | Nothing to change |
| repeat `apply --yes` | 0 | 2 s, with an empty command log |
| `doctor` after | 0 | 10 pass, 1 warn |

- Unchanged by apply: apt sources, effective sshd settings, every file under `/etc/ssh`, sudoers, the ufw files, `resolv.conf`, root's `authorized_keys`, listening sockets and enabled units. Apt added 40 packages and removed none.
- `dev` has UID 1000, only its own group, a locked password and no sudo. Its `authorized_keys` (0600) holds root's one plain key without its comment. Neither the output nor the command log holds key text.
- A real SSH login as `dev` from a second machine worked with the owner's key, and `sudo -n true` was denied. The PATH block put `~/.local/bin` and the mise shims first.
- As `dev`, `mise install` gave Node v26.15.0 in 3 s and the plugin sync exited 0 in 13 s. The parser and highlighter checks exited 1 on the first attempt: the scripted quit after the sync interrupted background parser installs, and the `lua` and `html` parsers then failed once with `Could not rename temp`. The same commands exited 0 on the second attempt, with 24 parsers built and no temporary directory left. Health stayed informational, as on the local guests.
- `hc`, `gh`, `tree-sitter`, `codex` and `mise` reported 0.1.23, 2.106.1, 0.27.2, 0.175.0 and 2026.12.6. `/opt/pipal-root` used 751 MB, of which Codex is 467 MB and mise 197 MB.
- As `dev`, `version`, `plan`, `status` and `doctor` ran without changes (`doctor` marked 2 findings unknown). `apply --yes` exited 1 and asked for the root session.
- Not covered: a reboot, an upgrade, a second provider, interactive editor use and vendor sign-in. The server was left provisioned for later baseline trials.

## Provider server: rootless Docker and Tailscale

On 2026-12-10 the same server took a test build of the M3 working tree with the `docker.rootless` and `baseline.tailscale` switches. The build predates the last widening of the "existing setup" checks, and its version string was set to `0.1.0-dev.m3a` so the installer would place it beside `0.1.0-dev`. Archive SHA-256 `05cc14f4c04da78a70b2f127fb939e275d260ff5b579019b4e592377efcac98e`, binary `b044888007d7f4c4e8caba92cdcc53fb898958ee19a072c1087598c3fed354e4`. The lead first removed an earlier manual Docker trial (packages purged, files removed, `nf_tables` unloaded), so the server held only the M2 setup.

| Step | Exit | Result |
| --- | --- | --- |
| `install.sh --dry-run`, `install.sh`, repeat | 0, 0, 0 | Installed beside `0.1.0-dev` and repointed `current`. The repeat reported an identical version |
| `status --exit-code` with the M2 configuration | 0 | The file has no M3 keys. Nothing to change |
| `plan`, `plan --exit-code` with `docker.rootless = true` | 0, 10 | 7 pending in order: three masks, the module file, the apt source, the packages, the linger file. No `baseline` heading |
| `apply --yes` in a terminal session, session killed 3 s into `apt-get install` | n/a | See the dropped session below |
| `status --exit-code` | 10 | 1 pending: the linger file |
| `apply --yes` | 0 | Created the linger file in 1 s |
| `status --exit-code` | 0 | Nothing to change |
| `dockerd-rootless-setuptool.sh check`, `install` as `dev` | 0, 0 | A real SSH login, no `--force`, 5 s |
| `plan --exit-code`, `apply --yes` with `baseline.tailscale = true` | 10, 0 | 3 pending, applied in 13 s |
| `status --exit-code`, repeat `apply --yes` | 0, 0 | Nothing to change |

- **Dropped session.** Apt started the install at 03:24:05 UTC. The SSH client was killed at 03:24:08 while `dpkg` was unpacking. One second later `pipal-root`, `apt-get` and `dpkg` were all still running. Apt's history records the end at 03:24:13. Afterwards `dpkg --audit` was clean and all eight packages were fully installed. Apply had exited, the lock was free, the command log ended with the install vector, and the next item, the linger file, did not exist.
- **Docker, root side.** The three unit paths link to `/dev/null` and the units report masked and inactive. No root `dockerd` or `containerd` ran, `/run/docker.sock` did not exist, the `docker` group has no members, no unit became enabled and no listener appeared. Apt added 10 packages (the eight requested plus `libslirp0` and `libsubid5`) and removed none. The installed source file has the pinned SHA-256. `nf_tables` was not loaded before apply and was loaded after it. `loginctl` reported `Linger=yes` for `dev`.
- **Docker, developer side.** The user service was active and enabled with the `rootless` context: Docker 29.10.1, overlayfs, cgroup v2, Compose v5.8.1, Buildx v0.39.1. `hello-world` ran, and a container published on `127.0.0.1:18080` answered HTTP 200. Docker warned that cpuset and block I/O limits are unavailable.
- **Tailscale.** Apt installed 1.106.4 from the vendor repository, one package added and none removed. The installed source file has the pinned SHA-256. `tailscaled` was enabled and active, and `tailscale status` said `Logged out.` The daemon opened UDP port 41641 on IPv4 and IPv6. An `unattended-upgrade --dry-run -d` listed `site=pkgs.tailscale.com` after the four Ubuntu origins.
- **Not covered.** A reboot, `tailscale up`, a host that already has Docker or Tailscale, arm64 on a provider, and the final binary with the widened checks.

## Provider server: SSH, firewall and tuning

On 2026-12-10, build `0.1.0-dev.m3b` from commit `88e07d1` ran on Ubuntu 26.04 amd64 with the earlier Core, Workbench, rootless Docker and Tailscale setup in place. Archive SHA-256 `44f9cf38be59036f1f01a79073ff8b3c66799021afe54d339c1a532807575562`, binary SHA-256 `03d6348299b569d88254a2aa68fb498b8f746bde3a607335bd8d434f95e3b00a`.

| Step | Recorded exit | Result |
| --- | --- | --- |
| 93 · `install.sh --dry-run`, install, repeat, old configuration status | 0, 0, 0, 0 | Installed beside both earlier builds. The existing configuration had nothing pending |
| 94 · Before apply | — | `PermitRootLogin yes`, password and keyboard-interactive authentication already off, `X11Forwarding yes`. UFW installed and disabled, with incoming policy `DROP`. No swap, 87 GB free, `vm.swappiness = 60` and all six redirect values set to `1` |
| 95/95b · HTTP probes before apply | — | The plain listener on TCP 18081 and the rootless Docker published port on TCP 18082 both returned HTTP 200 to outside IPv4 clients |
| 96 · Opt in | — | Turned on `baseline.ssh`, `baseline.firewall` and `baseline.tuning` for the run |
| 97 · `plan`, `plan --exit-code` | 0, 10 | Four pending resources in order: SSH, firewall, swap and sysctl |
| 98 · Apply | 0 | Finished in 2 s. The original SSH session survived |
| 99 · Verify, then status and repeat apply | 0 for `sshd -t`, status and repeat apply | SSH, UFW, swap and sysctl checks passed. No package changes or failed units. `swapfile.swap` was the only newly enabled unit |
| 99b · Reachability after apply | — | TCP 22 stayed open from outside. Both HTTP ports still returned 200 locally, and outside IPv4 probes went unanswered |
| 100 · Password-only login | 255 | SSH refused the login |
| 101 · Printed SSH undo, status, reapply, status | 10, 0, 0 for status, reapply and status | The undo restored the pre-run policy. Status showed one pending resource, SSH. Reapplying returned it to present |
| 102 · Fresh key login | — | A separate SSH connection authenticated successfully with a key |
| 103/104 · Reboot and verify | 0 for status and doctor, 1 for the step 104 wrapper | Boot ID changed and the pending kernel upgrade took effect (`7.0.0-43` to `7.0.0-48`). Status showed 30 present and zero pending. Doctor reported 11 pass |
| 105/105b · Restart probes | — | Both listeners were restarted after reboot. Both ports were still blocked from outside over IPv4 |
| 106 · Clean up probes, then status | 0 for status | The test listeners were cleaned up. Nothing pending |

- **SSH and firewall.** The `root:root` drop-in at mode `0644` contained exactly `PermitRootLogin prohibit-password`, `PasswordAuthentication no`, `KbdInteractiveAuthentication no` and `X11Forwarding no`. Effective policy showed `prohibit-password` and X11 forwarding off. UFW was active with incoming traffic denied and TCP 22 allowed on IPv4 and IPv6. The plan printed `TCP ports 22` for the single port.
- **Swap and sysctl.** `/swapfile` was active at 4 GiB, owned by `root:root` with mode `0600`. `swapfile.swap` was enabled and active. Swappiness was `10` and all six redirect values were `0`. `mkswap --file` opens the file nonexclusively. Apply re-inspects the resource immediately before running it, leaving a race only with another root process.
- **Repeat apply.** There were no pending resource changes. Apply still opened a command log.
- **Reboot.** SSH policy, UFW rules, swap and sysctl settings persisted, with zero failed units. The Docker masks and `nf_tables` persisted. No root `dockerd` or `containerd` was running. The lingering developer manager had rootless Docker active and enabled before the developer logged in. Docker reported 29.10.1, overlayfs and cgroup v2. `tailscaled` was active and logged out.
- **Step 104 wrapper.** Its final `grep` found no warning, failure or unknown lines and returned 1. Status and doctor both exited 0.
- **Still open.** Provider arm64, `tailscale up`, multiple SSH ports, and an existing account without a subordinate ID range. Starting with existing swap or an already-enabled firewall has unit coverage only.

## B2 webapp (local arm64 guest)

On 2026-12-10, the frozen B2 working-tree build ran the public webapp example in a disposable Ubuntu 26.04 arm64 guest. The harness used two revisions of the same example. The baseline switches were off, including tuning.

| Artifact | SHA-256 |
| --- | --- |
| Webapp v1 | `21f20c18df82540931c389fdabdb156d21d6b135d77b20cb2cbf863fdaf56a96` |
| Webapp v2 | `b912b36f2ef56cca6dc2013369a9bd69c89c9963b45ec78189081301ba0a7c8d` |
| Linux system test binary | `28f85c233b929b913b86cf5c5a549a3ff374217a61ba1aefd359287203ac7f0d` |
| Guest check script | `96d538953bacbce0e678f38bce70f3cc1868a51013e472b428f88950976c3c34` |

| Check | Returned exits and observations |
| --- | --- |
| Initial apply and terminal confirmation | Initial plan exited 10 and apply exited 0. The example created its developer-owned Git repository and owned service and timer files. Declining the v2 apply through a PTY exited 1 |
| Secret readiness and rotation | Before storage, plan exited 0 and status exited 10. Storage and rotation each exited 0, and status after storage exited 0. A linked destination was refused with exit 1 and an invalid option with exit 2. The canary scan exited 0 without finding the secret in output, command logs or journal |
| v1 to v2 and repair | Initial binary echo exited 0. The changed operation was refused with exit 1 before repair and plan showed drift with exit 10. Apply repaired the owned files and verified the follow-up. The repaired plan and repeat apply exited 0. Status kept the refused attempt at 10 until the operation succeeded |
| Raw streams and cancellation | Binary stdin matched stdout and stderr remained separate. A PTY echo returned a line before EOF and exited 0. Ctrl-C returned 124 with status 10. A later successful echo cleared the attempt and status returned 0 |
| Linux system tests and timer | `TestDeveloperForegroundStopsChild` and `TestRawScriptStreams` passed on Linux arm64. The example operation ran both manually and through the systemd timer. Final status, guest creation, guest execution, lifecycle checks, deletion and overall workflow each exited 0 |

The subsequent amd64 provider run covered the public webapp and actual SSH streaming. [Provider evidence](#provider-server-step-2-and-b2-webapp)

## Provider server: Step 2 and B2 webapp

The public webapp acceptance run passed on Ubuntu 26.04 amd64 at commit `b98c638`. `build-at.sh` used the `b2a` suffix. Both webapp binaries used the same source archive as the archived amd64 stock release. The run left the installed stock release in place.

| Artifact | SHA-256 |
| --- | --- |
| Archived stock release, amd64 | `26c7bb38b71376710790f90a06b0f7d3681eb882b07a65b5182ab3e03ac0b31d` |
| Webapp v1 | `fa4276cbeb1687c0fadea627994d5328bab970ce41e55a1deec172cf92731552` |
| Webapp v2 | `4a2c98dec13ffbec3aac417fbe1e71682429f3a68adaf1016262e41a2c6c9427` |

| Check | Returned exits and observations |
| --- | --- |
| Install | Preflight, package checks and apply exited 0. Apt added `postgresql` and `redis-server`. `webapp/git-init` was pending in the plan and healthy after apply, with Git files owned by `dev`. Apply created `/usr/local/lib/webapp/check`, ran `/usr/bin/dash -n /usr/local/lib/webapp/check` once, and ran `systemctl daemon-reload` once for each of the two unit files |
| Replacement | Before v2 apply, the changed operation was refused with exit 1. Apply replaced the owned helper and the changed operation. The log recorded `/usr/bin/dash -n /usr/local/lib/webapp/check` once for the replacement. Both helper revisions matched their expected content |
| Streams and attempts | A real SSH binary stream check exited 0, with stdout matching stdin byte-for-byte and diagnostics on stderr. Child failure returned 1, and failed and incomplete attempts each produced status 10. A competing run returned 4. Interruption returned 124 and status 10. A later successful run cleared the attempt |
| Timer and secrets | The example operation ran manually and through its systemd timer, with service exit 0. Secret storage and rotation each exited 0 with matching bytes and root-only file permissions. A symlink destination was refused with exit 1 and left intact. The canary scan exited 0 and found neither value in output, logs or journal |
| Final checks and cleanup | Final webapp status, checker, cleanup, staging cleanup and post-cleanup stock status each exited 0 |
