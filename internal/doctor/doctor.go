// Package doctor checks platform support, access and host health using read-only facts.
// Each finding carries a status and a message for the operator.
package doctor

import (
	"errors"
	"io/fs"
	"strings"

	"github.com/PipalAI/pipal-root/internal/apperr"
	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/platform"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/trust"
)

// Options selects the configuration and architecture policy for a diagnosis.
type Options struct {
	// ConfigPath defaults to the system configuration when empty.
	ConfigPath string
	// ConfigExplicit makes an unreadable configuration a usage error.
	ConfigExplicit bool
	// Experimental permits inspection on the experimental arm64 platform.
	Experimental bool
}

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
	Title string
	// Status is pass, warn, fail, unknown or skip.
	Status string
	// Message describes the result and any suggested operator action.
	Message string
}

// Run inspects the host and reports any failed checks in the diagnosis.
// An unsupported platform ends inspection after the platform finding.
func Run(s system.Facts, opts Options) (Diagnosis, error) {
	host := platform.Inspect(s)
	const target = "Use Ubuntu Server 26.04 on amd64. Arm64 requires --allow-experimental-platform."
	if !host.Supported(opts.Experimental) {
		finding := Finding{"Platform", fail, "Unsupported platform. " + target}
		return Diagnosis{Findings: []Finding{finding}, ExitCode: apperr.Unsupported}, nil
	}
	cfg, configStatus, err := configuration(s, opts)
	if err != nil {
		return Diagnosis{}, err
	}
	developer, sudo := access(s, cfg)
	base := Finding{"Platform", pass, "Ubuntu 26.04 " + host.Arch + "."}
	if host.Arch == "arm64" {
		base.Status = warn
		base.Message += " Experimental support enabled."
	}
	d := Diagnosis{Findings: []Finding{
		base, systemd(s, host.PIDOne), configStatus, developer, sudo, ssh(s),
		disk(s), memory(s), dpkg(s), unattended(s), reboot(s),
	}}
	for _, f := range d.Findings {
		if f.Status == fail {
			d.ExitCode = apperr.Failure
			break
		}
	}
	return d, nil
}

const (
	pass    = "pass"
	warn    = "warn"
	fail    = "fail"
	unknown = "unknown"
	skip    = "skip"
)

func configuration(s system.Facts, opts Options) (config.Config, Finding, error) {
	const title = "Configuration"
	path := opts.ConfigPath
	if path == "" {
		path = paths.Config
	}
	data, err := s.ReadFile(path)
	switch {
	case err != nil && opts.ConfigExplicit:
		message := "Cannot read the file selected with --config."
		if errors.Is(err, fs.ErrNotExist) {
			message = "The file selected with --config does not exist."
		}
		return config.Config{}, Finding{}, apperr.New(apperr.Invalid, message)
	case errors.Is(err, fs.ErrNotExist):
		return config.Config{}, Finding{
			title, skip, "No default configuration. Run pipal-root init to create one.",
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
