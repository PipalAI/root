package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/PipalAI/root/internal/apperr"
	"github.com/PipalAI/root/internal/output"
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/resources"
	"github.com/PipalAI/root/internal/system"
)

// Apply locks the host, inspects the plan and asks for confirmation before applying changes.
// The caller must first validate the platform, executable and configuration.
func Apply(
	ctx context.Context, s system.System, components []resources.Component,
	w output.Writer, confirm func() error,
) (err error) {
	lock, err := acquireLock(s)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	pending, err := Inspect(system.NewReadOnly(s), components, w)
	if err == nil && len(pending) > 0 {
		err = confirm()
	}
	if err := errors.Join(err, ctx.Err()); err != nil {
		return err
	}
	path, log, err := openLog(s, w, "apply")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	ctx = system.WithCommandLog(ctx, output.CommandLog(log))
	return applyPending(ctx, system.WithQueryLog(s, ctx), pending, w, path)
}

func applyPending(
	ctx context.Context, s system.System, pending []PendingRow, w output.Writer, logPath string,
) (err error) {
	ro := system.NewReadOnly(s)
	defer func() { err = errors.Join(err, w.EndProgress()) }()
	for _, r := range pending {
		if err := ctx.Err(); err != nil {
			return err
		}
		// An earlier resource (or the developer) may have supplied this item.
		result, err := resources.Recheck(ctx, r.Resource, ro)
		if err != nil {
			return fmt.Errorf("%s: %s %w", r.ID(), result.Message, err)
		}
		if !result.Pending {
			label := "present"
			if result.Waiting {
				if err := w.EndProgress(); err != nil {
					return err
				}
				label = "waiting"
			} else if w.Compact {
				continue
			}
			if err := w.Row(label, detail(r.ID(), result.Message)); err != nil {
				return err
			}
			continue
		}
		host := s
		if r.createOnly {
			if !result.CreateOnly {
				return fmt.Errorf("%s: %w", r.ID(), resources.ErrCreationConflict)
			}
			host = createOnly{s}
		}
		// Rechecking and printing progress can both block. File writes have no context.
		script, ok := r.Resource.(*resources.Script)
		if err := errors.Join(w.Applying(r.ID(), ok && script.Kind == "setup"), ctx.Err()); err != nil {
			return err
		}
		if err := r.Apply(ctx, host); err != nil {
			if errors.Is(err, resources.ErrCreationConflict) {
				return fmt.Errorf("%s: %w", r.ID(), resources.ErrCreationConflict)
			}
			return fmt.Errorf("%s: %w. See %s", r.ID(), err, logPath)
		}
	}
	return ctx.Err()
}

// A file can appear after the recheck, before the resource's final inspection.
type createOnly struct{ system.System }

func (s createOnly) WriteFileAtomic(path string, data []byte, mode fs.FileMode, replace bool) error {
	if replace {
		return resources.ErrCreationConflict
	}
	return s.System.WriteFileAtomic(path, data, mode, false)
}

func acquireLock(s system.System) (io.Closer, error) {
	if err := system.TrustedDirectory(s, paths.Logs, true); err != nil {
		return nil, err
	}
	if err := s.MkdirAll(paths.StateDir, 0755); err != nil {
		return nil, err
	}
	lock, err := s.AcquireLock(paths.ApplyLock)
	if errors.Is(err, system.ErrLocked) {
		return nil, apperr.New(apperr.Locked,
			"Another apply, upgrade or run holds the lock. Wait for it to finish.")
	}
	return lock, err
}

func openLog(s system.System, w output.Writer, kind string) (string, io.WriteCloser, error) {
	if err := s.MkdirAll(paths.Logs, 0755); err != nil {
		return "", nil, err
	}
	stamp := s.Now().UTC().Format("20060102T150405Z")
	path := filepath.Join(paths.Logs, kind+"-"+stamp+"-"+system.RunID()+".log")
	log, err := s.NewLog(path)
	if err != nil {
		return "", nil, err
	}
	if err := w.Text("Command log: " + path); err != nil {
		return "", nil, errors.Join(err, log.Close())
	}
	return path, log, nil
}
