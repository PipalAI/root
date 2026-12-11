//go:build linux

package system

import (
	"context"
	"io/fs"
	"os"
	"slices"
	"time"
)

// DevExecute runs a declared vector as the current developer in a separate process group.
func (s realSystem) DevExecute(
	ctx context.Context, u User, a []string, timeout time.Duration,
) (Result, error) {
	argv := DeveloperVector(u, a)
	if argv == nil || s.Euid() != 0 || !s.developer(u) {
		return Result{Code: -1}, fs.ErrPermission
	}
	return execute(ctx, argv, timeout, nil, developerForeground)
}

// BindScript connects a compiled path to the Linux runner. Nil streams select a silent probe.
func (s realSystem) BindScript(
	path, developer string, timeout time.Duration, streams *Streams,
) ScriptCall {
	start := func(ctx context.Context, argv []string) (int, error) {
		return run(ctx, argv, timeout, nil, scriptForeground, streams).Code, nil
	}
	return BindIdentity(s, path, developer, streams != nil, start)
}

// DevQuery checks the current account and inspects its home using GNU coreutils.
func (s realSystem) DevQuery(u User, a ...string) Result {
	if !AllowsDeveloperQuery(u, a) || !s.developer(u) {
		return Result{Code: -1, Err: "developer path or identity unavailable"}
	}
	return s.query(devCommand(u, a))
}

// DevRun checks root and the current developer before running a fixed home operation.
func (s realSystem) DevRun(ctx context.Context, u User, stdin []byte, a ...string) error {
	if !AllowsDeveloperWrite(u, a, stdin) || s.Euid() != 0 || !s.developer(u) {
		return fs.ErrPermission
	}
	_, err := execute(ctx, devCommand(u, a), queryTimeout, stdin, discardOutput)
	return err
}

// CreateAuthorizedKeys seeds the new directory through developer commands.
func (s realSystem) CreateAuthorizedKeys(ctx context.Context, u User, data []byte) error {
	return SeedAuthorizedKeys(ctx, s, u, data)
}

func (s realSystem) developer(u User) bool {
	if !homePath(u, u.Home) || (s.Euid() != 0 && s.Euid() != u.UID) {
		return false
	}
	actual, err := s.LookupUser(u.Name)
	return err == nil && actual == u
}

func devCommand(u User, a []string) []string {
	cmd := slices.Clone(a)
	cmd[0] = "/usr/bin/gnu" + cmd[0]
	if os.Geteuid() == 0 {
		cmd = append([]string{
			"/usr/sbin/runuser", "-u", u.Name, "--", "/usr/bin/gnuenv", "-i",
			"PATH=" + commandPath, "LANG=C.UTF-8", "LC_ALL=C.UTF-8",
			"HOME=" + u.Home, "USER=" + u.Name,
		}, cmd...)
	}
	return cmd
}
