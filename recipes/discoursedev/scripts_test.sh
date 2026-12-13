#!/bin/bash
# Execute only fixture programs, with a private HOME, PATH and install tree.
set -euo pipefail
export PATH=/usr/bin:/bin
cd "${BASH_SOURCE[0]%/*}"
tmp=$(mktemp -d "$PWD/.test.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
home="$tmp/home/dev-alt"
data="$home/.local/share/mise"
tool="$data/installs/github-discourse-dv"
pending="$tool/.pipal-root-dv.pending"
shim="$data/shims/dv"
config="$home/.config/mise"
pin="$config/conf.d/dv.toml"
mise="$tmp/usr/local/bin/mise"
target="$tmp/opt/pipal-root/mise-2026.12.6/mise"
version=1.0.116
exe="$tool/$version/dv"
amd=b9825e6792ad90bda5573076581a6b39de658dac6dabd247530683a89546169e
arm=ab4db24c163f217f890af046fc415cba56687c448c358a42d30fb04afff69bd4

mkdir -p "$home" "${target%/*}" "${mise%/*}"
for script in dv dv.check; do
    # Use only fixture paths and verifier bytes. Simulate an abrupt stop
    # immediately after a successful rename, without Python cleanup.
    sed -e 's@Path("/usr/local/bin/mise")@Path(os.environ["FIXTURE"]) / "usr/local/bin/mise"@' \
        -e 's@str(MISE.readlink())@str(MISE.readlink())[len(os.environ["FIXTURE"]):]@' \
        -e 's@MISE_DIGESTS\[arch\]@os.environ["EXPECTED_MISE"]@' \
        -e '/if rename(-100/i\    if os.environ["FAIL"] == "occupy" and target == PIN: target.write_bytes(b"occupied")' \
        -e '/raise OSError(ctypes.get_errno()/a\    if os.environ["STOP"] == target.name: os._exit(137)' \
        -e 's@os.uname().machine@os.environ["MACHINE"]@' \
        scripts/common.py "scripts/$script" > "$tmp/$script"
    grep -Fxq 'MISE = Path(os.environ["FIXTURE"]) / "usr/local/bin/mise"' "$tmp/$script"
    chmod 700 "$tmp/$script"
done

cat > "$tmp/binary" <<'BINARY'
#!/bin/bash
set -eu
[[ $# == 1 && $1 == version && $DV_SKIP_UPDATE_CHECK == 1 && $USER == dev-alt ]]
[[ $0 == */installs/github-discourse-dv/*/dv ]]
printf 'version %s\n' "$0" >> "$FIXTURE/calls"
printf 'diagnostic\n' >&2
case $FAIL in
    child) exit 1 ;;
    extra) printf 'unexpected line\n' ;;
    wrong) VERSION=${VERSION}0 ;;
esac
printf 'dv version %s (commit: a1b2c3d, built: 2026-01-01T00:00:00Z)\n' "$VERSION"
BINARY
cat > "$target" <<'FAKE'
#!/bin/bash
set -eu
printf 'mise %s\n' "$*" >> "$FIXTURE/calls"
printf 'diagnostic\n' >&2
[[ $PWD == "$HOME" && $USER == dev-alt && $MISE_AUTO_INSTALL == 0 && $MISE_NO_HOOKS == 1 ]]
case "$1" in
    --no-config)
        [[ $HOME == "$FIXTURE/home/dev-alt/.local/share/mise/"* && $MISE_DATA_DIR == "$HOME/.local/share/mise" ]]
        [[ $# == 3 && $2 == install && $3 == "github:discourse/dv[asset_pattern=dv_${VERSION}_linux_${ARCH}.tar.gz,checksum=sha256:$SHA]@$VERSION" ]]
        dir="$MISE_DATA_DIR/installs/github-discourse-dv"
        mkdir -p "$dir/$VERSION"
        [[ $FAIL != checksum ]] || exit 1
        cp "$FIXTURE/binary" "$dir/$VERSION/dv"
        touch "$dir/.mise.backend.toml" "$dir/$VERSION/LICENSE" "$dir/$VERSION/README.md"
        if [[ $FAIL == race ]]; then printf 'foreign\n' > "$PIN"; fi
        if [[ $FAIL == incomplete ]]; then rm "$dir/$VERSION/dv"; fi
        ;;
    ls)
        [[ $* == 'ls --current --json github:discourse/dv' && $MISE_OFFLINE == 1 && -f $PIN ]]
        [[ $FAIL != query ]] || exit 1
        if [[ $FAIL == override ]]; then PIN="$HOME/.mise.toml"; fi
        printf '[{"source":{"path":"%s"},"version":"%s","requested_version":"%s","active":true}]\n' "$PIN" "$VERSION" "$VERSION"
        ;;
    which)
        [[ $* == 'which dv' && $HOME == "$FIXTURE/home/dev-alt" && $MISE_OFFLINE == 1 ]]
        if [[ $FAIL == which ]]; then printf '%s/.local/bin/dv\n' "$HOME"; exit; fi
        printf '%s/.local/share/mise/installs/github-discourse-dv/%s/dv\n' "$HOME" "$VERSION"
        ;;
    *) exit 4 ;;
esac
FAKE
chmod 700 "$tmp/binary" "$target"
expected_mise=$(sha256sum "$target")
other="$tmp/opt/pipal-root/mise-2026.12.5/mise"
mkdir -p "${other%/*}"
cp "$target" "$other"

snapshot() {
    (cd "$home" && find . -printf '%p %y %l %m %U %G %s %T@ %n\n' && find . -type f -exec sha256sum {} +)
}

expect() {
    local before code=0
    : > "$tmp/calls"
    if [[ $1 == dv.check ]]; then before=$(snapshot); fi
    (cd "$home" && /usr/bin/env -i HOME="$home" USER=dev-alt XDG_RUNTIME_DIR="$tmp/run/user/1234" \
        PATH="$home/.local/bin:$data/shims:${mise%/*}:/usr/bin:/bin" LANG=C.UTF-8 LC_ALL=C.UTF-8 \
        FIXTURE="$tmp" PIN="$pin" VERSION="$version" MACHINE="${machine:-x86_64}" ARCH="${arch:-amd64}" \
        EXPECTED_MISE="${expected_mise%% *}" STOP="${stop:-}" \
        SHA="${sha:-$amd}" FAIL="${fail:-}" "$tmp/$1" </dev/null) >"$tmp/out" 2>"$tmp/err" || code=$?
    if [[ $code != "$2" || -s $tmp/out ]] || { [[ $1 == dv.check ]] &&
        { [[ -s $tmp/err || $(snapshot) != "$before" ]] || grep -q '^mise ' "$tmp/calls"; }; }; then
        printf '%s line %s got %s, expected %s\n' "$1" "${BASH_LINENO[0]}" "$code" "$2" >&2
        cat "$tmp/err" "$tmp/calls" >&2
        exit 1
    fi
}

# Workbench can supply a missing launcher and seed. Never substitute a foreign one.
expect dv.check 1
touch "$mise"
expect dv.check 2
rm "$mise"
ln -s "$other" "$mise"
expect dv.check 2
expect dv 1
[[ ! -s $tmp/calls ]]
rm "$mise"
ln -s "$target" "$mise"
expected_mise=wrong expect dv.check 2
expected_mise=wrong expect dv 1
[[ ! -s $tmp/calls ]]
mkdir -p "$config/conf.d" "$home/.local/bin"
printf '[tools]\nnode = "26.15.0"\n' > "$config/config.toml"
go="$config/conf.d/go.toml"
lazy="$config/conf.d/lazygit.toml"
printf '[tools]\ngo = "1.27.5"\n' > "$go"
printf '[tools]\nlazygit = "0.60.0"\n' > "$lazy"
pins() { stat -c '%i %y %a' "$go" "$lazy"; sha256sum "$go" "$lazy"; }
saved=$(pins)
expect dv.check 1
mkdir -p "$tool"
expect dv.check 2
expect dv 1
rmdir "$tool"
fragment="$config/conf.d/other.toml"
for bad in '"dv" = "1.2.3"' '"github:discourse/dv" = "1.2.3"' 'go = "1.2.3"' 'golang = "1.2.3"' \
           'node = "1.2.3"' 'bad = "latest"' 'bad = "1.2.3' $'ok = "1.2.3"\n[hooks]\nenter = "false"'; do
    printf '[tools]\n%s\n' "$bad" > "$fragment"
    expect dv.check 2
    expect dv 1
    [[ ! -s $tmp/calls ]]
done
rm "$fragment"
ln -s "$go" "$fragment"
expect dv.check 2
rm "$fragment"
ln "$go" "$tmp/hard"
expect dv.check 2
rm "$tmp/hard"
touch "$home/.mise.toml"
expect dv.check 2
rm "$home/.mise.toml"
fail=checksum expect dv 1
[[ ! -e $pin && ! -e $exe ]]
fail=incomplete expect dv 1
[[ ! -e $pin && ! -e $exe ]]
fail=wrong expect dv 1
[[ ! -e $pin && ! -e $exe ]]
fail=race expect dv 1
[[ $(cat "$pin") == foreign ]]
expect dv.check 2
rm "$pin"
fail=occupy expect dv 1
[[ $(cat "$pin") == occupied && ! -e $exe ]]
rm "$pin"
stop=dv.toml expect dv 137
[[ -f $pin && $(stat -c %h "$pin") == 1 && ! -e $exe ]]
original=$(stat -c '%i %y' "$pin")
expect dv.check 1
stop=LICENSE expect dv 137
[[ -f $pending && ! -e $exe ]]
expect dv.check 1
stop=dv expect dv 137
[[ -f $pending && -x $exe && ! -e $shim ]]
expect dv.check 1
fail=override expect dv 1
expect dv.check 1
expect dv 0
[[ ! -e $pending && $(pins) == "$saved" ]]
[[ $(stat -c '%i %y' "$pin") == "$original" && -x $exe && -L $shim ]]
grep -Fxq "checksum = \"sha256:$amd\"" "$pin"

# Neither cold nor stale update/tracking state can cause a mise or shim dispatch.
expect dv.check 0
[[ $(cat "$tmp/calls") == "version $exe" ]]
ln -sfn "$other" "$mise"
expect dv.check 0
[[ $(cat "$tmp/calls") == "version $exe" ]]
ln -sfn "$target" "$mise"
printf '[tools]\n"rust" = "1.90.0"\n' > "$fragment"
expect dv.check 0
grep -Fxq '"rust" = "1.90.0"' "$fragment"
mkdir -p "$home/.local/state/mise/tracked-configs" "$home/.cache/mise" "$home/.config/dv"
touch -t 200001010000 "$home/.local/state/mise/tracked-configs/stale" "$home/.config/dv/update-state.json"
expect dv.check 0
for fail in wrong extra child; do expect dv.check 2; done
unset fail
chmod 600 "$exe"
expect dv.check 2
chmod 700 "$exe"
ln "$exe" "$tmp/hard"
expect dv.check 2
rm "$tmp/hard"
mv "$exe" "$tmp/old"
printf '#!/bin/bash\nexit 0\n' > "$exe"
chmod 700 "$exe"
expect dv.check 2
expect dv 1
[[ ! -s $tmp/calls ]]
rm "$exe"
ln -s "$tmp/old" "$exe"
expect dv.check 2
rm "$exe"
expect dv.check 1
stop=dv expect dv 137
[[ -L $shim && -x $exe && -f $pending && $(stat -c %h "$exe") == 1 ]]
expect dv.check 1
ln "$pending" "$tmp/hard"
expect dv.check 2
expect dv 1
rm "$tmp/hard"
mv "$pending" "$tmp/retry"
printf 'foreign\n' > "$pending"
expect dv.check 2
expect dv 1
[[ $(cat "$pending") == foreign ]]
mv "$tmp/retry" "$pending"
for fail in query which; do
    expect dv 1
    expect dv.check 1
    [[ -f $pending && -x $exe ]]
done
unset fail
expect dv 0
grep -Fxq 'mise which dv' "$tmp/calls"
if grep -q ' install ' "$tmp/calls"; then exit 1; fi
[[ ! -e $pending && $(pins) == "$saved" ]]
expect dv.check 0
rm "$shim"
expect dv.check 1
expect dv 0
if grep -q ' install ' "$tmp/calls"; then exit 1; fi
ln -s "$exe" "$home/.local/bin/dv"
expect dv.check 2
expect dv 1
rm "$home/.local/bin/dv" "$shim"
ln -s "$exe" "$shim"
expect dv.check 2
rm "$shim"
ln -s "$mise" "$shim"

for path in "$pin" "$config/conf.d" "$config" "$home/.config" "$data" "$tool" "$tool/$version" "$data/shims"; do
    mv "$path" "$tmp/save"
    ln -s "$tmp/save" "$path"
    expect dv.check 2
    expect dv 1
    rm "$path"
    mv "$tmp/save" "$path"
done
ln "$pin" "$tmp/hard"
expect dv.check 2
rm "$tmp/hard"
cp "$pin" "$tmp/good"
# The literal substitution must stay inert in both programs.
# shellcheck disable=SC2016
for change in 's/1.0.116/latest/g' 's/amd64/arm64/g' 's/1.0.116/0.0.1/g' "s/$amd/$arm/" 's/1.0.116/$(touch PWN)/g'; do
    sed "$change" "$tmp/good" > "$pin"
    expect dv.check 2
    expect dv 1
    [[ ! -e $home/PWN && ! -s $tmp/calls ]]
done
cp "$tmp/good" "$pin"
printf '\0' >> "$pin"
expect dv.check 2

# A later canonical pin selects its own verified asset even on a repair.
version=1.0.999
sha=$(printf 'a%.0s' {1..64})
sed -e "s/1.0.116/$version/g" -e "s/$amd/$sha/" "$tmp/good" > "$pin"
original=$(stat -c '%i %y' "$pin")
expect dv.check 1
expect dv 0
expect dv.check 0
[[ $(stat -c '%i %y' "$pin") == "$original" && -x $exe && -x $tool/$version/dv ]]

mv "$home" "$tmp/first"
mkdir "$home"
version=1.0.116
machine=aarch64 arch=arm64 sha=$arm
expect dv 0
grep -Fxq "checksum = \"sha256:$arm\"" "$pin"
expect dv.check 0
