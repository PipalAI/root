package components_test

import (
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestPinnedToolRejectsEmptyLaunchers(t *testing.T) {
	f := systemtest.Ubuntu()
	f.Script(system.Result{Out: "arm64\n"}, "dpkg", "--print-architecture")
	tool := root.PinnedTool(root.Tool{
		Name:  "example",
		AMD64: root.Asset{Launchers: map[string]string{"example": "bin/example"}},
	})
	pending, message, err := tool.Inspect(f)
	if err == nil || err.Error() != "tool example has no launchers for arm64" || pending {
		t.Fatalf("inspection returned pending=%t, message=%q, error=%v", pending, message, err)
	}
}
