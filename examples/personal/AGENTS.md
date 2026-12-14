# Manage these machines

Use the target the owner named. These are build labels. Fill in the connection column in the private copy. Use only a verified current session or the owner's configured connection. If the target is ambiguous or the build differs, stop and report the mismatch.

| Target | Connection | Installed binary | Expected extras from `version` | Required claim |
| --- | --- | --- | --- | --- |
| dev | unset | `/usr/local/bin/pipal-root` | `workspace` | None |
| server | unset | `/usr/local/bin/pipal-root` | `workspace, user-manager` | `server` |

## On the chosen machine

Verify the SSH destination against the owner's trusted inventory. Check `id -un` and the installed binary's `version`. Help, version and operation discovery skip the machine claim. A missing, unsafe or mismatched claim stops host work. Report the refusal without printing machine IDs, changing the claim or trying a different build. Use the machine's operator instructions or the sibling checkout's `.agents/skills/pipal-root/SKILL.md`. Run only the relevant checks as the developer.

- Use `doctor --json` for host health, `plan --exit-code --json` for proposed changes and `status --exit-code --json` for current checks and last attempts. Exit 10 means pending work or status attention. Check `complete` and report unavailable checks. An absent report can mean an identity refusal. Read `waiting` even on exit 0. State the unmet prerequisite and leave it to the owner unless explicitly requested.
- Use `operations --json` or `operations COMPONENT/NAME --json` for discovery. On older builds use `run --help` and text reports. Verify prerequisites and output sensitivity before a run.
- Never infer authorization to change the machine from a request for information. Every change and named run needs a specific request and an authorized administration session. A run records an attempt even for a read-only body. Never escalate or change logins. Keep credentials, keys and raw sensitive output out of chat and logs.
- Review the complete plan before apply. Stop on unrelated changes. Verify the outcome, then report the target, commands, exits, affected IDs and any remaining uncertainty.

## In this repository

For a code change, start with the selected `machines/NAME/main.go` and the affected component. Keep changes local to that machine unless shared behavior is requested. Preserve installed resource IDs. Use the [local checks and build instructions](README.md#copy-and-test-locally). Test mutations only against the fake. Building a binary grants no permission to deploy it.
