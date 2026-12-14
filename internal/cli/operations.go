package cli

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/PipalAI/root/internal/output"
)

// Only public declaration fields belong here. A Script also contains executable bytes.
type operation struct {
	ID             string `json:"id"`
	Summary        string `json:"summary"`
	As             string `json:"as"`
	Timeout        string `json:"timeout"`
	Effect         string `json:"effect"`
	Stdin          string `json:"stdin"`
	Output         string `json:"output"`
	Prerequisites  string `json:"prerequisites"`
	Verify         string `json:"verify"`
	HasCheck       bool   `json:"has_check"`
	RequiresRoot   bool   `json:"requires_root"`
	RecordsAttempt bool   `json:"records_attempt"`
}

func (c composition) operations(selector string) []operation {
	note := func(v string) string { return output.Redact(cmp.Or(v, "unknown")) }
	ops := []operation{}
	for _, id := range slices.Sorted(maps.Keys(c.scripts)) {
		s := c.scripts[id]
		if s.Kind != "operation" || selector != "" && selector != id {
			continue
		}
		ops = append(ops, operation{
			ID: output.Redact(id), Summary: note(s.Summary), As: s.As, Timeout: s.Timeout.String(),
			Effect: note(s.Effect), Stdin: note(s.Stdin), Output: note(s.Output),
			Prerequisites: note(s.Prerequisites), Verify: note(s.Verify), HasCheck: s.Check != "",
			RequiresRoot: true, RecordsAttempt: true,
		})
	}
	return ops
}

func (c composition) operationHelp(selector string) string {
	var b strings.Builder
	for _, op := range c.operations(selector) {
		if b.Len() == 0 {
			b.WriteString("\n\nCompiled operations")
		}
		fmt.Fprintf(&b, "\n  %s (%s, %s)  %s", op.ID, op.As, op.Timeout, op.Summary)
		if selector != "" {
			fmt.Fprintf(&b, "\n    Body effect: %s\n    Stdin: %s\n    Output: %s", op.Effect, op.Stdin, op.Output)
			fmt.Fprintf(&b, "\n    Prerequisites: %s\n    Verify: %s\n    Has check: %t", op.Prerequisites, op.Verify, op.HasCheck)
			b.WriteString("\n    A run requires root and records an attempt, even for a read-only body.")
		}
	}
	return b.String()
}
