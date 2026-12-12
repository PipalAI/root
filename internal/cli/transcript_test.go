package cli_test

import (
	_ "embed"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

var (
	//go:embed testdata/fresh-cloud-init.txt
	freshInit string
	//go:embed testdata/fresh-cloud-plan.txt
	freshPlan string
	//go:embed testdata/fresh-cloud-doctor.txt
	freshDoctor string
	//go:embed testdata/fresh-cloud-apply.txt
	applyAfterPlan string
	//go:embed testdata/fresh-cloud-clean-plan.txt
	cleanPlan string
)

func TestFreshCloudTranscript(t *testing.T) {
	f := systemtest.Workbench()
	f.VendorHost()
	for _, pkg := range []string{"jq", "ripgrep", "fd-find", "fzf", "neovim", "gcc", "g++", "make"} {
		f.Package(pkg, "")
	}
	delete(f.Nodes, paths.FDFind)
	delete(f.Nodes, paths.FDLink)
	delete(f.Nodes, paths.Config)
	delete(f.Nodes, "/etc/pipal-root")
	delete(f.Accounts, "dev")
	delete(f.Env, "SUDO_USER")
	for path := range f.Nodes {
		if path == "/home/dev" || strings.HasPrefix(path, "/home/dev/") {
			delete(f.Nodes, path)
		}
	}
	f.Dir("/root/.ssh", 0, 0700)
	f.File("/root/.ssh/authorized_keys", systemtest.TestKey()+" fixture\n", 0, 0600)
	f.Dir("/etc/ssh/sshd_config.d", 0, 0755)
	f.Package("ufw", "1")
	f.File("/etc/ufw/ufw.conf", "ENABLED=no\n", 0, 0644)
	f.File("/etc/default/ufw", "DEFAULT_INPUT_POLICY=\"DROP\"\n", 0, 0644)
	f.Env["SSH_CONNECTION"] = "203.0.113.1 50000 203.0.113.10 22"
	const swapHeader = "Filename Type Size Used Priority\n"
	f.File("/proc/swaps", swapHeader, 0, 0444)
	f.Dir("/etc/sysctl.d", 0, 0755)
	f.Free["/"] = 80 << 30

	// Reflect the external commands' effects in the fake's live facts.
	ssh := []string{"sshd", "-T", "-C", "user=root"}
	f.Script(system.Result{Out: "pubkeyauthentication yes\n"}, append(slices.Clone(ssh),
		"-o", "PermitRootLogin=prohibit-password", "-o", "PasswordAuthentication=no",
		"-o", "KbdInteractiveAuthentication=no", "-o", "X11Forwarding=no")...)
	install := f.OnExecute
	f.OnExecute = func(argv []string) (system.Result, error) {
		switch {
		case slices.Equal(argv, []string{"useradd", "--create-home", "--home-dir", "/home/dev",
			"--shell", "/bin/bash", "--user-group", "--groups", "", "--", "dev"}):
			f.Account("dev", 1000, "/home/dev", "/bin/bash")
		case slices.Equal(argv, []string{"systemctl", "try-reload-or-restart", "ssh.service"}):
			f.Script(system.Result{Out: "port 22\npermitrootlogin prohibit-password\npasswordauthentication no\nkbdinteractiveauthentication no\n" +
				"authorizedkeysfile .ssh/authorized_keys\npubkeyauthentication yes\nauthenticationmethods any\nx11forwarding no\n"}, ssh...)
		case slices.Equal(argv, []string{"/usr/sbin/ufw", "--force", "enable"}):
			f.Nodes["/etc/ufw/ufw.conf"].Data = "ENABLED=yes\n"
		case slices.Equal(argv, []string{"/usr/sbin/mkswap", "--file", "--size", "4G", "/swapfile"}):
			f.File("/swapfile", "", 0, 0600)
		case slices.Equal(argv, []string{"systemctl", "enable", "--now", "swapfile.swap"}):
			f.Nodes["/proc/swaps"].Data = swapHeader + "/swapfile file 4194300 0 -2\n"
		}
		if len(argv) > 8 && argv[0] == "apt-get" && argv[1] == "install" && slices.Contains(argv[8:], "fd-find") {
			f.File(paths.FDFind, "", 0, 0755)
		}
		return install(argv)
	}

	// Keep the entire log path except for the random run ID.
	logID := regexp.MustCompile(`(?m)^(Command log: /var/lib/pipal-root/logs/apply-[0-9]{8}T[0-9]{6}Z-)[A-Z2-7]{26}\.log$`)
	for _, step := range []struct {
		args []string
		exit int
		want string
	}{
		{[]string{"init", "--developer", "dev"}, 0, strings.Replace(freshInit, "Review pipal-root plan", "Review "+paths.Command+" plan", 1)},
		{[]string{"plan"}, 0, freshPlan},
		{[]string{"plan", "--exit-code"}, 10, freshPlan},
		{[]string{"doctor"}, 0, freshDoctor},
		{[]string{"status"}, 0, freshPlan},
		{[]string{"apply", "--yes"}, 0, freshPlan + applyAfterPlan},
		{[]string{"plan"}, 0, cleanPlan},
		{[]string{"status", "--exit-code"}, 0, cleanPlan},
		{[]string{"apply", "--compact"}, 0, "Nothing to change.\n" +
			"Command log: /var/lib/pipal-root/logs/apply-20270115T080000Z-<run-id>.log\n" +
			"Test a new SSH login from a second terminal before you close this session.\n"},
	} {
		f.Calls = nil
		code, out, stderr := run(f, step.args...)
		if code != step.exit || stderr != "" {
			t.Fatalf("%v: exit %d, want %d, stderr %q\n%s", step.args, code, step.exit, stderr, out)
		}
		switch step.args[0] {
		case "plan", "doctor", "status":
			if writes := f.Mutations(); len(writes) != 0 {
				t.Fatalf("%v made writes: %v", step.args, writes)
			}
		case "apply":
			if f.Nodes["/var/lib/systemd/linger/dev"] == nil {
				t.Fatal("apply did not enable lingering for dev")
			}
			out = logID.ReplaceAllString(out, "${1}<run-id>.log")
		}
		if out != step.want {
			t.Fatalf("%v: unexpected stdout\n%s", step.args, out)
		}
	}
}
