package main

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"testing"
)

func TestStaticELF(t *testing.T) {
	// No section table. The load-time dependencies are in the program headers.
	h := elf.Header64{Machine: uint16(elf.EM_X86_64), Phoff: 64, Phentsize: 56, Phnum: 1}
	copy(h.Ident[:], "\x7fELF\x02\x01")
	p := elf.Prog64{Type: uint32(elf.PT_DYNAMIC), Off: 120, Filesz: 16}
	var d elf.Dyn64
	check := func(valid bool) {
		t.Helper()
		var data bytes.Buffer
		for _, field := range []any{h, p, d} {
			if err := binary.Write(&data, binary.LittleEndian, field); err != nil {
				t.Fatal(err)
			}
		}
		if err := staticELF(data.Bytes(), "amd64"); (err == nil) != valid {
			t.Fatalf("valid=%t, err=%v", valid, err)
		}
	}
	check(true)
	d.Tag = int64(elf.DT_NEEDED)
	check(false)
	d.Tag = 0
	p.Off = ^uint64(0)
	check(false)
	p.Type = uint32(elf.PT_INTERP)
	check(false)
	p.Type = uint32(elf.PT_LOAD)
	check(true)
	h.Phnum = 2
	check(false)
	h.Phnum = 1
	h.Phoff = ^uint64(0)
	check(false)
}
