package resources_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/engine"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestApplyContinuesPastForeignFD(t *testing.T) {
	f := systemtest.New()
	f.File(paths.FDLink, "existing fd", 0, 0755)
	f.Script(system.Result{Code: 1, Err: "no packages found matching make"}, "dpkg-query", "-W", "-f", system.PackageFormat, "make")
	f.Script(system.Result{}, "apt-get", "--error-on=any", "update")
	f.Script(system.Result{}, "apt-get", "install", "-o", "DPkg::Lock::Timeout=300", "--assume-yes", "--no-install-recommends", "--no-remove", "--", "make")
	component := resources.Component{Name: "core", Resources: []resources.Resource{
		resources.Symlink{Path: paths.FDLink, Target: paths.FDFind}, resources.Packages{Names: []string{"make"}},
	}}
	var out bytes.Buffer
	err := engine.Apply(context.Background(), f, []resources.Component{component}, output.New(f, &out, &out, true), func() error { return nil })
	if err != nil || !strings.Contains(out.String(), "present  core/symlink:") ||
		!strings.Contains(out.String(), "Applying core/apt-packages:tools") || f.Nodes[paths.FDLink].Data != "existing fd" {
		t.Fatal("apply should preserve foreign fd and continue installing missing packages", err)
	}
}
