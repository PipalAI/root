// Command pipal-root adds a web application component to the stock Pipal Root CLI.
// It demonstrates developer setup, a named operation, health checks and systemd units.
package main

import (
	"time"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/recipes/systemd"
)

func main() {
	root.Main(webapp)
}

// Build the second version with -ldflags '-X main.exampleRevision=v2'.
var exampleRevision = "v1"

const (
	helperPath = "/usr/local/lib/webapp/check"
	unitPath   = "/etc/systemd/system/webapp.service"
	timerPath  = "/etc/systemd/system/webapp.timer"
	secretName = "webapp-token"
)

func webapp(cfg root.Config) root.Component {
	helper := "#!/bin/sh\n/usr/bin/@GNU@test -f /etc/webapp.conf || exit 1\n"
	echoProgram := "/usr/bin/cat"
	if exampleRevision == "v2" {
		helper += "exec /usr/bin/@GNU@test -x /usr/local/bin/" + root.CommandName() + "\n"
		echoProgram = root.WithGNUCoreutils("/usr/bin/@GNU@cat")
	}
	return root.Component{
		Name: "webapp",
		Resources: []root.Resource{
			root.AptPackages("postgresql", "redis-server"),
			root.RootFile("/etc/webapp.conf", "mode=dev\n"),
			root.DeveloperDir(cfg.Developer, "projects/webapp"),
			root.Script{
				Kind:    "setup",
				Name:    "git-init",
				As:      "developer",
				Timeout: time.Minute,
				Summary: "Initialize the local webapp Git repository",
				Body:    "#!/bin/sh\nexec /usr/bin/git init --quiet -- projects/webapp\n",
				Check:   "#!/bin/sh\ntest -f projects/webapp/.git/HEAD\n",
			},
			root.OwnedFile(helperPath, root.WithGNUCoreutils(helper), 0755, []string{"/usr/bin/dash", "-n", helperPath}),
			root.Script{
				Kind:          "operation",
				Name:          "echo",
				As:            "developer",
				Timeout:       time.Minute,
				Summary:       "Copy input bytes to output",
				Body:          "#!/bin/sh\nexec " + echoProgram + "\n",
				Effect:        "read-only",
				Stdin:         "Public sample bytes until EOF.",
				Output:        "The same bytes on stdout.",
				Prerequisites: "Developer account.",
				Verify:        "Compare stdout byte for byte with the input.",
			},
			root.Script{
				Kind:    "check",
				Name:    "health",
				As:      "root",
				Timeout: time.Minute,
				Summary: "Check that the webapp helper is executable",
				Body: "#!/bin/sh\ntest -f " + helperPath +
					" && test -x " + helperPath + "\n",
			},
			root.Script{
				Kind:    "check",
				Name:    "secret-ready",
				As:      "root",
				Timeout: time.Minute,
				Summary: "Check " + secretName + " metadata " +
					"(store it with " + root.CommandName() + " secret " + secretName + ")",
				Body: root.WithGNUCoreutils(secretReadyProbe()),
			},
			root.OwnedFile(unitPath, serviceUnit, 0644),
			root.OwnedFile(timerPath, timerUnit, 0644),
			systemd.VerifyTimer("webapp", serviceUnit, timerUnit),
		},
	}
}

func secretReadyProbe() string {
	return `#!/bin/sh
for parent in / /etc /etc/pipal-root /etc/pipal-root/secrets; do
    [ -d "$parent" ] && [ ! -L "$parent" ] || exit 1
    metadata=$(/usr/bin/@GNU@stat --format='%a:%u' -- "$parent" 2>/dev/null) || exit 2
    mode=${metadata%:*}
    [ "${metadata#*:}" = 0 ] && [ "$((0$mode & 0022))" -eq 0 ] || exit 1
done
path=` + root.SecretPath(secretName) + `
[ -f "$path" ] && [ ! -L "$path" ] || exit 1
metadata=$(/usr/bin/@GNU@stat --format='%a:%u:%g:%h' -- "$path" 2>/dev/null) || exit 2
test "$metadata" = '600:0:0:1'
`
}

var serviceUnit = `[Unit]
Description=Run the Build on Root echo operation

[Service]
Type=oneshot
StandardInput=null
ExecStart=/usr/local/bin/` + root.CommandName() + ` run webapp/echo --allow-experimental-platform
`

const timerUnit = `[Unit]
Description=Run the Build on Root echo operation hourly

[Timer]
OnCalendar=hourly
Unit=webapp.service

[Install]
WantedBy=timers.target
`
