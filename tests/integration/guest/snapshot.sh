#!/usr/bin/env bash
# Report one digest. Raw home contents, key hashes and socket addresses stay in the fixture.
set -euo pipefail
# shellcheck source=tests/integration/guest/guard.sh
source "$(dirname -- "$0")/guard.sh"
[[ $(id -u) == 0 ]]
roots=(/etc /opt /usr/local /home/dev /root/.ssh /var/lib/apt/lists /var/cache/apt /var/lib/pipal-root)
case ${1:-} in ''|--repeat) ;; *) exit 2 ;; esac
prune=()
# A successful repeated apply may add a command log.
if [[ ${1:-} == --repeat ]]; then prune=(-path /var/lib/pipal-root/logs -prune -o); fi
{
    dpkg-query -W -f='${binary:Package}\t${Version}\t${db:Status-Abbrev}\n' | sort
    systemctl list-unit-files --no-legend --no-pager | sort
    ss -H -tuln | sort
    for path in "${roots[@]}"; do
        if [[ -e $path || -L $path ]]; then
            find "$path" "${prune[@]}" -printf '%p\t%y\t%m\t%U:%G\t%i\t%n\t%s\t%T@\t%C@\t%l\0' | sort -z
            find "$path" "${prune[@]}" -type f -print0 | sort -z | xargs -0 -r sha256sum --
        else
            printf 'absent %s\n' "$path"
        fi
    done
} | sha256sum | cut -d' ' -f1
