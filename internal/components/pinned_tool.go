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

	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/resources"
	"github.com/PipalAI/root/internal/system"
)

// PinnedTool declares an extension tool with a component-local ID and architecture-specific assets.
func PinnedTool(tool system.Tool) resources.Resource {
	return resources.WithID(pinnedTool{tool}, "tool:"+tool.Name)
}

const toolRoot = "/opt/pipal-root"

type pinnedTool struct{ system.Tool }

// WorkbenchTool returns the compiled pin for one enabled stock tool.
func WorkbenchTool(cfg config.Config, name string) (system.Tool, bool) {
	for _, r := range workbench(cfg).Resources {
		if t, ok := r.(pinnedTool); ok && t.Name == name {
			return t.Tool, true
		}
	}
	return system.Tool{}, false
}

// WorkbenchUpgrade limits the plan to the selected release. Ordinary apply stays create-only.
func WorkbenchUpgrade(t system.Tool) resources.Component {
	return resources.Component{Name: "workbench", Resources: []resources.Resource{
		&upgrade{pinnedTool: pinnedTool{t}},
	}}
}

type upgrade struct {
	pinnedTool
	plan system.ToolUpgrade
}

func (r *upgrade) Inspect(f system.Facts) (bool, string, error) {
	if r.plan.From == "" {
		u, err := system.InspectUpgrade(f, r.Tool)
		if err != nil {
			return false, "", err
		}
		if u.From == u.To {
			return false, u.Launcher + " already points to " + u.To, nil
		}
		r.plan = u
	} else if err := r.plan.Recheck(f); err != nil {
		return false, "", err
	}
	u := r.plan
	return true, fmt.Sprintf("Switch %s from %s to %s. Keep the previous release.\n%s\nSHA-256 %s",
		u.Launcher, u.From, u.To, u.URL, u.SHA256), nil
}

func (r *upgrade) Apply(ctx context.Context, s system.System) error {
	host, ok := s.(interface {
		UpgradeTool(context.Context, system.ToolUpgrade) error
	})
	if !ok {
		return system.ErrUnsupported
	}
	if err := host.UpgradeTool(ctx, r.plan); err != nil {
		return err
	}
	r.plan = system.ToolUpgrade{}
	return nil
}

// ID identifies a stock tool in the workbench plan.
func (r pinnedTool) ID() string { return "workbench/tool:" + r.Name }

func (r pinnedTool) FilePaths() []string {
	var paths []string
	for _, asset := range []system.Asset{r.AMD64, r.ARM64} {
		for name := range asset.Launchers {
			paths = append(paths, filepath.Join("/usr/local/bin", name))
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

// Inspect recognizes managed launchers, preserves foreign launchers and reports partial installs.
func (r pinnedTool) Inspect(f system.Facts) (bool, string, error) {
	arch := f.Query("dpkg", "--print-architecture")
	if arch.Code != 0 {
		return false, "", errors.New("cannot determine target architecture")
	}
	architecture := strings.TrimSpace(arch.Out)
	asset, ok := system.ToolAsset(r.Tool, architecture)
	if !ok {
		return false, "", errors.New("unsupported target architecture for workbench")
	}
	launchers := slices.Sorted(maps.Keys(asset.Launchers))
	if len(launchers) == 0 {
		return false, "", fmt.Errorf("tool %s has no launchers for %s", r.Name, architecture)
	}

	dir := filepath.Join(toolRoot, r.Name+"-"+r.Version)
	var foreign, installed int
	for i, name := range launchers {
		launchers[i] = filepath.Join("/usr/local/bin", name)
		target, err := managedLauncherTarget(f, launchers[i])
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return false, "", err
		case target == "":
			foreign++
		default:
			installed++
			launchers[i] += " points to " + target
		}
	}

	if foreign == len(launchers) {
		return false, strings.Join(launchers, ", ") + " is present, not installed by Root.", nil
	}
	if installed == len(launchers) {
		return false, strings.Join(launchers, ", ") + ".", nil
	}
	info, err := f.Lstat(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, "", fmt.Errorf("cannot inspect managed installation at %s", dir)
	}
	if foreign > 0 || installed > 0 {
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
