package personal_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"example.com/personal/components/workspace"
	"github.com/PipalAI/root"
	"github.com/PipalAI/root/recipes/usermanager"
	"github.com/PipalAI/root/testsupport"
)

const operation = "workspace/space"

func TestInspectMachines(t *testing.T) {
	for _, name := range []string{"dev", "server"} {
		t.Run(name, func(t *testing.T) {
			components := []func(root.Config) root.Component{workspace.Component}
			if name == "server" {
				components = append(components, usermanager.Component)
			}
			f := testsupport.Workbench()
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
				code := testsupport.Run(args, f, nil, &out, &stderr, components...)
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
	run(0, "apply", "--yes")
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
