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

// TrustedDirectory checks canonical absolute directory components. Missing trailing
// components may be created below the last verified root-only parent.
func TrustedDirectory(s Facts, path string, allowMissing bool) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fs.ErrInvalid
	}
	for _, p := range chain(path) {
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

// PackageStatus reports whether pkg is installed and its version when installed.
// It returns an error for an ambiguous response or an incomplete package state.
func PackageStatus(s Facts, pkg string) (bool, string, error) {
	r := s.Query("dpkg-query", "-W", "-f", PackageFormat, pkg)
	diagnostic := strings.TrimPrefix(strings.TrimSpace(r.Err), "dpkg-query: ")
	if r.Code == 1 && diagnostic == "no packages found matching "+pkg {
		return false, "", nil
	}
	fields := strings.Split(strings.TrimSuffix(r.Out, "\n"), "\t")
	base, _, _ := strings.Cut(pkg, ":")
	if r.Code != 0 || len(fields) != 3 ||
		(fields[0] != pkg && fields[0] != base) || len(fields[1]) != 3 {
		return false, "", errors.New("cannot establish installed state for " + pkg)
	}
	state, problem := fields[1][1], fields[1][2]
	if state == 'i' && problem == ' ' && fields[2] != "" {
		return true, fields[2], nil
	}
	if problem == ' ' && (state == 'n' || state == 'c') {
		return false, "", nil
	}
	return false, "", errors.New("incomplete dpkg state for " + pkg)
}

func chain(path string) []string {
	var dirs []string
	for p := path; ; p = filepath.Dir(p) {
		dirs = append(dirs, p)
		if p == "/" {
			break
		}
	}
	slices.Reverse(dirs)
	return dirs
}
