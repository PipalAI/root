# shellcheck shell=bash
# shellcheck disable=SC2154
for file in "$unit".{service,timer}; do
    [[ -e $file || -L $file ]] || exit 1
    metadata=$(stat -c '%u:%g:%h:%a' "$file") || exit 2
    [[ -f $file && ! -L $file && $metadata == 0:0:1:* ]] || exit 2
    [[ $metadata == 0:0:1:644 ]] || exit 1
done
# shellcheck disable=SC2154
sha256sum --check --status <<< "$service  $unit.service
$timer  $unit.timer" || exit 1
systemd-analyze --generators=no --man=no verify "$unit".{service,timer} &>/dev/null || exit 2
loaded() {
    for file in "$unit".{service,timer}; do
        state=$(systemctl show -p FragmentPath,NeedDaemonReload -- "${file##*/}" 2>/dev/null) || exit 1
        grep -Fxq "FragmentPath=$file" <<< "$state" && grep -Fxq 'NeedDaemonReload=no' <<< "$state" || exit 1
    done
}
