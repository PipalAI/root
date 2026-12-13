// Package discoursedev installs the Discourse dv CLI independently of Docker.
package discoursedev

import (
	"embed"
	"time"

	"github.com/PipalAI/pipal-root"
)

//go:embed scripts
var files embed.FS

// Component pins dv for the configured developer and checks it without running mise.
func Component(root.Config) root.Component {
	text := root.EmbeddedText(files)
	common := text("scripts/common.py")
	action := common + text("scripts/action.py")
	return root.Component{
		Name:     "discourse-dev",
		Requires: []string{"workbench"},
		Resources: []root.Resource{
			root.Script{
				Name: "dv", Kind: "setup", As: "developer", Timeout: 5 * time.Minute,
				Summary: "Install dv with mise and create ~/.config/mise/conf.d/dv.toml at 1.0.116 if absent",
				Body:    action + text("scripts/dv"),
				Check:   common + text("scripts/dv.check"),
			},
			root.DeveloperOperation("update-dv", "Update the pinned dv CLI to the latest stable release",
				5*time.Minute, action+text("scripts/update-dv")),
		},
	}
}
