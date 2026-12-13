package components

import (
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/resources"
)

func core() resources.Component {
	packages := resources.Packages{Names: []string{
		"git", "curl", "ca-certificates", "jq", "unzip", "ripgrep",
		"fd-find", "fzf", "neovim", "gcc", "g++", "make",
	}}
	return resources.Component{
		Name: "core",
		Resources: []resources.Resource{
			packages,
			resources.Symlink{Path: paths.FDLink, Target: paths.FDFind},
		},
	}
}
