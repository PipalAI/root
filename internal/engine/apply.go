package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/PipalAI/pipal-root/internal/apperr"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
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

	pending, err := inspect(system.NewReadOnly(s), components, w, true)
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
	ctx context.Context, s system.System, pending []pendingRow, w output.Writer, logPath string,
) error {
	ro := system.NewReadOnly(s)
	for _, item := range pending {
		if err := ctx.Err(); err != nil {
			return err
		}
		// An earlier resource (or the developer) may have supplied this item.
		r := item.resource
		missing, message, err := resources.Recheck(ctx, r, ro)
		if err != nil {
			return fmt.Errorf("%s: %s %w", r.ID(), message, err)
		}
		if !missing {
			if err := w.Text(row("present", r.ID(), message)); err != nil {
				return err
			}
			continue
		}
		if !item.replaces && resources.Replaces(r, ro) {
			return fmt.Errorf("%s: %w", r.ID(), resources.ErrCreationConflict)
		}
		if err := w.Text("Applying " + r.ID()); err != nil {
			return err
		}
		if err := r.Apply(ctx, s); err != nil {
			if errors.Is(err, resources.ErrCreationConflict) {
				return fmt.Errorf("%s: %w", r.ID(), resources.ErrCreationConflict)
			}
			return fmt.Errorf("%s: %w. See %s", r.ID(), err, logPath)
		}
	}
	return nil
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
			"Another apply or run holds the lock. Wait for it to finish.")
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
