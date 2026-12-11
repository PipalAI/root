package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/system"
)

// Packages installs the requested apt packages that are missing from the host.
type Packages struct {
	// Names gives the package names in their requested order.
	Names []string
}

// ID returns the stock package resource ID.
func (Packages) ID() string { return "core/apt-packages:tools" }

// Inspect reports missing packages and stops on an ambiguous dpkg state.
func (p Packages) Inspect(s system.Facts) (bool, string, error) {
	missing, err := missingPackages(s, p.Names)
	if err != nil {
		return false, "", err
	}
	if len(missing) == 0 {
		return false, "All requested packages are installed.", nil
	}
	return true, "Refresh apt lists and request missing packages: " + strings.Join(missing, ", ") +
		". Apt resolves dependencies and refuses any package removal.", nil
}

// Apply refreshes apt lists, rechecks missing packages, and requests them with removal disabled.
func (p Packages) Apply(ctx context.Context, s system.System) error {
	missing, err := missingPackages(s, p.Names)
	if err != nil || len(missing) == 0 {
		return err
	}
	update := []string{"apt-get", "--error-on=any", "update"}
	if err := Command(ctx, s, 15*time.Minute, "apt-get update", update); err != nil {
		return err
	}
	// Another package manager can finish work while apt refreshes the lists.
	missing, err = missingPackages(s, missing)
	if err != nil || len(missing) == 0 {
		return err
	}
	args := []string{
		"apt-get", "install", "-o", "DPkg::Lock::Timeout=300", "--assume-yes",
		"--no-install-recommends", "--no-remove", "--",
	}
	return Command(ctx, s, 30*time.Minute, "apt-get install", append(args, missing...))
}

// Command runs a checked argument vector and reports a failed step.
func Command(
	ctx context.Context, s system.System, timeout time.Duration, step string, argv []string,
) error {
	r, err := s.ExecuteContext(ctx, argv, timeout)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("command exited with status %d", r.Code)
	}
	if err == nil {
		return nil
	}
	if len(argv) != 0 && argv[0] == "apt-get" {
		if diagnostic := aptDiagnostic(r); diagnostic != "" {
			return fmt.Errorf("%s failed: %w\n%s", step, err, diagnostic)
		}
	}
	return fmt.Errorf("%s failed: %w", step, err)
}

func missingPackages(s system.Facts, names []string) ([]string, error) {
	var missing []string
	for _, name := range names {
		installed, _, err := system.PackageStatus(s, name)
		if err != nil {
			return nil, fmt.Errorf("%w. Inspect dpkg --audit", err)
		}
		if !installed {
			missing = append(missing, name)
		}
	}
	return missing, nil
}

var aptURL = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^[:space:]'"]+`)

func aptDiagnostic(r system.Result) string {
	stream := strings.TrimSpace(r.Err)
	stdout := stream == ""
	if stdout {
		stream = r.Out
	}
	stream = output.Redact(aptURL.ReplaceAllString(stream, "[repository URL]"))
	var lines []string
	for line := range strings.SplitSeq(stream, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || stdout && !strings.HasPrefix(line, "E:") &&
			!strings.HasPrefix(line, "Err:") && !strings.HasPrefix(line, "Error:") {
			continue
		}
		const lineLimit = 240
		if runes := []rune(line); len(runes) > lineLimit {
			line = string(runes[:lineLimit]) + "..."
		}
		lines = append(lines, line)
		if len(lines) == 4 {
			break
		}
	}
	return strings.Join(lines, "\n")
}
