#!/usr/bin/env bash
# Quy trình mỗi yêu cầu: branch mới -> làm + test -> commit phần của mình -> PR -> merge main -> deploy.
#   scripts/ship.sh new <branch>                          tạo branch từ origin/main; đang ở branch khác main thì làm tiếp trên đó
#   scripts/ship.sh check                                 lint + unit test phần bị đổi (scripts/check.sh, bước đã xanh thì bỏ qua)
#   scripts/ship.sh pr "<title>" [labels] [body] [file…]  commit đúng các file đưa vào (không đưa = phần đã git add), push, tạo PR
#   scripts/ship.sh deploy                                dùng lại binary CI đã build cho đúng nội dung origin/main (chưa có thì build từ ../kyuc-wt/.deploy), cài vào ~/.local/bin/kyuc, restart systemd --user kyuc
#   scripts/ship.sh issue "<title>" <labels> "<body>"     tạo issue khi phát hiện lỗi
set -euo pipefail

main_root=$(git -C "$(dirname "$0")/.." worktree list --porcelain | awk 'NR==1{print $2}')
wt_base="$(dirname "$main_root")/kyuc-wt"
export PATH="$HOME/go/bin:$PATH"

die() { echo "ship: $*" >&2; exit 1; }

cmd_new() {
  local br=${1:?branch} cur; cur=$(git branch --show-current)
  if [ -n "$cur" ] && [ "$cur" != main ]; then echo "ship: đang ở $cur, làm tiếp trên branch này"; return; fi
  git fetch -q origin main
  git switch -q --no-track -c "$br" origin/main
  git config core.hooksPath .husky
  echo "$br"
}

cmd_check() { bash "$(dirname "$0")/check.sh" go-lint go-test; }

cmd_pr() {
  local title=${1:?title} labels=${2:-} body=${3:-}
  shift $(( $# < 3 ? $# : 3 ))
  local br; br=$(git branch --show-current)
  [ "$br" = main ] && die "đang ở main, hãy dùng: ship.sh new <branch>"
  if [ $# -gt 0 ]; then
    git add -- "$@"
    git diff --cached --quiet -- "$@" || git commit -q -m "$title" -m "$body" -- "$@"
  else
    git diff --cached --quiet || git commit -q -m "$title" -m "$body"
  fi
  git fetch -q origin main
  if ! git merge-base --is-ancestor origin/main HEAD; then
    if [ -z "$(git status --porcelain --untracked-files=no)" ]; then
      git rebase -q origin/main || { git rebase --abort 2>/dev/null; die "rebase lên origin/main bị conflict, tự rebase xử lý rồi chạy lại"; }
    else
      git merge -q --no-edit origin/main || die "merge origin/main lỗi, xử lý conflict rồi chạy lại"
    fi
  fi
  git diff --quiet origin/main HEAD && die "branch không có thay đổi nào so với origin/main"
  git push -q --force-with-lease -u origin "$br"
  local args=(--title "$title" --body "${body:-$title}" --base main --head "$br")
  [ -n "$labels" ] && args+=(--label "$labels")
  [ "$(gh pr view "$br" --json state -q .state 2>/dev/null)" = OPEN ] || gh pr create "${args[@]}"
  gh pr view "$br" --json url -q .url
}

cmd_merge() {
  local br; br=$(git branch --show-current)
  local dir; dir=$(git rev-parse --show-toplevel)
  for _ in $(seq 30); do gh pr checks "$br" >/dev/null 2>&1 && break; [ "$(gh pr checks "$br" 2>&1 | grep -c "no checks")" = 0 ] && break; sleep 10; done
  gh pr checks "$br" --watch --fail-fast || die "CI đỏ, sửa rồi chạy lại"
  [ "$(gh pr checks "$br" --json bucket -q '[.[] | select(.bucket != "pass" and .bucket != "skipping")] | length')" = 0 ] || die "CI chưa xanh hết (có check bị huỷ), chạy lại CI rồi merge"
  gh pr merge "$br" --rebase --delete-branch=false
  git push -q origin --delete "$br" 2>/dev/null || true
  git fetch -q origin main
  if [ "$dir" != "$main_root" ]; then
    cd "$main_root"
    git worktree remove --force "$dir"
    git branch -D "$br" 2>/dev/null || true
  elif [ -z "$(git status --porcelain)" ]; then
    git switch -q main && git merge -q --ff-only origin/main && git branch -D "$br" 2>/dev/null || true
  else
    git merge -q --no-edit origin/main || { git merge --abort 2>/dev/null; echo "ship: chưa merge được origin/main vào $br (có thay đổi dở), ship sau sẽ merge"; }
  fi
  echo "merged $br"
  cmd_deploy
}

cmd_deploy() {
  local src="$wt_base/.deploy" out bin="$HOME/.local/bin/kyuc"
  git -C "$main_root" fetch -q origin main
  if [ -e "$src/.git" ]; then
    git -C "$src" checkout -q --force --detach origin/main
    git -C "$src" clean -qfd
  else
    mkdir -p "$wt_base"
    git -C "$main_root" worktree prune
    git -C "$main_root" worktree add -q --detach "$src" origin/main
  fi
  cd "$src"
  CHECK_ALL=1 bash scripts/check.sh build
  out=$(bash scripts/check.sh build-dir)
  if cmp -s "$out/kyuc" "$bin" && systemctl --user is-active -q kyuc; then
    echo "deployed $(git -C "$src" rev-parse --short HEAD) (binary không đổi, không restart)"
    return
  fi
  mkdir -p "$HOME/.local/bin"
  [ ! -e "$bin" ] || cp -f "$bin" "$bin.old"
  install -m 755 "$out/kyuc" "$bin.new" && mv -f "$bin.new" "$bin"
  if [ -e "$HOME/.config/systemd/user/kyuc.service" ]; then systemctl --user restart kyuc; else "$bin" install; fi
  for _ in $(seq 30); do "$bin" status 2>/dev/null | grep -q '^nền *đang chạy' && break; sleep 1; done
  "$bin" status | grep -q '^nền *đang chạy' || die "kyuc không chạy, xem: journalctl --user -u kyuc; bản cũ ở $bin.old"
  echo "deployed $(git -C "$src" rev-parse --short HEAD)"
}

cmd_issue() {
  gh issue create --title "${1:?title}" --label "${2:?labels}" --body "${3:?body}"
}

case "${1:-}" in
  new) shift; cmd_new "$@" ;;
  check) cmd_check ;;
  pr) shift; cmd_pr "$@" ;;
  merge) cmd_merge ;;
  deploy) cmd_deploy ;;
  issue) shift; cmd_issue "$@" ;;
  *) sed -n '2,7p' "$0"; echo "#   scripts/ship.sh merge                                 chờ CI, rebase and merge PR của branch, rồi deploy"; exit 1 ;;
esac
