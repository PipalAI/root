package components

import (
	_ "embed"
	"errors"
	"io/fs"
	"slices"

	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
)

//go:embed apt/pipal-root-docker.sources
var dockerSource string

var dockerAptSource = resources.RootFile{
	Path:    "/etc/apt/sources.list.d/pipal-root-docker.sources",
	Content: dockerSource,
}

var dockerUnits = []string{"docker.service", "docker.socket", "containerd.service"}
var modprobe = []string{"/usr/sbin/modprobe", "nf_tables"}

// docker masks the system units before installing packages for the developer's rootless daemon.
func docker(cfg config.Config) resources.Component {
	c := resources.Component{Name: "docker"}
	if !cfg.DockerRootless {
		return c
	}
	for _, unit := range dockerUnits {
		mask := resources.Symlink{Path: "/etc/systemd/system/" + unit, Target: "/dev/null"}
		c.Resources = append(c.Resources, resources.WithID(mask, "docker/mask:"+unit))
	}
	modules := resources.RootFile{
		Path:    "/etc/modules-load.d/pipal-root-docker.conf",
		Content: "nf_tables\n",
		Then:    [][]string{modprobe},
	}
	packages := resources.Packages{Names: []string{
		"docker-ce", "docker-ce-cli", "containerd.io", "docker-buildx-plugin",
		"docker-compose-plugin", "docker-ce-rootless-extras", "uidmap", "slirp4netns",
	}}
	linger := resources.RootFile{Path: "/var/lib/systemd/linger/" + cfg.Developer}
	c.Resources = append(c.Resources,
		resources.WithID(modules, "docker/modules"),
		resources.WithID(dockerAptSource, "docker/apt-source"),
		resources.WithID(packages, "docker/apt-packages"),
		resources.WithID(linger, "docker/linger:"+cfg.Developer),
	)
	for i, r := range c.Resources {
		c.Resources[i] = resources.Unless(r, foreignDocker)
	}
	c.Execute = func(a []string) bool { return slices.Equal(a, modprobe) }
	return c
}

// foreignDocker preserves foreign unit paths. Before all masks exist it also looks for
// another Docker installation or apt source.
func foreignDocker(f system.Facts) (string, error) {
	const reason = "This host has its own Docker. Leaving Docker alone."
	masked := 0
	for _, unit := range dockerUnits {
		target, err := f.Readlink("/etc/systemd/system/" + unit)
		switch {
		case target == "/dev/null":
			masked++
		case !errors.Is(err, fs.ErrNotExist):
			return reason, nil
		}
	}
	if masked < len(dockerUnits) && exists(f,
		"/usr/bin/docker", "/usr/bin/containerd",
		"/etc/apt/sources.list.d/docker.list", "/etc/apt/sources.list.d/docker.sources",
	) {
		return reason, nil
	}
	_, skip, err := dockerAptSource.SkipIfOccupied(f)
	return skip, err
}

// exists reports whether any path is present. An unreadable path counts as present.
func exists(f system.Facts, paths ...string) bool {
	return slices.ContainsFunc(paths, func(path string) bool {
		_, err := f.Lstat(path)
		return !errors.Is(err, fs.ErrNotExist)
	})
}
