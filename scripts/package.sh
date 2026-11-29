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

# ONNX Runtime for object detection, from the NuGet package "sloop fetch"
# uses. Its version and checksum live in cmd/sloop/fetch.go.
ort_version=$(sed -n 's/^[[:space:]]*ortVersion = "\(.*\)"$/\1/p' cmd/sloop/fetch.go)
ort_sha=$(sed -n 's/^[[:space:]]*ortSHA256 = "\(.*\)"$/\1/p' cmd/sloop/fetch.go)
ort_pkg="${ORT_NUPKG:-dist/.onnxruntime.nupkg}"
if [ ! -f "$ort_pkg" ]; then
  echo "Downloading ONNX Runtime ${ort_version}"
  curl -fsSL -o "$ort_pkg" "https://api.nuget.org/v3-flatcontainer/microsoft.ml.onnxruntime/${ort_version}/microsoft.ml.onnxruntime.${ort_version}.nupkg"
fi
echo "${ort_sha}  ${ort_pkg}" | sha256sum -c --quiet

# ort_path prints where the library for goos/goarch is in the package, or
# nothing when ONNX Runtime has no build for it.
ort_path() {
  case "$1/$2" in
    windows/amd64) echo runtimes/win-x64/native/onnxruntime.dll ;;
    windows/arm64) echo runtimes/win-arm64/native/onnxruntime.dll ;;
    linux/amd64) echo runtimes/linux-x64/native/libonnxruntime.so ;;
    linux/arm64) echo runtimes/linux-arm64/native/libonnxruntime.so ;;
    darwin/arm64) echo runtimes/osx-arm64/native/libonnxruntime.dylib ;;
  esac
}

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
  lib=$(ort_path "$goos" "$goarch")
  if [ -n "$lib" ]; then
    # Next to sloop, where it looks first, with Microsoft's license.
    unzip -q -j -o "$ort_pkg" "$lib" -d "$dir"
    unzip -q -p "$ort_pkg" LICENSE > "$dir/onnxruntime-LICENSE.txt"
    unzip -q -p "$ort_pkg" ThirdPartyNotices.txt > "$dir/onnxruntime-ThirdPartyNotices.txt"
  else
    echo "  (no ONNX Runtime for ${goos}/${goarch}: object detection is off there)"
  fi

  if [ "$goos" = windows ]; then
    (cd dist && zip -qr "${name}.zip" "$name")
  else
    tar -C dist -czf "dist/${name}.tar.gz" "$name"
  fi
  rm -rf "$dir"
done

[ -n "${ORT_NUPKG:-}" ] || rm -f "$ort_pkg"
(cd dist && sha256sum sloop-* > SHA256SUMS)
echo "Done:"
ls -l dist
