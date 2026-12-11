// Package platform identifies the host from read-only system facts.
// Inspection and mutation share the same platform policy, with an additional init check for writes.
package platform

import (
	"regexp"
	"strings"

	"github.com/PipalAI/pipal-root/internal/apperr"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
)

// Facts contains the host identifiers used by the platform checks.
type Facts struct {
	// Kernel is the operating system reported by the system boundary.
	Kernel string
	// ID is the distribution ID from os-release.
	ID string
	// Release is the distribution's VERSION_ID.
	Release string
	// Codename is the distribution's VERSION_CODENAME.
	Codename string
	// Arch is the architecture reported by dpkg.
	Arch string
	// PIDOne is the name of process 1.
	PIDOne string
}

// UbuntuTarget reports whether the kernel and distribution match the target Ubuntu release.
func (f Facts) UbuntuTarget() bool {
	return f.Kernel == "linux" && f.ID == "ubuntu" && f.Release == "26.04"
}

// Supported accepts amd64 on the target release and arm64 when experimental is enabled.
func (f Facts) Supported(experimental bool) bool {
	return f.UbuntuTarget() && (f.Arch == "amd64" || experimental && f.Arch == "arm64")
}

// RequireMutation requires a supported platform with systemd as PID 1 before host changes.
func (f Facts) RequireMutation(experimental bool) error {
	if !f.Supported(experimental) {
		return apperr.New(apperr.Unsupported, "Unsupported platform. Use Ubuntu Server 26.04 "+
			"on amd64 (arm64 requires --allow-experimental-platform). Nothing was changed.")
	}
	if f.PIDOne != "systemd" {
		return apperr.New(apperr.Unsupported,
			"Unsupported platform. Host changes require systemd as PID 1. Nothing was changed.")
	}
	return nil
}

// Inspect reads Linux release, architecture and init facts. Missing or invalid identifiers
// are left empty. On other operating systems it returns only the kernel name.
func Inspect(sys system.Facts) Facts {
	f := Facts{Kernel: sys.OS()}
	if f.Kernel != "linux" {
		return f
	}
	data, err := sys.ReadFile(paths.OSRelease)
	if err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			key, v, _ := strings.Cut(line, "=")
			switch key {
			case "ID":
				f.ID = token(v)
			case "VERSION_ID":
				f.Release = token(v)
			case "VERSION_CODENAME":
				f.Codename = token(v)
			}
		}
	}
	if r := sys.Query("dpkg", "--print-architecture"); r.Code == 0 {
		f.Arch = token(r.Out)
	}
	if comm, err := sys.ReadFile(paths.PIDOne); err == nil {
		f.PIDOne = token(string(comm))
	}
	return f
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9_.+-]{1,64}$`)

func token(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[0] == s[len(s)-1] {
		s = s[1 : len(s)-1]
	}
	if identifier.MatchString(s) {
		return s
	}
	return ""
}
