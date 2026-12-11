package resources

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/system"
)

// ErrCreationConflict reports a planned creation that now needs replacement.
var ErrCreationConflict = errors.New("a file now exists where the plan showed a creation. Run plan again.")

// RootFile publishes a root-owned file under trusted directories. By default the parent
// must exist and an occupied path is preserved.
type RootFile struct {
	// Path is the clean absolute destination.
	Path string
	// Content holds the exact bytes to publish.
	Content string
	// Mode defaults to 0644 and may use any bits in 0755.
	Mode fs.FileMode
	// Replace allows missing parents to be created and eligible files to be updated.
	// An eligible file is regular, owned by root:root, and has a single link.
	Replace bool
	// Then lists the root commands to run in order after a successful write.
	Then [][]string
}

// ID identifies the file by its destination.
func (r RootFile) ID() string { return "root-file:" + r.Path }

// Vectors declares the follow-up commands for root execution.
func (r RootFile) Vectors() ([][]string, [][]string) { return r.Then, nil }

// Inspect reports absent files and eligible replacements as pending. The plan explains
// whether an existing entry matches or will be left alone.
func (r RootFile) Inspect(f system.Facts) (bool, string, error) {
	state, detail, err := r.inspect(f)
	return state == absent || state == drift, detail, err
}

// SkipIfOccupied reports whether the file is present and gives a skip reason for a foreign entry.
func (r RootFile) SkipIfOccupied(f system.Facts) (present bool, reason string, err error) {
	state, _, err := r.inspect(f)
	tooLarge := errors.Is(err, system.ErrInspectionLimit) && len(r.Content) <= system.InspectionLimit
	if state == occupied || tooLarge {
		return true, r.Path + " is occupied; left unchanged. Skipping dependent resources.", nil
	}
	return err == nil && state != absent, "", err
}

// Apply publishes the file and runs its follow-ups. Replacement requires a fresh
// inspection so a matching or ineligible file can be skipped.
func (r RootFile) Apply(ctx context.Context, s system.System) error {
	state := absent
	if r.Replace {
		var err error
		if state, _, err = r.inspect(s); err != nil || state != absent && state != drift {
			return err
		}
	}
	return r.publish(ctx, s, state)
}

func (r RootFile) mode() fs.FileMode { return cmp.Or(r.Mode, 0644) }

func (r RootFile) change(action string) string {
	msg := fmt.Sprintf("%s %s (root:root %04o)", action, r.Path, r.mode())
	for _, a := range r.Then {
		if r.Replace {
			msg += ", then run " + output.QuoteCommand(a)
		} else {
			msg += ", then run " + strings.Join(a, " ")
		}
	}
	return msg + "."
}

type fileMatch uint8

const (
	exact fileMatch = iota
	absent
	drift
	occupied
)

func (r RootFile) inspect(f system.Facts) (fileMatch, string, error) {
	if !filepath.IsAbs(r.Path) || filepath.Clean(r.Path) != r.Path ||
		r.Path == "/" || r.mode()&^0755 != 0 {
		return exact, r.Path, fs.ErrInvalid
	}
	if r.Replace && len(r.Content) > system.InspectionLimit {
		return exact, r.Path, errors.New("desired file exceeds inspection limit")
	}
	if err := system.TrustedDirectory(f, filepath.Dir(r.Path), r.Replace); err != nil {
		return exact, r.Path, err
	}
	info, err := f.Lstat(r.Path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return absent, r.change("Create"), nil
	case err != nil:
		return exact, r.Path, err
	case info.RootOwnedFile() && (r.Replace || info.Mode.Perm()&0022 == 0):
		if r.Replace && info.Mode != r.mode() {
			return drift, r.change("Replace"), nil
		}
		data, err := f.ReadFile(r.Path)
		if r.Replace && errors.Is(err, system.ErrInspectionLimit) {
			return drift, r.change("Replace"), nil
		}
		if err != nil || string(data) == r.Content {
			return exact, r.Path + " is present.", err
		}
		if r.Replace {
			return drift, r.change("Replace"), nil
		}
	}
	return occupied, r.Path + " is occupied; left unchanged.", nil
}

func (r RootFile) publish(ctx context.Context, s system.System, state fileMatch) error {
	if dir := filepath.Dir(r.Path); r.Replace && dir != "/" {
		if err := s.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	if err := s.WriteFileAtomic(r.Path, []byte(r.Content), r.mode(), state == drift); err != nil {
		if state == absent && errors.Is(err, fs.ErrExist) {
			return ErrCreationConflict
		}
		return err
	}
	for i, argv := range r.Then {
		step := "follow-up"
		if len(argv) != 0 && !r.Replace {
			step = argv[0]
		}
		if err := Command(ctx, s, time.Minute, step, argv); err != nil {
			if !r.Replace && len(r.Then) == 1 {
				return fmt.Errorf("%s is in place, but %w. Run %s as root by hand",
					r.Path, err, strings.Join(argv, " "))
			}
			var remaining []string
			for _, followUp := range r.Then[i:] {
				remaining = append(remaining, output.QuoteCommand(followUp))
			}
			return fmt.Errorf("%s is in place, but %w. Run these remaining vectors as root in order: [%s]",
				r.Path, err, strings.Join(remaining, " "))
		}
	}
	return nil
}
