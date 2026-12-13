# Stopped user manager recovery on Ubuntu 26.04 amd64, 2026-12-13

The supervisor tested the candidate recipe bytes on base `59f2b55` on the same public guest and with the same configuration as the [Discourse trial](2026-12-13-discourse.md). The external Discourse build used a local Go module replacement. The static binary had SHA-256 `d0d5580dedd8411b4b7959f33820cd5f6feb163e2bccf8160220d0129133ff5a`. The supervisor stopped the trial container first.

**Before the fix.** With the user manager inactive, the system unit listing for `user@UID.service` was empty. The user bus and `systemd/private` socket nodes remained, but `systemctl --user list-sockets` reported connection refused. After a manual manager start, the enabled Docker unit showed `activating/start` first without its socket and then with it.

**Upgrade.** The candidate plan showed changes only for the three `rootless-docker` rows. Apply, plan and status succeeded.

**Recovery.** Twice, the supervisor stopped only the user manager and left linger enabled. Both socket nodes remained. Plan and status with `--exit-code` each returned 10. Only `user-manager/enable` and `rootless-docker/setup` were pending. Both cgroup checks needed attention in status. The manager stayed inactive during inspection.

On each run, one apply ran both setup rows and returned 0. Root’s next plan and status returned 0. The user manager and Docker were active. Docker reported the systemd cgroup driver and cgroup v2.
