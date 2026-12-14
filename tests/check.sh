#!/usr/bin/env bash
# Local checks use only this checkout, cached Go dependencies and temporary fixtures.
set -euo pipefail
cd "$(dirname -- "$0")/.."
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local

unformatted=$(gofmt -l .)
if [[ -n $unformatted ]]; then printf '%s\n' "$unformatted" >&2; exit 1; fi
for module in . examples/{personal,discourse,webapp}; do
    go -C "$module" vet -mod=readonly ./...
    go -C "$module" test -mod=readonly -count=1 ./...
done
for arch in amd64 arm64; do
    GOOS=linux GOARCH=$arch CGO_ENABLED=0 go vet -mod=readonly ./...
done
python3 -IB branding/generate.py --svg-only --check
if [[ $(uname -s) == Linux ]]; then
    for recipe in usermanager rootlessdocker discoursedev; do
        bash "recipes/$recipe/scripts_test.sh"
    done
    python3 -IB recipes/githubapp/scripts_test.py
else
    echo 'Skipping Linux-only recipe scripts.'
fi
