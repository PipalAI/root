"""Exercise the user service in a temporary home with simulated systemd, T3 and sockets."""
from hashlib import sha256
import json
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory

here = Path(__file__).parent
unit = (here / "testdata/editor.service").read_bytes()
prefix = f"#!/bin/bash\nunit=editor.service\ndigest={sha256(unit).hexdigest()}\n"
common = prefix + (here / "scripts/service.sh").read_text()
actions = common + (here / "scripts/manage.sh").read_text()
status = {"lan": {"enabled": False}, "connect": {"enabled": False}, "service": {"installed": False}}
state = {"host": "127.0.0.1", "port": 3773, "pid": 42, "serverVersion": "1.0.0"}

with TemporaryDirectory() as tmp:
    home = Path(tmp)
    tools = home / ".local/bin"
    tools.mkdir(parents=True)
    file = home / ".config/systemd/user/editor.service"
    file.parent.mkdir(parents=True)
    runtime = home / ".t3/userdata/server-runtime.json"
    runtime.parent.mkdir(parents=True)
    runtime.write_text(json.dumps(state))
    log = home / "actions"
    log.touch()

    def tool(name, body):
        script = tools / name
        script.write_text("#!/bin/bash\nset -eu\n" + body)
        script.chmod(0o700)

    tool("id", 'if [[ $1 == -u ]]; then echo "${ACCOUNT-1234}"; else echo dev; fi')
    tool("sleep", "exit 0")
    tool("systemctl", """
case $* in
    "list-units --state=active,reloading,refreshing --no-legend --no-pager user@1234.service")
        [[ -n ${STOPPED-} ]] || echo user@1234.service ;;
    "--user is-enabled editor.service")
        [[ -z ${ENABLE_ERROR-} ]]
        if [[ -e enabled ]]; then echo enabled; else echo disabled; exit 1; fi ;;
    "--user show editor.service --all -p FragmentPath,DropInPaths,NeedDaemonReload,ActiveState,MainPID")
        echo show >> queries
        [[ -z ${FAIL-} ]]
        if [[ -e active ]]; then echo "ActiveState=${ACTIVE-active}"; else echo ActiveState=inactive; fi
        echo "MainPID=${MAIN_PID-42}"
        echo "FragmentPath=${FRAGMENT-$HOME/.config/systemd/user/editor.service}"
        if [[ -z ${MISSING-} ]]; then echo "DropInPaths=${DROPIN-}"; fi
        echo "NeedDaemonReload=${RELOAD-no}" ;;
    "--user daemon-reload") echo reload >> actions ;;
    "--user enable --now editor.service") echo enable >> actions; touch active enabled ;;
    "--user restart editor.service")
        echo restart >> actions
        if [[ -z ${STALE-} ]]; then sed -i 's/1.0.0/1.1.0/' .t3/userdata/server-runtime.json; fi ;;
    *) exit 2 ;;
esac
""")
    tool("ss", """
if [[ -e active || -n ${BIND-} ]]; then
    echo "LISTEN 0 128 ${BIND-127.0.0.1}:3773 0.0.0.0:* users:((t3,pid=${PID-42},fd=7))"
    if [[ -n ${EXTRA-} ]]; then echo "LISTEN 0 128 [::]:3773 [::]:*"; fi
fi
""")
    tool("curl", """
[[ $* == "-q --noproxy * -fs --max-time 2 http://127.0.0.1:3773/api/auth/session" ]]
echo "$SESSION"
""")
    tool("t3", """
[[ $T3CODE_HOME == "$HOME/.t3" ]]
echo "$*" >> actions
case $* in
    "status --json") echo "$STATUS" ;;
    "--version") if [[ -e upgraded ]]; then echo 't3 v1.1.0'; else echo 't3 v1.0.0'; fi ;;
    "update --channel stable")
        [[ -z ${ERROR-} ]]
        if [[ -n ${DOWN-} ]]; then rm active; fi
        if [[ -n ${UPGRADE-} ]]; then touch upgraded; fi ;;
    *) exit 2 ;;
esac
""")

    def run(command, code=0, **options):
        body = common if command == "probe" else actions
        env = dict(USER="dev", HOME=tmp, PATH=f"{tools}:/usr/bin:/bin", STATUS=json.dumps(status),
                   SESSION='{"authenticated":false,"auth":{}}')
        log.write_text("")
        queries = home / "queries"
        queries.write_text("")
        r = subprocess.run(["/bin/bash", "-c", body + command + "\n"], env=env | options,
                           cwd=tmp, capture_output=True, timeout=10)
        assert r.returncode == code, (command, options, r.returncode, r.stderr)
        calls = log.read_text().splitlines()
        if command == "probe":
            assert not calls and not r.stdout and not r.stderr
            if code == 0:
                assert queries.read_text() == "show\n"
        return calls

    run("probe", 1)
    file.symlink_to(here.resolve() / "testdata/editor.service")
    run("probe", 2)
    file.unlink()
    file.write_bytes(unit + b"# changed\n")
    assert not run("setup", 2)
    file.write_bytes(unit)
    assert not run("setup", 2, ACCOUNT="0")
    assert not run("update", 2, USER="other")
    assert run("setup", 2, FAIL="yes") == ["status --json"]
    assert run("setup", 1, BIND="127.0.0.1") == ["status --json"]
    for key in status:
        flag = next(iter(status[key]))
        unsafe = json.dumps(status | {key: {flag: True}})
        for action in ("setup", "update"):
            assert run(action, 1, STATUS=unsafe) == ["status --json"]
    assert run("setup") == ["status --json", "reload", "enable"]
    run("probe")
    run("probe", 1, STOPPED="yes")
    run("probe", 2, ENABLE_ERROR="yes")
    run("probe", 2, ACTIVE="unknown")
    run("probe", ACTIVE="reloading")
    run("probe", ACTIVE="refreshing")
    for fault in (dict(FAIL="yes"), dict(FRAGMENT="/other"), dict(DROPIN="local.conf"),
                  dict(MISSING="yes"), dict(MAIN_PID=""), dict(MAIN_PID="0"),
                  dict(RELOAD="yes"), dict(PID="420"), dict(BIND="0.0.0.0"), dict(EXTRA="yes"),
                  dict(SESSION='{"authenticated":true,"auth":{}}'), dict(SESSION='{}')):
        code = 2 if "FAIL" in fault else 1
        run("probe", code, **fault)
        for action in ("setup", "update"):
            assert run(action, code, **fault) == ["status --json"]
    for drift in (dict(host="0.0.0.0"), dict(port=3774), dict(pid=43)):
        runtime.write_text(json.dumps(state | drift))
        run("probe", 1)
        assert run("update", 1) == ["status --json"]
    runtime.write_text(json.dumps(state))
    (home / "enabled").unlink()
    run("probe", 1)
    assert run("setup") == ["status --json", "reload", "enable"]
    update = ["status --json", "--version", "update --channel stable"]
    assert run("update", 1, ERROR="yes") == update
    assert run("update") == update + ["--version"]
    assert run("update", 1, DOWN="yes") == update + ["--version"]
    assert run("setup") == ["status --json", "reload", "enable"]
    assert run("update", 1, UPGRADE="yes", STALE="yes") == update + ["--version", "restart"]
    assert run("update") == update + ["--version", "restart"]
    run("probe")
