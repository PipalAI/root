# Workbench pins

The workbench always installs mise, Tree-sitter CLI, GitHub CLI and herdr-core, and installs Codex when `agents.codex = true`. The pins live in `workbenchTools` in `internal/components/pins.go`. Each SHA-256 covers the downloaded bytes, before decompression. The evidence was collected on 2026-12-09.

| Tool and version | Linux | Format | Download | SHA-256 | Launcher |
| --- | --- | --- | --- | --- | --- |
| mise 2026.12.6 | amd64 | raw | [mise-v2026.12.6-linux-x64](https://github.com/jdx/mise/releases/download/v2026.12.6/mise-v2026.12.6-linux-x64) | `78c52668fc94bc7e4b82a902f9a192f80296edd7a04990c4ff4da47d174ccdef` | `/usr/local/bin/mise` |
| mise 2026.12.6 | arm64 | raw | [mise-v2026.12.6-linux-arm64](https://github.com/jdx/mise/releases/download/v2026.12.6/mise-v2026.12.6-linux-arm64) | `1ce80ad2b79f13e322c33ae25ecb221b1951fc25c85d5c52a19d05d5d6772395` | `/usr/local/bin/mise` |
| Tree-sitter CLI 0.27.2 | amd64 | gz | [tree-sitter-linux-x64.gz](https://github.com/tree-sitter/tree-sitter/releases/download/v0.27.2/tree-sitter-linux-x64.gz) | `7ed56d152c52437397b9fcaa43cf341f49933cecc1ca291843f0d347c6e2cb3a` | `/usr/local/bin/tree-sitter` |
| Tree-sitter CLI 0.27.2 | arm64 | gz | [tree-sitter-linux-arm64.gz](https://github.com/tree-sitter/tree-sitter/releases/download/v0.27.2/tree-sitter-linux-arm64.gz) | `34fcc5c4fa7bdd2058a2a45a03b6eb9a49b03a93b6d52ec750f99b1516d98d33` | `/usr/local/bin/tree-sitter` |
| GitHub CLI 2.106.1 | amd64 | tar.gz | [gh_2.106.1_linux_amd64.tar.gz](https://github.com/cli/cli/releases/download/v2.106.1/gh_2.106.1_linux_amd64.tar.gz) | `1bbab1a7006c882dcfb729ea48dd592958b0a681b38da26692018f941955266d` | `/usr/local/bin/gh` |
| GitHub CLI 2.106.1 | arm64 | tar.gz | [gh_2.106.1_linux_arm64.tar.gz](https://github.com/cli/cli/releases/download/v2.106.1/gh_2.106.1_linux_arm64.tar.gz) | `b661012cb007e5bb27ddc95946c1a4280d266f93af0c99cae7623b7480b72024` | `/usr/local/bin/gh` |
| herdr-core 0.1.23 | amd64 | tar.gz | [herdr-core-linux-x86_64.tar.gz](https://releases.herdr.dev/core/0.1.23/herdr-core-linux-x86_64.tar.gz) | `c2779a183d8dae5183e08a3492b7fcb24e95d5da26386428365a884a9c02066d` | `/usr/local/bin/hc` |
| herdr-core 0.1.23 | arm64 | tar.gz | [herdr-core-linux-aarch64.tar.gz](https://releases.herdr.dev/core/0.1.23/herdr-core-linux-aarch64.tar.gz) | `7ea2d4a3ed1d5b8b93331f72666aabf6e219dc73c1791a84ab4ff4a6ef93483d` | `/usr/local/bin/hc` |
| Codex 0.175.0 | amd64 | tar.gz | [codex-package-x86_64-unknown-linux-musl.tar.gz](https://github.com/openai/codex/releases/download/rust-v0.175.0/codex-package-x86_64-unknown-linux-musl.tar.gz) | `b9ee41b79c26c8317001828fc6dd4ea30b38c8b191ec53ae8d56bf3148672281` | `/usr/local/bin/codex` |
| Codex 0.175.0 | arm64 | tar.gz | [codex-package-aarch64-unknown-linux-musl.tar.gz](https://github.com/openai/codex/releases/download/rust-v0.175.0/codex-package-aarch64-unknown-linux-musl.tar.gz) | `6eae104bf6fe9db0ab2549bd24153433e3cd85072a8f9a608de4071d49992c98` | `/usr/local/bin/codex` |

Each launcher links into `/opt/pipal-root/<name>-<version>/`: to `mise`, `tree-sitter` or `herdr-core` there, to `gh_2.106.1_linux_<arch>/bin/gh`, or to `bin/codex`.

## Sources and licences

- mise is MIT. Upstream publishes a checksum list, Minisign and OpenPGP signatures, and Packslip evidence. The byte check used the release digests. [Release](https://github.com/jdx/mise/releases/tag/v2026.12.6) · [Licence](https://github.com/jdx/mise/blob/v2026.12.6/LICENSE)
- Tree-sitter CLI is MIT. The gzip digests come from the release asset metadata. [Release](https://github.com/tree-sitter/tree-sitter/releases/tag/v0.27.2) · [Licence](https://github.com/tree-sitter/tree-sitter/blob/v0.27.2/LICENSE)
- GitHub CLI is MIT. The archive digests match the upstream checksum list. GitHub also publishes a release attestation. [Release](https://github.com/cli/cli/releases/tag/v2.106.1) · [Licence](https://github.com/cli/cli/blob/v2.106.1/LICENSE)
- herdr-core is Apache-2.0. The versioned publisher manifest supplies the URLs and checksums. That manifest is unsigned. [Manifest](https://releases.herdr.dev/core/0.1.23/manifest.json) · [Licence](https://github.com/herdrdev/herdr-core/blob/v0.1.23/LICENSE)
- Codex is Apache-2.0 with bundled third-party notices. The complete archives match the upstream checksums. The checks also covered the archive and executable Sigstore bundles, including the release workflow identity, certificate chain, and Rekor signed entry timestamp. A separate TUF chain and Merkle inclusion check were outside the review. Preserve the full package and notices. [Release](https://github.com/openai/codex/releases/tag/rust-v0.175.0) · [Licence](https://github.com/openai/codex/blob/rust-v0.175.0/LICENSE) · [NOTICE](https://github.com/openai/codex/blob/rust-v0.175.0/NOTICE)

## Publication and setup

Download over HTTPS into root-only staging under `/opt/pipal-root`, with one timeout and one size cap. Verify the hash before unpacking. Use `gzip -d` or `tar -xzf ARCHIVE --no-same-owner --no-same-permissions` as appropriate. Rename into `/opt/pipal-root/<name>-<version>/` and create the launcher link.

For a managed tool, Root checks that the launcher symlink and executable each have a single link and are owned by `root:root`. The executable must be a regular file at `0755`. Plan and status check every directory on the paths to the launcher and executable, including `/usr/local/bin`. Each directory must be root-owned, deny writes by group and others, and grant search permission to users outside the owning group. Root preserves foreign launchers and refuses unexpected or partial layouts. If publication left a version directory without its launcher, inspect and remove only the named incomplete tool directory yourself, then rerun apply. Stock apply installs pinned Workbench tools without executing them.

For one managed launcher, plan and status JSON include `installed_version` when the link points directly to the canonical executable path. This is the version in the installed path. Root never executes the tool or downloads release metadata for this report. A foreign launcher has `preserved: true` and no managed version.

For a new account, `/` and `/home` must grant search permission to users outside the owning group. An existing developer's missing or inaccessible home stops inspection. For a new entry, plan checks that the developer can write to its nearest existing parent. Replacing `~/.bashrc` also requires a writable home. Preserved entries need no write access. Apply rechecks before writing.

Create only absent `~/projects`, `~/.local/bin`, and `~/.config` and seed the developer's `~/.config/mise/config.toml` with Node `26.15.0`. The developer runs `mise install`. When Codex is enabled, seed an absent `~/.codex/AGENTS.md` with exactly:

> Create a commit, push or tag only when the owner explicitly asks. Follow the repository's own commit convention; where it has none, use a lowercase type, an optional scope and an imperative subject.
>
> For server tasks, prefer the host's Pipal Root skill. Use the installed binary for doctor, plan --exit-code, status --exit-code and run --help. Changes and named operations require an explicit request and an authorized session.

The [operator skill](../.agents/skills/pipal-root/SKILL.md) lives in the checkout. To use it from other projects, run the following as the developer from the root of a trusted checkout on Ubuntu. Choose the line pair for each agent you use. The links follow local edits and branch changes. Existing destinations are preserved.

```sh
mkdir -p ~/.agents/skills
ln -sT "$PWD/.agents/skills/pipal-root" ~/.agents/skills/pipal-root
mkdir -p ~/.claude/skills
ln -sT "$PWD/.agents/skills/pipal-root" ~/.claude/skills/pipal-root
```

Open a fresh session in another project. Ask the agent to check for a Codex update without installing it. Expect a preview using `upgrade codex --latest`. If the machine runs a custom build, use its server instructions and installed binary.

Seed the eleven-file Apache-2.0 LazyVim starter only at an absent `~/.config/nvim`. Verify embedded Git blob IDs and retain the licence. Include `THIRD-PARTY-NOTICES.md` at the source and release archive roots. The developer's first `nvim` launch fetches plugins. A seeded starter does not establish a working plugin stack. [Pinned starter](../THIRD-PARTY-NOTICES.md) · [Stock guest observations](results/toolchain.txt)

## Bash PATH block

With `shell.path_block = true`, a block between `# >>> pipal-root PATH >>>` and `# <<< pipal-root PATH <<<` prepends the developer's mise shims and `~/.local/bin`. Apply then gives manual next steps for the first editor launch, `codex login` when enabled, and `git config --global --edit`. Claude Code is outside the installer. [Claude Code vendor setup](https://code.claude.com/docs/en/setup)

Each part is added only when absent from `PATH`. Apply creates a missing `~/.bashrc` with the block alone. For an existing developer account, the plan for a missing file also covers prepending the block if a suitable file appears by recheck. Before publishing the edit with mode `0600`, Root checks that the file still contains the bytes it read. The plan shows the block for manual setup and leaves the file alone when the login shell is not Bash, or `~/.bashrc` is a link, not a regular file, not the developer's, or has stray markers.

After ruling out a symbolic link, plan and status use one developer command to check whether `~/.bashrc` is a readable, nonempty regular file owned by the developer. If the test returns false without output, Root checks each case separately so an empty file can still receive the block. Apply always runs the individual checks.

## Bump a pin

1. Download both new assets. Compute their SHA-256 and compare it with the upstream checksums or signatures. Record the source under Sources and licences.
2. Edit the version, URLs, digests and launcher paths in `workbenchTools`, and the table above. Run `go test ./...` and the integration `fresh` group on both targets.

Root keeps an installed release when its launcher points to the expected executable for that tool and architecture. This includes earlier and newer releases. A launcher into another managed tool or a different architecture's archive member stops inspection. Use `upgrade TOOL --yes` for the pin in the installed binary or `upgrade TOOL --latest --yes` to follow a newer stable release without changing these setup pins. Both leave the old installation in place. Seeded files such as the Node version in `~/.config/mise/config.toml` are never rewritten. [Upgrade one tool](operations.md#upgrade-one-workbench-tool)
