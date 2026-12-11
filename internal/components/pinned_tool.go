package components

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
)

// PinnedTool declares an extension tool with a component-local ID and architecture-specific assets.
func PinnedTool(tool system.Tool) resources.Resource {
	return resources.WithID(pinnedTool{tool}, "tool:"+tool.Name)
}

const toolRoot = "/opt/pipal-root"

type pinnedTool struct{ system.Tool }

// ID identifies a stock tool in the workbench plan.
func (r pinnedTool) ID() string { return "workbench/tool:" + r.Name }

// Inspect recognizes managed launchers, preserves foreign launchers and reports partial installs.
func (r pinnedTool) Inspect(f system.Facts) (bool, string, error) {
	arch := f.Query("dpkg", "--print-architecture")
	architecture := strings.TrimSpace(arch.Out)
	asset := r.AMD64
	switch {
	case arch.Code != 0:
		return false, "", errors.New("cannot determine target architecture")
	case architecture == "arm64":
		asset = r.ARM64
	case architecture != "amd64":
		return false, "", errors.New("unsupported target architecture for workbench")
	}
	if len(asset.Launchers) == 0 {
		return false, "", fmt.Errorf("tool %s has no launchers for %s", r.Name, architecture)
	}

	dir := filepath.Join(toolRoot, r.Name+"-"+r.Version)
	var launchers, foreign, installed []string
	for _, name := range slices.Sorted(maps.Keys(asset.Launchers)) {
		launcher := filepath.Join("/usr/local/bin", name)
		launchers = append(launchers, launcher)
		target, err := managedLauncherTarget(f, launcher)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return false, "", err
		case target == "":
			foreign = append(foreign, launcher)
		default:
			installed = append(installed, launcher+" points to "+target)
		}
	}

	if len(foreign) == len(launchers) {
		return false, strings.Join(foreign, ", ") + " is present, not installed by Root.", nil
	}
	if len(installed) == len(launchers) {
		return false, strings.Join(installed, ", ") + ".", nil
	}
	info, err := f.Lstat(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, "", fmt.Errorf("cannot inspect managed installation at %s", dir)
	}
	if len(foreign) > 0 || len(installed) > 0 {
		return false, "", fmt.Errorf("partial launcher layout for %s", dir)
	}
	if err == nil {
		if info.Mode.IsDir() {
			return false, "", fmt.Errorf("incomplete or unsafe managed installation at %s. "+
				"Remove that directory and run apply again.", dir)
		}
		return false, "", fmt.Errorf("unexpected entry at managed installation path %s", dir)
	}
	return true, fmt.Sprintf("Install %s %s (%s) in %s and link %s.\n%s\nSHA-256 %s",
		r.Name, r.Version, architecture, dir, strings.Join(launchers, ", "), asset.URL, asset.SHA256), nil
}

// Apply installs the selected asset only if its launchers and directory are still absent.
func (r pinnedTool) Apply(ctx context.Context, s system.System) error {
	missing, _, err := r.Inspect(s)
	if err != nil || !missing {
		return err
	}
	return s.InstallTool(ctx, r.Tool)
}

// managedLauncherTarget returns the verified target of a managed launcher, an empty target
// for a foreign entry, or fs.ErrNotExist for an absent launcher.
func managedLauncherTarget(f system.Facts, launcher string) (string, error) {
	info, err := f.Lstat(launcher)
	if errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err != nil {
		return "", fmt.Errorf("cannot inspect %s", launcher)
	}
	if info.Mode&fs.ModeSymlink == 0 {
		return "", nil
	}
	target, err := f.Readlink(launcher)
	if err != nil {
		return "", fmt.Errorf("cannot read launcher %s", launcher)
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(launcher), target)
	}
	target = filepath.Clean(target)
	if target != toolRoot && !strings.HasPrefix(target, toolRoot+"/") {
		return "", nil
	}
	if info.UID != 0 || !managedExecutable(f, target) {
		return "", fmt.Errorf("incomplete or unsafe managed launcher %s pointing to %s",
			launcher, target)
	}
	return target, nil
}

func managedExecutable(f system.Facts, target string) bool {
	if err := system.TrustedDirectory(f, filepath.Dir(target), false); err != nil {
		return false
	}
	info, err := f.Lstat(target)
	return err == nil && info.Mode.IsRegular() && info.UID == 0 &&
		info.Mode.Perm()&0022 == 0 && info.Mode.Perm()&0111 != 0
}
