package discoursedev

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/testsupport"
)

const (
	action = "/var/lib/pipal-root/scripts/discourse-dev/dv"
	probe  = action + ".check"
)

func TestCatalog(t *testing.T) {
	c := Component(root.Config{})
	if !reflect.DeepEqual(c, Component(root.Config{Developer: "dev-alt", DockerRootless: true})) ||
		c.Name != "discourse-dev" || !slices.Equal(c.Requires, []string{"workbench"}) || len(c.Resources) != 1 {
		t.Fatal("unexpected component or configuration-dependent catalog")
	}
	s := c.Resources[0].(root.Script)
	if s.ID() != "dv" || s.Kind != "setup" || s.As != "developer" || strings.Contains(s.Check, "def install(") {
		t.Fatal("expected a developer setup with a separate probe")
	}
	run(t, testsupport.Workbench(), 0, "version")
}

func run(t *testing.T, f *testsupport.Fake, want int, args ...string) string {
	t.Helper()
	f.Calls = nil
	var out, diag bytes.Buffer
	code := testsupport.Run(args, f, nil, &out, &diag, Component)
	if code != want {
		t.Fatalf("%v exit %d, want %d\n%s\n%s", args, code, want, out.String(), diag.String())
	}
	if args[0] != "apply" && len(f.Mutations()) != 0 {
		t.Fatal(f.Mutations())
	}
	return out.String() + diag.String()
}

func reports(t *testing.T, f *testsupport.Fake, want int, state string) {
	t.Helper()
	for _, cmd := range []string{"plan", "status"} {
		out := run(t, f, want, cmd, "--exit-code")
		if !strings.Contains(out, "discourse-dev/dv") || !strings.Contains(out, state) {
			t.Fatal(out)
		}
	}
}

func TestRetryAndInspection(t *testing.T) {
	f := testsupport.Workbench()
	reports(t, f, 10, "check=unavailable")
	f.Script(root.Result{Code: 1}, probe)
	starts := 0
	f.OnDevExecute = func(u root.User, args []string) (root.Result, error) {
		if u.Name != "dev" || !slices.Equal(args, []string{action}) {
			t.Fatal(u, args)
		}
		starts++
		switch starts {
		case 1:
			return root.Result{Code: 1}, nil
		case 3:
			f.Script(root.Result{}, probe)
		}
		return root.Result{}, nil
	}
	run(t, f, 1, "apply", "--yes")
	reports(t, f, 10, "check=unhealthy")
	f.Script(root.Result{Code: 2}, probe)
	reports(t, f, 1, "check failed with status 2")
	f.Script(root.Result{Code: 1}, probe)
	if out := run(t, f, 1, "apply", "--yes"); !strings.Contains(out, "setup postcheck did not pass") {
		t.Fatal(out)
	}
	run(t, f, 0, "apply", "--yes")
	run(t, f, 0, "apply", "--yes")
	if starts != 3 {
		t.Fatal(starts)
	}
	for _, uid := range []int{0, 1000} {
		f.UID = uid
		reports(t, f, 0, "check=healthy")
		for _, call := range f.Calls {
			if call.Method == "ObserveScript" {
				if call.Args[len(call.Args)-1] != probe || !slices.Contains(call.Args, "USER=dev") ||
					(call.Args[0] == "/usr/sbin/runuser") != (uid == 0) {
					t.Fatal(call)
				}
			}
		}
	}
}

func TestAccountAndWorkbenchPending(t *testing.T) {
	f := testsupport.Workbench()
	delete(f.Nodes, "/usr/local/bin/mise")
	f.File("/etc/pipal-root/config.toml", "schema_version = 1\n[machine]\ndeveloper = \"dev-alt\"\ncreate_developer = true\n", 0, 0644)
	s := Component(root.Config{}).Resources[0].(root.Script)
	f.File(action, s.Body, 0, 0755)
	f.File(probe, s.Check, 0, 0755)
	reports(t, f, 10, "pending  discourse-dev/dv")
	for _, c := range f.Calls {
		if c.Method == "ObserveScript" {
			t.Fatal("probe ran without developer", c)
		}
	}
	f.Script(root.Result{Code: 1}, probe)
	f.OnExecute = func(args []string) (root.Result, error) {
		if args[0] != "useradd" {
			t.Fatal(args)
		}
		f.Account("dev-alt", 1234, "/home/dev-alt", "/bin/bash")
		return root.Result{}, nil
	}
	f.OnDevExecute = func(u root.User, args []string) (root.Result, error) {
		if u.Name != "dev-alt" || !slices.Equal(args, []string{action}) ||
			f.Nodes["/usr/local/bin/mise"] == nil || f.Nodes[u.Home+"/.config/mise/config.toml"] == nil {
			t.Fatal("setup before prerequisites", u, args)
		}
		f.Script(root.Result{}, probe)
		return root.Result{}, nil
	}
	run(t, f, 0, "apply", "--yes")
	var calls []string
	for _, c := range f.Calls {
		if c.Method == "ObserveScript" || c.Method == "DevExecute" {
			path := c.Args[len(c.Args)-1]
			if !slices.Equal(c.Args, []string{"/usr/sbin/runuser", "-u", "dev-alt", "--",
				"/usr/bin/gnuenv", "-i", "-C", "/home/dev-alt",
				"PATH=/home/dev-alt/.local/bin:/home/dev-alt/.local/share/mise/shims:/usr/local/bin:/usr/bin:/bin",
				"LANG=C.UTF-8", "LC_ALL=C.UTF-8", "HOME=/home/dev-alt", "USER=dev-alt", "XDG_RUNTIME_DIR=/run/user/1234", path}) {
				t.Fatal(c)
			}
			calls = append(calls, path)
		}
	}
	if !slices.Equal(calls, []string{probe, probe, action, probe}) {
		t.Fatal(calls)
	}
}
