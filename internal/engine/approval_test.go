package engine_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/engine"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestApplyRefusesNewOwnedFileReplacement(t *testing.T) {
	const path = "/etc/example/settings"
	file := root.OwnedFile(path, "desired", 0644)
	checkConfirmationCollision(t, file, path)
}

func TestApplyRefusesNewScriptFileReplacement(t *testing.T) {
	job := root.Script{Kind: "operation", Name: "job", As: "root", Summary: "Example job",
		Body: "#!/bin/sh\n", Check: "#!/bin/sh\n", Timeout: time.Minute}
	file, err := resources.BindScript(job, "example", context.Background(), "apply", false)
	if err != nil {
		t.Fatal(err)
	}
	checkConfirmationCollision(t, file, paths.Scripts+"/example/job.check")
}

func checkConfirmationCollision(t *testing.T, r root.Resource, path string) {
	t.Helper()
	s := systemtest.Workbench()
	var out bytes.Buffer
	group := []root.Component{{Name: "example", Resources: []root.Resource{r}}}
	err := engine.Apply(context.Background(), s, group, output.New(s, &out, &out, true), func() error {
		if !strings.Contains(out.String(), "Create "+path+" (root:root ") {
			t.Fatal(out.String())
		}
		s.File(path, "supplied independently", 0, 0640)
		return nil
	})
	want := r.ID() + ": a file now exists where the plan showed a creation. Run plan again."
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
	if n := s.Nodes[path]; n == nil || n.Data != "supplied independently" || n.Mode != 0640 {
		t.Fatalf("competing entry changed: %v", n)
	}
	for _, call := range s.Mutations() {
		if call.Method == "WriteFileAtomic" {
			t.Fatalf("file written after the collision: %v", call.Args)
		}
	}
}
