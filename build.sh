#!/bin/sh
set -e
VERSION=$1   # example: ./build.sh 2.0.0-beta.1

# build <goos> <goarch> <npm-os> <npm-cpu> <extension>
build() {
  dir=npm/bytefetch-$3-$4
  mkdir -p $dir/bin
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -ldflags="-s -w" -o $dir/bin/bytefetch$5 .
  cat > $dir/package.json <<EOF
{
  "name": "bytefetch-$3-$4",
  "version": "$VERSION",
  "os": ["$3"],
  "cpu": ["$4"],
  "files": ["bin"]
}
EOF
}

build linux   amd64 linux  x64
build linux   arm64 linux  arm64
build darwin  amd64 darwin x64
build darwin  arm64 darwin arm64
build windows amd64 win32  x64 .exe

# Build it natively (no GOOS/GOARCH set).
dir=npm/bytefetch-android-arm64
mkdir -p $dir/bin
go build -ldflags="-s -w" -o $dir/bin/bytefetch .
cat > $dir/package.json <<EOF
{
  "name": "bytefetch-android-arm64",
  "version": "$VERSION",
  "os": ["android"],
  "cpu": ["arm64"],
  "files": ["bin"]
}
EOF

chmod +x npm/*/bin/bytefetch
