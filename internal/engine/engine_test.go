package engine_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/engine"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

// A create-only resource whose entire state is the live file.
type file struct {
	name        string
	onApply     func(system.System) error
	failInspect bool
}

func (f *file) ID() string { return "example/file:" + f.name }
func (f *file) Inspect(s system.Facts) (bool, string, error) {
	if _, ok := s.(system.System); ok {
		return false, "", errors.New("inspection received mutation methods")
	}
	if f.failInspect {
		return false, "check the input", fs.ErrPermission
	}
	_, err := s.Lstat("/example/" + f.name)
	if errors.Is(err, fs.ErrNotExist) {
		return true, "create the missing file", nil
	}
	return false, "preserve existing contents", err
}
func (f *file) Apply(_ context.Context, s system.System) error {
	if f.onApply != nil {
		return f.onApply(s)
	}
	return s.WriteFileAtomic("/example/"+f.name, []byte("new"), 0644, false)
}

func TestApplyFailureAndRetryFromLiveState(t *testing.T) {
	s := systemtest.Workbench()
	s.Dir("/example", 0, 0755)
	a, b, c := &file{name: "a"}, &file{name: "b"}, &file{name: "c"}
	group := []resources.Component{{Name: "fixture", Resources: []resources.Resource{a, b, c}}}
	var out bytes.Buffer
	w := output.New(s, &out, &out, true)
	yes := func() error { return nil }
	s.Errors["WriteFileAtomic /example/b"] = fs.ErrPermission
	err := engine.Apply(context.Background(), s, group, w, yes)
	if err == nil || !strings.Contains(err.Error(), b.ID()) || s.Nodes["/example/a"] == nil || s.Nodes["/example/b"] != nil || s.Nodes["/example/c"] != nil {
		t.Fatal(err, out.String())
	}
	if !strings.Contains(err.Error(), "/logs/apply-") {
		t.Fatal("missing log location", err)
	}
	delete(s.Errors, "WriteFileAtomic /example/b")
	s.File("/example/a", "changed since first apply", 0, 0644)
	s.Calls = nil
	if err := engine.Apply(context.Background(), s, group, w, yes); err != nil {
		t.Fatal(err)
	}
	var writes []string
	for _, call := range s.Calls {
		if call.Method == "WriteFileAtomic" {
			writes = append(writes, call.Args[0])
		}
	}
	if !slices.Equal(writes, []string{"/example/b", "/example/c"}) || s.Nodes["/example/a"].Data != "changed since first apply" {
		t.Fatal(writes)
	}
}

func TestApplyRechecksApprovedItemsAndStopsOnInspectionFailure(t *testing.T) {
	s := systemtest.Workbench()
	s.Dir("/example", 0, 0755)
	described := &file{name: "later"}
	first := &file{name: "first", onApply: func(s system.System) error {
		return s.WriteFileAtomic("/example/later", []byte("supplied independently"), 0644, false)
	}}
	group := []resources.Component{{Name: "one", Resources: []resources.Resource{first}}, {Name: "two", Resources: []resources.Resource{described}}}
	var out bytes.Buffer
	w := output.New(s, &out, &out, true)
	called := false
	if err := engine.Apply(context.Background(), s, group, w, func() error { called = true; return nil }); err != nil || !called {
		t.Fatal(err)
	}
	if s.Nodes["/example/later"].Data != "supplied independently" || strings.Contains(out.String(), "Applying "+described.ID()) {
		t.Fatal(out.String())
	}
	called = false
	s.Calls = nil
	described.failInspect = true
	err := engine.Apply(context.Background(), s, group, w, func() error { called = true; return nil })
	if err == nil || !strings.Contains(err.Error(), described.ID()) || !strings.Contains(out.String(), "check the input") || called {
		t.Fatal(err, out.String())
	}
	for _, call := range s.Calls {
		if call.Method == "NewLog" || call.Method == "WriteFileAtomic" {
			t.Fatal("continued after failed inspection", call)
		}
	}
}
