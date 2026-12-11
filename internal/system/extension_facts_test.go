package system_test

import (
	"slices"
	"testing"

	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestExtensionQueryThroughReadOnlyFake(t *testing.T) {
	query := []string{"/usr/bin/systemctl", "show", "--property=LoadState", "webapp.service"}
	execute := []string{"/usr/bin/systemctl", "is-active", "webapp.service"}
	system.SetCommands(
		func(a []string) bool { return slices.Equal(a, query) },
		func(a []string) bool { return slices.Equal(a, execute) },
		nil,
	)
	t.Cleanup(func() { system.SetCommands(nil, nil, nil) })
	f := systemtest.New()
	f.Script(system.Result{Out: "ready"}, query...)
	ro := system.NewReadOnly(f)
	if _, ok := ro.(system.System); ok {
		t.Fatal("read-only facts expose execute")
	}
	if r := ro.Query(query...); r.Code != 0 || r.Out != "ready" {
		t.Fatal(r)
	}
	if r := ro.Query(execute...); r.Code != -1 || r.Err != system.ErrReadOnly.Error() {
		t.Fatal(r)
	}
	if len(f.Calls) != 1 || f.Calls[0].Method != "Query" || len(f.Mutations()) != 0 {
		t.Fatal(f.Calls)
	}
}
