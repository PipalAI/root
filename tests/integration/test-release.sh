#!/usr/bin/env bash
# Host-only release controls. The synthetic Linux program is compiled but never run.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
repo=$(cd -- "$here/../.." && pwd -P)
work=$(mktemp -d /tmp/pipal-root-it-build.XXXXXXXX)
trap 'rm -rf -- "$work"' EXIT
mkdir -p "$work"/{source/{cmd/pipal-root,internal/version,packaging},cache,modules,tmp}
export GOCACHE="$work/cache" GOMODCACHE="$work/modules" TMPDIR="$work/tmp"
export GOTOOLCHAIN=local GOTELEMETRY=off GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off SOURCE_DATE_EPOCH=946684800
cd "$work/source"
cp -- "$repo"/{LICENSE,THIRD-PARTY-NOTICES.md} .
cp -- "$repo"/packaging/{build-release.go,install.sh} packaging/
printf 'module github.com/PipalAI/root\n\ngo 1.23\n' >go.mod
printf 'package version\nconst Version = "0.0.0-fixture"\n' >internal/version/version.go
printf 'package main\nfunc main() {}\n' >cmd/pipal-root/main.go
go build -mod=readonly -trimpath -o "$work/check-release" "$here/check-release.go"
go build -mod=readonly -trimpath -o "$work/builder" ./packaging/build-release.go
"$work/builder" -out "$work/first" >"$work/printed"
cmp "$work/printed" "$work/first/SHA256SUMS"
# A write to read-only stdout fails after the archives and checksums are published.
if "$work/builder" -out "$work/second" 1</dev/null 2>"$work/print-error"; then
    echo 'Release builder succeeded with read-only stdout.' >&2
    exit 1
fi
grep -Fq 'write /dev/stdout' "$work/print-error"
diff -rq -- "$work/first" "$work/second"
(cd "$work/first" && shasum -a 256 -c SHA256SUMS)
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH=$arch GOAMD64=v1 GOARM64=v8.0 GOFLAGS='' \
        go build -mod=readonly -trimpath -buildvcs=false -ldflags=-buildid= -o "$work/expected" ./cmd/pipal-root
    sha=$(shasum -a 256 "$work/expected" | cut -d' ' -f1)
    archive=$work/first/pipal-root-0.0.0-fixture-linux-$arch.tar.gz
    "$work/check-release" "$archive" THIRD-PARTY-NOTICES.md packaging/install.sh "$arch" "$sha"
done
# Change each reviewed input independently. No mismatch can pass.
reject() {
    if "$work/check-release" "$archive" "$@" >/dev/null 2>&1; then
        echo 'Release checker accepted a mismatch.' >&2
        exit 1
    fi
}
printf 'different\n' >"$work/wrong"
reject "$work/wrong" packaging/install.sh "$arch" "$sha"
reject THIRD-PARTY-NOTICES.md "$work/wrong" "$arch" "$sha"
reject THIRD-PARTY-NOTICES.md packaging/install.sh "$arch" bad
SOURCE_DATE_EPOCH=1 reject THIRD-PARTY-NOTICES.md packaging/install.sh "$arch" "$sha"
printf 'Synthetic repeat builds, both payloads, notice, installer, epoch and digest controls passed.\n'
