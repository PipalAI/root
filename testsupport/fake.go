// Package testsupport runs extension tests against Root's in-memory host.
// Use the same component factories in a test as in the custom binary.
package testsupport

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/internal/cli"
	"github.com/PipalAI/root/internal/system/systemtest"
)

// Fake records host calls while keeping files, accounts and command results in memory.
// Use [New], [Ubuntu] or [Workbench] to initialize a fixture and Mutations to inspect attempted writes.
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

// Workbench returns an [Ubuntu] fake with no pending changes under its minimal
// configuration. Existing launchers and home entries let tests focus on extensions.
func Workbench() *Fake {
	f := systemtest.Workbench()
	for _, name := range []string{"mise", "tree-sitter", "gh", "hc"} {
		f.File("/usr/local/bin/"+name, "", 0, 0755)
	}
	for _, dir := range []string{"projects", ".local/bin", ".config", ".config/nvim"} {
		f.Dir("/home/dev/"+dir, 1000, 0755)
	}
	f.File("/home/dev/.config/mise/config.toml", "", 1000, 0644)
	return f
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
	return cli.RunContext(context.Background(), nil, args, f, in, out, stderr, extra...)
}

// RunForMachine exercises the same claim checks as root.MainForMachine.
func RunForMachine(
	name string, args []string, f *Fake, in io.Reader, out, stderr io.Writer,
	extra ...func(root.Config) root.Component,
) int {
	return cli.RunContext(context.Background(), &name, args, f, in, out, stderr, extra...)
}

// InstalledFiles lists final path, UID:GID, mode and SHA-256 in write order.
// Call after a successful fake apply with synthetic inputs and a fresh call log.
func InstalledFiles(f *Fake) []string {
	var files []string
	for _, c := range f.Calls {
		var path string
		switch {
		case c.Method == "WriteFileAtomic":
			path = c.Args[0]
		case c.Method == "DevRun" && c.Args[0] == "dd":
			path = strings.TrimPrefix(c.Args[1], "of=")
		case c.Method == "DevRun" && c.Args[0] == "mv":
			path = c.Args[len(c.Args)-1]
		default:
			continue
		}
		if n := f.Nodes[path]; n != nil && n.Mode.IsRegular() {
			files = append(files, fmt.Sprintf("%s %d:%d %04o %x", path, n.UID, n.GID, n.Mode, sha256.Sum256([]byte(n.Data))))
		}
	}
	return files
}
