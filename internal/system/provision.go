package system

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

// PackageFormat requests the package name, three status columns and version from dpkg-query.
const PackageFormat = "${Package}\t${db:Status-Abbrev}\t${Version}\n"

// ValidTarget reports whether path is absolute, lexically clean and strictly below /.
func ValidTarget(path string) bool {
	return filepath.IsAbs(path) && path != "/" && filepath.Clean(path) == path
}

// CheckWrite requires root, a clean absolute destination and trusted parent directories.
func CheckWrite(s Facts, path string, missingParents bool) error {
	if !ValidTarget(path) || s.Euid() != 0 {
		return fs.ErrPermission
	}
	return TrustedDirectory(s, filepath.Dir(path), missingParents)
}

// TrustedDirectory checks canonical absolute directory components. Missing trailing
// components may be created below the last verified root-only parent.
func TrustedDirectory(s Facts, path string, allowMissing bool) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fs.ErrInvalid
	}
	for _, p := range PathChain(path) {
		f, err := s.Lstat(p)
		if allowMissing && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !f.Mode.IsDir() || f.UID != 0 || f.Mode.Perm()&0022 != 0 {
			return fmt.Errorf("unsafe directory %s", p)
		}
	}
	return nil
}

// PackageStatus reports whether pkg is installed.
// It returns an error for an ambiguous response or an incomplete package state.
func PackageStatus(s Facts, pkg string) (bool, error) {
	r := s.Query("dpkg-query", "-W", "-f", PackageFormat, pkg)
	diagnostic := strings.TrimPrefix(strings.TrimSpace(r.Err), "dpkg-query: ")
	if r.Code == 1 && diagnostic == "no packages found matching "+pkg {
		return false, nil
	}
	fields := strings.Split(strings.TrimSuffix(r.Out, "\n"), "\t")
	base, _, _ := strings.Cut(pkg, ":")
	if r.Code != 0 || len(fields) != 3 ||
		(fields[0] != pkg && fields[0] != base) || len(fields[1]) != 3 {
		return false, errors.New("cannot establish installed state for " + pkg)
	}
	state, problem := fields[1][1], fields[1][2]
	if state == 'i' && problem == ' ' && fields[2] != "" {
		return true, nil
	}
	if problem == ' ' && (state == 'n' || state == 'c') {
		return false, nil
	}
	return false, errors.New("incomplete dpkg state for " + pkg)
}

// PathChain lists a canonical absolute path and its ancestors, root first.
func PathChain(path string) []string {
	dirs := []string{path}
	for parent := filepath.Dir(path); parent != path; parent = filepath.Dir(path) {
		dirs = append(dirs, parent)
		path = parent
	}
	slices.Reverse(dirs)
	return dirs
}

// ToolAsset selects the pinned asset for a supported dpkg architecture.
func ToolAsset(t Tool, arch string) (Asset, bool) {
	switch arch {
	case "amd64":
		return t.AMD64, true
	case "arm64":
		return t.ARM64, true
	}
	return Asset{}, false
}

func validTool(t Tool, a Asset) bool {
	if !safeName(t.Name) || !safeName(t.Version) || len(a.Launchers) == 0 ||
		!slices.Contains([]string{"raw", "gz", "tar.gz"}, t.Format) ||
		t.Format != "tar.gz" && len(a.Launchers) != 1 {
		return false
	}
	for name, member := range a.Launchers {
		if !safeName(name) || !filepath.IsLocal(member) || member == "." ||
			filepath.Clean(member) != member ||
			t.Format != "tar.gz" && filepath.Base(member) != member {
			return false
		}
	}
	return true
}

func safeName(s string) bool {
	const allowed = "abcdefghijklmnopqrstuvwxyz0123456789.-_"
	return s != "." && s != ".." && s != "" && strings.Trim(s, allowed) == ""
}
