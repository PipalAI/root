package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/testsupport"
)

const (
	gitHead     = "/home/dev/projects/webapp/.git/HEAD"
	scriptDir   = "/var/lib/pipal-root/scripts/webapp/"
	gitAction   = scriptDir + "git-init"
	echoAction  = scriptDir + "echo"
	healthCheck = scriptDir + "health.check"
	secretCheck = scriptDir + "secret-ready.check"
)

func webHost() *testsupport.Fake {
	f := testsupport.Ubuntu()
	for _, name := range []string{"git", "curl", "ca-certificates", "jq", "unzip", "ripgrep", "fd-find", "fzf", "neovim", "gcc", "g++", "make", "postgresql", "redis-server"} {
		f.Package(name, "1")
	}
	f.Dir("/var/lib", 0, 0755)
	f.File("/usr/bin/fdfind", "", 0, 0755)
	f.Link("/usr/local/bin/fd", "/usr/bin/fdfind")
	for _, name := range []string{"mise", "tree-sitter", "gh", "hc"} {
		f.File("/usr/local/bin/"+name, "", 0, 0755)
	}
	for _, dir := range []string{"projects", ".local/bin", ".config", ".config/nvim"} {
		f.Dir("/home/dev/"+dir, 1000, 0755)
	}
	f.File("/home/dev/.config/mise/config.toml", "", 1000, 0644)
	return f
}

func TestWebappLifecycle(t *testing.T) {
	originalRevision := exampleRevision
	t.Cleanup(func() { exampleRevision = originalRevision })
	exampleRevision = "v1"
	f := webHost()
	f.Script(root.Result{Code: 1}, gitAction+".check")
	f.Script(root.Result{Code: 1}, secretCheck)
	f.Script(root.Result{}, healthCheck)
	gitRuns, echoRuns, reloads, echoExit := 0, 0, 0, 0
	syntaxChecks := 0
	f.OnExecute = func(a []string) (root.Result, error) {
		switch {
		case slices.Equal(a, []string{"/usr/bin/dash", "-n", helperPath}):
			syntaxChecks++
			if helper := f.Nodes[helperPath]; helper == nil || helper.Mode != 0755 {
				t.Fatal("syntax check ran before executable helper publication")
			}
		case slices.Equal(a, []string{"systemctl", "daemon-reload"}):
			reloads++
		default:
			t.Fatalf("unexpected root action %q", a)
		}
		return root.Result{}, nil
	}
	f.OnDevExecute = func(u root.User, a []string) (root.Result, error) {
		if u != f.Accounts["dev"] {
			t.Fatal(u, a)
		}
		if slices.Equal(a, []string{echoAction}) {
			echoRuns++
			return root.Result{Code: echoExit}, nil
		}
		if !slices.Equal(a, []string{gitAction}) || f.Nodes["/home/dev/projects/webapp"] == nil {
			t.Fatal("unexpected developer action", a)
		}
		gitRuns++
		f.File(gitHead, "ref: refs/heads/main\n", u.UID, 0644)
		f.Script(root.Result{}, gitAction+".check")
		return root.Result{}, nil
	}
	const value = "fixture-bytes-only-in-secret-stdin\x00\n"
	secret := root.SecretPath(secretName)
	run := func(want int, argv ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		f.Calls = nil
		input := ""
		if argv[0] == "secret" {
			input = value
		}
		code := testsupport.Run(argv, f, strings.NewReader(input), &out, &stderr, webapp)
		if code != want {
			t.Fatalf("%v exited %d, want %d: %s%s", argv, code, want, &out, &stderr)
		}
		if (argv[0] == "plan" || argv[0] == "status") && len(f.Mutations()) != 0 {
			t.Fatal(f.Mutations())
		}
		if argv[0] == "run" && out.Len() != 0 {
			t.Fatalf("framework wrote to operation stdout: %q", out.String())
		}
		if argv[0] == "run" && want == 1 && !strings.Contains(stderr.String(), "run apply first") {
			t.Fatalf("refusal omitted repair guidance: %s", &stderr)
		}
		marker := strings.TrimSuffix(value, "\x00\n")
		if strings.Contains(out.String()+stderr.String()+fmt.Sprint(f.Calls), marker) {
			t.Fatal("fixture bytes appeared in output or call trace")
		}
		for _, c := range f.Calls {
			if c.Method == "ReadFile" && slices.Contains(c.Args, secret) {
				t.Fatal("inspection read secret bytes")
			}
			if c.Method == "NewLog" && strings.Contains(f.Nodes[c.Args[0]].Data, marker) {
				t.Fatal("fixture bytes appeared in a log")
			}
		}
		return out.String()
	}
	for _, command := range []string{"plan", "status"} {
		report := run(10, command, "--exit-code")
		requireInOrder(t, report, "webapp/git-init", "Create "+helperPath, "webapp/echo", "webapp/health", "webapp/secret-ready", "Create "+unitPath, "Create "+timerPath)
	}
	run(0, "apply", "--yes")
	if helper := f.Nodes[helperPath]; helper == nil || helper.Mode != 0755 || !helper.RootOwnedFile() ||
		f.Nodes[gitHead] == nil || gitRuns != 1 || echoRuns != 0 || reloads != 2 || syntaxChecks != 1 {
		t.Fatal("apply without a secret did not converge the unguarded resources")
	}
	const command = "ExecStart=/usr/local/bin/webapp-root run webapp/echo --allow-experimental-platform"
	if unit := f.Nodes[unitPath]; unit == nil || !strings.Contains(unit.Data, command) ||
		!strings.Contains(unit.Data, "StandardInput=null") {
		t.Fatal("unit was not published with the fixed operation and closed stdin")
	}
	if timer := f.Nodes[timerPath]; timer == nil || !strings.Contains(timer.Data, "OnCalendar=hourly\nUnit=webapp.service") {
		t.Fatal("timer was not published with the hour and target unit")
	}
	run(0, "plan", "--exit-code")
	requireInOrder(t, run(10, "status", "--exit-code"), "webapp/echo", "last=never",
		"webapp/health", "check=healthy", "webapp/secret-ready", "webapp-root secret "+secretName, "check=unhealthy")
	run(0, "secret", secretName)
	if node := f.Nodes[secret]; node == nil || node.Mode != 0600 || node.Data != value || !node.RootOwnedFile() {
		t.Fatal("secret publication failed")
	}
	f.Script(root.Result{}, secretCheck)
	run(0, "status", "--exit-code")
	echoExit = 7
	run(7, "run", "webapp/echo")
	requireInOrder(t, run(10, "status", "--exit-code"), "webapp/echo", "exit=7")
	run(0, "plan", "--exit-code")
	run(0, "apply", "--yes")
	requireInOrder(t, run(10, "status", "--exit-code"), "webapp/echo", "exit=7")
	if gitRuns != 1 || echoRuns != 1 || reloads != 2 || syntaxChecks != 1 {
		t.Fatal("converged apply reran actions", gitRuns, echoRuns, reloads, syntaxChecks)
	}
	echoExit = 0
	run(0, "run", "webapp/echo")
	requireInOrder(t, run(0, "status", "--exit-code"), "webapp/echo", "exit=0")

	v1Helper, v1Echo := f.Nodes[helperPath].Data, f.Nodes[echoAction].Data
	exampleRevision = "v2"
	requireInOrder(t, run(10, "plan", "--exit-code"), "Replace "+helperPath, "webapp/echo")
	run(1, "run", "webapp/echo")
	if echoRuns != 2 || f.Nodes[echoAction].Data != v1Echo {
		t.Fatal("run dispatched or installed the drifted operation")
	}
	requireInOrder(t, run(10, "status", "--exit-code"), "webapp/echo", "exit=1")
	run(0, "apply", "--yes")
	if helper, echo := f.Nodes[helperPath].Data, f.Nodes[echoAction].Data; helper == v1Helper ||
		!strings.Contains(helper, "gnutest -x /usr/local/bin/webapp-root") || echo == v1Echo ||
		!strings.Contains(echo, "exec /usr/bin/gnucat") || syntaxChecks != 2 || echoRuns != 2 {
		t.Fatal("apply did not repair both v2 files and check the helper without running echo")
	}
	run(0, "plan", "--exit-code")
	requireInOrder(t, run(10, "status", "--exit-code"), "webapp/echo", "exit=1")
	run(0, "run", "webapp/echo")
	requireInOrder(t, run(0, "status", "--exit-code"), "webapp/echo", "exit=0")
	f.Script(root.Result{Code: 1}, healthCheck)
	requireInOrder(t, run(10, "status", "--exit-code"), "webapp/health", "check=unhealthy")
	run(0, "plan", "--exit-code")
}

func requireInOrder(t *testing.T, report string, parts ...string) {
	t.Helper()
	remaining := report
	for _, part := range parts {
		i := strings.Index(remaining, part)
		if i < 0 {
			t.Fatalf("%q missing or out of order in %s", part, report)
		}
		remaining = remaining[i+len(part):]
	}
}
