package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckedInArtwork(t *testing.T) {
	t.Chdir("..")
	if err := generate("branding", "", "", true); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := generate(out, "", "", true); err == nil || !strings.Contains(err.Error(), "svg/favicon.svg") {
		t.Fatal("check should list missing exports", err)
	}
	if entries, err := os.ReadDir(out); err != nil || len(entries) != 0 {
		t.Fatal("check wrote to the output directory", entries, err)
	}

	// Capture each rasterization request without installing a renderer.
	renderer := filepath.Join(t.TempDir(), "renderer")
	if err := os.WriteFile(renderer, []byte("#!/bin/sh\nprintf '%s %s\\n' \"$1\" \"$2\"\ncat\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := generate(out, "", renderer, false); err != nil {
		t.Fatal(err)
	}
	if err := generate(out, "", renderer, true); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	images, err := filepath.Glob("branding/png/*.png")
	if err != nil || len(images) != 15 {
		t.Fatal(len(images), err)
	}
	for _, image := range images {
		name := filepath.Base(image)
		cfg, err := png.DecodeConfig(bytes.NewReader(read(image)))
		if err != nil {
			t.Fatal(name, err)
		}
		svg := read(filepath.Join("branding/svg", strings.TrimSuffix(name, ".png")+".svg"))
		want := fmt.Appendf(nil, "--width %d\n%s", cfg.Width, svg)
		if !bytes.Equal(read(filepath.Join(out, "png", name)), want) {
			t.Fatal("renderer input or width changed", name)
		}
	}
}

func TestHarfBuzzOutlines(t *testing.T) {
	input := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="1200">
		<defs><g><g id="ink"><path d="M 0.00 -2.74 Z"/></g><g id="space"/></g></defs>
		<g><use xlink:href="#ink" x="5" y="20"/><use xlink:href="#space" x="400" y="20"/>
		<use xlink:href="#ink" x="700" y="21.5"/></g></svg>`)
	got, err := outline(input, "x x", -.022)
	if err != nil || got.Text != "x x" || got.Advance != 1200 || got.Tracking != -.044 ||
		len(got.Glyphs) != 2 || got.Glyphs[1] != (glyph{656, 1.5, "M 0 -2.7 Z"}) {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"<svg>", `<svg width="1"/>`, `<svg width="1"><use href="#missing"/></svg>`} {
		if _, err := outline([]byte(bad), "x", 0); err == nil {
			t.Fatal("accepted missing outlines", bad)
		}
	}
}

func TestRejectUnverifiedFont(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fraunces/files/fraunces-latin-opsz-normal.woff2")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("invalid"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := lettering(dir); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatal(err)
	}
}
