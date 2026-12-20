package system

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	toolRoot     = "/opt/pipal-root"
	launcherRoot = "/usr/local/bin"
)

// ToolUpgrade describes the single launcher an explicit Workbench upgrade can switch.
type ToolUpgrade struct {
	Tool
	Asset
	Launcher, From, To string
}

// InspectUpgrade accepts the exact installation layout published by InstallTool.
func InspectUpgrade(f Facts, t Tool) (ToolUpgrade, error) {
	arch := f.Query("dpkg", "--print-architecture")
	a, ok := ToolAsset(t, strings.TrimSpace(arch.Out))
	if arch.Code != 0 || !ok || len(a.Launchers) != 1 {
		return ToolUpgrade{}, ErrUnsupported
	}
	if !validTool(t, a) {
		return ToolUpgrade{}, fs.ErrInvalid
	}
	u := ToolUpgrade{Tool: t, Asset: a}
	var member string
	for name, path := range a.Launchers {
		u.Launcher, member = launcherRoot+"/"+name, path
	}
	if err := TrustedSearchPath(f, launcherRoot, false); err != nil {
		return u, err
	}
	link, err := f.Lstat(u.Launcher)
	if err != nil || link.Mode&fs.ModeSymlink == 0 || link.UID != 0 || link.GID != 0 || link.Links != 1 {
		return u, fmt.Errorf("expected an existing Root-managed launcher at %s", u.Launcher)
	}
	u.From, err = f.Readlink(u.Launcher)
	prefix := toolRoot + "/" + t.Name + "-"
	rest, managed := strings.CutPrefix(u.From, prefix)
	old, path, found := strings.Cut(rest, "/")
	before, after := releaseNumbers(old), releaseNumbers(t.Version)
	// Some archives include the version in the path to their executable.
	if err != nil || !managed || !found || before == nil || after == nil ||
		path != strings.ReplaceAll(member, t.Version, old) {
		return u, fmt.Errorf("unrecognized launcher target for %s", u.Launcher)
	}
	if !ManagedExecutable(f, u.From) {
		return u, fmt.Errorf("unsafe or missing executable for %s", u.Launcher)
	}
	if slices.Compare(before, after) > 0 {
		return u, fmt.Errorf("refusing to downgrade %s from %s to %s", t.Name, old, t.Version)
	}
	dest := prefix + t.Version
	u.To = dest + "/" + member
	if u.From != u.To {
		if _, err := f.Lstat(dest); !errors.Is(err, fs.ErrNotExist) {
			return u, fmt.Errorf("occupied or unreadable release directory %s", dest)
		}
	}
	return u, nil
}

// ManagedExecutable verifies a published tool and the developer's path to it.
func ManagedExecutable(f Facts, target string) bool {
	if err := TrustedSearchPath(f, filepath.Dir(target), false); err != nil {
		return false
	}
	file, err := f.Lstat(target)
	return err == nil && file.RootOwnedFile() && file.Mode == 0755
}

// Recheck binds the write to the reviewed pair of releases and the same architecture.
func (u ToolUpgrade) Recheck(f Facts) error {
	current, err := InspectUpgrade(f, u.Tool)
	if err != nil {
		return err
	}
	if u.From == u.To || current.From != u.From || current.To != u.To ||
		current.Launcher != u.Launcher || current.SHA256 != u.SHA256 {
		return errors.New("tool changed since the upgrade plan")
	}
	return nil
}

// Workbench pins use three decimal components, including calendar releases.
func releaseNumbers(version string) []uint64 {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return nil
	}
	var numbers []uint64
	for _, part := range parts {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil || strconv.FormatUint(n, 10) != part {
			return nil
		}
		numbers = append(numbers, n)
	}
	return numbers
}
