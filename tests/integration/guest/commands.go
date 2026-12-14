package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

func commands(dir, before string) error {
	logs, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var apt, ops [][]string
	for _, log := range logs {
		info, err := log.Info()
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("expected a regular command log")
		}
		data, err := os.ReadFile(filepath.Join(dir, log.Name()))
		if err != nil {
			return err
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if !strings.HasPrefix(line, `["`) {
				continue
			}
			v, err := vector(line)
			if err != nil {
				return err
			}
			switch filepath.Base(v[0]) {
			case "sh", "bash", "mise", "tree-sitter", "hc", "herdr-core", "gh", "codex", "claude", "nvim", "node":
				return errors.New("a root command invoked a shell or Workbench program")
			}
			if strings.HasPrefix(v[0], "/opt/pipal-root/") {
				return errors.New("a root command ran a downloaded tool")
			}
			switch v[0] {
			case "apt-get":
				apt = append(apt, v[1:])
			case "/usr/sbin/runuser":
				if len(v) < 7 || !slices.Equal(v[1:6], []string{"-u", "dev", "--", "/usr/bin/gnuenv", "-i"}) {
					return errors.New("incorrect developer command identity or environment")
				}
				v = v[6:]
				for len(v) > 0 && strings.Contains(v[0], "=") {
					v = v[1:]
				}
				if len(v) == 0 || v[0] != "/usr/bin/"+filepath.Base(v[0]) || !strings.HasPrefix(filepath.Base(v[0]), "gnu") || syscall.Access(v[0], 1) != nil {
					return errors.New("expected an executable GNU tool")
				}
				v[0] = filepath.Base(v[0])
				ops = append(ops, v)
			}
		}
	}
	installed, err := os.ReadFile(before)
	if err != nil {
		return err
	}
	if err := packages(apt, string(installed), os.Getenv("PIPAL_IT_ARCH")); err != nil {
		return err
	}
	return developer(ops, "/home/dev")
}

func packages(apt [][]string, installed, arch string) error {
	missing := make(map[string]bool)
	for _, pkg := range strings.Fields("git curl ca-certificates jq unzip ripgrep fd-find fzf neovim gcc g++ make") {
		missing[pkg] = true
	}
	for name := range strings.SplitSeq(installed, "\n") {
		delete(missing, strings.TrimSuffix(name, ":"+arch))
	}
	if len(missing) == 0 {
		if len(apt) != 0 {
			return errors.New("apply ran apt with all core packages present")
		}
	} else if len(apt) == 0 || len(apt) > 2 || !slices.Equal(apt[0], []string{"--error-on=any", "update"}) {
		return errors.New("expected a strict apt refresh")
	}
	if len(apt) == 2 {
		prefix := []string{"install", "-o", "DPkg::Lock::Timeout=300", "--assume-yes", "--no-install-recommends", "--no-remove", "--"}
		if len(apt[1]) <= len(prefix) || !slices.Equal(apt[1][:len(prefix)], prefix) {
			return errors.New("unexpected apt install options or empty package list")
		}
		for _, pkg := range apt[1][len(prefix):] {
			if !missing[pkg] {
				return errors.New("unexpected or repeated package request")
			}
			delete(missing, pkg)
		}
		fmt.Printf("Verified strict apt refresh and install options for %d missing core packages.\n", len(apt[1])-len(prefix))
	} else {
		fmt.Printf("Observed %d apt refresh and no package install.\n", len(apt))
	}
	return nil
}

func developer(ops [][]string, home string) error {
	bashrc := home + "/.bashrc"
	keys := home + "/.ssh/authorized_keys"
	var move []string
	test := false
	for _, v := range ops {
		if v[0] == "gnutest" && len(v) == 3 && strings.HasPrefix(v[2], home+"/") {
			test = true
		}
		if len(v) == 5 && slices.Equal(v[:3], []string{"gnumv", "-T", "--"}) && v[4] == bashrc {
			if move != nil {
				return errors.New("multiple .bashrc replacements")
			}
			move = v
		}
	}
	index := func(args ...string) int {
		return slices.IndexFunc(ops, func(v []string) bool { return slices.Equal(v, args) })
	}
	if !test || move == nil || index("gnucat", "--", bashrc) < 0 || index("gnumkdir", "-p", "--", home+"/projects") < 0 ||
		index("gnudd", "of="+keys, "conv=excl", "status=none") < 0 || index("gnuchmod", "0600", "--", keys) < 0 {
		return errors.New("missing GNU developer home or key setup command")
	}
	temp := move[3]
	dir := filepath.Dir(temp)
	if _, err := os.Lstat(dir); !os.IsNotExist(err) || filepath.Dir(dir) != home {
		return errors.New("unexpected or leftover .bashrc stage")
	}
	steps := []int{
		index("gnumkdir", "-m", "0700", "--", dir),
		index("gnudd", "of="+temp, "conv=excl", "status=none"),
		index("gnuchmod", "0600", "--", temp),
		index(move...),
		index("gnurmdir", "--", dir),
	}
	if steps[0] < 0 || !slices.IsSorted(steps) {
		return errors.New("missing or out-of-order .bashrc publication command")
	}
	fmt.Println("Verified developer runuser, gnuenv -i, gnutest, gnucat, gnumkdir, gnudd conv=excl, gnuchmod, gnumv -T and gnurmdir in the apply log.")
	return nil
}

// Accept only the logger's canonical Go-quoted vectors. Never print log data.
func vector(line string) ([]string, error) {
	var args []string
	for rest := strings.TrimPrefix(line, "["); strings.HasPrefix(rest, "\""); {
		raw, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return nil, errors.New("malformed command log")
		}
		arg, _ := strconv.Unquote(raw)
		args = append(args, arg)
		rest = strings.TrimPrefix(rest[len(raw):], " ")
	}
	if len(args) == 0 || fmt.Sprintf("%q", args) != line {
		return nil, errors.New("invalid command vector")
	}
	return args, nil
}
