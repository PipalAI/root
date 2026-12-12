package resources

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

var rootSSHQuery = []string{"sshd", "-T", "-C", "user=root"}

func TestPlainKeys(t *testing.T) {
	key := systemtest.TestKey()
	for _, tc := range []struct {
		name, line string
		valid      bool
	}{
		{"plain", "  " + key + " example comment", true},
		{"CRLF", key + "\r", true},
		{"options", `from="example.com",no-agent-forwarding ` + key, false},
		{"force command with spaces", `command="echo hello world" ` + key, false},
		{"certificate authority", "cert-authority " + key, false},
		{"comment", "# " + key, false},
		{"mismatched type", strings.Replace(key, "ssh-ed25519", "ssh-rsa", 1), false},
		{"truncated key", strings.TrimRight(key[:len(key)-4], "="), false},
		{"invalid encoding", "ssh-ed25519 !!!", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			typ, entry := plainKey(tc.line)
			if tc.valid && (typ != "ssh-ed25519" || entry != key) || !tc.valid && (typ != "" || entry != "") {
				t.Fatal("unexpected public key parsing")
			}
		})
	}
}

func newAccountHost() *systemtest.Fake {
	f := systemtest.New()
	f.Dir("/home", 0, 0755)
	f.Account("root", 0, "/root", "/bin/bash")
	f.Dir("/root/.ssh", 0, 0700)
	key := systemtest.TestKey()
	f.File(paths.AuthorizedKeys("/root"), key+" private-comment\nno-agent-forwarding "+key+"\n", 0, 0600)
	f.Script(system.Result{Out: "permitrootlogin prohibit-password\npubkeyauthentication yes\nauthorizedkeysfile .ssh/authorized_keys .ssh/authorized_keys2\n"}, rootSSHQuery...)
	f.OnExecute = func(argv []string) (system.Result, error) {
		if !slices.Equal(argv, []string{"useradd", "--create-home", "--home-dir", "/home/dev", "--shell", "/bin/bash", "--user-group", "--groups", "", "--", "dev"}) {
			return system.Result{}, errors.New("unexpected account command")
		}
		f.Account("dev", 1000, "/home/dev", "/bin/bash")
		return system.Result{}, nil
	}
	return f
}

func TestRootKeySourcePrefixes(t *testing.T) {
	for _, tc := range []struct {
		name, prefix string
		allowed      bool
	}{
		{"relative", "", true},
		{"absolute", "/root/", true},
		{"home token", "%h/", true},
		{"absolute then home token", "/root/%h/", false},
		{"home token then absolute", "%h//root/", false},
		{"repeated absolute", "/root//root/", false},
		{"repeated home token", "%h/%h/", false},
	} {
		for _, file := range []string{"authorized_keys", "authorized_keys2"} {
			t.Run(tc.name+"/"+file, func(t *testing.T) {
				f := newAccountHost()
				path := "/root/.ssh/" + file
				f.File(path, systemtest.TestKey()+"\n", 0, 0600)
				source := tc.prefix + ".ssh/" + file
				f.Script(system.Result{Out: "permitrootlogin yes\npubkeyauthentication yes\nauthorizedkeysfile " + source + "\n"}, rootSSHQuery...)
				reason := RootKeyLogin(f)
				read := calledWith(f, "ReadFile", path)
				if (reason == "") != tc.allowed || read != tc.allowed || len(f.Mutations()) != 0 {
					t.Fatalf("source %q: reason %q, stock file read %t, mutations %d", source, reason, read, len(f.Mutations()))
				}
			})
		}
	}
}

func TestInitialKeysWrittenOnce(t *testing.T) {
	for _, failSeed := range []bool{false, true} {
		f := newAccountHost()
		if failSeed {
			f.Errors["CreateAuthorizedKeys"] = errors.New("private-detail")
		}
		a := Account{config.Config{Developer: "dev", CreateDeveloper: true}}
		key := systemtest.TestKey()
		missing, message, err := a.Inspect(f)
		if err != nil || !missing || len(f.Mutations()) != 0 || !strings.Contains(message, "1 ssh-ed25519") ||
			strings.Contains(message, key) || strings.Contains(message, "private-comment") {
			t.Fatal("plan should show only key counts and types")
		}

		var log bytes.Buffer
		ctx := system.WithCommandLog(t.Context(), output.CommandLog(&log))
		err = a.Apply(ctx, f)
		if !strings.Contains(log.String(), "useradd") || strings.Contains(log.String(), key) ||
			strings.Contains(log.String(), "private-comment") {
			t.Fatal("account command log should omit key contents")
		}
		path := paths.AuthorizedKeys("/home/dev")
		if failSeed {
			if err == nil || !strings.Contains(err.Error(), "sudo -u dev -H") || strings.Contains(err.Error(), "private-detail") {
				t.Fatal("expected manual steps without command or key contents")
			}
		} else if n := f.Nodes[path]; err != nil || n == nil || n.UID != 1000 || n.Mode.Perm() != 0600 || n.Data != key+"\n" {
			t.Fatal("first creation should copy only the plain key as the new developer")
		}
		delete(f.Nodes, path)
		f.Calls = nil
		if err := a.Apply(ctx, f); err != nil || len(f.Mutations()) != 0 || f.Nodes[path] != nil {
			t.Fatal("rerun must never reseed the existing account")
		}
	}
}

func TestUnknownOrUnsafeRootSourceSkipsInitialKeys(t *testing.T) {
	const manual = "effective SSH key source"
	for _, tc := range []struct {
		name, guidance string
		edit           func(*systemtest.Fake)
	}{
		{"absent directory", "Root has no .ssh directory. For the default key file", func(f *systemtest.Fake) {
			delete(f.Nodes, paths.AuthorizedKeys("/root"))
			delete(f.Nodes, "/root/.ssh")
		}},
		{"PermitRootLogin no", manual, func(f *systemtest.Fake) {
			f.Script(system.Result{Out: "permitrootlogin no\npubkeyauthentication yes\nauthorizedkeysfile .ssh/authorized_keys\n"}, rootSSHQuery...)
		}},
		{"unknown settings", manual, func(f *systemtest.Fake) { f.Script(system.Result{Code: 1}, rootSSHQuery...) }},
		{"nonstandard source", manual, func(f *systemtest.Fake) {
			f.Script(system.Result{Out: "permitrootlogin yes\npubkeyauthentication yes\nauthorizedkeysfile /etc/ssh/keys\n"}, rootSSHQuery...)
		}},
		{"symlink source", manual, func(f *systemtest.Fake) { f.Link(paths.AuthorizedKeys("/root"), "/tmp/other") }},
		{"writable source", manual, func(f *systemtest.Fake) { f.Nodes[paths.AuthorizedKeys("/root")].Mode = 0666 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAccountHost()
			tc.edit(f)
			a := Account{config.Config{Developer: "dev", CreateDeveloper: true}}
			missing, message, err := a.Inspect(f)
			if err != nil || !missing || !strings.Contains(message, tc.guidance) || len(f.Mutations()) != 0 {
				t.Fatal("expected manual SSH guidance")
			}
			if err := a.Apply(t.Context(), f); err != nil || f.Nodes[paths.AuthorizedKeys("/home/dev")] != nil {
				t.Fatal("account should be created without initial keys")
			}
			if calledWith(f, "ReadFile", paths.AuthorizedKeys("/root")) {
				t.Fatal("unsafe or unknown key source was read")
			}
		})
	}
}
