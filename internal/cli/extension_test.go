package cli_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/cli"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestExtraComponents(t *testing.T) {
	f := systemtest.Ubuntu()
	for _, pkg := range []string{"git", "curl", "ca-certificates", "jq", "unzip", "ripgrep", "fd-find", "fzf", "neovim", "gcc", "g++", "make"} {
		f.Script(root.Result{Out: pkg + "\tii \t1\n"}, "dpkg-query", "-W", "-f", "${Package}\t${db:Status-Abbrev}\t${Version}\n", pkg)
	}
	f.File("/usr/local/bin/fd", "", 0, 0755)
	for _, name := range []string{"mise", "tree-sitter", "gh", "hc"} {
		f.File("/usr/local/bin/"+name, "", 0, 0755)
	}
	for _, dir := range []string{"projects", ".local/bin", ".config", ".config/nvim"} {
		f.Dir("/home/dev/"+dir, 1000, 0755)
	}
	f.File("/home/dev/.config/mise/config.toml", "", 1000, 0644)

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
		if !strings.Contains(report, "webapp/dev-dir:projects/webapp") {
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

func TestDuplicateBuiltInRejectedBeforeHostUse(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--help"}, {"init", "--print"}, {"plan"}} {
		f := systemtest.New()
		var out, stderr bytes.Buffer
		code := cli.MainInput(context.Background(), args, f, nil, &out, &stderr,
			func(root.Config) root.Component { return root.Component{Name: "core"} })
		if code != 2 || len(f.Calls) != 0 || out.Len() != 0 || !strings.Contains(stderr.String(), "duplicate extension name: core") {
			t.Fatalf("%v: code %d calls %v stdout %q stderr %q", args, code, f.Calls, &out, &stderr)
		}
	}
}

func TestExtensionNameValidation(t *testing.T) {
	for _, command := range []string{"version", "doctor", "plan", "apply"} {
		for _, names := range [][]string{{""}, {"webapp", "webapp"}, {"workbench"}} {
			f := systemtest.Ubuntu()
			var out, stderr bytes.Buffer
			var factories []func(root.Config) root.Component
			for _, name := range names {
				factories = append(factories, func(cfg root.Config) root.Component {
					if cfg.Developer != "" {
						t.Fatalf("%s used wrong configuration: %+v", command, cfg)
					}
					return root.Component{Name: name}
				})
			}
			code := cli.MainInput(context.Background(), []string{command}, f, nil, &out, &stderr, factories...)
			if code != 2 || len(f.Calls) != 0 || !strings.Contains(stderr.String(), "Invalid or duplicate extension name") {
				t.Fatalf("%s %q: code=%d stderr=%q mutations=%v", command, names, code, &stderr, f.Mutations())
			}
		}
	}
}

func TestActualExtensionNameValidation(t *testing.T) {
	for _, command := range []string{"plan", "apply"} {
		f := systemtest.Ubuntu()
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
