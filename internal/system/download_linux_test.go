//go:build linux

package system

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestToolPublication(t *testing.T) {
	const payload = "inert fixture payload"
	for _, scenario := range []string{"mismatch", "foreign launcher", "valid", "partial directory"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			base, bin := filepath.Join(root, "releases"), filepath.Join(root, "bin")
			if err := os.Mkdir(bin, 0755); err != nil {
				t.Fatal(err)
			}
			dest, launcher := filepath.Join(base, "example-1"), filepath.Join(bin, "example")
			tool := Tool{Name: "example", Version: "1", Format: "raw"}
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(payload)))
			switch scenario {
			case "mismatch":
				digest = strings.Repeat("0", 64)
			case "foreign launcher":
				if err := os.Symlink("/foreign/example", launcher); err != nil {
					t.Fatal(err)
				}
			case "valid":
				previous := syscall.Umask(0077)
				defer syscall.Umask(previous)
				New()
			case "partial directory":
				if err := os.MkdirAll(dest, 0755); err != nil {
					t.Fatal(err)
				}
			}
			asset := Asset{"https://example.com/tool", digest, map[string]string{"example": "example"}}
			requests := 0
			client := &http.Client{Transport: fixtureTransport(func(_ *http.Request) (*http.Response, error) {
				requests++
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
			})}
			err := installTool(context.Background(), tool, asset, base, bin, client)
			wantErr := scenario == "mismatch" || scenario == "partial directory"
			if (err != nil) != wantErr {
				t.Fatal(err)
			}
			target, err := os.Readlink(launcher)
			switch scenario {
			case "valid":
				info, statErr := os.Stat(dest)
				if statErr != nil {
					t.Fatal(statErr)
				}
				if got := info.Mode().Perm(); got != 0755 {
					t.Fatalf("published directory mode = %#o, want 0755", got)
				}
				got, readErr := os.ReadFile(launcher)
				if err != nil || target != filepath.Join(dest, "example") || string(got) != payload || readErr != nil || requests != 1 {
					t.Fatal(target, err, string(got), readErr, requests)
				}
			case "foreign launcher":
				if err != nil || target != "/foreign/example" || requests != 0 {
					t.Fatal(target, err, requests)
				}
			case "mismatch":
				entries, readErr := os.ReadDir(base)
				if err == nil || readErr != nil || len(entries) != 0 || requests != 1 {
					t.Fatal(err, entries, readErr, requests)
				}
			case "partial directory":
				if err == nil || requests != 0 {
					t.Fatal(err, requests)
				}
			}
		})
	}
}
