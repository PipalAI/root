package components

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/distro"
	"github.com/PipalAI/root/internal/resources"
	"github.com/PipalAI/root/internal/system"
)

var tailscaleAptSource = resources.RootFile{
	Path:    distro.AptSources + "pipal-root-tailscale.sources",
	Content: distro.TailscaleSource(),
}

func baseline(cfg config.Config) resources.Component {
	c := resources.Component{Name: "baseline"}
	if cfg.SSH {
		c.Resources = append(c.Resources, baselineSSH{})
		c.Query = func(a []string) bool { return slices.Equal(a, sshProjection) }
	}
	if cfg.Firewall {
		ufw := resources.WithID(resources.Packages{Names: []string{distro.FirewallPackage}}, "baseline/apt-packages:ufw")
		c.Resources = append(c.Resources, ufw, &baselineFirewall{})
	}
	if cfg.Tuning {
		c.Resources = append(c.Resources, baselineSwap{}, resources.WithID(sysctlFile, "baseline/sysctl"))
	}
	if cfg.SSH || cfg.Firewall || cfg.Tuning {
		c.Execute = func(a []string) bool {
			return cfg.SSH && slices.Equal(a, sshReload) ||
				cfg.Firewall && (slices.Equal(a, ufwEnable) || ufwAllow(a)) ||
				cfg.Tuning && (slices.Equal(a, makeSwap) || slices.Equal(a, swapUnit.Then[0]))
		}
	}
	if !cfg.Tailscale {
		return c
	}
	updates := resources.RootFile{
		Path:    distro.AptConfig + "52pipal-root-tailscale",
		Content: `Unattended-Upgrade::Origins-Pattern { "site=pkgs.tailscale.com"; };` + "\n",
	}
	packages := resources.Packages{Names: []string{distro.TailscalePackage}}
	for _, r := range []resources.Resource{
		resources.WithID(tailscaleAptSource, "baseline/tailscale-source"),
		resources.WithID(updates, "baseline/tailscale-updates"),
		resources.WithID(packages, "baseline/apt-packages:tailscale"),
	} {
		c.Resources = append(c.Resources, resources.Unless(r, foreignTailscale))
	}
	return c
}

const sshUndo = "rm /etc/ssh/sshd_config.d/10-pipal-root.conf && systemctl try-reload-or-restart " + distro.SSHService

var sshProjection = []string{
	"sshd", "-T", "-C", "user=root",
	"-o", "PermitRootLogin=prohibit-password",
	"-o", "PasswordAuthentication=no",
	"-o", "KbdInteractiveAuthentication=no",
	"-o", "X11Forwarding=no",
}
var sshReload = []string{"systemctl", "try-reload-or-restart", distro.SSHService + ".service"}
var sshFile = resources.RootFile{
	Path: "/etc/ssh/sshd_config.d/10-pipal-root.conf",
	Content: "PermitRootLogin prohibit-password\nPasswordAuthentication no\n" +
		"KbdInteractiveAuthentication no\nX11Forwarding no\n",
}

type baselineSSH struct{}

// ID identifies the SSH baseline.
func (baselineSSH) ID() string { return "baseline/ssh" }

func (baselineSSH) FilePaths() []string { return []string{sshFile.Path} }

// Inspect checks root key access before creation and the effective policy for a matching file.
func (baselineSSH) Inspect(f system.Facts) (bool, string, error) {
	file, err := resources.Describe(context.Background(), sshFile, f)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, "No sshd drop-in directory. SSH settings left unchanged.", nil
	case err != nil || file.Preserved:
		return false, file.Message, err
	case !file.Pending && f.Euid() != 0:
		return false, file.Message + " Run as root to verify the effective SSH settings.", nil
	case !file.Pending:
		if err := verifySSH(f); err != nil {
			return false, "Cannot verify " + sshFile.Path + ". Check sshd -T -C user=root.", err
		}
		return false, file.Message, nil
	}
	if reason := resources.RootKeyLogin(f); reason != "" {
		return false, reason + " SSH settings left unchanged.", nil
	}
	return true, file.Message + " Root will log in by key only. Password logins and X11 forwarding " +
		"will be turned off. Keep this session open and test a new login from a second terminal." +
		"\n  Undo: " + sshUndo, nil
}

// Apply checks projected authentication, creates the drop-in, then reloads and checks sshd.
func (baselineSSH) Apply(ctx context.Context, s system.System) error {
	if r := s.Query(sshProjection...); r.Code != 0 || !hasLine(r.Out, "pubkeyauthentication yes") {
		return errors.New("sshd projection did not confirm public key authentication. SSH settings left unchanged")
	}
	if err := sshFile.Apply(ctx, s); err != nil {
		return err
	}
	err := resources.Command(ctx, s, time.Minute, "SSH reload", sshReload)
	if err == nil {
		err = verifySSH(s)
	}
	if err != nil {
		return fmt.Errorf("%w. Undo: %s", err, sshUndo)
	}
	return nil
}

func verifySSH(f system.Facts) error {
	settings := resources.RootSSHSettings(f)
	if settings == nil {
		return errors.New("cannot read effective sshd settings for root")
	}
	if settings["permitrootlogin"] == "without-password" {
		settings["permitrootlogin"] = "prohibit-password"
	}
	// Check the existing public key access requirement alongside every drop-in directive.
	for line := range strings.Lines("PubkeyAuthentication yes\n" + sshFile.Content) {
		setting := strings.TrimSpace(line)
		key, want, ok := strings.Cut(setting, " ")
		if !ok || settings[strings.ToLower(key)] != want {
			return fmt.Errorf("sshd did not confirm %s for root", setting)
		}
	}
	return nil
}

var ufwEnable = []string{distro.UFW, "--force", "enable"}

func ufwAllow(a []string) bool {
	if len(a) != 3 || a[0] != distro.UFW || a[1] != "allow" {
		return false
	}
	port, ok := strings.CutSuffix(a[2], "/tcp")
	return ok && port != "" && port == decimalPort(port)
}

func decimalPort(s string) string {
	if n, err := strconv.ParseUint(s, 10, 16); err == nil && n != 0 {
		return strconv.FormatUint(n, 10)
	}
	return ""
}

func sshPorts(f system.Facts) []string {
	var ports []string
	add := func(s string) {
		if port := decimalPort(s); port != "" && !slices.Contains(ports, port) {
			ports = append(ports, port)
		}
	}
	if r := f.Query("sshd", "-T", "-C", "user=root"); r.Code == 0 {
		for line := range strings.SplitSeq(r.Out, "\n") {
			if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "port" {
				add(fields[1])
			}
		}
	}
	conn, _ := f.Getenv("SSH_CONNECTION")
	if fields := strings.Fields(conn); len(fields) >= 4 {
		add(fields[3])
	}
	return ports
}

func hasLine(text, line string) bool { return strings.Contains("\n"+text+"\n", "\n"+line+"\n") }

type baselineFirewall struct{ ports []string }

// ID identifies the UFW baseline.
func (baselineFirewall) ID() string { return "baseline/firewall" }

// Inspect plans the allow rules before enabling a firewall with an eligible policy.
func (r *baselineFirewall) Inspect(f system.Facts) (bool, string, error) {
	state, stateErr := f.ReadFile("/etc/ufw/ufw.conf")
	policy, policyErr := f.ReadFile("/etc/default/ufw")
	switch {
	case stateErr != nil && !errors.Is(stateErr, fs.ErrNotExist),
		policyErr != nil && !errors.Is(policyErr, fs.ErrNotExist):
		return false, "Cannot read UFW configuration.", errors.Join(stateErr, policyErr)
	case stateErr == nil && hasLine(string(state), "ENABLED=yes"):
		return false, "UFW is already enabled, rules left unchanged.", nil
	case policyErr == nil && !hasLine(string(policy), `DEFAULT_INPUT_POLICY="DROP"`):
		return false, "UFW incoming policy is not DROP. Firewall left unchanged.", nil
	}
	ports := sshPorts(f)
	if r.ports == nil {
		r.ports = ports
	} else if !slices.Equal(r.ports, ports) {
		return false, "", errors.New("SSH ports changed. Run plan again")
	}
	if len(ports) > 0 {
		return true, "Allow SSH on TCP ports " + strings.Join(ports, ", ") +
			", then enable UFW with incoming connections denied.", nil
	}
	return false, "No SSH port found. Firewall left unchanged.", nil
}

// Apply allows only the reviewed SSH ports before enabling UFW.
func (r *baselineFirewall) Apply(ctx context.Context, s system.System) error {
	if pending, _, err := r.Inspect(s); err != nil || !pending {
		return err
	}
	for _, port := range r.ports {
		rule := port + "/tcp"
		argv := []string{distro.UFW, "allow", rule}
		if err := resources.Command(ctx, s, time.Minute, "ufw allow "+rule, argv); err != nil {
			return err
		}
	}
	return resources.Command(ctx, s, time.Minute, "ufw --force enable", ufwEnable)
}

var makeSwap = []string{"/usr/sbin/mkswap", "--file", "--size", "4G", "/swapfile"}
var swapUnit = resources.RootFile{
	Path:    "/etc/systemd/system/swapfile.swap",
	Content: "[Swap]\nWhat=/swapfile\n\n[Install]\nWantedBy=swap.target\n",
	Then:    [][]string{{"systemctl", "enable", "--now", "swapfile.swap"}},
}
var sysctlFile = resources.RootFile{
	Path: "/etc/sysctl.d/60-pipal-root.conf",
	Content: "vm.swappiness = 10\n" +
		"net.ipv4.conf.all.accept_redirects = 0\nnet.ipv4.conf.default.accept_redirects = 0\n" +
		"net.ipv4.conf.all.send_redirects = 0\nnet.ipv4.conf.default.send_redirects = 0\n" +
		"net.ipv6.conf.all.accept_redirects = 0\nnet.ipv6.conf.default.accept_redirects = 0\n",
	Then: [][]string{{"/usr/sbin/sysctl", "-e", "-p", "/etc/sysctl.d/60-pipal-root.conf"}},
}

type baselineSwap struct{}

// ID identifies the swap file and its systemd unit.
func (baselineSwap) ID() string { return "baseline/swap" }

func (baselineSwap) FilePaths() []string { return []string{"/swapfile", swapUnit.Path} }

// Inspect checks active swap, the file and unit paths, and available space.
func (baselineSwap) Inspect(f system.Facts) (bool, string, error) {
	data, err := f.ReadFile("/proc/swaps")
	_, entries, _ := strings.Cut(string(data), "\n")
	switch {
	case err != nil:
		return false, "Cannot read /proc/swaps. Swap left unchanged.", nil
	case strings.TrimSpace(entries) != "":
		return false, "Swap is already active.", nil
	case exists(f, "/swapfile"):
		return false, "/swapfile is occupied. Swap left unchanged.", nil
	}
	missing, message, err := swapUnit.Inspect(f)
	if err != nil || !missing {
		return missing, message, err
	}
	if free, err := f.DiskUsage("/"); err != nil {
		return false, "Cannot check available space on /.", err
	} else if free < 8<<30 {
		return false, "Less than 8 GiB available on /. Swap left unchanged.", nil
	}
	return true, "Create a 4 GiB /swapfile. " + message, nil
}

// Apply creates the swap file, then publishes and enables its unit.
func (baselineSwap) Apply(ctx context.Context, s system.System) error {
	if err := resources.Command(ctx, s, 5*time.Minute, "mkswap", makeSwap); err != nil {
		return err
	}
	return swapUnit.Apply(ctx, s)
}

func foreignTailscale(f system.Facts) (string, error) {
	sourcePresent, reason, err := tailscaleAptSource.SkipIfOccupied(f)
	if reason != "" || err != nil && !errors.Is(err, fs.ErrNotExist) {
		return reason, err
	}
	installed, err := system.PackageStatus(f, distro.TailscalePackage)
	if err != nil || sourcePresent || !installed && !exists(f, distro.AptSources+"tailscale.list") {
		return "", err
	}
	return "This host has its own Tailscale. Leaving Tailscale alone.", nil
}
