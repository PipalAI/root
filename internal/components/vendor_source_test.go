package components_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestOccupiedVendorSourceSkipsWholeGroup(t *testing.T) {
	for _, name := range []string{"docker", "tailscale"} {
		t.Run(name, func(t *testing.T) {
			f := systemtest.Workbench()
			f.VendorHost()
			source := "/etc/apt/sources.list.d/pipal-root-" + name + ".sources"
			original := f.File(source, "Types: deb\n", 0, 0644)
			cs := vendor(name == "tailscale", name == "docker")
			for range 2 {
				f.Calls = nil
				pending, report := inspect(t, f, cs)
				wantRows := len(cs[0].Resources) + len(cs[1].Resources)
				sourceLookups := 0
				for _, call := range f.Calls {
					if call.Method == "Lstat" && call.Args[0] == source {
						sourceLookups++
					}
				}
				if sourceLookups != wantRows {
					t.Fatalf("%d source lookups for %d vendor rows", sourceLookups, wantRows)
				}
				if len(pending) != 0 || strings.Count(report, source+" is occupied") != wantRows ||
					!strings.Contains(report, "Nothing to change.") {
					t.Fatalf("pending %v; want every vendor row to explain the occupied source\n%s", pending, report)
				}
				if changes := apply(t, f, cs); len(changes) != 0 {
					t.Fatalf("occupied vendor source allowed changes: %v", changes)
				}
				if n := f.Nodes[source]; n != original || n.Data != "Types: deb\n" || n.Mode != 0644 {
					t.Fatal("the occupied source changed")
				}
			}
		})
	}
}

func TestOccupiedTailscaleSourceWithIncompletePackage(t *testing.T) {
	f := systemtest.Workbench()
	f.VendorHost()
	const source = "/etc/apt/sources.list.d/pipal-root-tailscale.sources"
	f.File(source, "Types: deb\n", 0, 0644)
	query := []string{"dpkg-query", "-W", "-f", system.PackageFormat, "tailscale"}
	f.Script(system.Result{Out: "tailscale\tiU \t1\n"}, query...)

	cs := vendor(true, true)
	pending, plan := inspect(t, f, cs)
	if !slices.Equal(pending, dockerIDs) || strings.Count(plan, source+" is occupied") != len(tailscaleIDs) {
		t.Fatalf("want only Docker pending and every Tailscale row skipped, got %v\n%s", pending, plan)
	}
	if _, next := inspect(t, f, cs); next != plan {
		t.Fatalf("repeat plan changed\nfirst:\n%s\nsecond:\n%s", plan, next)
	}
	for _, call := range f.Calls {
		if call.Method == "Query" && slices.Equal(call.Args, query) {
			t.Fatal("queried the Tailscale package with an occupied source")
		}
	}
}

func TestForeignTailscaleWithoutSourceDirectory(t *testing.T) {
	f := systemtest.Workbench()
	f.Package("tailscale", "1")
	pending, report := inspect(t, f, vendor(true, false))
	if len(pending) != 0 || strings.Count(report, "This host has its own Tailscale") != len(tailscaleIDs) {
		t.Fatal(pending, report)
	}
}
