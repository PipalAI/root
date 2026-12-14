package cli_test

import (
	"bytes"
	"encoding/json"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/PipalAI/root"
	"github.com/PipalAI/root/internal/cli"
	"github.com/PipalAI/root/internal/paths"
	"github.com/PipalAI/root/internal/system/systemtest"
)

type reportContract struct {
	Schema    int
	Command   string
	ExitCode  int `json:"exit_code"`
	Complete  bool
	Extra     []string `json:"extra_components"`
	Findings  []map[string]string
	Resources []struct {
		Component, ID, State, Message, Check  string
		Skipped, Waiting, Preserved, Replaces bool
		Last                                  *struct {
			Started  string
			ExitCode *int `json:"exit_code"`
		}
	}
}

// Check the command boundary even on terminals, where text output can include color.
func inspectJSON(t *testing.T, f *systemtest.Fake, args []string, code int, complete bool, extras ...func(root.Config) root.Component) reportContract {
	t.Helper()
	f.Terminal, f.Calls = true, nil
	var out, diag bytes.Buffer
	got := cli.MainInput(t.Context(), append(args, "--json"), f, nil, &out, &diag, extras...)
	var r reportContract
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Schema != 1 || r.Command != args[0] ||
		got != code || r.ExitCode != code || r.Complete != complete || r.Extra == nil ||
		complete && diag.Len() != 0 || len(f.Mutations()) != 0 {
		t.Fatalf("%v: code %d, parse error %v, writes %v\n%s%s", args, got, err, f.Mutations(), &out, &diag)
	}
	for _, marker := range []string{"private-fixture", "#!/", "\x1b", `\u001b`, systemtest.TestKey()} {
		if strings.Contains(out.String()+diag.String(), marker) {
			t.Fatalf("%v leaked a fixture or terminal escape", args)
		}
	}
	return r
}

func TestJSONDoctor(t *testing.T) {
	f := systemtest.Workbench()
	f.UID = 1000
	r := inspectJSON(t, f, []string{"doctor"}, 0, true)
	if len(r.Findings) != 11 || r.Findings[0]["title"] != "Platform" || r.Findings[0]["message"] == "" ||
		r.Findings[4]["status"] != "unknown" || r.Findings[5]["status"] != "unknown" {
		t.Fatal(r)
	}
	f.File(paths.Config, "invalid = 'private-fixture'\n", 0, 0644)
	r = inspectJSON(t, f, []string{"doctor"}, 1, true)
	if len(r.Findings) != 11 || r.Findings[2]["status"] != "fail" || r.Findings[3]["status"] != "skip" {
		t.Fatal(r)
	}
	inspectJSON(t, f, []string{"doctor", "--config", "/missing"}, 2, false)
	f.Kernel = "darwin"
	r = inspectJSON(t, f, []string{"doctor"}, 3, false)
	if len(r.Findings) != 1 || r.Findings[0]["status"] != "fail" {
		t.Fatal(r)
	}
}

func TestJSONInspection(t *testing.T) {
	f := systemtest.Workbench()
	f.File("/etc/demo", "private-fixture", 1000, 0644)
	guarded := root.Unless(root.RootFile("/etc/other", "private-fixture"), func(root.Facts) (string, error) {
		return "token=private-fixture\n" + systemtest.TestKey(), nil
	})
	f.File("/etc/update", "existing", 0, 0644)
	extra := component(root.OwnedFile("/etc/demo", "private-fixture", 0644), guarded,
		root.OwnedFile("/etc/update", "private-fixture", 0644))
	first := func(root.Config) root.Component { return root.Component{Name: "webapp"} }
	for _, command := range []string{"plan", "status"} {
		r := inspectJSON(t, f, []string{command, "--exit-code"}, 10, true, first, extra)
		rows := r.Resources
		if !slices.Equal(r.Extra, []string{"webapp", "demo"}) || len(rows) < 3 || rows[0].Component != "account" ||
			rows[0].State != "present" || !rows[len(rows)-3].Preserved || !rows[len(rows)-2].Skipped ||
			!strings.Contains(rows[len(rows)-2].Message, "[redacted]") || !rows[len(rows)-1].Replaces {
			t.Fatal(r)
		}
		inspectJSON(t, f, []string{command}, 0, true)
		inspectJSON(t, f, []string{command, "--config", "/missing"}, 2, false)
	}
}

func TestJSONCheckAndAttempt(t *testing.T) {
	f := systemtest.Workbench()
	op := job("operation")
	op.Check = op.Body
	op.Body += "# private-fixture\n"
	factory := component(op)
	scriptCLI(t, f, factory, 0, "apply", "--yes")
	const start = "2026-01-01T00:00:00Z"
	for _, tc := range []struct {
		record, state, health string
		probe, code           int
	}{
		{"", "present", "healthy", 0, 0},
		{"0", "present", "healthy", 0, 0},
		{"0", "attention", "unhealthy", 1, 10},
		{"7", "attention", "healthy", 0, 10},
		{"-", "attention", "healthy", 0, 10},
		{"private-fixture", "error", "healthy", 0, 1},
	} {
		if tc.record != "" {
			f.File(recordPath, start+" "+tc.record+"\n", 0, 0644)
		}
		f.Script(root.Result{Code: tc.probe, Out: "private-fixture", Err: "private-fixture"}, jobPath+".check")
		r := inspectJSON(t, f, []string{"status", "--exit-code"}, tc.code, tc.code != 1, factory)
		row := r.Resources[len(r.Resources)-1]
		probes := 0
		for _, call := range f.Calls {
			if call.Method == "ObserveScript" {
				probes++
			}
		}
		if row.ID != "demo/job" || row.State != tc.state || row.Check != tc.health || probes != 1 {
			t.Fatal(tc, row, probes)
		}
		last := row.Last
		if tc.code == 1 {
			if last != nil {
				t.Fatal(last)
			}
			continue
		}
		if last == nil {
			t.Fatal("missing operation history")
		}
		switch tc.record {
		case "":
			if last.Started != "" || last.ExitCode != nil {
				t.Fatal(last)
			}
		case "-":
			if last.Started != start || last.ExitCode != nil {
				t.Fatal(last)
			}
		default:
			if last.Started != start || last.ExitCode == nil || strconv.Itoa(*last.ExitCode) != tc.record {
				t.Fatal(tc, last)
			}
		}
	}
	// A plan reads neither the operation's probe nor its malformed attempt.
	r := inspectJSON(t, f, []string{"plan", "--exit-code"}, 0, true, factory)
	if row := r.Resources[len(r.Resources)-1]; row.Check != "" || row.Last != nil {
		t.Fatal(row)
	}
	f.File(recordPath, start+" 7\n", 0, 0644)
	f.File(jobPath+".check", "private-fixture", 0, 0755)
	r = inspectJSON(t, f, []string{"status", "--exit-code"}, 10, true, factory)
	row := r.Resources[len(r.Resources)-1]
	if row.State != "pending" || !row.Replaces || row.Check != "unavailable" || row.Last == nil || row.Last.ExitCode == nil || *row.Last.ExitCode != 7 {
		t.Fatal(row)
	}
}

func TestJSONWriteFailure(t *testing.T) {
	f := systemtest.Workbench()
	reader, writer := io.Pipe()
	reader.Close()
	var diag bytes.Buffer
	if code := cli.MainInput(t.Context(), []string{"plan", "--json", "--exit-code"}, f, nil, writer, &diag); code != 1 || diag.Len() == 0 || len(f.Mutations()) > 0 {
		t.Fatal(code, diag.String(), f.Mutations())
	}
}

func TestJSONUnavailableProbe(t *testing.T) {
	f := systemtest.Workbench()
	setup := job("setup")
	f.File(jobPath, setup.Body, 0, 0755)
	f.File(jobPath+".check", setup.Check, 0, 0755)
	f.UID = 1000
	for _, command := range []string{"plan", "status"} {
		r := inspectJSON(t, f, []string{command, "--exit-code"}, 10, true, component(setup))
		row := r.Resources[len(r.Resources)-1]
		if row.ID != "demo/job" || row.Check != "unavailable" || row.Last != nil || row.Skipped {
			t.Fatal(row)
		}
		for _, call := range f.Calls {
			if call.Method == "ObserveScript" {
				t.Fatal("root probe ran as developer")
			}
		}
	}
}
