package distro_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/testsupport"
)

func TestPort(t *testing.T) {
	f := testsupport.Workbench()
	run := func(want int, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := testsupport.Run(args, f, nil, &out, &diag); code != want {
			t.Fatalf("%v exited %d, want %d\n%s%s", args, code, want, out.String(), diag.String())
		}
		return out.String()
	}
	var version struct{ Target map[string]string }
	if err := json.Unmarshal([]byte(run(0, "version", "--json")), &version); err != nil {
		t.Fatal(err)
	}
	if version.Target["id"] != "example" || version.Target["version_id"] != "42" ||
		!strings.Contains(run(0, "--help"), "Example 42") ||
		root.GNUCoreutilsPackage != "coreutils" || root.WithGNUCoreutils("@GNU@stat") != "stat" {
		t.Fatal("target data did not reach the CLI and public helpers", version)
	}
	run(3, "apply", "--yes", "--allow-experimental-platform")
	if len(f.Mutations()) != 0 {
		t.Fatal("changed the Ubuntu fixture", f.Mutations())
	}

	f.File("/etc/os-release", "ID=example\nVERSION_ID=42\n", 0, 0644)
	f.Package("example-sshd", "")
	f.Package("example-updates", "")
	health := run(0, "doctor")
	for _, want := range []string{"Example 42", "OpenSSH server package is absent", "Unattended upgrades are absent"} {
		if !strings.Contains(health, want) {
			t.Fatalf("missing %q in %s", want, health)
		}
	}

	f.Nodes["/etc/pipal-root/config.toml"].Data += "\n[baseline]\ntailscale = true\n[docker]\nrootless = true\n"
	f.VendorHost()
	f.Dir("/etc/example/sources.list.d", 0, 0755)
	f.Dir("/etc/example/apt.conf.d", 0, 0755)
	packages := []string{"example-tools", "example-tailscale", "example-docker"}
	for _, pkg := range packages {
		f.Package(pkg, "")
	}
	plan := run(10, "plan", "--exit-code")
	for _, pkg := range packages {
		if !strings.Contains(plan, pkg) {
			t.Fatalf("missing %s in %s", pkg, plan)
		}
	}
	run(0, "apply", "--yes")
	run(0, "plan", "--exit-code")
	run(0, "status", "--exit-code")
	if f.Nodes["/etc/example/apt.conf.d/52pipal-root-tailscale"] == nil {
		t.Error("missing Tailscale update policy in the target apt directory")
	}
	for name, want := range map[string]string{
		"docker":    "fixture Docker source\n",
		"tailscale": "fixture Tailscale source\n",
	} {
		node := f.Nodes["/etc/example/sources.list.d/pipal-root-"+name+".sources"]
		if node == nil || node.Data != want {
			t.Errorf("wrong %s source", name)
		}
	}
}
