// Package t3code installs the standalone T3 Code CLI in the developer's home.
package t3code

import (
	_ "embed"
	"time"

	"github.com/PipalAI/root"
)

//go:embed scripts/cli
var install string

//go:embed scripts/cli.check
var check string

// CLI seeds an absent launcher. The build chooses how to run and update it.
func CLI() root.Script {
	return root.Script{Name: "cli", Kind: "setup", As: "developer", Timeout: 15 * time.Minute,
		Summary: "Install the verified T3 Code CLI for Linux amd64 in ~/.local/bin if absent",
		Body:    install, Check: check}
}
