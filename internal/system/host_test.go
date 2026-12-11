package system_test

import (
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/PipalAI/pipal-root/internal/system"
)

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
