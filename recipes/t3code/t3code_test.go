package t3code

import (
	"strings"
	"testing"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/testsupport"
)

func TestCLI(t *testing.T) {
	f := testsupport.Workbench()
	const path = "/var/lib/pipal-root/scripts/editor/cli"
	s := CLI()
	f.File(path, s.Body, 0, 0755)
	f.File(path+".check", s.Check, 0, 0755)
	f.Script(root.Result{}, path+".check")
	component := func(root.Config) root.Component {
		return root.Component{Name: "editor", Resources: []root.Resource{CLI()}}
	}
	var out strings.Builder
	if code := testsupport.Run([]string{"plan", "--exit-code"}, f, nil, &out, &out, component); code != 0 ||
		!strings.Contains(out.String(), "present  editor/cli") || s.As != "developer" || len(f.Mutations()) != 0 {
		t.Fatalf("unexpected plan (%d): %s", code, &out)
	}
}
