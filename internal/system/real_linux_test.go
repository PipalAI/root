//go:build linux

package system

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestNewResetsUmask(t *testing.T) {
	previous := syscall.Umask(0077)
	defer syscall.Umask(previous)
	New()
	if got := syscall.Umask(0022); got != 0022 {
		t.Fatalf("umask = %#o, want 0022", got)
	}
}

func TestCommandBoundaries(t *testing.T) {
	if queryTimeout <= 0 || queryTimeout > time.Minute {
		t.Fatal("unbounded query timeout")
	}
	for _, timeout := range []time.Duration{0, -1} {
		if r := run(context.Background(), []string{"must-never-start"}, timeout, nil, captureOutput, nil); r.Code != -1 {
			t.Fatal(r)
		}
	}
	if r := run(context.Background(), nil, time.Second, nil, captureOutput, nil); r.Code != -1 {
		t.Fatal(r)
	}
	var b limitedBuffer
	data := bytes.Repeat([]byte{'x'}, (8<<20)+1)
	n, err := b.Write(data)
	if err != nil || n != len(data) || !b.truncated || b.buf.Len() != 8<<20 {
		t.Fatal(n, err)
	}
}

func TestRealCommandSurfacesRejectOtherPrivilege(t *testing.T) {
	root := []string{"/usr/bin/true", "root"}
	dev := []string{"/usr/bin/true", "dev"}
	SetCommands(nil, func(a []string) bool { return slices.Equal(a, root) }, func(a []string) bool { return slices.Equal(a, dev) })
	t.Cleanup(func() { SetCommands(nil, nil, nil) })
	s := realSystem{}
	ctx := context.Background()
	for _, a := range [][]string{dev, {"/usr/bin/true", "root-near-miss"}} {
		if _, err := s.ExecuteContext(ctx, a, time.Second); !errors.Is(err, fs.ErrPermission) {
			t.Fatal("unexpected root admission", a, err)
		}
	}
	u := User{Name: "dev", UID: 1000, Home: "/home/dev"}
	for _, a := range [][]string{root, {"/usr/bin/true", "dev-near-miss"}} {
		if _, err := s.DevExecute(ctx, u, a, time.Second); !errors.Is(err, fs.ErrPermission) {
			t.Fatal("unexpected developer admission", a, err)
		}
	}
}
