package system_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PipalAI/pipal-root"
	"github.com/PipalAI/pipal-root/internal/cli"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
	"github.com/PipalAI/pipal-root/internal/system/systemtest"
)

type declaredProbe struct {
	id      string
	dev     [][]string
	inspect func(root.Facts)
	apply   func(context.Context, root.System) error
}

func (p declaredProbe) ID() string                        { return p.id }
func (p declaredProbe) Vectors() ([][]string, [][]string) { return nil, p.dev }
func (p declaredProbe) Inspect(f root.Facts) (bool, string, error) {
	p.inspect(f)
	return p.apply != nil, "", nil
}
func (p declaredProbe) Apply(ctx context.Context, s root.System) error {
	if p.apply == nil {
		panic("converged policy probe must not apply")
	}
	return p.apply(ctx, s)
}

func TestDeclaredVectorInvocation(t *testing.T) {
	f := systemtest.Workbench()
	rootVector := []string{"/usr/bin/systemctl", "restart", "test-app.service"}
	devVector := []string{"/usr/bin/git", "init", "--", "projects/test-app"}
	shared := []string{"/usr/bin/true"}
	f.Script(root.Result{}, shared...)
	query := []string{"/usr/bin/gnutest", "-d", "/var/lib/test-app"}
	f.Script(root.Result{}, query...)
	u := f.Accounts["dev"]
	probe := declaredProbe{id: "vector-check", dev: [][]string{devVector, shared}, inspect: func(ro root.Facts) {
		if !system.CanExecuteForTest(shared) || system.DeveloperVector(u, shared) == nil {
			t.Fatal("a vector declared for both identities must be available to both")
		}
		if !system.CanExecuteForTest(rootVector) || system.CanExecuteForTest(devVector) ||
			system.DeveloperVector(u, rootVector) != nil || system.DeveloperVector(u, devVector) == nil ||
			system.CanExecuteForTest(append(slices.Clone(rootVector), "extra")) ||
			system.DeveloperVector(u, devVector[:len(devVector)-1]) != nil ||
			ro.Query(rootVector...).Code != -1 || ro.Query(devVector...).Code != -1 || ro.Query(query...).Code != 0 {
			t.Fatal("query, root and developer vectors must stay on their own surfaces")
		}
	}}
	stop := errors.New("probe stops apply")
	probe.apply = func(ctx context.Context, s root.System) error {
		for _, a := range [][]string{rootVector, devVector[:len(devVector)-1]} {
			if _, err := s.DevExecute(ctx, u, a, time.Minute); !errors.Is(err, fs.ErrPermission) {
				t.Fatal("developer near miss or root vector admitted", err)
			}
		}
		wrong := u
		wrong.UID++
		for _, euid := range []int{0, u.UID} {
			f.UID = euid
			testUser := wrong
			if euid != 0 {
				testUser = u
			}
			if _, err := s.DevExecute(ctx, testUser, devVector, time.Minute); !errors.Is(err, fs.ErrPermission) {
				t.Fatal("developer identity or administration session skipped", err)
			}
		}
		f.UID = 0
		for _, a := range [][]string{devVector, query, append(slices.Clone(rootVector), "extra")} {
			f.Script(root.Result{}, a...)
			if _, err := s.ExecuteContext(ctx, a, time.Minute); !errors.Is(err, fs.ErrPermission) {
				t.Fatal("undeclared root execution", a, err)
			}
		}
		if _, err := s.ExecuteContext(ctx, shared, time.Minute); err != nil {
			t.Fatal("dual declaration refused", err)
		}
		if _, err := s.DevExecute(ctx, u, devVector, time.Minute); err != nil {
			t.Fatal(err)
		}
		return stop
	}
	checkAdmission := func(root.Config) root.Component {
		skip := func(root.Facts) (string, error) { return "", nil }
		return root.Component{
			Name:  "declared",
			Query: func(a []string) bool { return slices.Equal(a, query) },
			Resources: []root.Resource{
				root.Unless(root.OwnedFile("/etc/test-app.ini", "", 0644, rootVector, shared), func(root.Facts) (string, error) {
					return "temporarily skipped", nil
				}),
				root.Unless(root.Unless(probe, skip), skip),
			},
		}
	}
	for _, args := range [][]string{{"plan"}, {"status"}, {"apply", "--yes"}} {
		f.Calls = nil
		var out, stderr bytes.Buffer
		got := cli.MainInput(context.Background(), args, f, nil, &out, &stderr, checkAdmission)
		if args[0] == "apply" {
			if got != 1 || !strings.Contains(stderr.String(), stop.Error()) {
				t.Fatal(got, stderr.String())
			}
			var calls int
			for _, c := range f.Mutations() {
				if c.Method == "DevExecute" {
					calls++
					if !slices.Equal(c.Args[len(c.Args)-len(devVector):], devVector) {
						t.Fatal(c)
					}
				}
			}
			if calls != 1 {
				t.Fatalf("developer executed %d times", calls)
			}
		} else if got != 0 || len(f.Mutations()) != 0 {
			t.Fatal(got, stderr.String(), f.Mutations())
		}
		if system.CanExecuteForTest(rootVector) || system.DeveloperVector(u, devVector) != nil ||
			system.NewReadOnly(f).Query(query...).Code != -1 {
			t.Fatal("policy leaked out of the invocation")
		}
	}
}

func TestStockFileFollowUpAdmission(t *testing.T) {
	modprobe := []string{"/usr/sbin/modprobe", "nf_tables"}
	sysctl := []string{"/usr/sbin/sysctl", "-e", "-p", "/etc/sysctl.d/60-pipal-root.conf"}
	for _, tc := range []struct {
		config string
		want   []string
	}{{"", nil}, {"[docker]\nrootless = true", modprobe}, {"[baseline]\ntuning = true", sysctl}} {
		f := systemtest.Workbench()
		f.VendorHost()
		f.Dir("/etc/sysctl.d", 0, 0755)
		f.Nodes[paths.Config].Data += tc.config
		probe := declaredProbe{id: "commands", inspect: func(root.Facts) {
			for _, argv := range [][]string{modprobe, sysctl, {"modprobe", "nf_tables"}, {modprobe[0], "overlay"},
				{modprobe[0], "nf_tables", "extra"}, {sysctl[0], "-p", sysctl[3]}, {sysctl[0], "-e", "-p", "/etc/other.conf"}} {
				if system.CanExecuteForTest(argv) != slices.Equal(argv, tc.want) {
					t.Errorf("unexpected admission for %q with %q", argv, tc.config)
				}
			}
		}}
		extra := func(root.Config) root.Component {
			return root.Component{Name: "probe", Resources: []root.Resource{probe}}
		}
		var out bytes.Buffer
		code := cli.MainInput(t.Context(), []string{"plan"}, f, nil, &out, &out, extra)
		if code != 0 || !strings.Contains(out.String(), "probe/commands") || len(f.Mutations()) != 0 {
			t.Fatalf("plan with %q: %d %s", tc.config, code, out.String())
		}
	}
}

func TestInvocationCommandIsolation(t *testing.T) {
	f := systemtest.Workbench()
	query := []string{"/usr/bin/systemctl", "show", "--property=LoadState", "webapp.service"}
	execute := []string{"/usr/bin/systemctl", "is-active", "webapp.service"}
	f.Script(root.Result{Out: "loaded"}, query...)
	var built []string
	var called int
	extra := func(cfg root.Config) root.Component {
		built = append(built, cfg.Developer)
		return root.Component{
			Name: "webapp",
			Query: func(a []string) bool {
				return cfg.Developer == "dev" && slices.Equal(a, query)
			},
			Execute: func(a []string) bool {
				return cfg.Developer == "dev" && slices.Equal(a, execute)
			},
			Resources: []root.Resource{declaredProbe{id: "spool", inspect: func(f root.Facts) {
				called++
				if _, ok := f.(root.System); ok {
					t.Fatal("inspection exposes execute surface")
				}
				if f.Query(query...).Out != "loaded" || f.Query(execute...).Code != -1 {
					t.Fatal("unexpected query admission")
				}
				if !system.CanExecuteForTest(execute) || system.CanExecuteForTest(query) {
					t.Fatal("unexpected execute admission")
				}
			}}},
		}
	}
	var out, stderr bytes.Buffer
	run := func(command string, factories ...func(root.Config) root.Component) {
		t.Helper()
		if code := cli.MainInput(context.Background(), []string{command}, f, nil, &out, &stderr, factories...); code != 0 {
			t.Fatalf("%s exited %d: %s", command, code, &stderr)
		}
	}
	for range 2 {
		run("plan", extra)
		if !strings.Contains(out.String(), "webapp/spool") {
			t.Fatal(out.String())
		}
		run("plan")
		if system.NewReadOnly(f).Query(query...).Code != -1 || system.CanExecuteForTest(execute) {
			t.Fatal("stock admitted a custom vector after custom invocation")
		}
	}
	if called != 2 || !slices.Equal(built, []string{"", "dev", "", "dev"}) {
		t.Fatalf("inspections=%d configs=%v", called, built)
	}
}
