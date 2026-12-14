package system_test

import (
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/internal/system"
	"github.com/PipalAI/root/testsupport"
)

func TestMachineFixturePreservesSignalHandlers(t *testing.T) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGHUP, syscall.SIGPIPE)
	defer signal.Stop(ch)
	host := testsupport.Workbench()
	host.ClaimMachine("server", strings.Repeat("1", 32))
	extra := func(root.Config) root.Component { return root.Component{Name: "demo"} }
	if code := testsupport.RunForMachine("server", []string{"status"}, host, nil, io.Discard, io.Discard, extra); code != 0 {
		t.Fatal(code)
	}
	if signal.Ignored(syscall.SIGHUP) || signal.Ignored(syscall.SIGPIPE) {
		t.Fatal("fake inspection changed the test process's signal handlers")
	}
}

// A dropped SSH session sends SIGHUP. Under the apply context it must neither
// cancel Root nor kill the command Root is running.
func TestInterruptContextSurvivesHangup(t *testing.T) {
	ctx, stop := system.InterruptContext()
	defer stop()
	out, err := exec.Command("sh", "-c", "kill -HUP $$; echo alive").Output()
	if err != nil || string(out) != "alive\n" {
		t.Fatalf("child did not survive SIGHUP: %q, %v", out, err)
	}
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGPIPE} {
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-ctx.Done():
		t.Fatal("SIGHUP or SIGPIPE cancelled apply")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestInterruptContextCancelsOnInterruptAndTerminate(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		ctx, stop := system.InterruptContext()
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			t.Fatalf("%v did not cancel apply", sig)
		}
		stop()
	}
}
