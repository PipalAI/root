package components

import (
	"bytes"
	"context"
	"crypto/sha1"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/PipalAI/pipal-root/internal/config"
	"github.com/PipalAI/pipal-root/internal/engine"
	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/resources"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

func TestWorkbenchPlansAndApplies(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/optional=%t", arch, enabled), func(t *testing.T) {
				f := systemtest.Workbench()
				f.Script(system.Result{Out: arch + "\n"}, "dpkg", "--print-architecture")
				c := workbench(config.Config{Developer: "dev", Codex: enabled, PathBlock: enabled})
				for _, r := range c.Resources {
					missing, plan, err := r.Inspect(system.NewReadOnly(f))
					if err != nil || !missing {
						t.Fatalf("fresh plan for %s: missing=%t, %q, %v", r.ID(), missing, plan, err)
					}
					if tool, ok := r.(pinnedTool); ok {
						asset := tool.AMD64
						if arch == "arm64" {
							asset = tool.ARM64
						}
						for _, field := range []string{arch, tool.Version, asset.URL, asset.SHA256} {
							if !strings.Contains(plan, field) {
								t.Errorf("%s plan omits %q", r.ID(), field)
							}
						}
					}
				}
				if len(f.Mutations()) != 0 {
					t.Fatal("inspection attempted mutations")
				}
				applyWorkbench(t, f, c)
				for _, r := range c.Resources {
					if missing, message, err := r.Inspect(system.NewReadOnly(f)); err != nil || missing {
						t.Fatalf("installed plan for %s: missing=%t, %q, %v", r.ID(), missing, message, err)
					}
				}
				for _, call := range f.Mutations() {
					switch call.Method {
					case "DevRun":
						if !slices.Contains([]string{"mkdir", "dd"}, call.Args[0]) {
							t.Errorf("unexpected developer action %v", call)
						}
					case "InstallTool":
						// System owns data-only publication.
					default:
						t.Errorf("unexpected mutation %v", call)
					}
				}
				for _, name := range []string{"projects", ".local/bin", ".config", ".config/mise", ".config/nvim"} {
					n := f.Nodes["/home/dev/"+name]
					if n == nil || n.UID != 1000 || !n.Mode.IsDir() {
						t.Fatalf("expected developer-owned directory ~/%s", name)
					}
				}
				if file := f.Nodes["/home/dev/.config/mise/config.toml"]; file == nil || file.Data != "[tools]\nnode = \"26.15.0\"\n" || file.UID != 1000 {
					t.Fatal("Node pin missing or owned by the wrong user")
				}
				const wantCodex = "Create a commit, push or tag only when the owner explicitly asks. Follow the repository's own commit convention; where it has none, use a lowercase type, an optional scope and an imperative subject.\n"
				for name, content := range map[string]string{
					"/home/dev/.codex/AGENTS.md": wantCodex,
					"/home/dev/.bashrc":          pathBlock,
					"/usr/local/bin/codex":       "",
				} {
					node := f.Nodes[name]
					if (node != nil) != enabled || node != nil && node.Data != content {
						t.Errorf("wrong optional resource state at %s", name)
					}
				}
				for _, tool := range workbenchTools {
					if tool.Name == "codex" && !enabled {
						continue
					}
					asset := tool.AMD64
					if arch == "arm64" {
						asset = tool.ARM64
					}
					for name, member := range asset.Launchers {
						target := "/opt/pipal-root/" + tool.Name + "-" + tool.Version + "/" + member
						if node := f.Nodes["/usr/local/bin/"+name]; node == nil || node.Target != target {
							t.Errorf("expected %s to link to %s", name, target)
						}
					}
				}
				if err := fs.WalkDir(lazyvimStarter, "lazyvim", func(p string, e fs.DirEntry, err error) error {
					if err != nil || e.IsDir() {
						return err
					}
					expected, err := lazyvimStarter.ReadFile(p)
					if err != nil {
						return err
					}
					n := f.Nodes["/home/dev/.config/nvim/"+strings.TrimPrefix(p, "lazyvim/")]
					if n == nil || n.Data != string(expected) || n.UID != 1000 {
						t.Errorf("wrong starter file at %s", p)
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				f.Calls = nil
				applyWorkbench(t, f, c)
				if len(f.Mutations()) != 0 {
					t.Fatalf("repeat apply attempted mutations: %v", f.Mutations())
				}
			})
		}
	}
}

func applyWorkbench(t *testing.T, f system.System, c resources.Component) {
	t.Helper()
	for _, r := range c.Resources {
		if err := r.Apply(context.Background(), f); err != nil {
			t.Fatalf("apply %s: %v", r.ID(), err)
		}
	}
}

func TestDeveloperFileDirectChild(t *testing.T) {
	const target = "/home/dev/settings.txt"
	content := "example\n"
	f := systemtest.Workbench()
	f.Errors["DevRun mkdir"] = fs.ErrPermission
	r := DeveloperItem("dev-file:settings.txt", "dev", "settings.txt", &content)
	if pending, _, err := r.Inspect(system.NewReadOnly(f)); err != nil || !pending {
		t.Fatalf("fresh inspection returned pending=%t, err=%v", pending, err)
	}
	if err := r.Apply(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	calls := f.Mutations()
	if len(calls) != 1 || calls[0].Method != "DevRun" || !slices.Equal(calls[0].Args, []string{"dd", "of=" + target, "conv=excl", "status=none"}) {
		t.Fatalf("expected one exclusive developer write, got %v", calls)
	}
	node := f.Nodes[target]
	if node == nil || node.UID != f.Accounts["dev"].UID || node.Data != content {
		t.Fatalf("unexpected file at %s: %+v", target, node)
	}
	f.Calls = nil
	if err := r.Apply(context.Background(), f); err != nil || len(f.Mutations()) != 0 || f.Nodes[target] != node {
		t.Fatalf("repeat apply returned %v with mutations %v", err, f.Mutations())
	}
}

func TestWorkbenchOptionalResourcesAreIndependent(t *testing.T) {
	for _, cfg := range []config.Config{
		{Developer: "dev", PathBlock: true},
		{Developer: "dev", Codex: true},
	} {
		ids := map[string]bool{}
		for _, r := range workbench(cfg).Resources {
			ids[r.ID()] = true
		}
		if ids["workbench/home:.bashrc"] != cfg.PathBlock ||
			ids["workbench/tool:codex"] != cfg.Codex ||
			ids["workbench/home:.codex/AGENTS.md"] != cfg.Codex {
			t.Errorf("unexpected optional resources for %+v", cfg)
		}
	}
}

func TestWorkbenchPlansHomeAfterAccountCreation(t *testing.T) {
	f := systemtest.Workbench()
	delete(f.Accounts, "dev")
	for _, r := range workbench(config.Config{Developer: "dev", CreateDeveloper: true, PathBlock: true, Codex: true}).Resources {
		if _, isHome := r.(homeItem); !isHome {
			continue
		}
		missing, plan, err := r.Inspect(system.NewReadOnly(f))
		if err != nil || !missing || !strings.Contains(plan, "after the developer account exists") {
			t.Errorf("%s: missing=%t, %q, %v", r.ID(), missing, plan, err)
		}
		bashrc := "Add the PATH block to ~/.bashrc after the developer account exists. An existing file is rewritten with mode 0600.\n" + pathBlock
		if (r.ID() == "workbench/home:.bashrc") != (plan == bashrc) {
			t.Errorf("%s: unexpected PATH wording %q", r.ID(), plan)
		}
	}
	for _, call := range f.Calls {
		if call.Method == "DevQuery" || call.Method == "DevRun" {
			t.Errorf("developer command before account exists: %v", call)
		}
	}
}

func TestWorkbenchPreservesForeignPaths(t *testing.T) {
	f := systemtest.Workbench()
	launcher := f.File("/usr/local/bin/mise", "foreign tool", 0, 0755)
	f.Link("/home/dev/projects", "/example/missing")
	miseConfig := f.File("/home/dev/.config/mise/config.toml", "existing config", 1000, 0600)
	starter := f.Dir("/home/dev/.config/nvim", 1000, 0700)
	instructions := f.File("/home/dev/.codex/AGENTS.md", "existing instructions", 1000, 0600)
	c := workbench(config.Config{Developer: "dev", Codex: true})
	for _, r := range c.Resources {
		if r.ID() == "workbench/tool:mise" {
			missing, plan, err := r.Inspect(f)
			if err != nil || missing || !strings.Contains(plan, "present, not installed by Root") {
				t.Fatalf("foreign launcher: missing=%t, %q, %v", missing, plan, err)
			}
		}
	}
	applyWorkbench(t, f, c)
	for name, node := range map[string]*systemtest.Node{
		"/usr/local/bin/mise":                launcher,
		"/home/dev/.config/mise/config.toml": miseConfig,
		"/home/dev/.config/nvim":             starter,
		"/home/dev/.codex/AGENTS.md":         instructions,
	} {
		if f.Nodes[name] != node {
			t.Errorf("replaced existing path %s", name)
		}
	}
	if f.Nodes["/home/dev/projects"].Target != "/example/missing" || f.Nodes["/home/dev/.config/nvim/init.lua"] != nil {
		t.Fatal("changed an occupied developer path")
	}
}

func TestWorkbenchKeepsEarlierManagedTool(t *testing.T) {
	r := pinnedTool{workbenchTools[0]}
	f := systemtest.Workbench()
	const launcher = "/usr/local/bin/mise"
	const target = "/opt/pipal-root/mise-2026.12.5/mise"
	f.File(target, "", 0, 0755)
	f.Link(launcher, target)
	missing, message, err := r.Inspect(f)
	if err != nil || missing || message != launcher+" points to "+target+"." {
		t.Fatalf("earlier managed launcher: missing=%t, %q, %v", missing, message, err)
	}
	if err := r.Apply(context.Background(), f); err != nil || len(f.Mutations()) != 0 {
		t.Fatalf("earlier managed launcher should stay untouched: %v, %v", err, f.Mutations())
	}
}

func TestWorkbenchRefusesPartialTool(t *testing.T) {
	r := pinnedTool{workbenchTools[0]}
	for _, layout := range []string{"unlinked tree", "version file", "version symlink", "failed directory inspection", "dangling launcher", "dangling earlier launcher", "wrong member", "untrusted member"} {
		t.Run(layout, func(t *testing.T) {
			f := systemtest.Workbench()
			dir := "/opt/pipal-root/mise-2026.12.6"
			switch layout {
			case "unlinked tree":
				f.Dir(dir, 0, 0755)
			case "version file":
				f.File(dir, "", 0, 0644)
			case "version symlink":
				f.Link(dir, "/example/missing")
			case "failed directory inspection":
				f.Errors["Lstat "+dir] = fs.ErrPermission
			case "dangling launcher":
				f.Link("/usr/local/bin/mise", dir+"/mise")
			case "dangling earlier launcher":
				f.Link("/usr/local/bin/mise", "/opt/pipal-root/mise-2026.12.5/mise")
			case "wrong member":
				f.Link("/usr/local/bin/mise", dir+"/other")
			case "untrusted member":
				f.File(dir+"/mise", "", 1000, 0755)
				f.Link("/usr/local/bin/mise", dir+"/mise")
			}
			missing, _, err := r.Inspect(f)
			if err == nil || missing {
				t.Fatal("inspection accepted partial installation")
			}
			if layout == "unlinked tree" && !strings.Contains(err.Error(), dir+". Remove that directory and run apply again.") {
				t.Fatal("missing manual recovery instructions", err)
			}
			if strings.HasPrefix(layout, "version ") && err.Error() != "unexpected entry at managed installation path "+dir {
				t.Fatal("expected an unexpected entry report without deletion instructions", err)
			}
			if layout == "failed directory inspection" && err.Error() != "cannot inspect managed installation at "+dir {
				t.Fatal("expected inspection failure without deletion instructions", err)
			}
			if err := r.Apply(context.Background(), f); err == nil || len(f.Mutations()) > 0 {
				t.Fatal("apply accepted partial installation")
			}
		})
	}
}

func TestWorkbenchPlansForBashrcAppearingDuringConfirmation(t *testing.T) {
	const path = "/home/dev/.bashrc"
	const original = "# developer settings\n"
	f := systemtest.Workbench()
	r := homeItem{developer: "dev", path: ".bashrc", kind: homePATH}
	cs := []resources.Component{{Name: "workbench", Resources: []resources.Resource{r}}}
	var plan bytes.Buffer
	err := engine.Apply(t.Context(), f, cs, output.New(f, &plan, &plan, true), func() error {
		const want = "Create ~/.bashrc with the PATH block. If a suitable file appears first, " +
			"prepend the block and set its mode to 0600."
		if !strings.Contains(plan.String(), want) {
			t.Errorf("plan omits the possible PATH edit:\n%s", plan.String())
		}
		f.File(path, original, 1000, 0644)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Nodes[path]; got.Data != pathBlock+original || got.Mode != 0600 {
		t.Fatalf("unexpected .bashrc contents or mode: %q, %v", got.Data, got.Mode)
	}
}

func TestWorkbenchEditsBashrcAsDeveloper(t *testing.T) {
	const bashrc = "/home/dev/.bashrc"
	const secret = "sensitive-value-fixture"
	original := "# comment\r\nexport SAMPLE=" + secret
	f := systemtest.Workbench()
	f.File(bashrc, original, 1000, 0640)
	r := homeItem{developer: "dev", path: ".bashrc", kind: homePATH}
	f.UID = 1000
	missing, plan, err := r.Inspect(system.NewReadOnly(f))
	if err != nil || !missing || strings.Contains(plan, secret) || !strings.Contains(plan, pathBlock) || !strings.Contains(plan, "0600") {
		t.Fatal("developer plan did not safely show the exact Bash action", err)
	}
	f.UID = 0
	var log bytes.Buffer
	if err := r.Apply(system.WithCommandLog(context.Background(), output.CommandLog(&log)), f); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(log.String(), secret) || !strings.Contains(log.String(), `"runuser" "-u" "dev" "--"`) {
		t.Fatal("command log must show developer execution without shell contents")
	}
	got := f.Nodes[bashrc]
	if got.Data != pathBlock+original || got.Mode != 0600 || got.UID != 1000 {
		t.Fatal("Bash replacement changed original bytes or used unexpected ownership/mode")
	}
	for name := range f.Nodes {
		if strings.HasPrefix(name, "/home/dev/.pipal-root-") {
			t.Errorf("successful edit left a staging path %s", name)
		}
	}
	for _, call := range f.Calls {
		if strings.Contains(strings.Join(call.Args, " "), secret) {
			t.Fatalf("secret entered command arguments for %s", call.Method)
		}
		if call.Method == "ReadFile" || call.Method == "WriteFileAtomic" {
			t.Fatalf("home edit used root I/O: %s", call.Method)
		}
	}
	f.Calls = nil
	if err := r.Apply(context.Background(), f); err != nil || len(f.Mutations()) != 0 {
		t.Fatal("repeat PATH apply changed the existing block", err)
	}
}

func TestWorkbenchSkipsUnsuitableBashrc(t *testing.T) {
	const fixture = "sensitive-value-fixture"
	const bashrc = "/home/dev/.bashrc"
	r := homeItem{developer: "dev", path: ".bashrc", kind: homePATH}
	for name, setup := range map[string]func(*systemtest.Fake){
		"link":        func(f *systemtest.Fake) { f.Link(bashrc, "/example/missing") },
		"directory":   func(f *systemtest.Fake) { f.Dir(bashrc, 1000, 0700) },
		"wrong owner": func(f *systemtest.Fake) { f.File(bashrc, fixture, 0, 0644) },
		"markers":     func(f *systemtest.Fake) { f.File(bashrc, fixture+"\n"+pathBlock, 1000, 0600) },
		"duplicate":   func(f *systemtest.Fake) { f.File(bashrc, pathBlock+fixture+"\n"+pathBlock, 1000, 0600) },
		"non-Bash":    func(f *systemtest.Fake) { f.Account("dev", 1000, "/home/dev", "/bin/zsh") },
	} {
		t.Run(name, func(t *testing.T) {
			f := systemtest.Workbench()
			setup(f)
			missing, message, err := r.Inspect(system.NewReadOnly(f))
			if err != nil || missing || !strings.Contains(message, "left unchanged") ||
				!strings.HasSuffix(message, pathBlock) || strings.Contains(message, fixture) {
				t.Fatal("expected the manual PATH block without a pending action or private contents")
			}
			original := f.Nodes[bashrc]
			projects := homeItem{developer: "dev", path: "projects", kind: homeDirectory}
			applyWorkbench(t, f, resources.Component{Resources: []resources.Resource{r, projects}})
			if f.Nodes[bashrc] != original || f.Nodes["/home/dev/projects"] == nil || len(f.Mutations()) != 1 {
				t.Fatal("unsafe .bashrc was edited or unrelated work did not proceed")
			}
		})
	}
}

type failedPATHQuery struct {
	*systemtest.Fake
	flag   string
	result system.Result
}

func (f failedPATHQuery) DevQuery(u system.User, a ...string) system.Result {
	if a[0] == "test" && a[1] == f.flag && a[2] == "/home/dev/.bashrc" {
		return f.result
	}
	return f.Fake.DevQuery(u, a...)
}

func TestWorkbenchStopsOnBashrcInspectionErrors(t *testing.T) {
	const fixture = "sensitive-value-fixture"
	r := homeItem{developer: "dev", path: ".bashrc", kind: homePATH}
	for _, flag := range []string{"", "-L", "-e", "-f", "-O"} {
		t.Run(flag, func(t *testing.T) {
			f := systemtest.Workbench()
			mode := fs.FileMode(0600)
			if flag == "" {
				mode = 0 // cat fails after the file passes the suitability tests.
			}
			f.File("/home/dev/.bashrc", fixture, 1000, mode)
			sys := failedPATHQuery{f, flag, system.Result{Code: -1, Err: fixture}}
			if flag == "-O" {
				sys.result.Code = 1 // A command diagnostic is distinct from a false test.
			}
			missing, message, err := r.Inspect(system.NewReadOnly(sys))
			if missing || err == nil || strings.Contains(message+err.Error(), fixture) {
				t.Fatal("expected a redacted inspection error")
			}
			if err := r.Apply(context.Background(), sys); err == nil || len(f.Mutations()) != 0 {
				t.Fatal("apply proceeded after failed inspection")
			}
		})
	}
}

type editingDeveloper struct{ *systemtest.Fake }

func (f editingDeveloper) DevRun(ctx context.Context, u system.User, input []byte, a ...string) error {
	if a[0] == "chmod" {
		f.Nodes["/home/dev/.bashrc"].Data = "concurrent edit\n"
	}
	return f.Fake.DevRun(ctx, u, input, a...)
}

func TestWorkbenchLeavesStageOnConcurrentBashrcEdit(t *testing.T) {
	f := systemtest.Workbench()
	f.File("/home/dev/.bashrc", "before\n", 1000, 0600)
	r := homeItem{developer: "dev", path: ".bashrc", kind: homePATH}
	err := r.Apply(context.Background(), editingDeveloper{f})
	if err == nil || !strings.Contains(err.Error(), "changed before publication") || !strings.Contains(err.Error(), "/home/dev/.pipal-root-") {
		t.Fatalf("concurrent edit was not reported with its staging directory: %v", err)
	}
	if f.Nodes["/home/dev/.bashrc"].Data != "concurrent edit\n" {
		t.Fatal("concurrent edit lost")
	}
	for name, n := range f.Nodes {
		if strings.HasPrefix(name, "/home/dev/.pipal-root-") && n.Mode == fs.ModeDir|0700 {
			return
		}
	}
	t.Fatal("failed edit did not retain private staging directory")
}

func TestLazyVimStarterMatchesPinnedTree(t *testing.T) {
	blobs := map[string]string{
		".gitignore":              "cc5457ab807fad274a186d863d5b7c225948363d",
		".neoconf.json":           "7c480874658bdf329eb36d3e5aabd9bf9e0636a6",
		"LICENSE":                 "261eeb9e9f8b2b4b0d119366dda99c6fd7d35c64",
		"README.md":               "185280b0165c72d6005b4a319a8fc7ab40eada49",
		"init.lua":                "2514f9ed90d831793ec8b5ca4666040996d01e09",
		"lua/config/autocmds.lua": "4221e75867a5413b47250a33fcc7bab4afd406ad",
		"lua/config/keymaps.lua":  "2c134f7bc119a0f2b376b750965eb32559d37b05",
		"lua/config/lazy.lua":     "d73bfa104703557f2cb466d9c89485ae1d4f7be0",
		"lua/config/options.lua":  "3ea1454fa3580ee1ca5e9e9e03b87e5269aed64b",
		"lua/plugins/example.lua": "17f53d6f6f2429f0b13a07cdc8f4a63bcdc947a4",
		"stylua.toml":             "5d6c50dce955fe8b2d86106d4cc4616f5fc2fd59",
	}
	starter, err := fs.Sub(lazyvimStarter, "lazyvim")
	if err != nil {
		t.Fatal(err)
	}
	gitObject := func(kind string, body []byte) [sha1.Size]byte {
		return sha1.Sum(append(fmt.Appendf(nil, "%s %d\x00", kind, len(body)), body...))
	}
	var tree func(string) ([sha1.Size]byte, error)
	tree = func(dir string) ([sha1.Size]byte, error) {
		entries, err := fs.ReadDir(starter, dir)
		if err != nil {
			return [sha1.Size]byte{}, err
		}
		var data bytes.Buffer
		for _, e := range entries {
			p := path.Join(dir, e.Name())
			var digest [sha1.Size]byte
			mode := "100644"
			if e.IsDir() {
				mode = "40000"
				digest, err = tree(p)
			} else {
				var content []byte
				content, err = fs.ReadFile(starter, p)
				digest = gitObject("blob", content)
				if fmt.Sprintf("%x", digest) != blobs[p] {
					return digest, fmt.Errorf("unexpected Git blob for %s", p)
				}
				delete(blobs, p)
			}
			if err != nil {
				return digest, err
			}
			fmt.Fprintf(&data, "%s %s\x00", mode, e.Name())
			data.Write(digest[:])
		}
		return gitObject("tree", data.Bytes()), nil
	}
	digest, err := tree(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(blobs) != 0 || fmt.Sprintf("%x", digest) != "40894316c01237389aab089ca65cd8ec1b27500b" {
		t.Fatalf("wrong LazyVim tree %x, with %d missing blobs", digest, len(blobs))
	}
}
