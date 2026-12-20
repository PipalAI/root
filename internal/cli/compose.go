package cli

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/PipalAI/root/internal/components"
	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/output"
	"github.com/PipalAI/root/internal/resources"
	"github.com/PipalAI/root/internal/system"
)

type composition struct {
	components []resources.Component
	extraNames []string
	scripts    map[string]*resources.Script
}

// ValidateConfig checks a build locally without a host, command policy or script calls.
func ValidateConfig(data []byte, extra []func(config.Config) resources.Component) (config.Config, error) {
	if len(data) > system.InspectionLimit {
		return config.Config{}, system.ErrInspectionLimit
	}
	cfg, err := config.Parse(data)
	if err == nil && len(extra) > 0 {
		ctx := context.Background()
		var declared composition
		declared, err = compose(ctx, config.Config{}, extra, options{}, composition{})
		if err == nil {
			_, err = compose(ctx, cfg, extra, options{}, declared)
		}
	}
	if err != nil {
		return config.Config{}, errors.New(output.Redact(err.Error()))
	}
	return cfg, nil
}

// The first pass builds the catalog. The configured pass checks each script
// against it in declaration order before any calls can be bound.
func compose(
	ctx context.Context, cfg config.Config, extra []func(config.Config) resources.Component,
	o options, declared composition,
) (composition, error) {
	result := composition{
		components: slices.Grow(components.All(cfg), len(extra)),
		extraNames: make([]string, 0, len(extra)),
		scripts:    make(map[string]*resources.Script, len(declared.scripts)),
	}
	hasComponent := func(name string) bool {
		return slices.ContainsFunc(result.components, func(c resources.Component) bool {
			return c.Name == name
		})
	}
	var newDeveloper string
	if cfg.CreateDeveloper {
		newDeveloper = cfg.Developer
	}
	for index, factory := range extra {
		if factory == nil {
			return composition{}, usage(fmt.Sprintf("Missing component factory at position %d.", index+1))
		}
		c := factory(cfg)
		if declared.scripts != nil && c.Name != declared.extraNames[index] {
			return composition{}, usage("Component name differs from its compile-time declaration: " + declared.extraNames[index])
		}
		if c.Name == "" || hasComponent(c.Name) {
			return composition{}, usage("Invalid or duplicate extension name: " + c.Name)
		}
		for _, required := range c.Requires {
			if !hasComponent(required) {
				return composition{}, usage(fmt.Sprintf("Component %q requires %q to be listed before it.", c.Name, required))
			}
		}
		declarations := c.Resources
		c.Resources = make([]resources.Resource, len(declarations))
		ids := make(map[string]bool, len(c.Resources))
		for i, r := range declarations {
			script, err := resources.BindScript(r, c.Name, ctx, o.command, newDeveloper)
			if err != nil {
				return composition{}, usage(err.Error())
			}
			if script != nil {
				c.Resources[i] = script
			} else {
				c.Resources[i] = resources.WithID(r, c.Name+"/"+r.ID())
			}
			id := c.Resources[i].ID()
			if ids[id] && (script != nil || result.scripts[id] != nil) {
				return composition{}, usage("Duplicate script ID: " + id)
			}
			if script != nil {
				if d := declared.scripts[id]; declared.scripts != nil && (d == nil || !d.SameDeclaration(*script)) {
					return composition{}, usage("Script differs from its compile-time declaration: " + id)
				}
				result.scripts[id] = script
			}
			ids[id] = true
		}
		result.components = append(result.components, c)
		result.extraNames = append(result.extraNames, c.Name)
	}
	if o.singleScriptStatus() && result.scripts[o.operand] == nil {
		return composition{}, usage("Unknown script. Use an exact COMPONENT/NAME from status.")
	}
	if (o.command == "run" || o.command == "operations") && o.operand != "" {
		if op := result.scripts[o.operand]; op == nil || op.Kind != "operation" {
			return composition{}, usage("Unknown operation: " + o.operand)
		}
	}
	if len(result.scripts) < len(declared.scripts) {
		for _, id := range slices.Sorted(maps.Keys(declared.scripts)) {
			if result.scripts[id] == nil {
				return composition{}, usage("Script missing from configured catalog: " + id)
			}
		}
	}
	if err := resources.CheckDestinations(result.components); err != nil {
		return composition{}, usage(err.Error())
	}
	return result, nil
}

func (c composition) bindScripts(
	s system.System, developer string, streams *system.Streams, o options, trusted bool,
) error {
	binder, ok := s.(system.ScriptBinder)
	if len(c.scripts) > 0 && !ok {
		return system.ErrUnsupported
	}
	for id, script := range c.scripts {
		allowProbe := trusted && o.command != "run" && (o.operand == "" || id == o.operand)
		allowAction := (o.command == "apply" && script.Kind == "setup") ||
			(o.command == "run" && id == o.operand)
		script.BindCalls(binder, developer, streams, allowAction, allowProbe)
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
