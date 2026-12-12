package components_test

import (
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestPinnedToolLauncherSet(t *testing.T) {
	const bin = "/usr/local/bin/"
	tool := root.PinnedTool(root.Tool{
		Name: "example", Version: "2", Format: "tar.gz",
		AMD64: root.Asset{Launchers: map[string]string{"b": "b", "a": "a"}},
	})
	arm := systemtest.Ubuntu()
	arm.Script(system.Result{Out: "arm64\n"}, "dpkg", "--print-architecture")
	if pending, _, err := tool.Inspect(arm); pending || err == nil || err.Error() != "tool example has no launchers for arm64" {
		t.Fatal("expected empty launcher set rejection", err)
	}

	f := systemtest.Ubuntu()
	if pending, message, err := tool.Inspect(f); !pending || err != nil || !strings.Contains(message, bin+"a, "+bin+"b") {
		t.Fatal(pending, message, err)
	}
	f.File(bin+"b", "", 0, 0755)
	if pending, _, err := tool.Inspect(f); pending || err == nil || !strings.Contains(err.Error(), "partial launcher layout") {
		t.Fatal("expected partial layout error", err)
	}
	f.File(bin+"a", "", 0, 0755)
	if pending, message, err := tool.Inspect(f); pending || err != nil || message != bin+"a, "+bin+"b is present, not installed by Root." {
		t.Fatal(pending, message, err)
	}

	// A complete, trusted installation stays in place, even on an earlier version.
	for _, dir := range []string{"/opt/pipal-root/example-1/", "/opt/pipal-root/example-2/"} {
		for _, name := range []string{"a", "b"} {
			f.File(dir+name, "", 0, 0755)
			f.Link(bin+name, dir+name)
		}
		want := bin + "a points to " + dir + "a, " + bin + "b points to " + dir + "b."
		if pending, message, err := tool.Inspect(f); pending || err != nil || message != want {
			t.Fatal(pending, message, err)
		}
		if err := tool.Apply(t.Context(), f); err != nil || len(f.Mutations()) != 0 {
			t.Fatalf("managed launchers should stay untouched: %v, %v", err, f.Mutations())
		}
	}
}
