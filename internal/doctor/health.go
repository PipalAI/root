package doctor

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/system"
)

func disk(s system.Facts) Finding {
	const title = "Disk"
	const gib = 1 << 30
	var rows []string
	state := pass
	for _, path := range []string{"/", "/var"} {
		free, used, inodes, err := system.DiskStats(s, path)
		switch {
		case err != nil:
			state = unknown
			rows = append(rows, "Cannot measure "+path)
			continue
		case free < gib:
			return Finding{title, fail, "Make at least 1 GiB available on " + path + "."}
		case state == pass && max(used, inodes) >= 85:
			state = warn
		}
		row := fmt.Sprintf("%s %.1f GiB free", path, float64(free)/gib)
		if used >= 0 {
			row += fmt.Sprintf(", %d%% space used", used)
		}
		if inodes >= 0 {
			row += fmt.Sprintf(", %d%% inodes used", inodes)
		}
		rows = append(rows, row)
	}
	return Finding{title, state, strings.Join(rows, ". ") + "."}
}

func memory(s system.Facts) Finding {
	const title = "Memory"
	const unavailable = "Cannot determine available memory. Check /proc/meminfo."
	data, err := s.ReadFile(paths.Meminfo)
	if err != nil {
		return Finding{title, unknown, unavailable}
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[0] != "MemAvailable:" || fields[2] != "kB" {
			continue
		}
		n, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			break
		}
		message := fmt.Sprintf("%d MiB available.", n/1024)
		if n < 512*1024 {
			return Finding{title, warn, message + " Review memory use before running builds."}
		}
		return Finding{title, pass, message}
	}
	return Finding{title, unknown, unavailable}
}

func dpkg(s system.Facts) Finding {
	const title = "Apt and dpkg"
	r := s.Query("dpkg", "--audit")
	if r.Code != 0 {
		return Finding{title, unknown, "Cannot complete dpkg --audit. Inspect the package database."}
	}
	if strings.TrimSpace(r.Out+r.Err) != "" {
		return Finding{
			title, fail, "Package database needs attention. Inspect dpkg --audit before using apt.",
		}
	}
	return Finding{title, pass, "dpkg --audit reports no problems."}
}

const updatesTitle = "Security updates"

func unattended(s system.Facts) Finding {
	present, err := system.PackageStatus(s, "unattended-upgrades")
	if err != nil {
		return Finding{updatesTitle, unknown, "Cannot inspect the unattended-upgrades package."}
	}
	if !present {
		return Finding{updatesTitle, warn,
			"Unattended upgrades are absent. Review how the host receives security updates."}
	}
	r := s.Query("apt-config", "dump")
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
	validEnable := enabled == "0" || enabled == "1"
	always := interval == "always"
	if !validEnable || (!always && err != nil) {
		return Finding{updatesTitle, unknown,
			"Unrecognized settings. Review apt's periodic upgrade configuration."}
	}
	if enabled == "0" || (!always && days == 0) {
		return Finding{updatesTitle, warn,
			"Periodic unattended upgrades are disabled. Review apt's update schedule."}
	}
	if !security {
		return Finding{updatesTitle, unknown,
			"Periodic unattended upgrades are enabled. Verify the allowed origins " +
				"cover security updates."}
	}
	return Finding{
		updatesTitle, pass, "Periodic unattended upgrades and a security origin are configured.",
	}
}

func reboot(s system.Facts) Finding {
	const title = "Reboot"
	_, err := s.Stat(paths.Reboot)
	if errors.Is(err, fs.ErrNotExist) {
		return Finding{title, pass, "No reboot request recorded."}
	}
	if err != nil {
		return Finding{title, unknown, "Cannot inspect the reboot indicator."}
	}
	return Finding{
		title, warn, "The host requests a reboot. Schedule it when work can be interrupted.",
	}
}
