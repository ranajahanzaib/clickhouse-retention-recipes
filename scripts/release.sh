#!/bin/sh
set -eu
version=${VERSION:-1.0.0}
mkdir -p dist
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for os in darwin linux windows; do
 for arch in amd64 arm64; do
  name="retention-recipes-$version-$os-$arch"
  mkdir -p "$tmp/$name"
  ext=
  [ "$os" != windows ] || ext=.exe
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -o "$tmp/$name/retentionctl$ext" ./cmd/retentionctl
  cp -R recipes configs docs README.md LICENSE SECURITY.md CHANGELOG.md "$tmp/$name/"
  if [ -n "${RETENTION_REPORT_DIR:-}" ] && [ -d "$RETENTION_REPORT_DIR" ]; then
   cp -R "$RETENTION_REPORT_DIR" "$tmp/$name/reports"
  fi
  tar -czf "dist/$name.tar.gz" -C "$tmp" "$name"
 done
done
(cd dist && shasum -a 256 ./*.tar.gz > SHA256SUMS)
