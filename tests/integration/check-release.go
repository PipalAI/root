// Command check-release verifies a release as data. It never invokes the installer or ELF.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 6 {
		fmt.Fprintln(os.Stderr, "Usage: check-release ARCHIVE NOTICE INSTALLER ARCH ELF-SHA256")
		os.Exit(2)
	}
	if err := checkRelease(os.Args[1], os.Args[2], os.Args[3], os.Args[4], os.Args[5]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Verified linux/%s archive, static ELF, SHA-256 and starter attribution.\n", os.Args[4])
}

func checkRelease(archive, notice, installer, arch, digest string) error {
	name := regexp.MustCompile(`^(pipal-root-([0-9][a-zA-Z0-9_.+-]*)-linux-(amd64|arm64))\.tar\.gz$`)
	match := name.FindStringSubmatch(filepath.Base(archive))
	if match == nil || match[3] != arch {
		return errors.New("archive name or architecture differs")
	}
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	r := bufio.NewReader(file)
	header, err := r.Peek(10)
	if err != nil || header[3]&8 != 0 || binary.LittleEndian.Uint32(header[4:8]) != 0 {
		return errors.New("invalid gzip header, name or timestamp")
	}
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var epoch time.Time
	files := map[string][]byte{}
	for _, suffix := range []string{"/", "/LICENSE", "/THIRD-PARTY-NOTICES.md", "/VERSION", "/bin/", "/bin/pipal-root", "/install.sh"} {
		h, err := tr.Next()
		if err != nil || h.Name != match[1]+suffix {
			return fmt.Errorf("missing or out-of-order archive member %q", suffix)
		}
		if suffix == "/" {
			epoch = h.ModTime
			if want, ok := os.LookupEnv("SOURCE_DATE_EPOCH"); ok {
				seconds, err := strconv.ParseInt(want, 10, 64)
				if err != nil || !epoch.Equal(time.Unix(seconds, 0)) {
					return errors.New("incorrect release epoch")
				}
			}
		}
		kind, mode := byte(tar.TypeReg), int64(0644)
		switch suffix {
		case "/", "/bin/":
			kind, mode = tar.TypeDir, 0755
		case "/bin/pipal-root", "/install.sh":
			mode = 0755
		}
		if h.Typeflag != kind || h.Mode != mode || h.Uid != 0 || h.Gid != 0 || h.Uname != "" || h.Gname != "" || !h.ModTime.Equal(epoch) {
			return fmt.Errorf("incorrect type, mode, ownership or time for %q", suffix)
		}
		if files[suffix], err = io.ReadAll(tr); err != nil {
			return err
		}
	}
	if _, err := tr.Next(); err != io.EOF {
		return errors.New("extra or invalid archive member")
	}
	if tail, err := io.ReadAll(gz); err != nil || len(bytes.Trim(tail, "\x00")) != 0 {
		return errors.New("invalid gzip checksum or trailing data")
	}
	if string(files["/VERSION"]) != match[2]+"\n" {
		return errors.New("incorrect version")
	}
	for key, path := range map[string]string{"/install.sh": installer, "/THIRD-PARTY-NOTICES.md": notice} {
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(files[key], want) {
			return fmt.Errorf("%s differs from the reviewed source", key)
		}
	}
	text := bytes.ToLower(files["/THIRD-PARTY-NOTICES.md"])
	for _, term := range []string{"lazyvim/starter", "803bc181d7c0d6d5eeba9274d9be49b287294d99", "apache license", "end of terms and conditions"} {
		if !bytes.Contains(text, []byte(term)) {
			return errors.New("missing starter attribution or Apache license text")
		}
	}
	payload := files["/bin/pipal-root"]
	if fmt.Sprintf("%x", sha256.Sum256(payload)) != digest {
		return errors.New("ELF differs from reviewed SHA-256")
	}
	return staticELF(payload, arch)
}

// Inspect program headers directly. A stripped ELF can lack section headers.
func staticELF(data []byte, arch string) error {
	order := binary.LittleEndian
	var h elf.Header64
	machine := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[arch]
	if _, err := binary.Decode(data, order, &h); err != nil || string(h.Ident[:6]) != "\x7fELF\x02\x01" || elf.Machine(h.Machine) != machine {
		return errors.New("ELF architecture differs")
	}
	var p elf.Prog64
	if int(h.Phentsize) != binary.Size(p) || h.Phnum == 0 || h.Phoff > uint64(len(data)) ||
		uint64(h.Phnum)*uint64(h.Phentsize) > uint64(len(data))-h.Phoff {
		return errors.New("invalid ELF program headers")
	}
	programs := data[h.Phoff:]
	for range h.Phnum {
		n, err := binary.Decode(programs, order, &p)
		if err != nil {
			return err
		}
		programs = programs[n:]
		switch elf.ProgType(p.Type) {
		case elf.PT_INTERP:
			return errors.New("ELF has an interpreter")
		case elf.PT_DYNAMIC:
			if p.Off > uint64(len(data)) || p.Filesz > uint64(len(data))-p.Off {
				return errors.New("invalid dynamic segment")
			}
			dynamic := data[p.Off : p.Off+p.Filesz]
			for len(dynamic) > 0 {
				var d elf.Dyn64
				n, err := binary.Decode(dynamic, order, &d)
				if err != nil {
					return err
				}
				if elf.DynTag(d.Tag) == elf.DT_NULL {
					break
				}
				if elf.DynTag(d.Tag) == elf.DT_NEEDED {
					return errors.New("ELF needs a shared library")
				}
				dynamic = dynamic[n:]
			}
		}
	}
	return nil
}
