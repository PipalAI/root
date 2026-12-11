package system_test

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestFakeLockRequiresRootOwnerGroupAndSingleLink(t *testing.T) {
	for _, tc := range []struct {
		name  string
		uid   int
		gid   int
		links uint64
	}{
		{"non-root caller", 1000, 0, 1},
		{"non-root group", 0, 1000, 1},
		{"two links", 0, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := systemtest.New()
			f.UID = tc.uid
			n := f.File("/lock", "", 0, 0600)
			n.GID, n.Links = tc.gid, tc.links
			if _, err := f.AcquireLock("/lock"); !errors.Is(err, fs.ErrPermission) {
				t.Fatalf("got %v, want permission denied", err)
			}
		})
	}
}
