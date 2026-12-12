package platform_test

import (
	"testing"

	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/platform"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestGateMatrix(t *testing.T) {
	for _, tc := range []struct {
		name, kernel, id, version, arch string
		flag, want                      bool
	}{
		{"release", "linux", "ubuntu", "26.04", "amd64", false, true}, {"experimental refused", "linux", "ubuntu", "26.04", "arm64", false, false},
		{"experimental enabled", "linux", "ubuntu", "26.04", "arm64", true, true}, {"noble", "linux", "ubuntu", "24.04", "amd64", true, false},
		{"debian", "linux", "debian", "26.04", "amd64", true, false}, {"macOS", "darwin", "ubuntu", "26.04", "amd64", true, false},
		{"missing os-release", "linux", "", "", "amd64", false, false}, {"other arch", "linux", "ubuntu", "26.04", "riscv64", true, false},
		{"missing dpkg", "linux", "ubuntu", "26.04", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := systemtest.Ubuntu()
			s.Kernel = tc.kernel
			if tc.id == "" {
				delete(s.Nodes, paths.OSRelease)
			} else {
				s.File(paths.OSRelease, "ID='"+tc.id+"'\nVERSION_ID=\""+tc.version+"\"\nVERSION_CODENAME=resolute", 0, 0644)
			}
			s.Script(system.Result{Out: tc.arch}, "dpkg", "--print-architecture")
			f := platform.Inspect(s)
			if f.Supported(tc.flag) != tc.want {
				t.Errorf("%+v", f)
			}
			if tc.want && (f.ID != tc.id || f.Release != tc.version || f.Arch != tc.arch || f.PIDOne != "systemd") {
				t.Fatal(f)
			}
		})
	}
}
