package cli

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/PipalAI/pipal-root/internal/components"
	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
)

type composition struct {
	components []resources.Component
	extraNames []string
	scripts    map[string]*resources.Script
}

func compose(
	ctx context.Context, cfg config.Config, extra []func(config.Config) resources.Component, o options,
) (composition, error) {
	result := composition{
		components: components.All(cfg),
		scripts:    make(map[string]*resources.Script),
	}
	hasComponent := func(name string) bool {
		return slices.ContainsFunc(result.components, func(c resources.Component) bool {
			return c.Name == name
		})
	}
	for _, factory := range extra {
		c := factory(cfg)
		if c.Name == "" || hasComponent(c.Name) {
			return composition{}, usage("Invalid or duplicate extension name: " + c.Name)
		}
		for _, required := range c.Requires {
			if !hasComponent(required) {
				return composition{}, usage(fmt.Sprintf("Component %q requires %q to be listed before it.", c.Name, required))
			}
		}
		c.Resources = slices.Clone(c.Resources)
		ids := map[string]bool{}
		for i, r := range c.Resources {
			script, err := resources.BindScript(r, c.Name, ctx, o.command, cfg.CreateDeveloper)
			if err != nil {
				return composition{}, usage(err.Error())
			}
			id := c.Name + "/" + r.ID()
			if ids[id] && (script != nil || result.scripts[id] != nil) {
				return composition{}, usage("Duplicate script ID: " + id)
			}
			if script != nil {
				result.scripts[id] = script
				c.Resources[i] = script
			} else {
				c.Resources[i] = resources.WithID(r, id)
			}
			ids[id] = true
		}
		result.components = append(result.components, c)
		result.extraNames = append(result.extraNames, c.Name)
	}
	if o.command == "run" && (!o.help || o.operand != "") {
		if op := result.scripts[o.operand]; op == nil || op.Kind != "operation" {
			return composition{}, usage("Unknown operation: " + o.operand)
		}
	}
	return result, nil
}

func (c composition) bindScripts(
	s system.System, declared map[string]*resources.Script, developer string,
	streams *system.Streams, o options, trusted bool,
) error {
	binder, ok := s.(system.ScriptBinder)
	if len(c.scripts) > 0 && !ok {
		return system.ErrUnsupported
	}
	allowProbe := trusted && o.command != "run"
	for id, script := range c.scripts {
		if d := declared[id]; d == nil || !d.SameDeclaration(*script) {
			return usage("Script differs from its compile-time declaration: " + id)
		}
		allowAction := (o.command == "apply" && script.Kind == "setup") ||
			(o.command == "run" && id == o.operand)
		script.BindCalls(binder, developer, streams, allowAction, allowProbe)
	}
	if len(c.scripts) != len(declared) {
		for _, id := range slices.Sorted(maps.Keys(declared)) {
			if c.scripts[id] == nil {
				return usage("Script missing from configured catalog: " + id)
			}
		}
	}
	return nil
}

func setCommandPolicy(cs []resources.Component) {
	var root, dev commandVectors
	for _, c := range cs {
		for _, r := range c.Resources {
			asRoot, asDev := resources.Vectors(r)
			root.add(asRoot)
			dev.add(asDev)
		}
	}
	query := func(argv []string) bool {
		return slices.ContainsFunc(cs, func(c resources.Component) bool {
			return c.Query != nil && c.Query(argv)
		})
	}
	execute := func(argv []string) bool {
		return root.contains(argv) || slices.ContainsFunc(cs, func(c resources.Component) bool {
			return c.Execute != nil && c.Execute(argv)
		})
	}
	system.SetCommands(query, execute, dev.contains)
}

// Copy each argv so the policy uses the declared arguments throughout the invocation.
type commandVectors [][]string

func (v *commandVectors) add(vectors [][]string) {
	for _, argv := range vectors {
		*v = append(*v, slices.Clone(argv))
	}
}

func (v commandVectors) contains(argv []string) bool {
	return slices.ContainsFunc(v, func(declared []string) bool {
		return slices.Equal(argv, declared)
	})
}
