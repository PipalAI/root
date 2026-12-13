// Package rootlessdocker sets up Docker for the developer after user-manager.
package rootlessdocker

import (
	_ "embed"
	"errors"
	"time"

	"github.com/PipalAI/pipal-root"
)

//go:embed scripts/probe
var probe string

//go:embed scripts/setup
var setup string

// Component requires stock Docker preparation and a running user manager.
func Component(cfg root.Config) root.Component {
	ready := func(f root.Facts) (string, error) {
		if !cfg.DockerRootless {
			return "", errors.New("rootless Docker requires docker.rootless = true")
		}
		reason, err := root.DockerConflict(f)
		if err == nil && reason != "" {
			return "", errors.New(reason)
		}
		return "", err
	}
	return root.Component{
		Name:     "rootless-docker",
		Requires: []string{"user-manager"},
		Resources: []root.Resource{
			root.Unless(root.Script{
				Name: "setup", Kind: "setup", As: "developer", Timeout: 3 * time.Minute,
				Summary: "Install or repair rootless Docker, enable and start the user service and select the rootless context. On check status 3, assign subordinate UIDs and GIDs manually.",
				Body:    probe + setup, Check: probe + "probe setup\n",
			}, ready),
			root.Script{
				Name: "cgroup-driver", Kind: "check", As: "developer", Timeout: time.Minute,
				Summary: "Check Docker uses the systemd cgroup driver", Body: probe + "probe driver\n",
			},
			root.Script{
				Name: "cgroup-v2", Kind: "check", As: "developer", Timeout: time.Minute,
				Summary: "Check Docker uses cgroup v2", Body: probe + "probe v2\n",
			},
		},
	}
}
