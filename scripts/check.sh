#!/usr/bin/env bash
# scripts/check.sh <bước…>   go-lint go-test build
#   Bỏ qua bước không liên quan tới file đổi (CHECK_FILES, mặc định so với origin/main; CHECK_ALL=1 chạy mọi bước)
#   và bước đã xanh cho đúng nội dung code này (dấu ở ~/.cache/kyuc-check, CHECK_FORCE=1 chạy lại).
#   Dùng chung cho hook Stop, ship.sh check, pre-push, CI và deploy nên mỗi bước chỉ chạy một lần.
# scripts/check.sh build-dir  in thư mục binary build cho nội dung hiện tại
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"
export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"
command -v go >/dev/null || PATH="/usr/local/go/bin:$PATH"
cache="$HOME/.cache/kyuc-check"
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/gotmp}"
mkdir -p "$GOTMPDIR"

go_re='\.go$|^go\.(mod|sum)$|^\.golangci\.|^(cmd|internal|test)/|^scripts/check\.sh$'

die() { echo "check: $*" >&2; exit 1; }

worktree_tree() {
  if [ -z "$(git status --porcelain)" ]; then git rev-parse 'HEAD^{tree}'; return; fi
  local idx; idx=$(mktemp)
  cp "$(git rev-parse --git-path index)" "$idx"
  GIT_INDEX_FILE=$idx git add -A
  GIT_INDEX_FILE=$idx git write-tree
  rm -f "$idx"
}

tools() {
  go env GOVERSION
  [ "$1" != go-lint ] || golangci-lint version --short 2>/dev/null || true
}

key() { { git ls-tree -r "$tree" | re=$go_re awk -F'\t' '$2 ~ ENVIRON["re"]'; tools "$1"; } | sha1sum | cut -c1-16; }

go_lint() {
  command -v golangci-lint >/dev/null || die "thiếu golangci-lint: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"
  golangci-lint run --allow-parallel-runners ./...
  go test ./test/arch/ >/dev/null || { echo "check: vi phạm luật kiến trúc: go test ./test/arch/ -v" >&2; return 1; }
  if ! command -v gorocheck >/dev/null 2>&1; then echo "check: bỏ qua gorocheck (chưa cài)" >&2; return; fi
  gorocheck --no-staticcheck --tests ./...
}

go_test() { go test -race $(go list ./... | grep -v '/test/arch$'); }

build() {
  local out="$cache/build/$k" ver
  ver=$(git describe --tags --always --dirty 2>/dev/null || echo dev)
  rm -rf "$out.tmp"
  CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$ver" -o "$out.tmp/kyuc" ./cmd/kyuc
  mv -T "$out.tmp" "$out" 2>/dev/null || rm -rf "$out.tmp"
  ls -1dt "$cache/build"/*/ 2>/dev/null | tail -n +5 | xargs -r rm -rf
}

run() {
  local name=$1 fn=$2 k stamp rc
  if [ "$all" != 1 ] && ! grep -Eq "$go_re" <<<"$files"; then echo "check: $name — bỏ qua (không đổi file liên quan)"; return; fi
  k=$(key "$name")
  if [ "$name" = build ]; then stamp="$cache/build/$k/.ok"; else stamp="$cache/ok/$name-$k"; fi
  if [ -z "${CHECK_FORCE:-}" ] && [ -e "$stamp" ]; then echo "check: $name — đã xanh cho nội dung này, bỏ qua"; return; fi
  echo "check: $name"
  set +e
  (set -e; "$fn")
  rc=$?
  set -e
  [ "$rc" = 0 ] || die "$name đỏ"
  mkdir -p "$(dirname "$stamp")" && touch "$stamp"
}

[ $# -gt 0 ] || { sed -n '2,6p' "$0"; exit 1; }
tree=$(worktree_tree)
if [ "$1" = build-dir ]; then echo "$cache/build/$(key build)"; exit; fi

all=${CHECK_ALL:-0}
if [ -n "${CHECK_FILES+x}" ]; then
  files=$CHECK_FILES
elif base=$(git merge-base HEAD origin/main 2>/dev/null); then
  files=$({ git diff --name-only "$base"; git ls-files -o --exclude-standard; })
else
  all=1 files=""
fi
mkdir -p "$cache/ok"
find "$cache/ok" -type f -mtime +30 -delete 2>/dev/null || true

for s; do
  case $s in
    go-lint) run go-lint go_lint ;;
    go-test) run go-test go_test ;;
    build) run build build ;;
    *) die "không có bước $s" ;;
  esac
done
