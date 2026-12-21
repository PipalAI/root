package components

import (
	"github.com/PipalAI/root/internal/distro"
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/resources"
)

func core() resources.Component {
	return resources.Component{
		Name: "core",
		Resources: []resources.Resource{
			resources.Packages{Names: distro.CorePackages()},
			resources.Symlink{Path: paths.FDLink, Target: paths.FDFind},
		},
	}
}
