package personal_test

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"example.com/personal/components/workspace"
	"github.com/PipalAI/root"
	"github.com/PipalAI/root/recipes/githubapp"
	"github.com/PipalAI/root/recipes/usermanager"
	"github.com/PipalAI/root/testsupport"
)

const operation = "workspace/space"

//go:embed config.toml
var config string

func TestLocalConfig(t *testing.T) {
	f := testsupport.Ubuntu()
	f.File("/etc/pipal-root/config.toml", config, 0, 0644)
	var out bytes.Buffer
	code := testsupport.Run([]string{"doctor", "--json"}, f, nil, &out, &out)
	type finding struct{ Title, Status string }
	var report struct {
		Complete bool
		Findings []finding
	}
	// A real account may be absent on the fixture. Only check the configuration.
	if code > 1 || len(f.Mutations()) != 0 || json.Unmarshal(out.Bytes(), &report) != nil ||
		!report.Complete || !slices.Contains(report.Findings, finding{"Configuration", "pass"}) {
		t.Fatalf("config.toml failed the configuration check: %s", &out)
	}
}

func TestServerClaim(t *testing.T) {
	f := testsupport.Workbench()
	id := strings.Repeat("1", 32) + "\n"
	f.File("/etc/machine-id", id, 0, 0444)
	for _, name := range []string{"", "dev"} {
		if name != "" {
			f.File("/etc/pipal-root-machine", name+" "+id, 0, 0644)
		}
		for _, args := range [][]string{{"status", "--json"}, {"apply", "--yes"}} {
			var out, diag bytes.Buffer
			code := testsupport.RunForMachine("server", args, f, nil, &out, &diag, workspace.Component, usermanager.Component)
			if code != 1 || out.Len() != 0 || diag.Len() == 0 || len(f.Mutations()) != 0 ||
				strings.Contains(diag.String(), strings.TrimSpace(id)) {
				t.Fatalf("%v with claim %q: exit %d, writes %v", args, name, code, f.Mutations())
			}
		}
	}
}

func TestInspectMachines(t *testing.T) {
	for _, name := range []string{"dev", "server"} {
		t.Run(name, func(t *testing.T) {
			f := testsupport.Workbench()
			if name == "server" {
				id := strings.Repeat("1", 32) + "\n"
				f.File("/etc/machine-id", id, 0, 0444)
				f.File("/etc/pipal-root-machine", name+" "+id, 0, 0644)
			}
			f.File("/etc/passwd", "dev:x:1000:1000::/home/dev:/bin/bash\n", 0, 0644)
			f.UID = f.Accounts["dev"].UID
			for _, cmd := range []string{"operations", "plan", "status"} {
				args, want := []string{cmd, "--json"}, 0
				if cmd != "operations" {
					args, want = append(args, "--exit-code"), 10
				}
				var report struct {
					Complete   bool
					Extras     []string `json:"extra_components"`
					Operations []struct {
						ID, As, Effect string
						RecordsAttempt bool `json:"records_attempt"`
						RequiresRoot   bool `json:"requires_root"`
					}
					Resources []struct{ ID, State string }
				}
				var out, stderr bytes.Buffer
				var code int
				if name == "server" {
					code = testsupport.RunForMachine(name, args, f, nil, &out, &stderr, workspace.Component, usermanager.Component)
				} else {
					code = testsupport.Run(args, f, nil, &out, &stderr, workspace.Component)
				}
				if code != want || len(f.Mutations()) != 0 || json.Unmarshal(out.Bytes(), &report) != nil ||
					!report.Complete || slices.Contains(report.Extras, "user-manager") != (name == "server") {
					t.Fatalf("%v exit %d, writes %v\n%s%s", args, code, f.Mutations(), &out, &stderr)
				}
				if cmd == "operations" {
					if len(report.Operations) != 1 {
						t.Fatal(&out)
					}
					op := report.Operations[0]
					if op.ID != operation || op.As != "developer" || op.Effect != "read-only" || !op.RequiresRoot || !op.RecordsAttempt {
						t.Fatal(op)
					}
					continue
				}
				pending := map[string]bool{}
				for _, row := range report.Resources {
					pending[row.ID] = row.State == "pending"
				}
				if !pending[operation] || !pending["workspace/dev-dir:projects/scratch"] ||
					pending["user-manager/enable"] != (name == "server") {
					t.Fatal(pending)
				}
			}
		})
	}
}

func TestOperationHistory(t *testing.T) {
	f := testsupport.Workbench()
	run := func(want int, args ...string) string {
		t.Helper()
		f.Calls = nil
		var out bytes.Buffer
		if got := testsupport.Run(args, f, nil, &out, &out, workspace.Component); got != want {
			t.Fatalf("%v exit %d, want %d\n%s", args, got, want, &out)
		}
		if (args[0] == "plan" || args[0] == "status") && len(f.Mutations()) > 0 {
			t.Fatalf("%v wrote to host: %v", args, f.Mutations())
		}
		return out.String()
	}
	var plan struct {
		Complete bool
		ID       string `json:"plan_id"`
	}
	out := run(10, "plan", "--exit-code", "--json")
	if json.Unmarshal([]byte(out), &plan) != nil || !plan.Complete || len(plan.ID) != 64 {
		t.Fatal(out)
	}
	run(0, "apply", "--yes", "--expect-plan", plan.ID)
	if out := run(0, "status", "--exit-code"); !strings.Contains(out, "last=never") {
		t.Fatal(out)
	}
	f.Script(root.Result{Code: 1}, "/var/lib/pipal-root/scripts/"+operation)
	run(1, "run", operation)
	f.UID = f.Accounts["dev"].UID
	run(0, "plan", "--exit-code")
	if out := run(10, "status", "--exit-code"); !strings.Contains(out, "attention  "+operation) || !strings.Contains(out, "exit=1") {
		t.Fatal(out)
	}
}

// TestOptionalGitHubApp adds the recipe only to this fake development machine.
func TestOptionalGitHubApp(t *testing.T) {
	app := githubapp.Options{
		Slug: "example-app", Owner: "dev", Repository: "example-private",
		PublicOrigin: "example/project", Checkout: "projects/project",
	}
	f := testsupport.Workbench()
	for _, pkg := range []string{"python3", "openssl", "gnu-coreutils"} {
		f.Package(pkg, "1")
	}
	var out bytes.Buffer
	if code := testsupport.Run([]string{"apply", "--yes"}, f, nil, &out, &out, workspace.Component, app.Component); code != 0 {
		t.Fatal(code, &out)
	}
	check := func(command, state string, want int) {
		t.Helper()
		f.Calls = nil
		out.Reset()
		args := []string{command, "--json", "--exit-code"}
		code := testsupport.Run(args, f, nil, &out, &out, workspace.Component, app.Component)
		var report struct {
			Complete  bool
			Resources []struct {
				ID, State string
				Waiting   bool
			}
		}
		if code != want || len(f.Mutations()) > 0 || json.Unmarshal(out.Bytes(), &report) != nil || !report.Complete {
			t.Fatalf("%v exit %d, writes %v\n%s", args, code, f.Mutations(), &out)
		}
		for _, row := range report.Resources {
			if row.ID == "github-app/checkout" && row.State == state && row.Waiting == (state == "waiting") {
				return
			}
		}
		t.Fatalf("expected checkout %s in %s", state, &out)
	}
	check("plan", "waiting", 0)
	check("status", "waiting", 0)
	// Only simulate the metadata that the guard checks. Never request a real key.
	f.Dir("/home/dev/.pipal-root-github-app", 1000, 0700)
	f.File("/home/dev/.pipal-root-github-app/credential", "fixture", 1000, 0600)
	check("plan", "pending", 10)
}
