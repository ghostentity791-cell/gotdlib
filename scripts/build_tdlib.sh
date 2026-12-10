#!/bin/sh
set -eu

OUT="${1:-$PWD/out}"
TDLIB_REF="${TDLIB_REF:-master}"
JOBS="${JOBS:-$(nproc)}"
EXPECTED_VERSION="1.8.71"

mkdir -p "$OUT"

if [ -f /etc/alpine-release ]; then
  apk add --no-cache build-base cmake gperf git linux-headers openssl-dev zlib-dev
else
  export DEBIAN_FRONTEND=noninteractive
  apt-get update
  apt-get install -y --no-install-recommends build-essential ca-certificates cmake git gperf libssl-dev zlib1g-dev
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

git clone https://github.com/tdlib/td.git "$WORK/td"
cd "$WORK/td"
git checkout "$TDLIB_REF"

VER="$(sed -n 's/^project(TDLib VERSION \([0-9][0-9.]*\).*/\1/p' CMakeLists.txt | head -n 1)"
[ -n "$VER" ] || { echo "ERROR: could not read the TDLib version from CMakeLists.txt"; exit 1; }
echo "Building TDLib $VER (ref: $TDLIB_REF)"
if [ "$VER" != "$EXPECTED_VERSION" ]; then
  echo "WARNING: the bindings in this repository target TDLib $EXPECTED_VERSION but you are building $VER."
  echo "         Newer builds are usually compatible; if something breaks, pass TDLIB_REF=<commit of $EXPECTED_VERSION>."
fi

cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
cmake --build build --target tdjson -j "$JOBS"

LIB="$(find build -maxdepth 3 -name 'libtdjson.so*' ! -type l | head -n 1)"
[ -n "$LIB" ] || { echo "ERROR: libtdjson.so was not produced"; exit 1; }
cp "$LIB" "$OUT/libtdjson.so.$VER"
strip --strip-unneeded "$OUT/libtdjson.so.$VER" 2>/dev/null || true

echo "Done: $OUT/libtdjson.so.$VER"
