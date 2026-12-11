package cli_test

import (
	"bytes"
	"context"
	"io"
	"slices"
	"testing"

	"github.com/PipalAI/pipal-root/internal/cli"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestConfirmationLeavesSetupInput(t *testing.T) {
	f := systemtest.Workbench()
	f.Terminal = true
	f.Script(system.Result{Code: 1}, jobPath+".check")
	const payload = "setup input\x00\xff\nnext line\n"
	in := bytes.NewBufferString(" Yes \r\n" + payload)
	var received []byte
	capture := func(_ context.Context, argv []string, streams *system.Streams) (system.Result, error) {
		if !slices.Equal(argv, []string{jobPath}) || streams == nil || streams.In != in {
			t.Fatal("expected the setup action with the original input stream")
		}
		f.Script(system.Result{}, jobPath+".check")
		var err error
		received, err = io.ReadAll(streams.In)
		return system.Result{}, err
	}
	host := streamHost{f, capture}
	var stderr bytes.Buffer
	code := cli.MainInput(context.Background(), []string{"apply"}, host, in, io.Discard, &stderr,
		component(job("setup")))
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("apply exited %d: %s", code, &stderr)
	}
	if string(received) != payload {
		t.Errorf("setup received %q, want the bytes after confirmation %q", received, payload)
	}
}
