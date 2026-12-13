package cli_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/cli"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/testsupport"
)

func TestExtraComponents(t *testing.T) {
	f := testsupport.Workbench()

	built := func(name string) func(root.Config) root.Component {
		return func(cfg root.Config) root.Component {
			return root.Component{Name: name, Resources: []root.Resource{
				root.DeveloperDir(cfg.Developer, "projects/"+name),
			}}
		}
	}
	var out, stderr bytes.Buffer
	run := func(want int, argv ...string) string {
		t.Helper()
		out.Reset()
		stderr.Reset()
		got := cli.MainInput(context.Background(), argv, f, nil, &out, &stderr, built("webapp"), built("other"))
		if got != want {
			t.Fatalf("%v exited %d, want %d\n%s\n%s", argv, got, want, &out, &stderr)
		}
		return out.String()
	}
	for _, command := range []string{"version", "doctor"} {
		if got := run(0, command); !strings.Contains(got, "Extra components: webapp, other") {
			t.Fatal(got)
		}
	}
	for _, command := range []string{"plan", "status"} {
		report := run(10, command, "--exit-code", "--no-color")
		if strings.Count(report, "  pending  ") != 2 ||
			!strings.Contains(report, "pending  webapp/dev-dir:projects/webapp") ||
			!strings.Contains(report, "pending  other/dev-dir:projects/other") {
			t.Fatal(report)
		}
		last := -1
		for _, name := range []string{"account", "core", "workbench", "webapp", "other"} {
			offset := strings.Index("\n"+report, "\n"+name+"\n")
			if offset <= last {
				t.Fatalf("%s out of order in %s", name, report)
			}
			last = offset
		}
	}
	if len(f.Mutations()) != 0 {
		t.Fatal(f.Mutations())
	}
	run(0, "apply", "--yes")
	for _, n := range []string{"webapp", "other"} {
		if dir := f.Nodes["/home/dev/projects/"+n]; dir == nil || dir.UID != 1000 {
			t.Fatalf("missing developer directory for %s", n)
		}
	}
	run(0, "status", "--exit-code")
}

func TestExtensionNameValidation(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--help"}, {"init", "--print"}, {"doctor"}, {"plan"}, {"apply"}} {
		for _, names := range [][]string{{""}, {"webapp", "webapp"}, {"workbench"}, {"core"}} {
			f := testsupport.Ubuntu()
			var out, stderr bytes.Buffer
			var factories []func(root.Config) root.Component
			for _, name := range names {
				factories = append(factories, func(cfg root.Config) root.Component {
					if cfg.Developer != "" {
						t.Fatalf("%v used wrong configuration: %+v", args, cfg)
					}
					return root.Component{Name: name}
				})
			}
			code := cli.MainInput(context.Background(), args, f, nil, &out, &stderr, factories...)
			want := "Invalid or duplicate extension name: " + names[len(names)-1]
			if code != 2 || len(f.Calls) != 0 || out.Len() != 0 || !strings.Contains(stderr.String(), want) {
				t.Fatalf("%v %q: code=%d stdout=%q stderr=%q calls=%v", args, names, code, &out, &stderr, f.Calls)
			}
		}
	}
}

func TestActualExtensionNameValidation(t *testing.T) {
	for _, command := range []string{"plan", "apply"} {
		f := testsupport.Ubuntu()
		var out, stderr bytes.Buffer
		code := cli.MainInput(context.Background(), []string{command}, f, nil, &out, &stderr,
			func(cfg root.Config) root.Component {
				if cfg.Developer != "" {
					return root.Component{Name: "core"}
				}
				return root.Component{Name: "webapp"}
			})
		if code != 2 || len(f.Mutations()) != 0 {
			t.Fatalf("%s: code %d mutations %v stderr %s", command, code, f.Mutations(), &stderr)
		}
	}
}

func TestComponentRequirements(t *testing.T) {
	database := func(root.Config) root.Component { return root.Component{Name: "database"} }
	webapp := func(root.Config) root.Component {
		return root.Component{
			Name:      "webapp",
			Requires:  []string{"docker", "database"},
			Resources: []root.Resource{root.RootFile("/etc/webapp.conf", "")},
		}
	}

	t.Run("earlier extra and built-in", func(t *testing.T) {
		var out, stderr bytes.Buffer
		code := testsupport.Run([]string{"version"}, testsupport.New(), nil, &out, &stderr, database, webapp)
		if code != 0 || stderr.Len() != 0 || !strings.Contains(out.String(), "Extra components: database, webapp") {
			t.Fatalf("version: code=%d stdout=%q stderr=%q", code, &out, &stderr)
		}
		for _, enabled := range []bool{false, true} {
			f := testsupport.Workbench()
			if enabled {
				f.VendorHost()
				f.File(paths.Config, vendorConfig, 0, 0644)
			}
			var out, stderr bytes.Buffer
			code := testsupport.Run([]string{"plan"}, f, nil, &out, &stderr, database, webapp)
			if code != 0 || stderr.Len() != 0 || len(f.Mutations()) != 0 ||
				strings.Contains(out.String(), "\ndocker\n") != enabled ||
				!strings.Contains(out.String(), "pending  webapp/root-file:/etc/webapp.conf") {
				t.Fatalf("docker.rootless=%t: code=%d stdout=%q stderr=%q writes=%v", enabled, code, &out, &stderr, f.Mutations())
			}
		}
	})

	for _, tc := range []struct {
		name  string
		extra []func(root.Config) root.Component
	}{
		{"missing", []func(root.Config) root.Component{webapp}},
		{"listed later", []func(root.Config) root.Component{webapp, database}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := root.CommandName() + `: Component "webapp" requires "database" to be listed before it.` + "\n"
			for _, args := range [][]string{
				nil, {"--help"}, {"version"}, {"init"}, {"init", "--print"}, {"doctor"}, {"plan"}, {"status"},
				{"apply"}, {"upgrade", "mise"}, {"secret", "app-token"}, {"run", "--help"}, {"run", "webapp/job"},
			} {
				f := testsupport.Ubuntu()
				var out, stderr bytes.Buffer
				code := testsupport.Run(args, f, nil, &out, &stderr, tc.extra...)
				if code != 2 || len(f.Calls) != 0 || out.Len() != 0 || stderr.String() != want {
					t.Fatalf("%v: code=%d stdout=%q stderr=%q calls=%v", args, code, &out, &stderr, f.Calls)
				}
			}
		})
	}

	want := root.CommandName() + `: Component "webapp" requires "webapp" to be listed before it.` + "\n"
	t.Run("requires itself", func(t *testing.T) {
		f := testsupport.Ubuntu()
		var out, stderr bytes.Buffer
		code := testsupport.Run([]string{"version"}, f, nil, &out, &stderr, func(root.Config) root.Component {
			return root.Component{Name: "webapp", Requires: []string{"webapp"}}
		})
		if code != 2 || len(f.Calls) != 0 || out.Len() != 0 || stderr.String() != want {
			t.Fatalf("version: code=%d stdout=%q stderr=%q calls=%v", code, &out, &stderr, f.Calls)
		}
	})

	t.Run("requires itself with loaded config", func(t *testing.T) {
		f := testsupport.Workbench()
		var out, stderr bytes.Buffer
		code := testsupport.Run([]string{"plan"}, f, nil, &out, &stderr, func(cfg root.Config) root.Component {
			c := root.Component{Name: "webapp"}
			if cfg.Developer != "" {
				c.Requires = []string{"webapp"}
			}
			return c
		})
		if code != 2 || len(f.Mutations()) != 0 || out.Len() != 0 || stderr.String() != want {
			t.Fatalf("plan: code=%d stdout=%q stderr=%q writes=%v", code, &out, &stderr, f.Mutations())
		}
	})
}
