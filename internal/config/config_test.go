package config_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/config"
)

func valid() map[string]any {
	return map[string]any{"schema_version": int64(1), "machine": map[string]any{"developer": "dev"}}
}

func TestValidation(t *testing.T) {
	for _, tc := range []struct {
		name, toml string
		problems   []string
	}{
		{"missing schema", "[machine]\ndeveloper='dev'", []string{"schema_version"}},
		{"missing developer", "schema_version=1", []string{"machine.developer"}},
		{"wrong tables", "schema_version=true\nmachine=3\ndevelopment=[]", []string{"schema_version", "machine", "development"}},
		{"all problems", "schema_version=2\n[machine]\ndevelper='dev'\n[development]\ncore=0\nextra=true", []string{"schema_version", "machine.developer", "machine.develper", "development.core", "development.extra"}},
		{"float schema", "schema_version=1.0\n[machine]\ndeveloper='dev'", []string{"schema_version"}},
		{"root", "schema_version=1\n[machine]\ndeveloper='root'", []string{"machine.developer"}},
		{"wrong Codex type", "schema_version=1\nmachine.developer='dev'\nagents.codex=1", []string{"agents.codex"}},
		{"wrong PATH type", "schema_version=1\nmachine.developer='dev'\nshell.path_block='true'", []string{"shell.path_block"}},
		{"wrong vendor types", "schema_version=1\nmachine.developer='dev'\nbaseline.tailscale='yes'\ndocker.rootless=1", []string{"baseline.tailscale", "docker.rootless"}},
		{"bad create", "schema_version=1\n[machine]\ndeveloper='dev'\ncreate_developer='true'", []string{"machine.create_developer"}},
		{"bad core", "schema_version=1\n[machine]\ndeveloper='dev'\n[development]\ncore='false'", []string{"development.core"}},
		{"bad developer type", "schema_version=1\n[machine]\ndeveloper=42", []string{"machine.developer"}},
		{"bad TOML", "[bad", []string{"config"}},
		{"duplicate key", "schema_version=1\nschema_version=1", []string{"config"}},
		{"literal dot", "schema_version=1\n[machine]\ndeveloper='dev'\n'name.extra'=1", []string{`machine."name.extra"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := config.Parse([]byte(tc.toml))
			var p config.Problems
			if !errors.As(err, &p) || len(p) != len(tc.problems) {
				t.Fatalf("%v", err)
			}
			var keys []string
			for _, v := range p {
				k, _, _ := strings.Cut(v, ":")
				keys = append(keys, k)
			}
			for _, want := range tc.problems {
				if !slices.Contains(keys, want) {
					t.Errorf("missing %s in %v", want, p)
				}
			}
		})
	}
}

func TestUnknownPathsAndSuggestions(t *testing.T) {
	for _, tc := range []struct{ name, extra, want string }{
		{"empty table", "\n[network]", "network: unknown key."},
		{"unknown nested table", "\n[backup.storage]", "backup.storage: unknown key."},
		{"removed switch", "\n[development]\ncore=true", "development.core: unknown key."},
		{"Claude switch removed", "\n[agents]\nclaude_code=true", "agents.claude_code: unknown key."},
		{"old feature", "\n[services]\ndocker=true", "services.docker: unknown key."},
		{"array of tables", "\n[[tools]]\nname='x'", "tools: unknown key."},
		{"unknown leaf", "\n[machine.extra]\nname='x'", "machine.extra.name: unknown key."},
		{"mistyped table", "\n[machin]", "machin: unknown key. Did you mean machine?"},
		{"mistyped developer", "\nmachine.develper='dev'", "machine.develper: unknown key. Did you mean machine.developer?"},
		{"mistyped creation", "\nmachine.create_devloper=true", "machine.create_devloper: unknown key. Did you mean machine.create_developer?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := config.Parse([]byte("schema_version=1\nmachine.developer='dev'" + tc.extra))
			if err == nil || err.Error() != tc.want {
				t.Fatal(err)
			}
		})
	}
}

func TestDeveloperName(t *testing.T) {
	for _, name := range []string{"_", "dev", "_dev-2", strings.Repeat("x", 32)} {
		if err := config.DeveloperName(name); err != nil {
			t.Error(err)
		}
	}
	for _, name := range []string{"", "root", "9dev", "Deb", "dev/other", "dev\n", "dev;cmd", "-dev", "développeur", strings.Repeat("x", 33)} {
		if err := config.DeveloperName(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestDefaultsAndStarters(t *testing.T) {
	c, err := config.Validate(valid())
	if err != nil || c != (config.Config{Developer: "dev"}) {
		t.Fatal(c, err)
	}
	for _, create := range []bool{true, false} {
		text, err := config.Starter("dev", create)
		if err != nil || !strings.Contains(text, "~/.bashrc") || !strings.Contains(text, "Codex") {
			t.Fatal(err, text)
		}
		c, err = config.Parse([]byte(text))
		if err != nil || c != (config.Config{Developer: "dev", CreateDeveloper: create, PathBlock: true, Codex: true, DockerRootless: true, SSH: true, Firewall: true, Tuning: true}) {
			t.Fatal(c, err)
		}
	}
}

func TestErrorsDoNotEchoValues(t *testing.T) {
	for _, s := range []string{"[machine]\ndeveloper='hidden-fixture'\n[bad", "schema_version=1\n[machine]\ndeveloper='hidden-fixture;root'"} {
		_, err := config.Parse([]byte(s))
		if err == nil || strings.Contains(err.Error(), "hidden-fixture") {
			t.Fatal(err)
		}
	}
}

func TestIndependentConfigSwitches(t *testing.T) {
	for _, pathBlock := range []bool{false, true} {
		for _, codex := range []bool{false, true} {
			doc := fmt.Sprintf("schema_version=1\nmachine.developer='dev'\nshell.path_block=%t\nagents.codex=%t\nbaseline.tailscale=%[2]t\nbaseline.ssh=%[1]t\nbaseline.firewall=%[2]t\nbaseline.tuning=%[1]t\ndocker.rootless=%[1]t", pathBlock, codex)
			got, err := config.Parse([]byte(doc))
			want := config.Config{Developer: "dev", PathBlock: pathBlock, Codex: codex, Tailscale: codex, DockerRootless: pathBlock, SSH: pathBlock, Firewall: codex, Tuning: pathBlock}
			if err != nil || got != want {
				t.Fatal(got, err)
			}
		}
	}
}
