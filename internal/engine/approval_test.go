package engine_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/internal/engine"
	"github.com/PipalAI/root/internal/output"
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/resources"
	"github.com/PipalAI/root/internal/system/systemtest"
)

func TestApplyRefusesNewOwnedFileReplacement(t *testing.T) {
	const path = "/etc/example/settings"
	file := root.OwnedFile(path, "desired", 0644)
	checkCreationCollision(t, file, path)
	checkCreationCollision(t, struct{ root.Resource }{file}, path)
}

func TestApplyRefusesNewScriptFileReplacement(t *testing.T) {
	job := root.Script{Kind: "operation", Name: "job", As: "root", Summary: "Example job",
		Body: "#!/bin/sh\n", Check: "#!/bin/sh\n", Timeout: time.Minute}
	file, err := resources.BindScript(job, "example", t.Context(), "apply", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	checkCreationCollision(t, file, paths.Scripts+"/example/job.check")
}

type progressWriter struct {
	bytes.Buffer
	onApply func()
	failDot bool
}

func (w *progressWriter) Write(p []byte) (int, error) {
	if w.failDot && string(p) == "." {
		return 0, io.ErrClosedPipe
	}
	if bytes.HasPrefix(p, []byte("Applying ")) {
		w.onApply()
	}
	return w.Buffer.Write(p)
}

func TestCompactProgressWriteStopsNextChange(t *testing.T) {
	s := systemtest.New()
	first, next := "/etc/example/first", "/etc/example/next"
	group := []root.Component{{Name: "example", Resources: []root.Resource{
		resources.WithID(root.OwnedFile(first, "first", 0644), "example/first"),
		resources.WithID(root.OwnedFile(next, "next", 0644), "example/next"),
	}}}
	out := &progressWriter{onApply: func() {}, failDot: true}
	w := output.New(s, out, out, true)
	w.Compact = true
	err := engine.Apply(t.Context(), s, group, w, func([]engine.PendingRow) error { return nil })
	if !errors.Is(err, io.ErrClosedPipe) || !strings.HasSuffix(out.String(), "Applying example .\n") ||
		s.Nodes[first] == nil || s.Nodes[next] != nil {
		t.Fatal(err, out.String(), s.Mutations())
	}
}

func TestApplyStopsWhenCancelledBeforePublication(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := systemtest.New()
	file := root.OwnedFile("/etc/example/settings", "new", 0644)
	group := []root.Component{{Name: "example", Resources: []root.Resource{file}}}
	out := &progressWriter{onApply: cancel}
	err := engine.Apply(ctx, s, group, output.New(s, out, out, true), func([]engine.PendingRow) error { return nil })
	if !errors.Is(err, context.Canceled) || s.Nodes["/etc/example"] != nil {
		t.Fatalf("expected cancellation before creating the file's parents, got %v and %v", err, s.Mutations())
	}
}

func checkCreationCollision(t *testing.T, r root.Resource, path string) {
	t.Helper()
	for _, tc := range []struct {
		stage   string
		compact bool
	}{{"confirmation", false}, {"after recheck", false}, {"confirmation", true}, {"after recheck", true}} {
		stage := tc.stage
		t.Run(stage, func(t *testing.T) {
			s := systemtest.New()
			if script, ok := r.(*root.Script); ok && stage == "after recheck" {
				s.File(paths.Scripts+"/"+r.ID(), script.Body, 0, 0755)
			}
			compete := func(at string) {
				if stage == at {
					s.File(path, "supplied independently", 0, 0640)
				}
			}
			out := &progressWriter{onApply: func() { compete("after recheck") }}
			group := []root.Component{{Name: "example", Resources: []root.Resource{r}}}
			w := output.New(s, out, out, true)
			w.Compact = tc.compact
			err := engine.Apply(t.Context(), s, group, w, func([]engine.PendingRow) error {
				want := "Create " + path + " (root:root "
				if _, script := r.(*root.Script); script && tc.compact && stage == "confirmation" {
					want = "Install operation (root)"
				}
				if !strings.Contains(out.String(), want) {
					t.Fatal(out.String())
				}
				compete("confirmation")
				return nil
			})
			want := r.ID() + ": a file now exists where the plan showed a creation. Run plan again."
			if err == nil || err.Error() != want {
				t.Fatalf("error = %v, want %q", err, want)
			}
			if n := s.Nodes[path]; n == nil || n.Data != "supplied independently" || n.Mode != 0640 {
				t.Fatalf("competing entry changed: %v", n)
			}
			if writes := filePaths(s, "WriteFileAtomic"); len(writes) != 0 {
				t.Fatalf("files written after the collision: %v", writes)
			}
		})
	}
}

func TestApplyInspectsGuardAndOwnedFileOncePerPass(t *testing.T) {
	const path = "/etc/example/settings"
	s := systemtest.New()
	s.File(path, "old", 0, 0644)
	guards := 0
	file := root.Unless(root.OwnedFile(path, "new", 0644), func(root.Facts) (string, error) {
		guards++
		return "", nil
	})
	check := func(wantGuards int, wantReads ...string) {
		t.Helper()
		if reads := filePaths(s, "ReadFile"); guards != wantGuards || !slices.Equal(reads, wantReads) {
			t.Fatalf("guards=%d, reads=%v, want %d and %v", guards, reads, wantGuards, wantReads)
		}
	}
	out := &progressWriter{onApply: func() { check(2, path, path) }}
	group := []root.Component{{Name: "example", Resources: []root.Resource{file}}}
	err := engine.Apply(t.Context(), s, group, output.New(s, out, out, true), func([]engine.PendingRow) error {
		check(1, path)
		return nil
	})
	if err != nil || s.Nodes[path].Data != "new" {
		t.Fatal(err, out.String())
	}
	check(2, path, path, path) // Publication still checks the destination again.
}
