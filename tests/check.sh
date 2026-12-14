#!/usr/bin/env bash
# Local checks use only this checkout, cached Go dependencies and temporary fixtures.
set -euo pipefail
cd "$(dirname -- "$0")/.."
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local

if [[ $(uname -s) == Linux ]]; then
    missing=()
    for tool in /usr/bin/{git,jq,openssl,python3}; do
        if [[ ! -x $tool ]]; then missing+=("$tool"); fi
    done
    if ((${#missing[@]})); then
        echo "Linux recipe fixtures need ${missing[*]}." >&2
        exit 1
    fi
fi

unformatted=$(gofmt -l .)
if [[ -n $unformatted ]]; then printf '%s\n' "$unformatted" >&2; exit 1; fi
if command -v shellcheck >/dev/null && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    bash tests/shellcheck.sh
else
    echo 'Skipping ShellCheck. It needs shellcheck and a Git checkout.'
fi
for module in . examples/{personal,discourse,webapp}; do
    echo "Checking $module"
    go -C "$module" vet -mod=readonly ./...
    go -C "$module" test -mod=readonly -count=1 ./...
done
go test -mod=readonly -count=1 -ldflags '-X github.com/PipalAI/root/internal/paths.Command=ops-root' ./internal/cli
for arch in amd64 arm64; do
    echo "Vetting linux/$arch"
    GOOS=linux GOARCH=$arch CGO_ENABLED=0 go vet -mod=readonly ./...
done
python3 -IB branding/generate.py --svg-only --check
if [[ $(uname -s) == Linux ]]; then
    for recipe in usermanager rootlessdocker discoursedev; do
        echo "Checking $recipe"
        bash "recipes/$recipe/scripts_test.sh"
    done
    echo 'Checking githubapp'
    python3 -IB recipes/githubapp/scripts_test.py
else
    echo 'Skipping Linux-only recipe scripts.'
fi
