#!/usr/bin/env bash
# Builds release packages into dist/ and writes dist/SHA256SUMS.
#
#   scripts/package.sh v0.1.0
#
# Set TARGETS to build only some of them, for example
# TARGETS="linux/amd64" scripts/package.sh dev
set -euo pipefail

version="${1:?usage: scripts/package.sh <version>}"
targets="${TARGETS:-windows/amd64 linux/amd64 linux/arm64 darwin/arm64 darwin/amd64}"

cd "$(dirname "$0")/.."
rm -rf dist
mkdir -p dist

for target in $targets; do
  goos="${target%/*}"
  goarch="${target#*/}"
  name="sloop-${version}-${goos}-${goarch}"
  dir="dist/${name}"
  exe="sloop"
  [ "$goos" = windows ] && exe="sloop.exe"

  echo "Building ${name}"
  mkdir -p "$dir"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
    go build -trimpath -ldflags "-s -w -X main.version=${version}" -o "${dir}/${exe}" ./cmd/sloop
  cp README.md LICENSE sloop.example.yml "$dir/"
  [ "$goos" = windows ] && cp start.ps1 "$dir/"

  if [ "$goos" = windows ]; then
    (cd dist && zip -qr "${name}.zip" "$name")
  else
    tar -C dist -czf "dist/${name}.tar.gz" "$name"
  fi
  rm -rf "$dir"
done

(cd dist && sha256sum sloop-* > SHA256SUMS)
echo "Done:"
ls -l dist
