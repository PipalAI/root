//go:build !linux

package system

import (
	"context"
	"io"
	"io/fs"
	"time"
)

// New returns local process facts on platforms without a Linux host implementation.
// Filesystem, account and command operations report ErrUnsupported.
func New() System { return unsupported{} }

type unsupported struct{ host }

// ReadFile returns ErrUnsupported for file reads.
func (unsupported) ReadFile(string) ([]byte, error) { return nil, ErrUnsupported }

// Stat returns ErrUnsupported for file metadata.
func (unsupported) Stat(string) (File, error) { return File{}, ErrUnsupported }

// Lstat returns ErrUnsupported for entry metadata.
func (unsupported) Lstat(string) (File, error) { return File{}, ErrUnsupported }

// Readlink returns ErrUnsupported for symlink targets.
func (unsupported) Readlink(string) (string, error) { return "", ErrUnsupported }

// Resolve returns ErrUnsupported for path resolution.
func (unsupported) Resolve(string) (string, error) { return "", ErrUnsupported }

// Executable returns ErrUnsupported for executable verification.
func (unsupported) Executable() (string, error) { return "", ErrUnsupported }

// LookupUser returns ErrUnsupported for account names.
func (unsupported) LookupUser(string) (User, error) { return User{}, ErrUnsupported }

// LookupUID returns ErrUnsupported for numeric user IDs.
func (unsupported) LookupUID(int) (User, error) { return User{}, ErrUnsupported }

// Users returns ErrUnsupported for account enumeration.
func (unsupported) Users() ([]User, error) { return nil, ErrUnsupported }

// DiskUsage returns ErrUnsupported for filesystem capacity.
func (unsupported) DiskUsage(string) (uint64, error) { return 0, ErrUnsupported }

// Query reports the unsupported platform in the command inspection result.
func (unsupported) Query(...string) Result { return Result{Code: -1, Err: ErrUnsupported.Error()} }

// DevQuery reports the unsupported platform in the developer inspection result.
func (s unsupported) DevQuery(User, ...string) Result { return s.Query() }

// ExecuteContext returns ErrUnsupported for root commands.
func (unsupported) ExecuteContext(context.Context, []string, time.Duration) (Result, error) {
	return Result{Code: -1}, ErrUnsupported
}

// AcquireLock returns ErrUnsupported for locking.
func (unsupported) AcquireLock(string) (io.Closer, error) { return nil, ErrUnsupported }

// NewLog returns ErrUnsupported for log creation.
func (unsupported) NewLog(string) (io.WriteCloser, error) { return nil, ErrUnsupported }

// WriteFileAtomic returns ErrUnsupported for file publication.
func (unsupported) WriteFileAtomic(string, []byte, fs.FileMode, bool) error {
	return ErrUnsupported
}

// SymlinkAtomic returns ErrUnsupported for symlink creation.
func (unsupported) SymlinkAtomic(string, string, bool) error { return ErrUnsupported }

// MkdirAll returns ErrUnsupported for directory creation.
func (unsupported) MkdirAll(string, fs.FileMode) error { return ErrUnsupported }

// CreateAuthorizedKeys returns ErrUnsupported for key seeding.
func (unsupported) CreateAuthorizedKeys(context.Context, User, []byte) error {
	return ErrUnsupported
}

// DevRun returns ErrUnsupported for developer home operations.
func (unsupported) DevRun(context.Context, User, []byte, ...string) error { return ErrUnsupported }

// DevExecute returns ErrUnsupported for developer commands.
func (unsupported) DevExecute(context.Context, User, []string, time.Duration) (Result, error) {
	return Result{Code: -1}, ErrUnsupported
}

// InstallTool returns ErrUnsupported for tool installation.
func (unsupported) InstallTool(context.Context, Tool) error { return ErrUnsupported }
