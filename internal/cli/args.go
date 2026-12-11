package cli

import (
	"strings"

	"github.com/PipalAI/pipal-root/internal/apperr"
	"github.com/PipalAI/pipal-root/internal/paths"
)

type options struct {
	command      string
	operand      string
	config       string
	developer    string
	help         bool
	noColor      bool
	experimental bool
	preview      bool
	exitCode     bool
	yes          bool
}

func (o options) needsInterruptContext(hasExtras bool) bool {
	if o.help {
		return false
	}
	switch o.command {
	case "apply", "run":
		return true
	case "plan", "status":
		return hasExtras
	default:
		return false
	}
}

func usage(message string) error {
	return apperr.New(apperr.Invalid, message)
}

func parse(args []string) (options, error) {
	var o options
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if !strings.HasPrefix(arg, "-") {
			if err := o.positional(arg); err != nil {
				return o, err
			}
			continue
		}
		key, value, assigned := strings.Cut(arg, "=")
		if key == "--developer" || key == "--config" {
			if !assigned && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
				value, args = args[0], args[1:]
			}
			if value == "" {
				return o, usage(key + " requires a value.")
			}
			if key == "--developer" {
				o.developer = value
			} else {
				o.config = value
			}
			continue
		}
		switch arg {
		case "-h", "--help":
			o.help = true
		case "--no-color":
			o.noColor = true
		case "--allow-experimental-platform":
			o.experimental = true
		case "--print":
			o.preview = true
		case "--exit-code":
			o.exitCode = true
		case "--yes":
			o.yes = true
		default:
			return o, usage("Unknown option. See pipal-root --help.")
		}
	}
	return o, o.validate()
}

func (o *options) positional(arg string) error {
	if arg != "" && o.operand == "" && (o.command == "secret" || o.command == "run") {
		if o.command == "secret" && !paths.ValidName(arg) {
			return usage("Invalid secret name. Use 1–63 lowercase letters, digits or hyphens, " +
				"starting with a letter or digit.")
		}
		o.operand = arg
		return nil
	}
	if o.command != "" {
		return usage("Unexpected positional argument. See --help.")
	}
	switch arg {
	case "version", "init", "doctor", "plan", "apply", "status", "secret", "run":
		o.command = arg
		return nil
	default:
		return usage("Unknown command. See pipal-root --help.")
	}
}

func (o options) validate() error {
	if o.config != "" {
		switch o.command {
		case "doctor", "plan", "apply", "status", "secret", "run":
		default:
			return usage("--config belongs to doctor, plan, apply, status, secret and run.")
		}
	}
	switch {
	case o.command == "run" && o.operand == "" && !o.help:
		return usage("run requires COMPONENT/NAME. See pipal-root run --help.")
	case o.command == "secret" && o.operand == "" && !o.help:
		return usage("secret requires NAME. See pipal-root secret --help.")
	case (o.preview || o.developer != "") && o.command != "init":
		return usage("--print and --developer belong to init.")
	case o.yes && o.command != "apply":
		return usage("--yes belongs to apply.")
	case o.exitCode && o.command != "plan" && o.command != "status":
		return usage("--exit-code belongs to plan and status.")
	}
	return nil
}

func help(cmd string) string {
	var body string
	switch cmd {
	case "":
		body = `pipal-root <command> [options]

Commands
  version   Show release and configuration schema version
  init      Create the starter configuration
  doctor    Check the host
  plan      Show configured resources and proposed changes
  apply     Confirm and apply planned changes
  status    Inspect current resources
  secret    Store a named secret from standard input
  run       Run a compiled operation`
	case "version":
		body = "pipal-root version\n\nShow the release and configuration schema version."
	case "init":
		body = "pipal-root init [--developer NAME] [--print]\n\nCreate " + paths.Config +
			". Use --print for a read-only preview."
	case "doctor":
		body = "pipal-root doctor [--config PATH]\n\nInspect the host and report findings."
	case "run":
		body = "pipal-root run COMPONENT/NAME [--config PATH]\n\n" +
			"Run one installed operation as declared. Child input and output use the calling streams."
	case "status":
		body = "pipal-root status [--config PATH] [--exit-code]\n\n" +
			"Report resources, live checks and operation attempts. " +
			"With --exit-code, items needing attention return 10."
	case "plan":
		body = "pipal-root plan [--config PATH] [--exit-code]\n\n" +
			"Inspect configured resources. With --exit-code, pending changes return 10."
	case "apply":
		body = "pipal-root apply [--config PATH] [--yes]\n\n" +
			"Review and apply the plan as root. Use --yes for a noninteractive run."
	case "secret":
		body = "pipal-root secret NAME [--config PATH]\n\n" +
			"Store or rotate a secret as root. Redirect a protected file or pipe 1 byte to 1 MiB " +
			"to standard input."
	}
	return "Usage: " + body + `

Shared options
  --allow-experimental-platform  Accept Ubuntu 26.04 on arm64
  --no-color                     Disable terminal colors
  -h, --help                     Show help`
}
