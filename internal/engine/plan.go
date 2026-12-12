// Package engine inspects live resources and prints plan and status reports in component order.
// Apply and named operations share a lock and open a command log after authorization.
package engine

import (
	"fmt"
	"strings"

	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
)

// PendingRow keeps the resource and the replacement permission shown in its plan.
type PendingRow struct {
	resources.Resource
	createOnly bool
}

// Inspect prints the ordered plan and returns the resources marked pending or needing attention.
// An inspection or output error stops the report at that resource.
func Inspect(
	s system.Facts, components []resources.Component, w output.Writer,
) ([]PendingRow, error) {
	var pending []PendingRow
	var attention bool
	for _, c := range components {
		if len(c.Resources) == 0 {
			continue
		}
		if err := w.Heading(c.Name); err != nil {
			return nil, err
		}
		for _, r := range c.Resources {
			result, err := resources.Describe(r, s)
			if err != nil {
				if result.Message != "" {
					line := "  " + r.ID() + "  " + result.Message
					if e := w.Text(line); e != nil {
						return nil, e
					}
				}
				return nil, fmt.Errorf("%s: %w", r.ID(), err)
			}
			label := "present"
			switch {
			case result.Pending:
				label = "pending"
			case result.Attention:
				label, attention = "attention", true
			}
			if result.Pending || result.Attention {
				pending = append(pending, PendingRow{r, result.CreateOnly})
			}
			if err := w.Text(row(label, r.ID(), result.Message)); err != nil {
				return nil, err
			}
		}
	}
	if len(pending) == 0 {
		return nil, w.Text("Nothing to change.")
	}
	if attention {
		return pending, w.Text(fmt.Sprintf("%d need attention.", len(pending)))
	}
	return pending, w.Text(fmt.Sprintf("%d pending.", len(pending)))
}

// row formats one report line: a state word, the resource ID and its message.
// Later lines of a message are indented to sit under the ID.
func row(state, id, message string) string {
	message = strings.ReplaceAll(strings.TrimRight(message, "\n"), "\n", "\n           ")
	return strings.TrimRight(fmt.Sprintf("  %-7s  %s  %s", state, id, message), " ")
}
