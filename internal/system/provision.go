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
	return trustedDirectory(s, path, allowMissing, false)
}

// TrustedSearchPath additionally requires traversal for users outside the owning group.
func TrustedSearchPath(s Facts, path string, allowMissing bool) error {
	return trustedDirectory(s, path, allowMissing, true)
}

func trustedDirectory(s Facts, path string, allowMissing, search bool) error {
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
		if !f.Mode.IsDir() || f.UID != 0 || f.Mode.Perm()&0022 != 0 || search && f.Mode&0001 == 0 {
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
	if r.Code != 0 {
		return false, errors.New("cannot establish installed state for " + pkg)
	}
	return installed(pkg, r.Out)
}

// MissingPackages returns missing packages in declaration order, even when dpkg sorts the rows.
func MissingPackages(s Facts, names []string) ([]string, error) {
	rows, err := packageRows(s, names)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, name := range names {
		var present bool
		if rows == nil {
			present, err = PackageStatus(s, name)
		} else if line, found := rows[name]; found {
			present, err = installed(name, line)
		}
		if err != nil {
			return nil, err
		}
		if !present {
			missing = append(missing, name)
		}
	}
	return missing, nil
}

// A nil map selects individual lookups. dpkg coalesces duplicates and omits
// architecture qualifiers from the Package field.
func packageRows(s Facts, names []string) (map[string]string, error) {
	if len(names) < 2 {
		return nil, nil
	}
	rows := make(map[string]string, len(names))
	for _, name := range names {
		if _, duplicate := rows[name]; duplicate || strings.Contains(name, ":") {
			return nil, nil
		}
		rows[name] = "" // A missing row must fail validation unless dpkg reports it absent.
	}
	r := s.Query(append([]string{"dpkg-query", "-W", "-f", PackageFormat}, names...)...)
	unknown := errors.New("cannot establish installed state for requested packages")
	if r.Code == 1 && strings.TrimSpace(r.Err) != "" {
		for line := range strings.Lines(r.Err) {
			line = strings.TrimPrefix(strings.TrimSpace(line), "dpkg-query: ")
			name, ok := strings.CutPrefix(line, "no packages found matching ")
			if _, requested := rows[name]; !ok || !requested {
				return nil, unknown
			}
			delete(rows, name)
		}
	} else if r.Code != 0 {
		return nil, unknown
	}
	for line := range strings.Lines(r.Out) {
		name, _, _ := strings.Cut(line, "\t")
		if prev, requested := rows[name]; !requested || prev != "" {
			return nil, unknown
		}
		rows[name] = line
	}
	return rows, nil
}

func installed(pkg, line string) (bool, error) {
	name, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
	status, version, ok := strings.Cut(rest, "\t")
	base, _, _ := strings.Cut(pkg, ":")
	if !ok || name != pkg && name != base || len(status) != 3 || strings.Contains(version, "\t") {
		return false, errors.New("cannot establish installed state for " + pkg)
	}
	switch status[1:] {
	case "i ":
		if version != "" {
			return true, nil
		}
	case "n ", "c ":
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
