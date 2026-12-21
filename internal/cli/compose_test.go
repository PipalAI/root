package cli_test

import (
	"strings"
	"testing"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/internal/system/systemtest"
)

func TestComponentNameDisplay(t *testing.T) {
	f := systemtest.Workbench()
	named := func(name string) func(root.Config) root.Component {
		return func(root.Config) root.Component {
			return root.Component{Name: name, Resources: []root.Resource{root.RootFile("/etc/example", "")}}
		}
	}
	for _, name := range []string{
		"core ", " core", "core\u00a0", "co\u200bre", "co\u200dre", "core\u200f", "\u202ecore", "co\u2066re", "core\xff",
	} {
		out, diag := scriptCLI(t, f, named(name), 2, "status", "--json")
		if out != "" || len(f.Calls) != 0 || !strings.Contains(diag, "Invalid extension name") {
			t.Fatalf("%q: stdout %q, diagnostics %q, calls %v", name, out, diag, f.Calls)
		}
	}
	const name = "Demo café"
	report := inspectJSON(t, f, []string{"status", name}, 0, true, named(name))
	if report.Selector != name || len(report.Resources) != 1 || report.Resources[0].Component != name {
		t.Fatal(report)
	}
}
