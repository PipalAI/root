#!/usr/bin/env bash
# Sourced before any guest script reads test inputs or changes the machine.
if [[ $(uname -s) != Linux || ! -f /etc/pipal-root-it-machine || -L /etc/pipal-root-it-machine ]]; then
    echo "This script requires a disposable Linux machine with the integration-test sentinel." >&2
    exit 1
fi
export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
if [[ ! $(cat /etc/pipal-root-it-machine) =~ ^pipal-root-it-[a-z0-9][a-z0-9-]*$ ||
    $(stat -c %u /etc/pipal-root-it-machine) != 0 ||
    -n $(find /etc/pipal-root-it-machine -maxdepth 0 -perm /022 -print) ]]; then
    echo "The guest sentinel has an invalid name, owner or write permissions." >&2
    exit 1
fi
