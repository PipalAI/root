package system_test

import (
	"bytes"
	"errors"
	"io/fs"
	"reflect"
	"testing"

	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestPackageStatusRequiresCompleteInstallation(t *testing.T) {
	f := systemtest.New()
	for _, out := range []string{"git\tii \t\n", "git\tiU \t1\n", "git\tiiR\t1\n", "other\tii \t1\n"} {
		f.Script(system.Result{Out: out}, "dpkg-query", "-W", "-f", system.PackageFormat, "git")
		if installed, err := system.PackageStatus(system.NewReadOnly(f), "git"); installed || err == nil {
			t.Errorf("accepted incomplete or mismatched package status %q", out)
		}
	}
}

func TestFakeChecksDeveloperHomeAdmission(t *testing.T) {
	f := systemtest.New()
	f.Account("dev", 1000, "/home/dev", "/bin/bash")
	u := f.Accounts["dev"]
	if r := f.DevQuery(u, "test", "-d", "/"); r.Code != -1 {
		t.Fatalf("query outside the developer home: got code %d, want -1", r.Code)
	}
	var log bytes.Buffer
	ctx := system.WithCommandLog(t.Context(), output.CommandLog(&log))
	for _, tc := range []struct {
		name  string
		stdin []byte
		argv  []string
	}{
		{"empty vector", nil, nil},
		{"unexpected stdin", []byte{}, []string{"mkdir", "-p", "--", "/home/dev/projects"}},
		{"unlisted mode", nil, []string{"chmod", "0666", "--", "/home/dev/file"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := f.DevRun(ctx, u, tc.stdin, tc.argv...); !errors.Is(err, fs.ErrPermission) {
				t.Fatalf("got %v, want permission denied", err)
			}
		})
	}
	if log.Len() != 0 || f.Nodes["/home/dev/projects"] != nil {
		t.Fatal("a refused operation logged a command or created a directory")
	}
	if err := f.DevRun(ctx, u, nil, "mkdir", "-p", "--", "/home/dev/projects"); err != nil {
		t.Fatal(err)
	}
	if r := f.DevQuery(u, "test", "-d", "/home/dev/projects"); r.Code != 0 {
		t.Fatalf("query of created directory: got code %d, want 0", r.Code)
	}
}

func TestInitialSSHDirectoryReservationFake(t *testing.T) {
	f := systemtest.New()
	f.Account("dev", 1000, "/home/dev", "/bin/bash")
	u := f.Accounts["dev"]
	const dir = "/home/dev/.ssh"
	f.Dir(dir, u.UID, 0750)
	if err := f.CreateAuthorizedKeys(t.Context(), u, []byte("inert fixture\n")); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("occupied directory: got %v, want %v", err, fs.ErrExist)
	}
	want := []systemtest.Call{
		{Method: "CreateAuthorizedKeys", Args: []string{u.Name}},
		{Method: "DevRun", Args: []string{"mkdir", "-m", "0700", "--", dir}},
	}
	if got := f.Mutations(); !reflect.DeepEqual(got, want) {
		t.Fatalf("mutations: got %v, want %v", got, want)
	}
	if n := f.Nodes[dir]; n == nil || n.Mode != fs.ModeDir|0750 || f.Nodes[dir+"/authorized_keys"] != nil {
		t.Fatal("expected the occupied directory to retain its mode and the key path to remain absent")
	}
}

func TestFakeLockRequiresRootOwnerGroupAndSingleLink(t *testing.T) {
	for _, tc := range []struct {
		name               string
		caller, owner, gid int
		links              uint64
	}{
		{"non-root caller", 1000, 0, 0, 1},
		{"non-root owner", 0, 1000, 0, 1},
		{"non-root group", 0, 0, 1000, 1},
		{"two links", 0, 0, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.New()
			f.UID = tc.caller
			n := f.File("/lock", "", tc.owner, 0600)
			n.GID, n.Links = tc.gid, tc.links
			if _, err := f.AcquireLock("/lock"); !errors.Is(err, fs.ErrPermission) {
				t.Fatalf("got %v, want permission denied", err)
			}
		})
	}
}
