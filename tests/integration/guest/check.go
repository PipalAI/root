// Command check is cross-built on the host for a disposable Linux integration guest.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"syscall"

	"github.com/BurntSushi/toml"
)

const stage = "/var/lib/pipal-root-it"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	const marker = "/etc/pipal-root-it-machine"
	info, err := os.Lstat(marker)
	if runtime.GOOS != "linux" || err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&022 != 0 ||
		info.Sys().(*syscall.Stat_t).Uid != 0 {
		return errors.New("a disposable Linux integration guest is required")
	}
	id, err := os.ReadFile(marker)
	if err != nil || !regexp.MustCompile(`^pipal-root-it-[a-z0-9][a-z0-9-]*\n?$`).Match(id) {
		return errors.New("invalid guest sentinel")
	}
	switch {
	case len(args) == 2 && args[0] == "extract" && os.Geteuid() == 0:
		return extract(args[1], stage)
	case len(args) == 1 && args[0] == "config":
		return starter("/etc/pipal-root/config.toml")
	case len(args) == 1 && args[0] == "commands":
		return commands("/var/lib/pipal-root/logs", stage+"/private/installed-before")
	case len(args) == 1 && args[0] == "workbench" && os.Geteuid() != 0:
		return workbench("/home/dev")
	case len(args) == 1 && args[0] == "path" && os.Geteuid() != 0:
		return bashrc("/home/dev/.bashrc", "/etc/skel/.bashrc")
	}
	return errors.New("invalid guest check or identity")
}

// Only verified inputs reach here. Extract fresh directories and files under staging.
// The guest's tar can fail on translated amd64 even for the unsupported-platform tests.
func extract(archive, dir string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			_, err = io.Copy(io.Discard, gz) // verify gzip checksum
			return err
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(h.Name, "/")
		if !fs.ValidPath(name) || name == "." {
			return errors.New("unsafe archive path")
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := root.Mkdir(name, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			mode := os.FileMode(0644)
			if h.Mode&0100 != 0 {
				mode = 0755
			}
			dst, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(dst, tr)
			if err := errors.Join(copyErr, dst.Close()); err != nil {
				return err
			}
		default:
			return errors.New("unexpected archive member type")
		}
	}
}

const instructions = "Create a commit, push or tag only when the owner explicitly asks. Follow the repository's own commit " +
	"convention; where it has none, use a lowercase type, an optional scope and an imperative subject.\n\n" +
	"For server tasks, prefer the host's Pipal Root skill. Use the installed binary for doctor, plan --exit-code, " +
	"status --exit-code and run --help. Changes and named operations require an explicit request and an authorized session."

func workbench(home string) error {
	for _, name := range []string{"projects", ".local/bin", ".config", ".config/mise/config.toml", ".codex/AGENTS.md", ".config/nvim/LICENSE"} {
		info, err := os.Lstat(home + "/" + name)
		if err != nil || int(info.Sys().(*syscall.Stat_t).Uid) != os.Getuid() {
			return fmt.Errorf("missing or wrongly owned %s", name)
		}
	}
	mise, err := os.ReadFile(home + "/.config/mise/config.toml")
	if err != nil || string(mise) != "[tools]\nnode = \"26.15.0\"\n" {
		return errors.New("wrong mise seed")
	}
	agents, err := os.ReadFile(home + "/.codex/AGENTS.md")
	if err != nil || strings.TrimSpace(string(agents)) != instructions {
		return errors.New("wrong Codex instructions")
	}
	return nil
}

func bashrc(path, template string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	original, err := os.ReadFile(template)
	if err != nil || len(original) == 0 || !bytes.HasSuffix(data, original) {
		return errors.New("original .bashrc not preserved")
	}
	start, end := []byte("# >>> pipal-root PATH >>>"), []byte("# <<< pipal-root PATH <<<")
	if !bytes.HasPrefix(data, start) || bytes.Count(data, start) != 1 || bytes.Count(data, end) != 1 {
		return errors.New("incorrect PATH markers")
	}
	return nil
}

func starter(path string) error {
	var got map[string]any
	if _, err := toml.DecodeFile(path, &got); err != nil {
		return errors.New("invalid starter TOML")
	}
	want := map[string]any{
		"schema_version": int64(1),
		"machine":        map[string]any{"developer": "dev", "create_developer": true},
		"shell":          map[string]any{"path_block": true},
		"agents":         map[string]any{"codex": true},
		"baseline":       map[string]any{"ssh": true, "firewall": true, "tuning": true, "tailscale": false},
		"docker":         map[string]any{"rootless": true},
	}
	if !reflect.DeepEqual(got, want) {
		return errors.New("unexpected starter settings")
	}
	return nil
}
