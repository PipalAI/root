package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestExtract(t *testing.T) {
	dir, archive := t.TempDir(), t.TempDir()+"/input.tgz"
	unpack := func(headers ...tar.Header) error {
		var b bytes.Buffer
		gz := gzip.NewWriter(&b)
		tw := tar.NewWriter(gz)
		for i := range headers {
			if err := tw.WriteHeader(&headers[i]); err != nil {
				t.Fatal(err)
			}
			if headers[i].Size != 0 {
				if _, err := tw.Write([]byte("payload")); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := errors.Join(tw.Close(), gz.Close()); err != nil {
			t.Fatal(err)
		}
		write(t, archive, b.String())
		return extract(archive, dir)
	}
	bin := tar.Header{Name: "bin/", Typeflag: tar.TypeDir}
	file := tar.Header{Name: "bin/check", Typeflag: tar.TypeReg, Mode: 07777, Size: 7}
	if err := unpack(bin, file); err != nil {
		t.Fatal(err)
	}
	dst := dir + "/bin/check"
	if info, err := os.Stat(dst); err != nil || info.Mode()&0100 == 0 || info.Mode()&^(os.FileMode(0755)) != 0 {
		t.Fatal(info, err)
	}
	for _, bad := range []tar.Header{file, {Name: "../escape"}, {Name: "/absolute"},
		{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "bin/check"},
		{Name: "link", Typeflag: tar.TypeLink, Linkname: "bin/check"}} {
		if err := unpack(bad); err == nil {
			t.Fatal(bad)
		}
	}
	if data, err := os.ReadFile(dst); err != nil || string(data) != "payload" {
		t.Fatal(string(data), err)
	}
}

func TestGuestFiles(t *testing.T) {
	const example = "../../../examples/minimal.toml"
	if err := starter(example); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	data, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	write(t, home+"/config", strings.Replace(string(data), "tailscale = false", "tailscale = true", 1))
	if starter(home+"/config") == nil {
		t.Fatal("accepted changed defaults")
	}
	for _, d := range []string{"projects", ".local/bin", ".config/mise", ".config/nvim", ".codex"} {
		if err := os.MkdirAll(home+"/"+d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(t, home+"/.config/mise/config.toml", "[tools]\nnode = \"26.15.0\"\n")
	write(t, home+"/.config/nvim/LICENSE", "fixture")
	write(t, home+"/.codex/AGENTS.md", instructions+"\n")
	if err := workbench(home); err != nil {
		t.Fatal(err)
	}
	write(t, home+"/.codex/AGENTS.md", "changed")
	if workbench(home) == nil {
		t.Fatal("accepted changed instructions")
	}
	const block = "# >>> pipal-root PATH >>>\n# <<< pipal-root PATH <<<\n"
	path, template := home+"/.bashrc", home+"/skel"
	write(t, template, "original\n")
	write(t, path, block+"original\n")
	if err := bashrc(path, template); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"original\n", block + "changed", block + block + "original\n", "\n" + block + "original\n"} {
		write(t, path, bad)
		if bashrc(path, template) == nil {
			t.Fatal("accepted incorrect PATH edit")
		}
	}
}

func TestRejectedLogCommands(t *testing.T) {
	dir := t.TempDir()
	for line, reason := range map[string]string{
		`["/bin/bash"]`:                     "a root command",
		`["/opt/pipal-root/tool"]`:          "a root command",
		`["/usr/sbin/runuser" "-u" "root"]`: "incorrect developer",
		`["/usr/sbin/runuser" "-u" "dev" "--" "/usr/bin/gnuenv" "-i" "HOME=/home/dev" "bash"]`: "expected an executable",
	} {
		write(t, dir+"/apply.log", line+"\n")
		if err := commands(dir, ""); err == nil || !strings.HasPrefix(err.Error(), reason) {
			t.Fatalf("expected %q, got %v", reason, err)
		}
	}
}

func TestCommands(t *testing.T) {
	args := []string{"test", "two words", "quote \" and slash \\", "line\nfeed"}
	if got, err := vector(fmt.Sprintf("%q", args)); err != nil || !slices.Equal(got, args) {
		t.Fatal(got, err)
	}
	for _, bad := range []string{`["unterminated]`, `["first""second"]`, `["first" "\z"]`} {
		if _, err := vector(bad); err == nil {
			t.Fatal("accepted malformed command record")
		}
	}
	const installed = "git:amd64\ncurl\nca-certificates\njq\nunzip\nripgrep\nfd-find\nfzf\nneovim\ngcc\ng++\n"
	update := []string{"--error-on=any", "update"}
	install := strings.Fields("install -o DPkg::Lock::Timeout=300 --assume-yes --no-install-recommends --no-remove -- make")
	if err := packages([][]string{update, install}, installed, "amd64"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][][]string{nil, {{"update"}}, {update, install[:7]}, {update, append(slices.Clone(install), "make")}, {update, append(slices.Clone(install), "git")}} {
		if packages(bad, installed, "amd64") == nil {
			t.Fatalf("unexpected apt acceptance: %v", bad)
		}
	}
	h := t.TempDir()
	dir := h + "/.pipal-root-stage"
	temp, keys := dir+"/new", h+"/.ssh/authorized_keys"
	ops := [][]string{
		{"gnutest", "-e", h + "/projects"}, {"gnucat", "--", h + "/.bashrc"}, {"gnumkdir", "-p", "--", h + "/projects"},
		{"gnudd", "of=" + keys, "conv=excl", "status=none"}, {"gnuchmod", "0600", "--", keys},
		{"gnumkdir", "-m", "0700", "--", dir}, {"gnudd", "of=" + temp, "conv=excl", "status=none"},
		{"gnuchmod", "0600", "--", temp}, {"gnumv", "-T", "--", temp, h + "/.bashrc"}, {"gnurmdir", "--", dir},
	}
	if err := developer(ops, h); err != nil {
		t.Fatal(err)
	}
	ops[6], ops[7] = ops[7], ops[6]
	if developer(ops, h) == nil {
		t.Fatal("accepted chmod before dd")
	}
}
