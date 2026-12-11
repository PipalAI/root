package components_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/components"
	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/engine"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

var (
	dockerIDs = []string{"docker/mask:docker.service", "docker/mask:docker.socket", "docker/mask:containerd.service",
		"docker/modules", "docker/apt-source", "docker/apt-packages", "docker/linger:dev"}
	tailscaleIDs = []string{"baseline/tailscale-source", "baseline/tailscale-updates", "baseline/apt-packages:tailscale"}
	modprobe     = []string{"/usr/sbin/modprobe", "nf_tables"}
)

// vendor returns the baseline and docker components.
func vendor(tailscale, docker bool) []resources.Component {
	return components.All(config.Config{Developer: "dev", Tailscale: tailscale, DockerRootless: docker})[3:]
}

func inspect(t *testing.T, f *systemtest.Fake, cs []resources.Component) (ids []string, report string) {
	t.Helper()
	var out bytes.Buffer
	pending, err := engine.Inspect(system.NewReadOnly(f), cs, output.New(f, &out, &out, true))
	if err != nil {
		t.Fatal(err, out.String())
	}
	for _, r := range pending {
		ids = append(ids, r.ID())
	}
	return ids, out.String()
}

func apply(t *testing.T, f *systemtest.Fake, cs []resources.Component) (changes []systemtest.Call) {
	t.Helper()
	f.Calls = nil
	var out bytes.Buffer
	if err := engine.Apply(context.Background(), f, cs, output.New(f, &out, &out, true), func() error { return nil }); err != nil {
		t.Fatal(err, out.String())
	}
	for _, c := range f.Mutations() {
		if slices.Contains([]string{"Execute", "WriteFileAtomic", "SymlinkAtomic"}, c.Method) {
			changes = append(changes, c)
		}
	}
	return changes
}

func TestVendorFreshHostConverges(t *testing.T) {
	f := systemtest.Workbench()
	f.VendorHost()
	cs := vendor(true, true)
	if ids, _ := inspect(t, f, cs); !slices.Equal(ids, append(slices.Clone(tailscaleIDs), dockerIDs...)) {
		t.Fatal(ids)
	}
	changes := apply(t, f, cs)
	step := func(method, arg string) int {
		return slices.IndexFunc(changes, func(c systemtest.Call) bool { return c.Method == method && slices.Contains(c.Args, arg) })
	}
	install := slices.IndexFunc(changes, func(c systemtest.Call) bool { return slices.Contains(c.Args, "docker-ce") })
	if mask := step("SymlinkAtomic", "/etc/systemd/system/containerd.service"); mask < 0 || install < mask ||
		step("Execute", modprobe[0]) < 0 || step("WriteFileAtomic", "/var/lib/systemd/linger/dev") < install {
		t.Fatal("masks must precede the Docker packages", changes)
	}
	for _, c := range changes {
		if c.Method == "Execute" && !strings.HasPrefix(c.Args[0], "apt-get") && !slices.Equal(c.Args, modprobe) {
			t.Fatal("unexpected command", c)
		}
	}
	if ids, report := inspect(t, f, cs); len(ids) != 0 || !strings.Contains(report, "Nothing to change.") {
		t.Fatal(ids, report)
	}
	if len(apply(t, f, cs)) != 0 {
		t.Fatal("a repeat apply must change nothing")
	}
}

func TestForeignSetupsAreLeftAlone(t *testing.T) {
	const source = "/etc/apt/sources.list.d/pipal-root-tailscale.sources"
	for _, tc := range []struct {
		name, want string
		docker     bool
		prepare    func(*systemtest.Fake)
	}{
		{"unit file", "This host has its own Docker", true, func(f *systemtest.Fake) { f.File("/etc/systemd/system/docker.service", "[Unit]\n", 0, 0644) }},
		{"other link", "This host has its own Docker", true, func(f *systemtest.Fake) {
			f.Link("/etc/systemd/system/docker.socket", "/lib/systemd/system/docker.socket")
		}},
		{"docker CLI only", "This host has its own Docker", true, func(f *systemtest.Fake) { f.File("/usr/bin/docker", "", 0, 0755) }},
		{"docker CLI, one mask", "This host has its own Docker", true, func(f *systemtest.Fake) {
			f.Link("/etc/systemd/system/docker.service", "/dev/null")
			f.File("/usr/bin/docker", "", 0, 0755)
		}},
		{"containerd only", "This host has its own Docker", true, func(f *systemtest.Fake) { f.File("/usr/bin/containerd", "", 0, 0755) }},
		{"docker.list", "This host has its own Docker", true, func(f *systemtest.Fake) { f.File("/etc/apt/sources.list.d/docker.list", "deb x\n", 0, 0644) }},
		{"docker.sources", "This host has its own Docker", true, func(f *systemtest.Fake) { f.File("/etc/apt/sources.list.d/docker.sources", "Types: deb\n", 0, 0644) }},
		{"tailscale.list", "This host has its own Tailscale", false, func(f *systemtest.Fake) { f.File("/etc/apt/sources.list.d/tailscale.list", "deb x\n", 0, 0644) }},
		{"tailscale", "This host has its own Tailscale", false, func(f *systemtest.Fake) { f.Package("tailscale", "1") }},
		{"occupied source", "occupied; left unchanged", false, func(f *systemtest.Fake) { f.File(source, "Types: deb\n", 0, 0644) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.Workbench()
			f.VendorHost()
			tc.prepare(f)
			cs := vendor(!tc.docker, tc.docker)
			ids, report := inspect(t, f, cs)
			if tc.name == "occupied source" {
				changes := apply(t, f, cs)
				if slices.Contains(ids, "baseline/tailscale-source") || !strings.Contains(report, tc.want) ||
					f.Nodes[source].Data != "Types: deb\n" || slices.ContainsFunc(changes, func(c systemtest.Call) bool { return c.Args[0] == source }) {
					t.Fatal(ids, report, changes)
				}
				return
			}
			if len(ids) != 0 || strings.Count(report, tc.want) != len(cs[0].Resources)+len(cs[1].Resources) {
				t.Fatal(ids, report)
			}
			if changes := apply(t, f, cs); len(changes) != 0 {
				t.Fatal("changed a foreign setup", changes)
			}
		})
	}
}

func TestDockerCommandPredicate(t *testing.T) {
	c := vendor(false, true)[1]
	for _, a := range [][]string{modprobe, {"modprobe", "nf_tables"}, {"/usr/sbin/modprobe", "nf_tables", "x"}, {"/usr/sbin/modprobe", "overlay"}, {"apt-get", "--error-on=any", "update"}} {
		if c.Execute(a) != slices.Equal(a, modprobe) {
			t.Error(a)
		}
	}
	if c.Query != nil || vendor(true, false)[1].Execute != nil || vendor(true, false)[0].Execute != nil {
		t.Fatal("only the docker switch adds a command")
	}
}
