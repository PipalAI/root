package t3code

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/testsupport"
)

//go:embed testdata/editor.service
var editorUnit string

func TestServiceCatalog(t *testing.T) {
	for _, name := range []string{"", "../editor", "-editor", "editor.service", "a b", "a\nb", strings.Repeat("a", 64)} {
		if Service(root.Config{}, name, editorUnit).Name != "" {
			t.Errorf("accepted unit stem %q", name)
		}
	}
	if Service(root.Config{}, "editor", "").Name != "" {
		t.Error("accepted empty unit")
	}

	c := Service(root.Config{}, "editor", editorUnit)
	var ids []string
	for _, r := range c.Resources {
		ids = append(ids, r.ID())
	}
	if c.Name != "t3code" || !slices.Equal(c.Requires, []string{"user-manager"}) ||
		!slices.Equal(ids, []string{"cli", "update", "dev-file:.config/systemd/user/editor.service", "service"}) {
		t.Fatal(c.Name, c.Requires, ids)
	}
	update := c.Resources[1].(root.Script)
	setup := c.Resources[3].(root.Script)
	if c.Resources[0] != CLI() || update.Kind != "operation" || update.As != "developer" ||
		update.Effect != "changes" || update.Stdin != "none" || setup.Kind != "setup" || setup.As != "developer" {
		t.Fatal("unexpected service roles")
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(editorUnit)))
	// Keep the Bash fixture and the three installed entry points in sync.
	common := "#!/bin/bash\nunit=editor.service\ndigest=" + digest + "\n" + text("scripts/service.sh")
	actions := common + text("scripts/manage.sh")
	if setup.Check != common+"probe\n" || setup.Body != actions+"setup\n" || update.Body != actions+"update\n" {
		t.Error("unexpected service script binding")
	}
}

func TestServiceInspection(t *testing.T) {
	// The CLI compares script declarations across both factory passes.
	manager := func(root.Config) root.Component {
		return root.Component{Name: "user-manager", Resources: []root.Resource{root.RootFile("/etc/manager-ready", "")}}
	}
	editor := func(cfg root.Config) root.Component { return Service(cfg, "editor", editorUnit) }
	f := testsupport.Workbench()
	f.Account("dev-alt", 1234, "/home/dev-alt", "/bin/bash")
	f.Nodes["/etc/pipal-root/config.toml"].Data = "schema_version = 1\n[machine]\ndeveloper = \"dev-alt\"\n"
	const dir = "/var/lib/pipal-root/scripts/t3code/"
	f.Script(root.Result{}, dir+"cli.check")
	f.Script(root.Result{}, dir+"service.check")
	var out strings.Builder
	if code := testsupport.Run([]string{"apply", "--yes"}, f, nil, &out, &out, manager, editor); code != 0 {
		t.Fatalf("apply exit %d: %s", code, &out)
	}
	if n := f.Nodes["/home/dev-alt/.config/systemd/user/editor.service"]; n == nil || n.UID != 1234 || n.Data != editorUnit {
		t.Fatal("unit not installed for the configured developer")
	}
	for _, cmd := range []string{"plan", "status"} {
		for _, tc := range []struct {
			probe, exit int
			row         string
		}{{0, 0, "present  t3code/service"}, {1, 10, "pending  t3code/service"}} {
			f.Script(root.Result{Code: tc.probe}, dir+"service.check")
			f.Calls = nil
			out.Reset()
			code := testsupport.Run([]string{cmd, "--exit-code"}, f, nil, &out, &out, manager, editor)
			if code != tc.exit || !strings.Contains(out.String(), tc.row) || len(f.Mutations()) != 0 {
				t.Fatalf("%s exit %d, mutations %v\n%s", cmd, code, f.Mutations(), &out)
			}
		}
	}
}
