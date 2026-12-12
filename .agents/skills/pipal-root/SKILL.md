---
name: pipal-root
description: Inspect a server managed by Pipal Root, explain a plan, troubleshoot drift, preview a Workbench upgrade, or find the right installed operation. Use for the stock pipal-root CLI and generic Root questions. Prefer the server's own skill for a custom build.
---

# Operate Pipal Root

Work on the intended server. Check `id -un` and use the installed `/usr/local/bin/pipal-root`. For a custom build use its trusted installed path and operator instructions. If the binary is missing, report that. Never run a checkout build as root to get around a missing installation or trust check.

## Inspect first

Run only the checks relevant to the request. These examples use the stock installation.

```sh
r=/usr/local/bin/pipal-root
"$r" version
"$r" doctor
"$r" status --exit-code
"$r" plan --exit-code
```

- `doctor` checks the host. Some checks need root. `status` includes operation history and script checks. `plan` shows what apply would change. Use the installed config unless the owner selected a different one.
- For `plan` and `status` with `--exit-code`, 10 means pending work or status attention. Read each reason. A preserved file or skipped check can say `present`. Treat an unavailable check as unverified. Exit 1 can mean an incomplete report.
- On a custom build, `"$r" run --help` lists compiled operations on stderr. `"$r" run COMPONENT/NAME --help` describes one. The stock build has none. Help alone does not establish that the installed script is ready.

## Make a scoped change

Follow the active repository and host rules. A question or a check grants no permission to change the machine. Only act on the owner's specific request in an authorized administration session. The developer can inspect and preview. If root is needed, give the owner the exact next command and explain its effect. Do not grant privileges or use a different login.

- To check for a Codex update use `"$r" upgrade codex --latest`. For an authorized update use `"$r" upgrade codex --latest --yes` as root, then repeat the preview and verify `codex --version` as the developer. The same syntax accepts `gh`, `mise`, `tree-sitter` and `herdr-core`. Omitting `--latest` targets the compiled pin. Routine upgrades need no rebuild.
- For setup, inspect the full plan as root. Explain any access changes, replacements and service effects. Apply only the reviewed scope with `"$r" apply`. Stop on unrelated changes. Keep a working login open during SSH or firewall work and verify a fresh login. Repeat the plan and status afterward.
- A named `run` executes immediately, requires root even for a developer action, and records an attempt. Check the exact operation, inputs and output sensitivity first. Exit 4 can mean the shared lock is held. Do not remove it or blindly retry a failed operation.

Keep credentials out of chat, command arguments and logs. Leave secret entry to the owner through protected stdin to `secret NAME`. Child output can be sensitive. Report what ran, what changed, what remains unverified and the next action, without raw secrets or keys.
