package resources

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestAccountConflictsAndOptIn(t *testing.T) {
	for _, tc := range []struct {
		name   string
		create bool
		prep   func(*systemtest.Fake)
	}{
		{"system account", false, func(f *systemtest.Fake) { f.Account("dev", 501, "/home/dev", "/bin/bash") }},
		{"missing opt-in", false, func(f *systemtest.Fake) { delete(f.Accounts, "dev"); delete(f.Nodes, "/home/dev") }},
		{"occupied home", true, func(f *systemtest.Fake) { delete(f.Accounts, "dev") }},
		{"unknown account", true, func(f *systemtest.Fake) { f.Errors["LookupUser dev"] = fs.ErrPermission }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := Account{config.Config{Developer: "dev", CreateDeveloper: tc.create}}
			f := systemtest.Ubuntu()
			tc.prep(f)
			if _, _, err := a.Inspect(f); err == nil {
				t.Fatal("expected inspection error")
			}
			if err := a.Apply(context.Background(), f); err == nil || len(f.Mutations()) != 0 {
				t.Fatal("expected refusal before any mutation")
			}
		})
	}
}

func TestExistingAccountUsesDeveloperProbeAndIsPreserved(t *testing.T) {
	f := systemtest.Ubuntu()
	a := Account{config.Config{Developer: "dev", CreateDeveloper: true}}
	keyFile := paths.AuthorizedKeys("/home/dev")
	delete(f.Nodes, keyFile)
	missing, message, err := a.Inspect(f)
	if err != nil || missing || !strings.Contains(message, "sudo -u dev -H -- /bin/sh") ||
		!strings.Contains(message, `mkdir -p -- "$HOME/.ssh" && cat >> "$HOME/.ssh/authorized_keys"`) {
		t.Fatal("expected manual SSH guidance for the existing account")
	}
	var sawDeveloperQuery bool
	for _, call := range f.Calls {
		if call.Method == "DevQuery" && slices.Contains(call.Args, keyFile) {
			sawDeveloperQuery = true
		}
		if call.Method == "ReadFile" && slices.Contains(call.Args, keyFile) {
			t.Fatal("read keys outside developer credentials")
		}
	}
	if !sawDeveloperQuery {
		t.Fatal("missing developer-credential inspection")
	}
	if err := a.Apply(context.Background(), f); err != nil || len(f.Mutations()) != 0 {
		t.Fatal("existing user was not preserved")
	}
}

func TestLinkIsExclusiveAndRecognizesMatchingTarget(t *testing.T) {
	l := Symlink{paths.FDLink, paths.FDFind}
	f := systemtest.New()
	f.Dir(filepath.Dir(l.Path), 0, 0755)
	f.File(l.Target, "", 0, 0755)
	missing, message, err := l.Inspect(f)
	if err != nil || !missing || !strings.Contains(message, l.Target) || len(f.Mutations()) != 0 {
		t.Fatal("expected a read-only plan for the new fd link")
	}
	if err := l.Apply(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if missing, _, err := l.Inspect(f); err != nil || missing {
		t.Fatal("expected correct destination to satisfy the resource")
	}
}

func TestLinkPreservesForeignEntries(t *testing.T) {
	l := Symlink{paths.FDLink, paths.FDFind}
	for _, tc := range []struct {
		name string
		put  func(*systemtest.Fake)
	}{
		{"file", func(f *systemtest.Fake) { f.File(l.Path, "preserve", 0, 0755) }},
		{"directory", func(f *systemtest.Fake) { f.Dir(l.Path, 0, 0755) }},
		{"link", func(f *systemtest.Fake) { f.File("/usr/bin/other", "", 0, 0755); f.Link(l.Path, "/usr/bin/other") }},
		{"dangling link", func(f *systemtest.Fake) { f.Link(l.Path, "/usr/bin/other") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.New()
			f.Dir(filepath.Dir(l.Path), 0, 0755)
			tc.put(f)
			before := *f.Nodes[l.Path]
			missing, message, err := l.Inspect(f)
			if err != nil || missing || !strings.Contains(message, "Leaving it alone") {
				t.Fatal("foreign entry should be reported as present", message, err)
			}
			if err := l.Apply(context.Background(), f); err != nil || len(f.Mutations()) != 0 || *f.Nodes[l.Path] != before {
				t.Fatal("apply should preserve the foreign entry without blocking", err)
			}
		})
	}
}

func TestLinkKeepsInspectionErrorsAndRejectsMissingTargetOnCreate(t *testing.T) {
	l := Symlink{paths.FDLink, paths.FDFind}
	f := systemtest.New()
	f.Dir(filepath.Dir(l.Path), 0, 0755)
	f.Errors["Lstat "+l.Path] = fs.ErrPermission
	if _, _, err := l.Inspect(f); err == nil {
		t.Fatal("unreadable fd path should fail inspection")
	}
	delete(f.Errors, "Lstat "+l.Path)
	f.Link(l.Path, "/usr/bin/other")
	f.Errors["Readlink "+l.Path] = fs.ErrPermission
	if _, _, err := l.Inspect(f); err == nil {
		t.Fatal("unreadable link target should fail inspection")
	}
	delete(f.Errors, "Readlink "+l.Path)
	delete(f.Nodes, l.Path)
	if err := l.Apply(context.Background(), f); err == nil || len(f.Mutations()) != 0 {
		t.Fatal("cannot create fd link without an executable fdfind")
	}
}

func TestPackagesOnlyRequestMissingAndStopOnFailure(t *testing.T) {
	p := Packages{[]string{"git", "gcc", "make"}}
	update := []string{"apt-get", "--error-on=any", "update"}
	install := []string{"apt-get", "install", "-o", "DPkg::Lock::Timeout=300", "--assume-yes", "--no-install-recommends", "--no-remove", "--", "gcc", "make"}
	for _, stage := range []string{"", "update", "install"} {
		t.Run("failure="+stage, func(t *testing.T) {
			f := systemtest.New()
			f.Script(system.Result{Out: "git\tii \t1\n"}, "dpkg-query", "-W", "-f", system.PackageFormat, "git")
			for _, name := range []string{"gcc", "make"} {
				f.Script(system.Result{Code: 1, Err: "dpkg-query: no packages found matching " + name}, "dpkg-query", "-W", "-f", system.PackageFormat, name)
			}
			missing, message, err := p.Inspect(f)
			if err != nil || !missing || !strings.Contains(message, "gcc, make") || !strings.Contains(message, "refuses any package removal") || len(f.Mutations()) != 0 {
				t.Fatal("expected a read-only plan naming the missing packages and apt safeguards")
			}
			var calls [][]string
			f.OnExecute = func(argv []string) (system.Result, error) {
				calls = append(calls, argv)
				if slices.Contains(argv, stage) {
					return system.Result{Code: 100, Err: "E: Unable to resolve package dependencies\nW: Repository https://example.com?secret=private-marker"}, errors.New("command exited with status 100")
				}
				return system.Result{}, nil
			}
			var log bytes.Buffer
			err = p.Apply(system.WithCommandLog(context.Background(), output.CommandLog(&log)), f)
			if (err != nil) != (stage != "") || err != nil && !strings.Contains(err.Error(), "apt-get "+stage) {
				t.Fatal("unexpected apt result", err)
			}
			if err != nil && (!strings.Contains(err.Error(), "Unable to resolve package dependencies") ||
				strings.Contains(err.Error(), "private-marker")) {
				t.Fatal("expected a specific apt diagnostic with the source URL redacted")
			}
			if !strings.Contains(log.String(), "apt-get") || strings.Contains(log.String(), "Unable to resolve") ||
				strings.Contains(log.String(), "private-marker") {
				t.Fatal("command log should contain argv and omit apt diagnostics")
			}
			if len(calls) == 0 || !slices.Equal(calls[0], update) {
				t.Fatal("apply must start by updating apt")
			}
			if stage == "update" {
				if len(calls) != 1 {
					t.Fatal("install ran after a failed update")
				}
			} else if len(calls) != 2 || !slices.Equal(calls[1], install) {
				t.Fatal("unexpected install arguments", calls)
			}
		})
	}
}

func TestPackagesSkipAnInstallCompletedDuringRefresh(t *testing.T) {
	p := Packages{[]string{"make"}}
	f := systemtest.New()
	query := []string{"dpkg-query", "-W", "-f", system.PackageFormat, "make"}
	f.Script(system.Result{Code: 1, Err: "no packages found matching make"}, query...)
	f.OnExecute = func(argv []string) (system.Result, error) {
		if !slices.Equal(argv, []string{"apt-get", "--error-on=any", "update"}) {
			return system.Result{}, errors.New("unexpected install after package became available")
		}
		f.Script(system.Result{Out: "make\tii \t1\n"}, query...)
		return system.Result{}, nil
	}
	if err := p.Apply(context.Background(), f); err != nil {
		t.Fatal(err)
	}
}
