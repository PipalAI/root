package root_test

import (
	"embed"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/testsupport"
)

//go:embed go.mod
var files embed.FS

func TestEmbeddedText(t *testing.T) {
	text := root.EmbeddedText(files)
	if got := text("go.mod"); !strings.HasPrefix(got, "module github.com/PipalAI/pipal-root\n") {
		t.Fatalf("unexpected embedded text %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("missing script did not fail at declaration")
		}
	}()
	text("missing")
}

func TestNeedsRoot(t *testing.T) {
	host := testsupport.Ubuntu()
	const path = "/etc/webapp.conf"
	host.File(path, "old", 0, 0600)
	file := root.Unless(root.OwnedFile(path, "new", 0600), root.NeedsRoot)
	host.UID = 1000
	host.Calls = nil
	pending, msg, err := file.Inspect(host)
	if pending || err != nil || !strings.Contains(msg, "Check as root") ||
		len(host.Calls) != 1 || host.Calls[0].Method != "Euid" {
		t.Fatalf("developer inspection = %v %q %v, calls %v", pending, msg, err, host.Calls)
	}
	host.UID = 0
	if pending, msg, err := file.Inspect(host); !pending || err != nil || !strings.Contains(msg, "Replace") {
		t.Fatalf("root inspection = %v %q %v", pending, msg, err)
	}
	if calls := host.Mutations(); len(calls) != 0 {
		t.Fatalf("inspection mutated host: %v", calls)
	}
}
