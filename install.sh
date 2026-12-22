#!/bin/sh
# Cài kyuc vào ~/.local/bin từ bản phát hành mới nhất trên GitHub, có kiểm sha256.
#   curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
set -eu

base=${KYUC_RELEASE:-https://github.com/mihb123/kyuc/releases/latest/download}
bin=${KYUC_BIN:-$HOME/.local/bin}

[ "$(uname -s)" = Linux ] || { echo "kyuc: chỉ hỗ trợ Linux" >&2; exit 1; }
case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "kyuc: chưa có bản cho $(uname -m)" >&2; exit 1 ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
file=kyuc_linux_$arch.tar.gz
curl -fsSL "$base/$file" -o "$tmp/$file"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"
(cd "$tmp" && grep " $file\$" checksums.txt | sha256sum -c - >/dev/null) || { echo "kyuc: $file sai sha256" >&2; exit 1; }
tar -xzf "$tmp/$file" -C "$tmp" kyuc
mkdir -p "$bin"
install -m 755 "$tmp/kyuc" "$bin/kyuc.new"
mv -f "$bin/kyuc.new" "$bin/kyuc"
echo "Đã cài $("$bin/kyuc" --version) vào $bin/kyuc"
case ":$PATH:" in *":$bin:"*) ;; *) echo "Thêm $bin vào PATH để gọi kyuc ở mọi nơi" ;; esac
echo "Bước tiếp: $bin/kyuc install   (kết nối Claude, Codex, agy và chạy nền)"
