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
	"github.com/PipalAI/root/internal/system"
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

func TestApplyKeepsReplacementPermissionSpecificToEachFile(t *testing.T) {
	for _, changed := range []string{"body", "check"} {
		for _, stage := range []string{"confirmation", "publication"} {
			t.Run(changed+"/"+stage, func(t *testing.T) {
				f := systemtest.New()
				job, err := resources.BindScript(root.Script{Kind: "operation", Name: "job", As: "root",
					Summary: "Example job", Body: "#!/bin/sh\n", Check: "#!/bin/sh\n", Timeout: time.Minute},
					"example", t.Context(), "apply", "", nil)
				if err != nil {
					t.Fatal(err)
				}
				path := paths.Scripts + "/example/job"
				approved, extra := path, path+".check"
				if changed == "body" {
					approved, extra = extra, approved
				}
				f.File(approved, "old", 0, 0755)
				compete := func(at string) {
					if at == stage {
						f.File(extra, "independent", 0, 0755)
					}
				}
				out := &progressWriter{onApply: func() { compete("publication") }}
				group := []root.Component{{Name: "example", Resources: []root.Resource{job}}}
				err = engine.Apply(t.Context(), f, group, output.New(f, out, out, true), func(rows []engine.PendingRow) error {
					if len(rows) != 1 || !rows[0].Replaces || !strings.Contains(rows[0].Message, "Create "+extra) {
						t.Fatal(rows)
					}
					compete("confirmation")
					return nil
				})
				if !errors.Is(err, resources.ErrCreationConflict) || f.Nodes[extra].Data != "independent" {
					t.Fatal(err, f.Nodes[extra], out.String())
				}
				if stage == "confirmation" && f.Nodes[approved].Data != "old" {
					t.Fatal("recheck did not stop the row before publication")
				}
			})
		}
	}
}

func TestApplyRefusesUnplannedCompanionCreation(t *testing.T) {
	for _, stage := range []string{"confirmation", "publication"} {
		t.Run(stage, func(t *testing.T) {
			f := systemtest.New()
			job, err := resources.BindScript(root.Script{Kind: "setup", Name: "job", As: "root",
				Summary: "Example job", Body: "#!/bin/sh\n", Check: "#!/bin/sh\n", Timeout: time.Minute},
				"example", t.Context(), "apply", "", nil)
			if err != nil {
				t.Fatal(err)
			}
			job.BindCalls(f, "dev", &system.Streams{}, true, true)
			path := paths.Scripts + "/example/job"
			f.File(path, job.Body, 0, 0755)
			f.File(path+".check", job.Check, 0, 0755)
			f.Script(root.Result{Code: 1}, path+".check")
			remove := func(at string) {
				if stage == at {
					delete(f.Nodes, path+".check")
				}
			}
			out := &progressWriter{onApply: func() { remove("publication") }}
			group := []root.Component{{Name: "example", Resources: []root.Resource{job}}}
			err = engine.Apply(t.Context(), f, group, output.New(f, out, out, true), func(rows []engine.PendingRow) error {
				if len(rows) != 1 || strings.Contains(rows[0].Message, ".check") {
					t.Fatal(rows)
				}
				remove("confirmation")
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), "Run plan again") || f.Nodes[path+".check"] != nil {
				t.Fatal(err, out.String(), f.Mutations())
			}
		})
	}
}

func TestApplyCannotExpandPackageSelection(t *testing.T) {
	for _, stage := range []string{"confirmation", "publication", "refresh", "shrink", "wrapped", "wrapped-refresh", "wrapped-confirmation"} {
		t.Run(stage, func(t *testing.T) {
			f := systemtest.New()
			f.Package("git", "1")
			f.Package("make", "")
			f.Package("gcc", "")
			item := root.Unless(root.AptPackages("git", "gcc", "make"), func(system.Facts) (string, error) { return "", nil })
			if strings.HasPrefix(stage, "wrapped") {
				item = struct{ root.Resource }{item}
			}
			group := []root.Component{{Name: "example", Resources: []root.Resource{item}}}
			change := func(at string) {
				if at == strings.TrimPrefix(stage, "wrapped-") {
					f.Package("git", "")
				} else if stage == "shrink" && at == "confirmation" {
					f.Package("make", "1")
				}
			}
			f.OnExecute = func(a []string) (system.Result, error) {
				if slices.Equal(a, system.AptUpdate()) {
					change("refresh")
				}
				return system.Result{}, nil
			}
			out := &progressWriter{onApply: func() { change("publication") }}
			err := engine.Apply(t.Context(), f, group, output.New(f, out, out, true), func(rows []engine.PendingRow) error {
				if len(rows) != 1 || !strings.Contains(rows[0].Message, "gcc, make.") {
					t.Fatal(rows)
				}
				change("confirmation")
				return nil
			})
			var installs [][]string
			for _, c := range f.Mutations() {
				if c.Method == "Execute" && slices.Contains(c.Args, "install") {
					installs = append(installs, c.Args)
				}
			}
			if stage == "wrapped" {
				if err != nil || len(installs) != 1 || !slices.Equal(installs[0], system.AptInstall("gcc", "make")) {
					t.Fatal(err, installs)
				}
			} else if stage == "shrink" {
				if err != nil || len(installs) != 1 || !slices.Equal(installs[0], system.AptInstall("gcc")) {
					t.Fatal(err, installs)
				}
			} else if err == nil || !strings.Contains(err.Error(), "plan again") || len(installs) != 0 {
				t.Fatal(err, installs)
			}
		})
	}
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
