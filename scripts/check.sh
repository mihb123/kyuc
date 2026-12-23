#!/usr/bin/env bash
# scripts/check.sh <bước…>   go-lint go-test build web
#   Bỏ qua bước không liên quan tới file đổi (CHECK_FILES, mặc định so với origin/main; CHECK_ALL=1 chạy mọi bước)
#   và bước đã xanh cho đúng nội dung code này (dấu ở ~/.cache/kyuc-check, CHECK_FORCE=1 chạy lại).
#   Dùng chung cho hook Stop, ship.sh check, pre-push và CI nên mỗi bước chỉ chạy một lần.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"
export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"
command -v go >/dev/null || PATH="/usr/local/go/bin:$PATH"
cache="$HOME/.cache/kyuc-check"
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/gotmp}"
mkdir -p "$GOTMPDIR"

go_re='\.go$|^go\.(mod|sum)$|^\.golangci\.|^(cmd|internal|test)/|^scripts/check\.sh$'
web_re='^web/|^internal/(web|app|store|search)/.*\.go$|^go\.mod$|^scripts/check\.sh$'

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
  [ "$1" != web ] || node -v
  [ "$1" != go-lint ] || golangci-lint version --short 2>/dev/null || true
}

scope() { if [ "$1" = web ]; then echo "$web_re"; else echo "$go_re"; fi; }

key() { { git ls-tree -r "$tree" | re=$(scope "$1") awk -F'\t' '$2 ~ ENVIRON["re"]'; tools "$1"; } | sha1sum | cut -c1-16; }

go_lint() {
  command -v golangci-lint >/dev/null || die "thiếu golangci-lint: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"
  golangci-lint run --allow-parallel-runners ./...
  go test ./test/arch/ >/dev/null || { echo "check: vi phạm luật kiến trúc: go test ./test/arch/ -v" >&2; return 1; }
  if ! command -v gorocheck >/dev/null 2>&1; then echo "check: bỏ qua gorocheck (chưa cài)" >&2; return; fi
  gorocheck --no-staticcheck --tests ./...
}

go_test() { go test -race $(go list ./... | grep -v '/test/arch$'); }

web() {
  command -v npm >/dev/null || die "thiếu Node: cài Node 24 để build giao diện"
  go run ./internal/web/gen | diff -u web/src/lib/api-types.ts - || die "web/src/lib/api-types.ts lệch với kiểu Go, chạy: make web-types"
  cd web
  [ node_modules/.package-lock.json -nt package-lock.json ] || npm ci --ignore-scripts --no-audit --no-fund
  npm run lint
  npm run build
}

build() { CGO_ENABLED=0 go build -trimpath -o /dev/null ./cmd/kyuc; }

run() {
  local name=$1 fn=$2 k stamp rc
  if [ "$all" != 1 ] && ! grep -Eq "$(scope "$name")" <<<"$files"; then echo "check: $name — bỏ qua (không đổi file liên quan)"; return; fi
  k=$(key "$name")
  stamp="$cache/ok/$name-$k"
  if [ -z "${CHECK_FORCE:-}" ] && [ -e "$stamp" ]; then echo "check: $name — đã xanh cho nội dung này, bỏ qua"; return; fi
  echo "check: $name"
  set +e
  (set -e; "$fn")
  rc=$?
  set -e
  [ "$rc" = 0 ] || die "$name đỏ"
  mkdir -p "$(dirname "$stamp")" && touch "$stamp"
}

[ $# -gt 0 ] || { sed -n '2,5p' "$0"; exit 1; }
tree=$(worktree_tree)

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
    web) run web web ;;
    *) die "không có bước $s" ;;
  esac
done
