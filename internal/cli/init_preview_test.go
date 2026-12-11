package cli_test

import (
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/apperr"
	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestInitPreviewRefusesRedactedConfiguration(t *testing.T) {
	f := systemtest.Ubuntu()
	delete(f.Nodes, paths.Config)
	// This synthetic account name matches the output filter.
	name := "dev-sk-" + strings.Repeat("x", 16)
	code, out, stderr := run(f, "init", "--print", "--developer", name)
	if code != apperr.Invalid || out != "" ||
		stderr != "pipal-root: Cannot print the starter configuration without redacting it.\n" {
		t.Fatalf("preview returned %d, stdout length %d, stderr %q", code, len(out), stderr)
	}
	if writes := f.Mutations(); len(writes) != 0 {
		t.Fatalf("preview made %d writes", len(writes))
	}

	code, _, stderr = run(f, "init", "--developer", name)
	if code != 0 || stderr != "" {
		t.Fatalf("init exited %d: %s", code, stderr)
	}
	cfg, err := config.Parse([]byte(f.Nodes[paths.Config].Data))
	if err != nil || cfg.Developer != name {
		t.Fatal("init did not store the requested account in a usable configuration")
	}
}

func TestInitPreviewMatchesWrittenConfiguration(t *testing.T) {
	f := systemtest.Ubuntu()
	delete(f.Nodes, paths.Config)
	code, preview, stderr := run(f, "init", "--print", "--developer", "dev")
	if code != 0 || stderr != "" || len(f.Mutations()) != 0 {
		t.Fatalf("preview exited %d with %d writes: %s", code, len(f.Mutations()), stderr)
	}
	code, _, stderr = run(f, "init", "--developer", "dev")
	if code != 0 || stderr != "" {
		t.Fatalf("init exited %d: %s", code, stderr)
	}
	if f.Nodes[paths.Config].Data != preview {
		t.Fatal("preview bytes differ from the written starter")
	}
}
