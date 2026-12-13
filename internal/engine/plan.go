// Package engine inspects live resources and prints plan and status reports in component order.
// Apply and named operations share a lock and open a command log after authorization.
package engine

import (
	"fmt"
	"strings"

	"github.com/PipalAI/root/internal/output"
	"github.com/PipalAI/root/internal/resources"
	"github.com/PipalAI/root/internal/system"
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
	var waiting int
	for _, c := range components {
		if !w.Compact && len(c.Resources) > 0 {
			if err := w.Heading(c.Name); err != nil {
				return nil, err
			}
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
			case result.Waiting:
				label = "waiting"
				waiting++
			}
			if result.Pending || result.Attention {
				pending = append(pending, PendingRow{r, result.CreateOnly})
			} else if w.Compact && !result.Waiting {
				continue
			}
			if w.Compact && result.Brief != "" {
				result.Message = result.Brief
			}
			if err := w.Row(label, detail(r.ID(), result.Message)); err != nil {
				return nil, err
			}
		}
	}
	if waiting > 0 {
		if err := w.Summary("waiting", fmt.Sprintf("%d waiting.", waiting)); err != nil {
			return nil, err
		}
		if len(pending) == 0 {
			return nil, nil
		}
	}
	if len(pending) == 0 {
		return nil, w.Summary("pass", "Nothing to change.")
	}
	if attention {
		return pending, w.Summary("attention", fmt.Sprintf("%d need attention.", len(pending)))
	}
	return pending, w.Summary("pending", fmt.Sprintf("%d pending.", len(pending)))
}

// Indent continuation lines under the resource ID.
func detail(id, message string) string {
	message = strings.ReplaceAll(strings.TrimRight(message, "\n"), "\n", "\n           ")
	return strings.TrimRight(id+"  "+message, " ")
}
