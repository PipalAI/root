package system

import (
	"path/filepath"
	"regexp"
	"slices"
)

var (
	accountName                        = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	extraQuery, extraExecute, extraDev func([]string) bool
)

// SetCommands registers the additional predicates for one CLI invocation.
// The CLI serializes invocations and clears these predicates when it returns.
func SetCommands(query, execute, dev func([]string) bool) {
	extraQuery, extraExecute, extraDev = query, execute, dev
}

// RejectsRootVector reports whether an active invocation excludes argv from root execution.
func RejectsRootVector(argv []string) bool {
	return (extraQuery != nil || extraExecute != nil || extraDev != nil) && !canExecute(argv)
}

func canQuery(argv []string) bool   { return allowedQuery(argv) || admits(extraQuery, argv) }
func canExecute(argv []string) bool { return allowedExecute(argv) || admits(extraExecute, argv) }

func admits(predicate func([]string) bool, argv []string) bool {
	return predicate != nil && len(argv) != 0 && argv[0] != "" && predicate(slices.Clone(argv))
}

func allowedQuery(argv []string) bool {
	return packageQuery(argv) || slices.Equal(argv, PackageAudit()) || slices.Equal(argv, AptConfig()) ||
		slices.Equal(argv, []string{"systemctl", "is-system-running"}) ||
		slices.Equal(argv, []string{"sshd", "-T", "-C", "user=root"}) ||
		len(argv) == 5 && slices.Equal(argv[:4], []string{"sudo", "-n", "-l", "-U"}) && accountName.MatchString(argv[4])
}

func allowedExecute(argv []string) bool {
	if len(argv) == 11 && argv[0] == "useradd" && accountName.MatchString(argv[10]) {
		name := argv[10]
		return slices.Equal(argv, []string{
			"useradd", "--create-home", "--home-dir", filepath.Join("/home", name),
			"--shell", "/bin/bash", "--user-group", "--groups", "", "--", name,
		})
	}
	return slices.Equal(argv, AptUpdate()) || packageArgs(argv, AptInstall())
}
