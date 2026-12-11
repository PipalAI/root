# A tour of the Go code

Start with one row in a first plan. The core component proposes linking `/usr/local/bin/fd` to the executable installed by Ubuntu’s `fd-find` package. Follow that link through the code in this order.

1. **The system boundary.** Open [`system.Facts` and `system.System`](../internal/system/system.go). Look for `Lstat` and `Readlink` on the read interface, then `SymlinkAtomic` on the write interface. The Linux implementation operates on the server. Tests can supply the same facts from an [in-memory host](../internal/system/systemtest/).
2. **A resource inspects and applies.** Read [`Symlink`](../internal/resources/symlink.go). Its ID identifies the plan row. Inspection checks the parent and the entry itself. A missing entry needs work. An existing entry stays in place, even when it points somewhere else. Apply checks again and verifies the target before creating the link.
3. **A component orders its resources.** In [the core component](../internal/components/core.go), the package installation precedes the link. That order lets apt supply the target before the link needs it.
4. **The engine plans, then applies.** Read [plan inspection](../internal/engine/plan.go), then [apply](../internal/engine/apply.go). Apply acquires the lock, prints the plan, obtains confirmation for pending work and rechecks each pending resource. If a run stops partway through, the next plan inspects what is on the machine.
5. **The CLI connects the pieces.** Start at the [stock executable](../cmd/pipal-root/main.go), follow [`root.Main`](../root.go) to [the CLI](../internal/cli/), and trace `plan`. The command reads the configuration, composes the components and passes a read-only view to the engine. Compare the link in [the first plan](../internal/cli/testdata/fresh-cloud-plan.txt) with [the plan after apply](../internal/cli/testdata/fresh-cloud-clean-plan.txt).

For a custom binary, read [the webapp example](../examples/webapp/) alongside [Build on Root](build-on-root.md). An extension supplies another component to the same CLI and engine.
