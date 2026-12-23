#!/usr/bin/env bash
# scripts/package.sh <tag> <thư mục>   build gói phát hành linux amd64, arm64 và checksums.txt
set -euo pipefail

tag=${1:?tag} out=${2:?thư mục}
mkdir -p "$out"
npm --prefix web ci --ignore-scripts --no-audit --no-fund
npm --prefix web run build
[ -s internal/web/dist/index.html ] || { echo "package: chưa có giao diện web" >&2; exit 1; }
for arch in amd64 arm64; do
  tmp=$(mktemp -d)
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$tag" -o "$tmp/kyuc" ./cmd/kyuc
  tar -czf "$out/kyuc_linux_$arch.tar.gz" -C "$tmp" kyuc
  rm -rf "$tmp"
done
cd "$out"
sha256sum ./*.tar.gz | sed 's|\./||' >checksums.txt
