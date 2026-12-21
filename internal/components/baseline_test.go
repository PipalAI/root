package components_test

import (
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/root/internal/components"
	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/system"
	"github.com/PipalAI/root/internal/system/systemtest"
)

const (
	sshDropIn = "/etc/ssh/sshd_config.d/10-pipal-root.conf"
	undoSSH   = "rm /etc/ssh/sshd_config.d/10-pipal-root.conf && systemctl try-reload-or-restart ssh"
	sshConfig = "PermitRootLogin prohibit-password\nPasswordAuthentication no\nKbdInteractiveAuthentication no\nX11Forwarding no\n"
	sshBefore = "permitrootlogin prohibit-password\nauthorizedkeysfile .ssh/authorized_keys\npubkeyauthentication yes\n"
	sshAfter  = sshBefore + "passwordauthentication no\nkbdinteractiveauthentication no\nx11forwarding no\n"
	swapPath  = "/etc/systemd/system/swapfile.swap"
	sysPath   = "/etc/sysctl.d/60-pipal-root.conf"
)

var (
	sshFacts   = []string{"sshd", "-T", "-C", "user=root"}
	projection = []string{"sshd", "-T", "-C", "user=root", "-o", "PermitRootLogin=prohibit-password", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no", "-o", "X11Forwarding=no"}
	reloadSSH  = []string{"systemctl", "try-reload-or-restart", "ssh.service"}
	enableUFW  = []string{"/usr/sbin/ufw", "--force", "enable"}
	mkswap     = []string{"/usr/sbin/mkswap", "--file", "--size", "4G", "/swapfile"}
	enableSwap = []string{"systemctl", "enable", "--now", "swapfile.swap"}
	loadSysctl = []string{"/usr/sbin/sysctl", "-e", "-p", sysPath}
)

func TestBaselineSSH(t *testing.T) {
	validProjection := system.Result{Out: "pubkeyauthentication yes\n"}
	override := func(from, to string) string { return strings.Replace(sshAfter, from, to, 1) }
	r := components.All(config.Config{SSH: true})[3].Resources[0]
	for _, tc := range []struct {
		name, present, after string
		prepare              func(*systemtest.Fake)
		project              system.Result
		reload, queryExit    int
		wantErr              string
	}{
		{name: "no plain key", present: "contain no supported plain public keys", prepare: func(f *systemtest.Fake) {
			f.Nodes["/root/.ssh/authorized_keys"].Data = "restrict " + systemtest.TestKey()
		}},
		{name: "forbidden root", present: "PermitRootLogin is no", prepare: func(f *systemtest.Fake) {
			f.Script(system.Result{Out: "permitrootlogin no\n"}, sshFacts...)
		}},
		{name: "directory missing", present: "SSH settings left unchanged", prepare: func(f *systemtest.Fake) {
			delete(f.Nodes, "/etc/ssh/sshd_config.d")
		}},
		{name: "occupied", present: "occupied", prepare: func(f *systemtest.Fake) {
			f.Link(sshDropIn, "/etc/ssh/sshd_config")
		}},
		{name: "bad exit", project: system.Result{Code: 255, Out: "pubkeyauthentication yes\n"}, wantErr: "SSH settings left unchanged"},
		{name: "bad projection", project: system.Result{Out: "notpubkeyauthentication yes\npubkeyauthentication yes-extra\n"}, wantErr: "SSH settings left unchanged"},
		{name: "reload fails", project: validProjection, reload: 1, wantErr: undoSSH},
		{name: "query fails", project: validProjection, queryExit: 255, after: sshAfter, wantErr: undoSSH},
		{name: "password still on", project: validProjection, after: override("passwordauthentication no", "passwordauthentication yes"), wantErr: undoSSH},
		{name: "keyboard interactive still on", project: validProjection, after: override("kbdinteractiveauthentication no", "kbdinteractiveauthentication yes"), wantErr: undoSSH},
		{name: "X11 still on", project: validProjection, after: override("x11forwarding no", "x11forwarding yes"), wantErr: undoSSH},
		{name: "missing public key setting", project: validProjection, after: override("pubkeyauthentication yes\n", ""), wantErr: undoSSH},
		{name: "public keys off", project: validProjection, after: override("pubkeyauthentication yes", "pubkeyauthentication no"), wantErr: undoSSH},
		{name: "conflicting settings", project: validProjection, after: sshAfter + "x11forwarding yes\n", wantErr: undoSSH},
		{name: "root unrestricted", project: validProjection, after: override("prohibit-password", "yes"), wantErr: undoSSH},
		{name: "root forbidden", project: validProjection, after: override("prohibit-password", "no"), wantErr: undoSSH},
		{name: "forced commands", project: validProjection, after: override("prohibit-password", "forced-commands-only"), wantErr: undoSSH},
		{name: "old spelling", project: validProjection, after: override("prohibit-password", "without-password")},
		{name: "applied", project: validProjection, after: sshAfter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.Ubuntu()
			f.Dir("/etc/ssh/sshd_config.d", 0, 0755)
			f.File("/root/.ssh/authorized_keys", systemtest.TestKey(), 0, 0600)
			f.Script(system.Result{Out: sshBefore}, sshFacts...)
			if tc.prepare != nil {
				tc.prepare(f)
			}
			missing, message, err := r.Inspect(system.NewReadOnly(f))
			if err != nil || missing != (tc.present == "") || !strings.Contains(message, tc.present) || len(f.Mutations()) != 0 {
				t.Fatal(missing, message, err, f.Mutations())
			}
			if !missing {
				if strings.Contains(message, "Skip initial SSH keys.") {
					t.Fatal(message)
				}
				return
			}
			for _, want := range []string{"key only", "Password logins and X11 forwarding", "keep this session open", "second terminal", undoSSH} {
				if !strings.Contains(strings.ToLower(message), strings.ToLower(want)) {
					t.Errorf("plan missing %q: %s", want, message)
				}
			}
			f.Script(tc.project, projection...)
			f.OnExecute = func(a []string) (system.Result, error) {
				f.Script(system.Result{Code: tc.queryExit, Out: tc.after}, sshFacts...)
				return system.Result{Code: tc.reload}, nil
			}
			f.Calls = nil
			err = r.Apply(t.Context(), f)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.HasSuffix(err.Error(), tc.wantErr)) {
				t.Fatal(err)
			}
			want := []systemtest.Call{{Method: "Query", Args: projection}}
			if tc.wantErr == "SSH settings left unchanged" {
				if f.Nodes[sshDropIn] != nil || len(f.Mutations()) != 0 {
					t.Fatal(f.Mutations())
				}
			} else {
				checkRootFile(t, f, sshDropIn, sshConfig)
				want = append(want,
					systemtest.Call{Method: "WriteFileAtomic", Args: []string{sshDropIn, "false"}},
					systemtest.Call{Method: "Execute", Args: reloadSSH})
				if tc.reload == 0 {
					want = append(want, systemtest.Call{Method: "Query", Args: sshFacts})
				}
			}
			var steps []systemtest.Call
			for _, c := range f.Calls {
				if c.Method != "Euid" {
					steps = append(steps, c)
				}
			}
			if !reflect.DeepEqual(steps, want) {
				t.Fatal(steps, want)
			}
			if err == nil {
				f.Calls = nil
				f.Script(system.Result{Out: override("x11forwarding no", "x11forwarding yes")}, sshFacts...)
				pending, message, err := r.Inspect(system.ReportFacts(f))
				if pending || err == nil || !strings.Contains(err.Error(), "X11Forwarding") ||
					strings.Contains(message+err.Error(), undoSSH) || len(f.Mutations()) != 0 {
					t.Fatal("missed override after apply", pending, err, f.Calls)
				}
			}
		})
	}
}

func TestBaselineSSHReview(t *testing.T) {
	for _, tc := range []struct {
		name, file, message string
		uid, queries, exit  int
		disabled            bool
	}{
		{name: "disabled", file: sshConfig, disabled: true},
		{name: "foreign", file: "# custom\n", message: "occupied"},
		{name: "developer", uid: 1000, file: sshConfig, message: "Run as root"},
		{name: "verified", file: sshConfig, queries: 1, message: "is present"},
		{name: "query failed", file: sshConfig, queries: 1, exit: 255, message: "Check sshd -T -C user=root"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.Ubuntu()
			f.UID = tc.uid
			f.File(sshDropIn, tc.file, 0, 0644)
			queries := 0
			f.OnQuery = func(a []string) (system.Result, bool) {
				if !slices.Equal(a, sshFacts) {
					t.Fatal("unexpected query", a)
				}
				queries++
				return system.Result{Out: sshAfter, Code: tc.exit}, true
			}
			f.Calls = nil
			for _, r := range components.All(config.Config{SSH: !tc.disabled})[3].Resources {
				pending, message, err := r.Inspect(system.ReportFacts(f))
				if pending || (err != nil) != (tc.exit != 0) || !strings.Contains(message, tc.message) {
					t.Fatal(pending, message, err)
				}
			}
			if queries != tc.queries || len(f.Mutations()) != 0 {
				t.Fatal(f.Calls)
			}
		})
	}
}

func TestBaselineFirewall(t *testing.T) {
	ports := "port 22\nport 65535\nport 022\nport 0\nport 65536\nport +2\nport 22/tcp\nport 40 extra\n"
	for _, tc := range []struct {
		name, state, policy, ports, connection, message string
		pending                                         bool
	}{
		{"ports", "ENABLED=no", "DROP", ports, "203.0.113.1 12345 203.0.113.2 2200", "22, 65535, 2200", true},
		{"connection duplicate", "ENABLED=no", "DROP", ports, "203.0.113.1 12345 203.0.113.2 22", "22, 65535,", true},
		{"connected without sshd settings", "ENABLED=no", "DROP", "", "203.0.113.1 12345 203.0.113.2 2200", "ports 2200,", true},
		{"already enabled", "ENABLED=yes", "DROP", ports, "", "already enabled, rules left unchanged", false},
		{"different policy", "ENABLED=no", "ACCEPT", ports, "", "policy is not DROP", false},
		{"missing state with ACCEPT policy", "", "ACCEPT", "port 22\n", "", "policy is not DROP", false},
		{"no port", "ENABLED=no", "DROP", "port 0\nport -1\nport 65536\n", "", "No SSH port", false},
		{"not installed", "", "", "port 22\n", "", "ports 22,", true},
		{"policy file missing", "ENABLED=no", "", "port 22\n", "", "ports 22,", true},
		{"state file missing", "", "DROP", "port 22\n", "", "ports 22,", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			baseline := components.All(config.Config{Firewall: true})[3:4]
			r := baseline[0].Resources[1]
			f := systemtest.Ubuntu()
			if tc.state != "" {
				f.File("/etc/ufw/ufw.conf", "# state\n"+tc.state+"\n", 0, 0644)
			}
			if tc.policy != "" {
				f.File("/etc/default/ufw", "DEFAULT_INPUT_POLICY=\""+tc.policy+"\"\n", 0, 0644)
			}
			f.Script(system.Result{Out: tc.ports}, sshFacts...)
			f.Env["SSH_CONNECTION"] = tc.connection
			missing, message, err := r.Inspect(system.NewReadOnly(f))
			if err != nil || missing != tc.pending || !strings.Contains(message, tc.message) || len(f.Mutations()) != 0 {
				t.Error(missing, message, err, f.Mutations())
			}
			for _, c := range f.Calls {
				if c.Method == "Query" && !slices.Equal(c.Args, sshFacts) {
					t.Fatal("unexpected firewall query", c)
				}
			}
			f.OnExecute = func([]string) (system.Result, error) { return system.Result{}, nil }
			if !tc.pending {
				f.Package("ufw", "1")
				if changes := apply(t, f, baseline); len(changes) != 0 {
					t.Fatal("unexpected firewall changes", changes)
				}
			}
			if tc.name == "ports" {
				f.Script(system.Result{Out: "port 2222\n"}, sshFacts...)
				if err := r.Apply(t.Context(), f); err == nil || len(f.Mutations()) != 0 {
					t.Fatal("accepted changed ports")
				}
				f.Script(system.Result{Out: tc.ports}, sshFacts...)
				if err := r.Apply(t.Context(), f); err != nil {
					t.Fatal(err)
				}
				want := []systemtest.Call{
					{Method: "Execute", Args: []string{"/usr/sbin/ufw", "allow", "22/tcp"}},
					{Method: "Execute", Args: []string{"/usr/sbin/ufw", "allow", "65535/tcp"}},
					{Method: "Execute", Args: []string{"/usr/sbin/ufw", "allow", "2200/tcp"}},
					{Method: "Execute", Args: enableUFW},
				}
				if got := f.Mutations(); !reflect.DeepEqual(got, want) {
					t.Fatal(got, want)
				}
			}
		})
	}
}

func TestBaselineTuning(t *testing.T) {
	rs := components.All(config.Config{Tuning: true})[3].Resources
	for _, tc := range []struct {
		name, present string
		prepare       func(*systemtest.Fake)
	}{
		{"active swap", "already active", func(f *systemtest.Fake) { f.Nodes["/proc/swaps"].Data += "/swap file 1 0 -2\n" }},
		{"unreadable swaps", "Cannot read /proc/swaps", func(f *systemtest.Fake) { f.Errors["ReadFile /proc/swaps"] = fs.ErrPermission }},
		{"occupied swapfile", "occupied", func(f *systemtest.Fake) { f.Link("/swapfile", "/absent") }},
		{"occupied unit", "occupied", func(f *systemtest.Fake) { f.File(swapPath, "other unit", 0, 0644) }},
		{"low space", "Less than 8 GiB", func(f *systemtest.Fake) { f.Free["/"] = 8<<30 - 1 }},
		{"applied", "", func(f *systemtest.Fake) { f.Free["/"] = 8 << 30 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.Ubuntu()
			f.File("/proc/swaps", "Filename Type Size Used Priority\n", 0, 0444)
			f.Dir("/etc/systemd/system", 0, 0755)
			f.Dir("/etc/sysctl.d", 0, 0755)
			tc.prepare(f)
			missing, message, err := rs[0].Inspect(system.NewReadOnly(f))
			if err != nil || missing != (tc.present == "") || !strings.Contains(message, tc.present) || len(f.Mutations()) != 0 {
				t.Fatal(missing, message, err, f.Mutations())
			}
			if !missing {
				return
			}
			f.OnExecute = func([]string) (system.Result, error) { return system.Result{}, nil }
			for _, r := range rs {
				if err := r.Apply(t.Context(), f); err != nil {
					t.Fatal(err)
				}
			}
			checkRootFile(t, f, swapPath, "[Swap]\nWhat=/swapfile\n\n[Install]\nWantedBy=swap.target\n")
			checkRootFile(t, f, sysPath, `vm.swappiness = 10
net.ipv4.conf.all.accept_redirects = 0
net.ipv4.conf.default.accept_redirects = 0
net.ipv4.conf.all.send_redirects = 0
net.ipv4.conf.default.send_redirects = 0
net.ipv6.conf.all.accept_redirects = 0
net.ipv6.conf.default.accept_redirects = 0
`)
			want := []systemtest.Call{
				{Method: "Execute", Args: mkswap},
				{Method: "WriteFileAtomic", Args: []string{swapPath, "false"}},
				{Method: "Execute", Args: enableSwap},
				{Method: "WriteFileAtomic", Args: []string{sysPath, "false"}},
				{Method: "Execute", Args: loadSysctl},
			}
			if got := f.Mutations(); !reflect.DeepEqual(got, want) {
				t.Fatal(got, want)
			}
		})
	}
}

func checkRootFile(t *testing.T, f *systemtest.Fake, path, content string) {
	t.Helper()
	if n := f.Nodes[path]; n == nil || n.Data != content || n.Mode != 0644 || n.UID != 0 || n.GID != 0 {
		t.Fatalf("%s: got %+v", path, n)
	}
}

func TestBaselineCommandPredicates(t *testing.T) {
	for _, tc := range []struct {
		cfg   config.Config
		query [][]string
		exec  [][]string
	}{
		{cfg: config.Config{}},
		{config.Config{SSH: true}, [][]string{projection}, [][]string{reloadSSH}},
		{config.Config{Firewall: true}, nil, [][]string{enableUFW, {"/usr/sbin/ufw", "allow", "1/tcp"}, {"/usr/sbin/ufw", "allow", "65535/tcp"}}},
		{config.Config{Tuning: true}, nil, [][]string{mkswap, enableSwap}},
	} {
		c := components.All(tc.cfg)[3]
		for _, a := range [][]string{nil, projection, sshFacts, append(slices.Clone(projection), "-t")} {
			want := slices.ContainsFunc(tc.query, func(v []string) bool { return slices.Equal(a, v) })
			if got := c.Query != nil && c.Query(a); got != want {
				t.Errorf("query %q with %+v = %t, want %t", a, tc.cfg, got, want)
			}
		}
		for _, a := range [][]string{nil, reloadSSH, enableUFW, mkswap, enableSwap, loadSysctl,
			{"systemctl", "try-reload-or-restart", "ssh"}, {"systemctl", "enable", "swapfile.swap"},
			{"/usr/sbin/mkswap", "--file", "--size", "8G", "/swapfile"}, {"/usr/sbin/sysctl", "-p", sysPath},
			{"/usr/sbin/ufw", "enable"}, {"ufw", "allow", "22/tcp"}, {"/usr/sbin/ufw", "allow", "1/tcp"},
			{"/usr/sbin/ufw", "allow", "65535/tcp"}, {"/usr/sbin/ufw", "allow", "0/tcp"}, {"/usr/sbin/ufw", "allow", "65536/tcp"},
			{"/usr/sbin/ufw", "allow", "022/tcp"}, {"/usr/sbin/ufw", "allow", "22/udp"}, {"/usr/sbin/ufw", "allow", "22/tcp", "extra"},
		} {
			want := slices.ContainsFunc(tc.exec, func(v []string) bool { return slices.Equal(a, v) })
			if got := c.Execute != nil && c.Execute(a); got != want {
				t.Errorf("execute %q with %+v = %t, want %t", a, tc.cfg, got, want)
			}
		}
	}
}
