# shellcheck shell=bash
# The build supplies the unit filename and digest. The developer owns the file.
set -euo pipefail
file=$HOME/.config/systemd/user/${unit:?}
export T3CODE_HOME=$HOME/.t3
runtime=$T3CODE_HOME/userdata/server-runtime.json

verify_unit() {
    uid=$(id -u) || exit 2
    [[ $uid =~ ^[1-9][0-9]*$ && $(id -un) == "$USER" ]] || exit 2
    [[ -e $file || -L $file ]] || exit 1
    [[ -f $file && -O $file && ! -L $file ]] || exit 2
    printf '%s  %s\n' "${digest:?}" "$file" | sha256sum --check --status || exit 2
}

loaded() {
    local state
    state=$(systemctl --user show "$unit" --all -p FragmentPath,DropInPaths,NeedDaemonReload) || exit 2
    grep -Fxq "FragmentPath=$file" <<<"$state" &&
        grep -Fxq 'DropInPaths=' <<<"$state" &&
        grep -Fxq 'NeedDaemonReload=no' <<<"$state"
}

active() {
    local state
    state=$(systemctl --user show "$unit" -p ActiveState --value) || exit 2
    case $state in
        active|reloading|refreshing) return 0 ;;
        inactive|failed|activating|deactivating) return 1 ;;
        *) exit 2 ;;
    esac
}

ready() {
    local pid sockets
    active || return 1
    pid=$(systemctl --user show "$unit" -p MainPID --value) || exit 2
    [[ $pid =~ ^[1-9][0-9]*$ && -f $runtime && ! -L $runtime ]] || return 1
    jq -se --argjson pid "$pid" 'length == 1 and
        (.[0] | .pid == $pid and .host == "127.0.0.1" and .port == 3773)' "$runtime" >/dev/null || return 1
    sockets=$(ss -H -ltnp 'sport = :3773') || exit 2
    [[ $sockets != *$'\n'* && $(awk '{print $4}' <<<"$sockets") == 127.0.0.1:3773 &&
        $sockets == *"pid=$pid,"* ]] || return 1
    curl -q --noproxy '*' -fs --max-time 2 http://127.0.0.1:3773/api/auth/session |
        jq -se 'length == 1 and (.[0] | .authenticated == false and (.auth | type == "object"))' >/dev/null
}

probe() {
    exec >/dev/null 2>&1
    verify_unit
    # A stopped manager is repairable by the preceding manager resource.
    local manager enabled
    manager=$(systemctl list-units --state=active,reloading,refreshing --no-legend --no-pager "user@$uid.service") || exit 2
    [[ -n $manager ]] || exit 1
    enabled=$(systemctl --user is-enabled "$unit") || {
        [[ $enabled == disabled ]] && exit 1
        exit 2
    }
    [[ $enabled == enabled ]] || exit 1
    loaded && ready || exit 1
}
