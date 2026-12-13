#!/bin/bash
# Linux fixtures. No host account, allocation files, manager or Docker client.
set -eu
cd "${BASH_SOURCE[0]%/*}"
tmp=$(mktemp -d "$PWD/.fixtures.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
home=$tmp/home/dev
bin=$tmp/bin
run=$tmp/run/user/1234
units=$home/.config/systemd/user
unit=$units/docker.service
config=$home/.docker/config.json
meta=$home/.docker/contexts/meta/12b961af5feb3e9d39f93b2cefb9a1a944f18d02cca0cac2f04f5a982240605f
mkdir -p "$home" "$bin" "$tmp/ids" "$run"
for tool in awk jq find gnustat gnusha256sum; do
    ln -s "/usr/bin/${tool#gnu}" "$bin/$tool"
done

# Substitute only fixed host paths and IDs in the fixture copy. Keep the
# production prefix free of test switches. Both search paths are isolated.
# shellcheck disable=SC2016
sed -e "s|PATH=/usr/bin:/bin|PATH=$bin|" -e "s|/usr/bin|$bin|g" \
    -e "s|/run/user/|$tmp/run/user/|g" -e "s|/etc/sub|$tmp/ids/sub|g" \
    -e 's/$EUID/1234/g; s/${GROUPS\[0\]}/2345/g' scripts/probe > "$tmp/check"
if grep -Eq '/usr/bin|/etc/sub|PATH=/(bin|sbin)' "$tmp/check"; then exit 1; fi
cat >> "$tmp/check" <<'CHECK'
if [[ $1 == preflight ]]; then
    preflight
    printf '[%s,%s,%s]' "$service" "$enablement" "$context" >&3
else
    probe "$1"
fi
CHECK

cat > "$bin/systemctl" <<'FAKE'
#!/bin/bash
printf 'synthetic diagnostic\n' >&2
case "$*" in
    '--user list-sockets --state=active --full --no-legend --no-pager')
        printf B >&3
        printf '%s/bus %s dbus.service\n%s\n' "$XDG_RUNTIME_DIR" "${bus-dbus.socket}" "$extra"
        exit "${bus_error:-0}" ;;
    '--user show --all --property=LoadState,FragmentPath,DropInPaths,TriggeredBy,NeedDaemonReload,UnitFileState,ActiveState,SubState docker.service')
        printf S >&3
        printf '%s\n' "$properties"
        exit "${show_error:-0}" ;;
    *) printf X >&3; exit 2 ;;
esac
FAKE
cat > "$bin/docker" <<'FAKE'
#!/bin/bash
case "$*" in
    'context inspect --format {{.Name}}|{{.Endpoints.docker.Host}}')
        printf C >&3
        if [[ -n $warning ]]; then printf 'synthetic warning\n' >&2; fi
        printf '%s\n' "${effective-rootless|unix://$XDG_RUNTIME_DIR/docker.sock}"
        exit "${context_error:-0}" ;;
    'info --format {{range .SecurityOptions}}{{if eq . "name=rootless"}}rootless{{end}}{{end}}|{{.CgroupDriver}}|{{.CgroupVersion}}')
        printf I >&3
        printf 'synthetic diagnostic\n' >&2
        printf '%s\n' "${info-rootless|systemd|2}"
        exit "${info_error:-0}" ;;
    *) printf X >&3; exit 2 ;;
esac
FAKE
for tool in newuidmap newgidmap dockerd-rootless.sh dockerd-rootless-setuptool.sh; do
    printf '#!/bin/bash\nprintf X >&3\nexit 2\n' > "$bin/$tool"
done
chmod +x "$bin"/{docker,systemctl,newuidmap,newgidmap,dockerd-rootless*.sh}

# Bind synthetic socket nodes without a listener. Relative paths keep the
# names short even in a deep checkout.
socket() (
    cd "$run"
    /usr/bin/python3 -ISB -c 'import socket,sys; socket.socket(socket.AF_UNIX).bind(sys.argv[1])' "$1"
)

# B = user bus, S = service, C = context, I = engine. Compare the exact
# sequence separately from the two silent streams.
expect() {
    local code=0 trace
    trace=$(/usr/bin/env -i HOME="$home" USER=dev XDG_RUNTIME_DIR="$run" \
        PATH="$home/.local/bin:$bin" properties="$properties" "${@:4}" \
        /bin/bash "$tmp/check" "$3" </dev/null 3>&1 >"$tmp/out" 2>"$tmp/err") || code=$?
    if [[ $code != "$1" || $trace != "$2" || -s $tmp/out || -s $tmp/err ]]; then
        printf 'fixture line %s failed (%s exit %s, expected %s)\n' "${BASH_LINENO[0]}" "$3" "$code" "$1" >&2
        exit 1
    fi
}

properties='LoadState=not-found
FragmentPath=
DropInPaths=
TriggeredBy=
NeedDaemonReload=no
UnitFileState=
ActiveState=inactive
SubState=dead'
for tool in newuidmap newgidmap docker dockerd-rootless.sh dockerd-rootless-setuptool.sh jq; do
    mv "$bin/$tool" "$tmp/held"
    expect 1 '' setup
    mv "$tmp/held" "$bin/$tool"
done
expect 2 '' setup
echo 'dev:100000:65536' > "$tmp/ids/subuid"
echo '1234:200000:65536' > "$tmp/ids/subgid"
for file in "$tmp/ids"/sub{uid,gid}; do
    mv "$file" "$tmp/held"
    for invalid in '' 'other:100000:65536' 'dev:100000:65535' 'dev:100000:65536x' \
        'dev:1:65536' 'dev:4294967290:65536' $'dev:100000:40000\n1234:100001:40000'; do
        printf '%s\n' "$invalid" > "$file"
        expect 3 '' preflight
    done
    mv "$tmp/held" "$file"
done
printf '1234:132768:32768\ndev:100000:32768\n' > "$tmp/ids/subuid"
mv "$run" "$tmp/held"
expect 1 '' setup
mv "$tmp/held" "$run"
expect 1 '' setup
touch "$run/bus"
expect 2 '' preflight
rm "$run/bus"
socket bus
expect 2 B setup bus_error=1
expect 2 B preflight bus=other.socket
expect 2 BS setup show_error=1
expect 2 BS setup properties=
expect 1 BS setup
expect 0 'BS[missing,,missing]' preflight
[[ ! -e $home/.docker && ! -e $home/.config ]]

# Exact installer output with no flags, including the ExecStart space.
mkdir -p "$units"
space=' '
cat > "$unit" <<UNIT
[Unit]
Description=Docker Application Container Engine (Rootless)
Documentation=https://docs.docker.com/go/rootless/
Requires=dbus.socket

[Service]
Environment=PATH=/usr/bin:/sbin:/usr/sbin:/usr/bin:/bin
ExecStart=/usr/bin/dockerd-rootless.sh${space}
ExecReload=/bin/kill -s HUP \$MAINPID
TimeoutSec=0
RestartSec=2
Restart=always
StartLimitBurst=3
StartLimitInterval=60s
LimitNOFILE=infinity
LimitNPROC=infinity
LimitCORE=infinity
TasksMax=infinity
Delegate=yes
Type=notify
NotifyAccess=all
KillMode=mixed

[Install]
WantedBy=default.target
UNIT
expect 2 BS preflight
properties="LoadState=loaded
FragmentPath=$unit
DropInPaths=
TriggeredBy=
NeedDaemonReload=no
UnitFileState=disabled
ActiveState=inactive
SubState=dead"
expect 0 'BS[stopped,disabled,missing]' preflight
expect 1 BS setup
mv "$unit" "$tmp/held"
ln -s "$tmp/held" "$unit"
expect 2 BS preflight
rm "$unit"
ln "$tmp/held" "$unit"
expect 2 BS preflight
rm "$unit"
sed 's/Restart=always/Restart=no/' "$tmp/held" > "$unit"
expect 2 BS preflight
mv "$tmp/held" "$unit"
for conflict in "$properties"$'\nActiveState=inactive' "${properties/DropInPaths=/DropInPaths=override.conf}" \
    "${properties/TriggeredBy=/TriggeredBy=docker.socket}" "${properties/disabled/masked}" \
    "${properties/Reload=no/Reload=yes}" "${properties/"$unit"/elsewhere}"; do
    expect 2 BS preflight "properties=$conflict"
done

properties=${properties/disabled/enabled}
mkdir -p "$meta"
write_meta() {
    printf '{"Name":"rootless","Metadata":{"Description":"Rootless mode"},"Endpoints":{"docker":{"Host":"%s","SkipTLSVerify":false}}}\n' "$1" > "$meta/meta.json"
}
write_meta unix:///var/run/docker.sock
expect 2 '' preflight
write_meta "unix://$run/docker.sock"
expect 0 'BS[stopped,enabled,default]' preflight
echo '{"auths":{},"currentContext":"default"}' > "$config"
expect 0 'BS[stopped,enabled,default]' preflight
for invalid in '{' '{}{}' '{"currentContext":"custom"}' '{"cliPluginsExtraDirs":["."]}' '{"other":true}' \
    '{"currentContext":"custom","currentContext":"default"}' \
    '{"currentContext":"custom","current\u0043ontext":null}' \
    '{"currentContext":"rootless","nested":[{"a":{"x":1},"a":{"y":1}}]}'; do
    echo "$invalid" > "$config"
    expect 2 '' preflight
done
echo '{"currentContext":"rootless"}' > "$config"
cp "$meta/meta.json" "$tmp/original"
for duplicate in 's|"Host":|"Host":"unix:///other","Host":|' \
    's|"Description":|"Description":"other","Description":|' \
    's|"Name":|"Name":"other","Name":|'; do
    sed "$duplicate" "$tmp/original" > "$meta/meta.json"
    expect 2 '' preflight
done
mv "$tmp/original" "$meta/meta.json"

# Check every declaration, even if the canonical lookup would succeed.
other=$(dirname "$meta")/.other
mkdir "$other"
cp "$meta/meta.json" "$other/meta.json"
expect 2 '' preflight
echo '{"Name":"rootless","Endpoints":{"docker":{"Host":"unix:///other"}}}' > "$other/meta.json"
expect 2 '' setup
echo '{"Name":"rootless","Name":"other"}' > "$other/meta.json"
expect 2 '' preflight
mv "$other/meta.json" "$tmp/held"
ln -s "$tmp/held" "$other/meta.json"
expect 2 '' preflight
rm "$other/meta.json" "$tmp/held"
ln -s "$meta" "$other/link"
expect 2 '' preflight
rm "$other/link"
unrelated='{"Name":"other","Metadata":{},"Endpoints":{"docker":{"Host":"unix:///other"}}}'
echo "$unrelated" > "$other/meta.json"
expect 0 'BSC[stopped,enabled,rootless]' preflight

# Bound the work even for unrelated contexts. A failed listing is never empty.
printf '%*s' 1048576 '' >> "$other/meta.json"
expect 2 '' preflight
printf '{"Name":"other","data":[%s0]}' "$(printf '%s,' {1..4096})" > "$other/meta.json"
expect 2 '' preflight
printf '{"Name":"other","data":%s0%s}' "$(printf '[%.0s' {1..65})" "$(printf ']%.0s' {1..65})" > "$other/meta.json"
expect 2 '' preflight
echo "$unrelated" > "$other/meta.json"
mv "$bin/find" "$tmp/list"
expect 2 '' preflight
cat > "$bin/find" <<'FAKE'
#!/bin/bash
for ((i=0; i<513; i++)); do printf '%s\0' "$2"; done
FAKE
chmod +x "$bin/find"
expect 2 '' preflight
mv "$tmp/list" "$bin/find"

mv "$meta" "$tmp/held"
expect 2 '' preflight
mv "$tmp/held" "$meta"
mkdir "$home/.docker/cli-plugins"
expect 2 '' setup
rmdir "$home/.docker/cli-plugins"
expect 1 BSC setup
expect 0 'BSC[stopped,enabled,rootless]' preflight
expect 2 BSC preflight context_error=1
expect 2 BSC preflight warning=yes
expect 2 BSC setup effective="other|unix://$run/docker.sock"
expect 2 BSC setup effective='rootless|unix:///var/run/docker.sock'
for override in DOCKER_HOST DOCKER_CONTEXT DOCKER_CONFIG DOCKER_TLS_VERIFY XDG_CONFIG_HOME XDG_RUNTIME_DIR DBUS_SESSION_BUS_ADDRESS; do
    expect 2 '' setup "$override=other"
done
mkdir -p "$home/.local/bin"
ln -s "$bin/docker" "$home/.local/bin/docker"
expect 2 '' setup
rm "$home/.local/bin/docker"

socket docker.sock
expect 2 BS setup
properties=${properties/inactive/active}
properties=${properties/dead/running}
expect 2 B setup "extra=$run/docker.sock other.socket other.service"
expect 1 BSC setup "properties=${properties/enabled/enabled-runtime}"
expect 0 'BSC[running,disabled,rootless]' preflight "properties=${properties/enabled/disabled}"
expect 1 BSC setup "properties=${properties/enabled/disabled}"
mv "$run/docker.sock" "$tmp/held"
expect 2 BS setup
ln -s "$tmp/held" "$run/docker.sock"
expect 2 BS setup
mv -T "$tmp/held" "$run/docker.sock"
ln "$run/docker.sock" "$tmp/held"
expect 2 BS setup
rm "$tmp/held"
expect 0 'BSC[running,enabled,rootless]' preflight
expect 2 BSC setup effective='rootless|unix:///var/run/docker.sock'
write_meta unix:///var/run/docker.sock
expect 2 '' setup
write_meta "unix://$run/docker.sock"
for mode in setup driver v2; do
    expect 0 BSCI "$mode"
    expect 2 BSCI "$mode" info_error=1
    expect 2 BSCI "$mode" 'info=|systemd|2'
    expect 2 BSCI "$mode" info=
done
expect 0 BSCI setup 'info=rootless||'
expect 1 BSCI driver 'info=rootless|cgroupfs|2'
expect 0 BSCI v2 'info=rootless|cgroupfs|2'
expect 1 BSCI v2 'info=rootless|systemd|1'
expect 0 BSCI driver 'info=rootless|systemd|1'

rm "$config"
expect 1 BS setup
rm "$meta/meta.json"
expect 2 '' preflight
rmdir "$meta"
expect 0 'BS[running,enabled,missing]' preflight
expect 1 BS setup
[[ $(<"$other/meta.json") == "$unrelated" ]]
mkdir "$other/nested"
echo '{"Name":"rootless"}' > "$other/nested/meta.json"
expect 2 '' preflight
mv "$other/nested/meta.json" "$other/meta.json"
expect 2 '' preflight
[[ ! -e $meta && ! -e $config ]]
