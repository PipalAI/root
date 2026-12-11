// Package testsupport runs extension tests against Root's in-memory host.
// Use the same component factories in a test as in the custom binary.
package testsupport

import (
	"context"
	"io"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/cli"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

// Fake records host calls while keeping files, accounts and command results in memory.
// Use [New] or [Ubuntu] to initialize a fixture and Mutations to inspect attempted writes.
type Fake = systemtest.Fake

// New returns a Linux fake with an empty root directory and initialized fixture maps.
func New() *Fake {
	return systemtest.New()
}

// Ubuntu returns an Ubuntu 26.04 amd64 fake with root and dev accounts, a minimal
// configuration and scripted system queries.
func Ubuntu() *Fake {
	return systemtest.Ubuntu()
}

// Run invokes the CLI on f with the supplied streams and returns its exit code.
// A test can capture stdout and stderr separately and check the recorded host calls.
//
//	host := testsupport.Ubuntu()
//	var stdout, stderr bytes.Buffer
//	code := testsupport.Run([]string{"version"}, host, nil, &stdout, &stderr, webapp)
//	if code != 0 || len(host.Mutations()) != 0 {
//		t.Fatalf("exit %d, mutations %v, stderr %s", code, host.Mutations(), &stderr)
//	}
func Run(
	args []string, f *Fake, in io.Reader, out, stderr io.Writer,
	extra ...func(root.Config) root.Component,
) int {
	return cli.MainInput(context.Background(), args, f, in, out, stderr, extra...)
}
