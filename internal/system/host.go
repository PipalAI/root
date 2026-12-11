package system

import (
	"context"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

// InterruptContext cancels on SIGINT and SIGTERM. A hangup must not kill a running
// command, so SIGHUP and SIGPIPE are ignored here and in every command started later.
func InterruptContext() (context.Context, context.CancelFunc) {
	signal.Ignore(syscall.SIGHUP, syscall.SIGPIPE)
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

type host struct{}

// OS returns the platform of the running binary.
func (host) OS() string { return runtime.GOOS }

// Now reads the local clock.
func (host) Now() time.Time { return time.Now() }

// Euid reads the effective user ID of the process.
func (host) Euid() int { return os.Geteuid() }

// Getenv looks up a variable in the process environment.
func (host) Getenv(key string) (string, bool) { return os.LookupEnv(key) }

// IsTerminal checks the file descriptor underlying w.
func (host) IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && terminal(f)
}
