package cli

import (
	"encoding/json"
	"io"

	"github.com/PipalAI/root/internal/apperr"
	"github.com/PipalAI/root/internal/output"
	"github.com/PipalAI/root/internal/resources"
)

// Only report fields go on the wire. Resource declarations can contain file and script bodies.
type jsonReport struct {
	Schema          int           `json:"schema"`
	Command         string        `json:"command"`
	ExitCode        int           `json:"exit_code"`
	Complete        bool          `json:"complete"`
	PlanID          string        `json:"plan_id,omitempty"`
	ExtraComponents []string      `json:"extra_components"`
	Findings        []finding     `json:"findings,omitzero"`
	Resources       []resourceRow `json:"resources,omitzero"`
	Operations      []operation   `json:"operations,omitzero"`
}

type finding struct {
	Title   string `json:"title"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type resourceRow struct {
	Component string   `json:"component"`
	ID        string   `json:"id"`
	State     string   `json:"state"`
	Message   string   `json:"message"`
	Waiting   bool     `json:"waiting,omitempty"`
	Skipped   bool     `json:"skipped,omitempty"`
	Preserved bool     `json:"preserved,omitempty"`
	Replaces  bool     `json:"replaces,omitempty"`
	Check     string   `json:"check,omitempty"`
	Last      *attempt `json:"last,omitempty"`
}

type attempt struct {
	Started  string `json:"started,omitempty"`
	ExitCode *int   `json:"exit_code,omitempty"`
}

func (r *jsonReport) row(component, id, state string, result resources.Inspection) error {
	row := resourceRow{
		Component: output.Redact(component), ID: output.Redact(id), State: state,
		Message: output.Redact(result.Message), Skipped: result.Skipped, Waiting: result.Waiting,
		Preserved: result.Preserved, Replaces: result.Replaces, Check: result.Check,
	}
	if last := result.Last; last != nil {
		row.Last = &attempt{Started: last.Started, ExitCode: last.ExitCode}
	}
	r.Resources = append(r.Resources, row)
	return nil
}

func (r *jsonReport) write(out io.Writer, extras []string, code int, err error) error {
	r.ExtraComponents = make([]string, len(extras))
	for i, name := range extras {
		r.ExtraComponents[i] = output.Redact(name)
	}
	r.Complete = err == nil && code != apperr.Unsupported
	if err != nil {
		code = apperr.Code(err)
	}
	r.ExitCode = code
	return json.NewEncoder(out).Encode(r)
}
