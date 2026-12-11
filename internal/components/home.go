package components

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
)

// DeveloperItem declares a path relative to the developer's home. A nil content pointer
// requests a directory. A non-nil pointer supplies the bytes for a new file.
func DeveloperItem(id, dev, path string, content *string) resources.Resource {
	r := homeItem{developer: dev, path: path}
	if content != nil {
		r.kind, r.seed = homeFile, *content
	}
	return resources.WithID(r, id)
}

//go:embed all:lazyvim
var lazyvimStarter embed.FS

type homeKind uint8

const (
	homeDirectory homeKind = iota
	homeFile
	homeStarter
	homePATH
)

type homeItem struct {
	developer string
	path      string
	kind      homeKind
	seed      string
	detail    string
}

// ID identifies a stock developer-home item by its relative path.
func (r homeItem) ID() string { return "workbench/home:" + r.path }

// Inspect checks the path as the developer, or describes it provisionally for a missing account.
func (r homeItem) Inspect(f system.Facts) (bool, string, error) {
	user, err := f.LookupUser(r.developer)
	if errors.Is(err, fs.ErrNotExist) {
		return true, r.pendingAccount(), nil
	}
	if err != nil {
		return false, "", errors.New("cannot look up the developer account")
	}
	state, err := r.inspect(f, user)
	return state.action != keep, state.message, err
}

// Apply creates the item or publishes the opted-in Bash PATH edit as the developer.
func (r homeItem) Apply(ctx context.Context, s system.System) error {
	user, err := s.LookupUser(r.developer)
	if err != nil {
		return errors.New("cannot look up the developer account")
	}
	state, err := r.inspect(s, user)
	if err != nil || state.action == keep {
		return err
	}
	target := filepath.Join(user.Home, r.path)
	switch r.kind {
	case homeDirectory:
		return s.DevRun(ctx, user, nil, "mkdir", "-p", "--", target)
	case homeFile:
		if parent := filepath.Dir(target); parent != user.Home {
			if err := s.DevRun(ctx, user, nil, "mkdir", "-p", "--", parent); err != nil {
				return err
			}
		}
		return writeNewDeveloperFile(ctx, s, user, target, []byte(r.seed))
	case homeStarter:
		return seedLazyVim(ctx, s, user, target)
	case homePATH:
		if state.action == create {
			return writeNewDeveloperFile(ctx, s, user, target, []byte(pathBlock))
		}
		return r.editPATH(ctx, s, user, target, state.content)
	}
	return errors.New("unknown developer resource")
}

type homeAction uint8

const (
	keep homeAction = iota
	create
	prepend
)

type homeState struct {
	action  homeAction
	content string
	message string
}

func (r homeItem) createMessage() string { return "Create ~/" + r.path + r.detail }

// pendingAccount describes the item while the account is absent. useradd copies
// /etc/skel/.bashrc, so apply then rewrites that file rather than creating it.
func (r homeItem) pendingAccount() string {
	if r.kind == homePATH {
		return "Add the PATH block to ~/" + r.path + " after the developer account exists. " +
			"An existing file is rewritten with mode 0600.\n" + pathBlock
	}
	return r.createMessage() + " after the developer account exists."
}

func (r homeItem) inspect(f system.Facts, user system.User) (homeState, error) {
	if !filepath.IsLocal(r.path) || filepath.Clean(r.path) != r.path || r.path == "." ||
		user.UID <= 0 || !filepath.IsAbs(user.Home) ||
		filepath.Clean(user.Home) != user.Home || user.Home == "/" {
		return homeState{}, errors.New("cannot establish a safe developer home")
	}
	target := user.Home
	for _, part := range strings.Split(r.path, "/") {
		if linked, err := developerTest(f, user, "-L", target); err != nil {
			return homeState{}, r.pathError()
		} else if linked {
			return r.unsafeParent()
		}
		dir, err := developerTest(f, user, "-d", target)
		if err != nil {
			return homeState{}, r.pathError()
		}
		if !dir {
			occupied, err := developerTest(f, user, "-e", target)
			if err != nil {
				return homeState{}, r.pathError()
			}
			if occupied || target == user.Home {
				return r.unsafeParent()
			}
			return r.create()
		}
		if ok, err := developerTest(f, user, "-x", target); err != nil || !ok {
			return homeState{}, r.pathError()
		}
		target = filepath.Join(target, part)
	}
	if r.kind == homePATH {
		return r.inspectPATH(f, user, target)
	}
	exists, err := developerOccupied(f, user, target)
	if err != nil {
		return homeState{}, r.pathError()
	}
	if exists {
		return homeState{message: "~/" + r.path + " is present; left unchanged."}, nil
	}
	return r.create()
}

func (r homeItem) create() (homeState, error) {
	return homeState{action: create, message: r.createMessage() + "."}, nil
}

func (r homeItem) unsafeParent() (homeState, error) {
	if r.kind == homePATH {
		return homeState{}, r.pathError()
	}
	return homeState{message: "~/" + r.path +
		" left unchanged because a parent is not a real directory."}, nil
}

func developerTest(f system.Facts, user system.User, flag, target string) (bool, error) {
	result := f.DevQuery(user, "test", flag, target)
	if result.Code == 0 {
		return true, nil
	}
	if result.Code == 1 && result.Err == "" {
		return false, nil
	}
	return false, errors.New("developer test failed")
}

func developerOccupied(f system.Facts, user system.User, target string) (bool, error) {
	if linked, err := developerTest(f, user, "-L", target); linked || err != nil {
		return linked, err
	}
	return developerTest(f, user, "-e", target)
}

func (r homeItem) pathError() error {
	if r.kind == homePATH {
		return errors.New("cannot safely edit ~/.bashrc. As the developer, " +
			"add these lines at the top of your Bash startup file:\n" + pathBlock)
	}
	return fmt.Errorf("cannot inspect ~/%s as the developer", r.path)
}

func writeNewDeveloperFile(
	ctx context.Context, s system.System, user system.User, target string, content []byte,
) error {
	return s.DevRun(ctx, user, content, "dd", "of="+target, "conv=excl", "status=none")
}

func seedLazyVim(ctx context.Context, s system.System, user system.User, target string) error {
	return fs.WalkDir(lazyvimStarter, "lazyvim", func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, "lazyvim"), "/")
		dest := filepath.Join(target, rel)
		if entry.IsDir() {
			return s.DevRun(ctx, user, nil, "mkdir", "-p", "--", dest)
		}
		data, err := lazyvimStarter.ReadFile(p)
		if err != nil {
			return err
		}
		return writeNewDeveloperFile(ctx, s, user, dest, data)
	})
}
