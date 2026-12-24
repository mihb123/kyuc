#!/bin/sh
# Cài kyuc vào ~/.local/bin từ bản phát hành mới nhất trên GitHub, có kiểm sha256.
#   curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
set -eu

lang=${KYUC_LANG:-${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}}
say() { case $lang in vi*) echo "$1" ;; *) echo "$2" ;; esac; }

base=${KYUC_RELEASE:-https://github.com/mihb123/kyuc/releases/latest/download}
bin=${KYUC_BIN:-$HOME/.local/bin}

[ "$(uname -s)" = Linux ] || { say "kyuc: chỉ hỗ trợ Linux" "kyuc: only Linux is supported" >&2; exit 1; }
case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) say "kyuc: chưa có bản cho $(uname -m)" "kyuc: no build for $(uname -m)" >&2; exit 1 ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
file=kyuc_linux_$arch.tar.gz
curl -fsSL "$base/$file" -o "$tmp/$file"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"
(cd "$tmp" && grep " $file\$" checksums.txt | sha256sum -c - >/dev/null) || { say "kyuc: $file sai sha256" "kyuc: $file has the wrong sha256" >&2; exit 1; }
tar -xzf "$tmp/$file" -C "$tmp" kyuc
mkdir -p "$bin"
install -m 755 "$tmp/kyuc" "$bin/kyuc.new"
mv -f "$bin/kyuc.new" "$bin/kyuc"
version=$("$bin/kyuc" --version)
say "Đã cài $version vào $bin/kyuc" "Installed $version to $bin/kyuc"
case ":$PATH:" in *":$bin:"*) ;; *) say "Thêm $bin vào PATH để gọi kyuc ở mọi nơi" "Add $bin to PATH to run kyuc from anywhere" ;; esac
say "Bước tiếp: $bin/kyuc install   (kết nối Claude, Codex, agy và chạy nền)" "Next: $bin/kyuc install   (connect Claude, Codex, agy and run in the background)"
