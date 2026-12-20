// Package doctor checks platform support, access and host health using read-only facts.
// Each finding carries a status and a message for the operator.
package doctor

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/PipalAI/root/internal/apperr"
	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/platform"
	"github.com/PipalAI/root/internal/system"
	"github.com/PipalAI/root/internal/trust"
)

// Diagnosis is the ordered report returned by Run.
type Diagnosis struct {
	// Findings are in display order, with the platform check first.
	Findings []Finding
	// ExitCode is the command result for this report.
	ExitCode int
}

// Finding reports the outcome of a single host check.
type Finding struct {
	// Title names the check in the report.
	Title string `json:"title"`
	// Status is pass, warn, fail, unknown or skip.
	Status string `json:"status"`
	// Message describes the result and any suggested operator action.
	Message string `json:"message"`
}

// Run inspects the host and reports any failed checks in the diagnosis.
// An empty config path selects the optional default. An explicit path must be readable.
func Run(ctx context.Context, s system.Facts, configPath string, experimental bool) (Diagnosis, error) {
	host := platform.Inspect(s)
	if err := ctx.Err(); err != nil {
		return Diagnosis{}, err
	}
	const target = "Use Ubuntu Server 26.04 on amd64. Arm64 requires --allow-experimental-platform."
	if !host.Supported(experimental) {
		finding := Finding{"Platform", fail, "Unsupported platform. " + target}
		return Diagnosis{Findings: []Finding{finding}, ExitCode: apperr.Unsupported}, nil
	}
	cfg, configStatus, err := configuration(s, configPath)
	if err != nil {
		return Diagnosis{}, err
	}
	developer, sudo := access(s, cfg)
	login, updates := packageFindings(s)
	base := Finding{"Platform", pass, "Ubuntu 26.04 " + host.Arch + "."}
	if host.Arch == "arm64" {
		base.Status = warn
		base.Message += " Experimental support enabled."
	}
	d := Diagnosis{Findings: []Finding{
		base, systemd(s, host.PIDOne), configStatus, developer, sudo, login,
		disk(s), memory(s), dpkg(s), updates, reboot(s),
	}}
	for _, f := range d.Findings {
		if f.Status == fail {
			d.ExitCode = apperr.Failure
			break
		}
	}
	return d, ctx.Err()
}

func packageFindings(s system.Facts) (Finding, Finding) {
	const server, updates = "openssh-server", "unattended-upgrades"
	var serverAbsent bool
	if s.Euid() == 0 {
		missing, err := system.MissingPackages(s, []string{server, updates})
		if err == nil {
			return ssh(s, slices.Contains(missing, server)), unattended(s, !slices.Contains(missing, updates), nil)
		}
		// Retry independently so one incomplete package cannot obscure the other finding.
		present, err := system.PackageStatus(s, server)
		serverAbsent = err == nil && !present
	}
	present, err := system.PackageStatus(s, updates)
	return ssh(s, serverAbsent), unattended(s, present, err)
}

const (
	pass    = "pass"
	warn    = "warn"
	fail    = "fail"
	unknown = "unknown"
	skip    = "skip"
)

func configuration(s system.Facts, configPath string) (config.Config, Finding, error) {
	const title = "Configuration"
	path := cmp.Or(configPath, paths.Config)
	data, err := s.ReadFile(path)
	switch {
	case err != nil && configPath != "":
		message := "Cannot read the file selected with --config."
		if errors.Is(err, fs.ErrNotExist) {
			message = "The file selected with --config does not exist."
		}
		return config.Config{}, Finding{}, apperr.New(apperr.Invalid, message)
	case errors.Is(err, fs.ErrNotExist):
		return config.Config{}, Finding{
			title, skip, "No default configuration. Run " + paths.Command + " init to create one.",
		}, nil
	case err != nil:
		return config.Config{}, Finding{
			title, unknown, "Cannot read the default configuration. Check file access.",
		}, nil
	}
	cfg, err := config.Parse(data)
	if err != nil {
		message := "Invalid configuration. " + strings.ReplaceAll(err.Error(), "\n", " ")
		return config.Config{}, Finding{title, fail, message}, nil
	}
	t, err := trust.Check(s, path)
	if err != nil {
		return cfg, Finding{
			title, unknown, "Configuration is valid. Cannot verify file and parent ownership.",
		}, nil
	}
	if !t.Trusted {
		return cfg, Finding{title, warn,
			"Configuration is valid. Use a root-owned file and parent directories " +
				"without group or world write access."}, nil
	}
	return cfg, Finding{title, pass, "Configuration is valid and trusted."}, nil
}

func systemd(s system.Facts, pidOne string) Finding {
	const title = "Systemd"
	if pidOne == "" {
		return Finding{title, unknown, "Cannot identify PID 1. Host changes require systemd as PID 1."}
	}
	if pidOne != "systemd" {
		return Finding{title, fail, "Systemd is not PID 1. Use a server booted with systemd."}
	}
	r := s.Query("systemctl", "is-system-running")
	state := strings.TrimSpace(r.Out)
	switch state {
	case "running":
		if r.Code == 0 {
			return Finding{title, pass, "Systemd is PID 1 and reports a running system."}
		}
	case "degraded", "initializing", "starting", "maintenance", "stopping", "offline":
		return Finding{title, warn, "Systemd reports " + state + ". Inspect systemctl status."}
	}
	return Finding{title, unknown, "Systemd is PID 1. Inspect systemctl status for manager health."}
}
