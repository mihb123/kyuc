#!/usr/bin/env bash
set -u
agent=${1:-claude}
input=$(cat)
field() { jq -r "$1 // empty" <<<"$input" 2>/dev/null; }

allow() {
  case $agent in
    agy) jq -cn --arg r "${1:-}" '{decision: "stop", reason: $r}' ;;
    *) if [ -n "${1:-}" ]; then jq -cn --arg m "$1" '{systemMessage: $m}'; else echo '{}'; fi ;;
  esac
  exit 0
}

block() {
  case $agent in
    agy) jq -cn --arg r "$1" '{decision: "continue", reason: $r}' ;;
    *) jq -cn --arg r "$1" '{decision: "block", reason: $r}' ;;
  esac
  exit 0
}

dir=$(field '.cwd')
[ -z "$dir" ] && dir=$(field '.workspacePaths[0]')
[ -z "$dir" ] && dir=${CLAUDE_PROJECT_DIR:-$PWD}
root=$(git -C "$dir" rev-parse --show-toplevel 2>/dev/null) || allow
cd "$root" || allow

[ "$agent" = agy ] && [ "$(jq -r '.fullyIdle' <<<"$input" 2>/dev/null)" = false ] && allow

base=$(git merge-base HEAD origin/main 2>/dev/null || git rev-parse HEAD)
files=$({ git diff --name-only --diff-filter=ACMR "$base"; git ls-files --others --exclude-standard; } | sort -u)
[ -z "$files" ] && allow

out=$(PREPUSH_FILES="$files" sh .husky/pre-push </dev/null 2>&1 && CHECK_FILES="$files" bash scripts/check.sh go-test 2>&1) && allow

retry=false
[ "$(field '.stop_hook_active')" = true ] && retry=true
[ "$agent" = agy ] && [ "$(field '.executionNum')" -ge 3 ] 2>/dev/null && retry=true
if [ "$retry" = true ]; then
  allow "stop-check: check vẫn đỏ, push hoặc CI sẽ bị chặn. Chạy: scripts/ship.sh check, hoặc PREPUSH_FILES=\"\$(git diff --name-only origin/main)\" sh .husky/pre-push"
fi

block "$(printf '%s\n' "$out" | tail -40)
stop-check: check (golangci-lint, test/arch, gorocheck, go test) đang đỏ trên các file đã đổi. Sửa cho sạch rồi mới kết thúc; lỗi không thuộc phần mình làm thì báo user."
