package main

import (
	"context"
	"slices"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/testsupport"
)

func TestWebapp(t *testing.T) {
	f := testsupport.Ubuntu()
	const pkgFormat = "${Package}\t${db:Status-Abbrev}\t${Version}\n"
	for _, pkg := range []string{"postgresql", "redis-server"} {
		f.Script(root.Result{Code: 1, Err: "dpkg-query: no packages found matching " + pkg}, "dpkg-query", "-W", "-f", pkgFormat, pkg)
	}
	var executed [][]string
	f.OnExecute = func(argv []string) (root.Result, error) {
		executed = append(executed, slices.Clone(argv))
		if len(argv) > 1 && argv[0] == "apt-get" && argv[1] == "install" {
			for _, pkg := range []string{"postgresql", "redis-server"} {
				f.Script(root.Result{Out: pkg + "\tii \t1\n"}, "dpkg-query", "-W", "-f", pkgFormat, pkg)
			}
		}
		return root.Result{}, nil
	}

	c := webapp(root.Config{Developer: "dev"})
	wantIDs := []string{"apt-packages", "root-file:/etc/webapp.conf", "dev-dir:projects/webapp"}
	bootstrap := c.Resources[:len(wantIDs)]
	for i, r := range bootstrap {
		missing, _, err := r.Inspect(f)
		if r.ID() != wantIDs[i] || !missing || err != nil {
			t.Fatalf("%s: pending=%t, error=%v", r.ID(), missing, err)
		}
	}
	if len(f.Mutations()) != 0 {
		t.Fatal(f.Mutations())
	}
	ctx := context.Background()
	for _, r := range bootstrap {
		if err := r.Apply(ctx, f); err != nil {
			t.Fatalf("%s: %v", r.ID(), err)
		}
	}
	if len(executed) != 2 || !slices.Equal(executed[0], []string{"apt-get", "--error-on=any", "update"}) ||
		!slices.Equal(executed[1], []string{"apt-get", "install", "-o", "DPkg::Lock::Timeout=300", "--assume-yes", "--no-install-recommends", "--no-remove", "--", "postgresql", "redis-server"}) {
		t.Fatal(executed)
	}
	rootFile := f.Nodes["/etc/webapp.conf"]
	if rootFile.UID != 0 || rootFile.Mode != 0644 || rootFile.Data != "mode=dev\n" {
		t.Fatal(rootFile)
	}
	home := f.Nodes["/home/dev/projects/webapp"]
	if home.UID != 1000 || !home.Mode.IsDir() {
		t.Fatal(home)
	}
	for _, r := range bootstrap {
		if pending, msg, err := r.Inspect(f); err != nil || pending {
			t.Fatalf("%s: %t %s %v", r.ID(), pending, msg, err)
		}
	}
	rootFile.Data = "operator content\n"
	if pending, _, err := c.Resources[1].Inspect(f); err != nil || pending {
		t.Fatalf("occupied file: pending=%t error=%v", pending, err)
	}
	if err := c.Resources[1].Apply(ctx, f); err == nil || rootFile.Data != "operator content\n" {
		t.Fatalf("exclusive create: error=%v content=%q", err, rootFile.Data)
	}
}

func TestDeveloperFileAndPinnedTool(t *testing.T) {
	f := testsupport.Ubuntu()
	asset := root.Asset{Launchers: map[string]string{"demo-tool": "demo-tool"}}
	want := []string{"dev-file:projects/webapp/README", "tool:demo-tool"}
	for i, r := range []root.Resource{
		root.DeveloperFile("dev", "projects/webapp/README", "Read me.\n"),
		root.PinnedTool(root.Tool{Name: "demo-tool", Version: "1", Format: "raw", AMD64: asset, ARM64: asset}),
	} {
		if r.ID() != want[i] {
			t.Fatalf("ID %q, want %q", r.ID(), want[i])
		}
		if pending, _, err := r.Inspect(f); err != nil || !pending {
			t.Fatalf("%s: %t %v", r.ID(), pending, err)
		}
		if err := r.Apply(context.Background(), f); err != nil {
			t.Fatal(err)
		}
		if pending, _, err := r.Inspect(f); err != nil || pending {
			t.Fatalf("%s: %t %v", r.ID(), pending, err)
		}
	}
	got := f.Nodes["/home/dev/projects/webapp/README"]
	if got.UID != 1000 || got.Data != "Read me.\n" {
		t.Fatal(got)
	}
}
