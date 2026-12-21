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
