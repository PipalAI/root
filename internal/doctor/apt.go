package doctor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/PipalAI/root/internal/distro"
	"github.com/PipalAI/root/internal/system"
)

func packageFindings(s system.Facts) (Finding, Finding) {
	const server, updates = distro.SSHServerPackage, distro.UpdatesPackage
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

func packageAudit(s system.Facts) Finding {
	const title = "Apt and dpkg"
	r := s.Query(system.PackageAudit()...)
	if r.Code != 0 {
		return Finding{title, unknown, "Cannot complete dpkg --audit. Inspect the package database."}
	}
	if strings.TrimSpace(r.Out) != "" || strings.TrimSpace(r.Err) != "" {
		return Finding{title, fail, "Package database needs attention. Inspect dpkg --audit before using apt."}
	}
	return Finding{title, pass, "dpkg --audit reports no problems."}
}

const updatesTitle = "Security updates"

func unattended(s system.Facts, present bool, err error) Finding {
	if err != nil {
		return Finding{updatesTitle, unknown, "Cannot inspect the " + distro.UpdatesPackage + " package."}
	}
	if !present {
		return Finding{updatesTitle, warn,
			"Unattended upgrades are absent. Review how the host receives security updates."}
	}
	r := s.Query(system.AptConfig()...)
	if r.Code != 0 || strings.TrimSpace(r.Out) == "" {
		return Finding{updatesTitle, unknown, "Cannot read apt settings for unattended upgrades."}
	}
	return periodicUpgrades(r.Out)
}

func periodicUpgrades(settings string) Finding {
	enabled, interval, security := "1", "0", false
	for line := range strings.SplitSeq(settings, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSuffix(value, ";"), "\"")
		switch key {
		case "APT::Periodic::Enable":
			enabled = value
		case "APT::Periodic::Unattended-Upgrade":
			interval = value
		case "Unattended-Upgrade::Allowed-Origins::", "Unattended-Upgrade::Origins-Pattern::":
			security = security || strings.Contains(value, "-security")
		}
	}
	days, err := strconv.ParseUint(interval, 10, 32)
	always := interval == "always"
	switch {
	case enabled != "0" && enabled != "1", !always && err != nil:
		return Finding{updatesTitle, unknown, "Unrecognized settings. Review apt's periodic upgrade configuration."}
	case enabled == "0", !always && days == 0:
		return Finding{updatesTitle, warn, "Periodic unattended upgrades are disabled. Review apt's update schedule."}
	case !security:
		return Finding{updatesTitle, unknown,
			"Periodic unattended upgrades are enabled. Verify the allowed origins " +
				"cover security updates."}
	}
	return Finding{updatesTitle, pass, "Periodic unattended upgrades and a security origin are configured."}
}
