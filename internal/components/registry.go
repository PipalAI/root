// Package components assembles the built-in resources in apply order. It includes the
// optional resources and command predicates selected by the machine configuration.
package components

import (
	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/resources"
)

// All returns the ordered stock components, including empty groups for disabled switches.
func All(cfg config.Config) []resources.Component {
	return []resources.Component{
		{Name: "account", Resources: []resources.Resource{&resources.Account{Config: cfg}}},
		core(),
		workbench(cfg),
		baseline(cfg),
		docker(cfg),
	}
}
