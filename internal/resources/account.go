package resources

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/PipalAI/root/internal/config"
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/system"
)

// Account preserves an existing regular developer account or creates one when configured.
type Account struct {
	// Config supplies the developer name and permission to create the account.
	Config config.Config
	// SeedDigest binds the plan to the eligible key bytes without printing them.
	SeedDigest *[sha256.Size]byte
}

// ID identifies the configured developer account.
func (a Account) ID() string { return "account/user-account:" + a.Config.Developer }

// Inspect describes account creation, initial key seeding, or the existing account to preserve.
func (a *Account) Inspect(s system.Facts) (bool, string, error) {
	u, missing, err := a.inspectAccount(s)
	if err != nil {
		return false, "", err
	}
	if !missing {
		summary := fmt.Sprintf("Preserve the existing developer account %s.", u.Name)
		r := s.DevQuery(u, "test", "-s", paths.AuthorizedKeys(u.Home))
		switch {
		case r.Code == 0:
			return false, summary, nil
		case r.Code == 1 && r.Err == "":
			return false, summary + " The default authorized_keys is missing or empty. " +
				addDefaultKey(u.Name), nil
		default:
			return false, summary + " Cannot inspect the default authorized_keys as the developer. " +
				manualSSH(u.Name), nil
		}
	}
	seed := rootKeys(s)
	if a.SeedDigest == nil {
		a.SeedDigest = new(sha256.Sum256(seed.data))
	}
	return true, fmt.Sprintf(
		"Create %s with a private primary group, a locked password and /bin/bash. %s",
		a.Config.Developer, seed.summary(a.Config.Developer)), nil
}

// Apply creates a missing account and seeds qualifying keys only during that creation.
func (a Account) Apply(ctx context.Context, s system.System) error {
	_, missing, err := a.inspectAccount(s)
	if err != nil || !missing {
		return err
	}
	seed := rootKeys(s)
	if a.SeedDigest == nil || *a.SeedDigest != sha256.Sum256(seed.data) {
		return errors.New("initial SSH keys changed. Run plan again")
	}
	name := a.Config.Developer
	argv := []string{
		"useradd", "--create-home", "--home-dir", a.home(), "--shell", "/bin/bash",
		"--user-group", "--groups", "", "--", name,
	}
	if err := Command(ctx, s, time.Minute, "useradd", argv); err != nil {
		return err
	}
	if len(seed.data) == 0 {
		return nil
	}
	u, err := s.LookupUser(name)
	if err != nil || u.Name != name || u.UID < 1000 || u.Home != a.home() || u.Shell != "/bin/bash" {
		return errors.New("useradd succeeded but the new account could not be verified. " + manualSSH(name))
	}
	if err := s.CreateAuthorizedKeys(ctx, u, seed.data); err != nil {
		return errors.New("the account was created but its initial SSH keys could not be written. " +
			addDefaultKey(name))
	}
	return nil
}

func (a Account) home() string { return filepath.Join(paths.HomeBase, a.Config.Developer) }

func (a Account) inspectAccount(s system.Facts) (system.User, bool, error) {
	name := a.Config.Developer
	if err := config.DeveloperName(name); err != nil {
		return system.User{}, false, err
	}
	u, err := s.LookupUser(name)
	switch {
	case err == nil:
		if u.Name != name || u.UID < 1000 {
			return u, false, errors.New("choose a regular developer account with UID 1000 or higher")
		}
		return u, false, nil
	case !errors.Is(err, fs.ErrNotExist):
		return u, false, errors.New("cannot inspect the developer account. Check the account database")
	case !a.Config.CreateDeveloper:
		return u, false, fmt.Errorf(
			"developer account %s is missing. Create it or enable machine.create_developer", name)
	}
	err = a.CheckNewHome(s)
	return u, err == nil, err
}

// CheckNewHome checks the destination before creating a missing developer.
func (a Account) CheckNewHome(s system.Facts) error {
	if err := system.TrustedSearchPath(s, paths.HomeBase, false); err != nil {
		return errors.New("verify that /home is a trusted, root-owned directory the new developer can enter")
	}
	if _, err := s.Lstat(a.home()); !errors.Is(err, fs.ErrNotExist) {
		return errors.New("the proposed home is occupied or unreadable. Choose an unused account and home")
	}
	return nil
}

func manualSSH(name string) string {
	return fmt.Sprintf("Check the developer's effective SSH key source. "+
		"Add the intended public key there as %s and test a second SSH login.", name)
}

func addDefaultKey(name string) string {
	return fmt.Sprintf(`For the default key file, replace /path/to/key.pub and run:
  sudo -u %s -H -- /bin/sh -c 'umask 077 && mkdir -p -- "$HOME/.ssh" && cat >> "$HOME/.ssh/authorized_keys"' < /path/to/key.pub
For a custom SSH key source, add the key to the effective file as %s. Test a second SSH login.`, name, name)
}
