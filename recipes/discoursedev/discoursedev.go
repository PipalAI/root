// Package discoursedev installs the Discourse dv CLI independently of Docker.
package discoursedev

import (
	"embed"
	"time"

	"github.com/PipalAI/root"
)

//go:embed scripts
var files embed.FS

var text = root.EmbeddedText(files)

// Component pins dv for the configured developer and checks it without running mise.
func Component(root.Config) root.Component {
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
			root.Script{
				Name: "update-dv", Kind: "operation", As: "developer", Timeout: 5 * time.Minute,
				Summary: "Update the pinned dv CLI to the latest stable release",
				Body:    action + text("scripts/update-dv"),
				Effect:  "changes", Stdin: "none", Output: "Silent on success. Diagnostics on stderr.",
				Prerequisites: "Working dv setup, reviewed mise and access to GitHub releases.",
				Verify:        "Check discourse-dev/dv in status and compare the version in ~/.config/mise/conf.d/dv.toml with the release.",
			},
		},
	}
}
