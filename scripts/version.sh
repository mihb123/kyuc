#!/usr/bin/env bash
# In phiên bản sẽ phát hành cho HEAD theo commit từ tag gần nhất: feat -> minor, fix/perf/refactor/build -> patch, còn lại -> không in gì
set -euo pipefail

last=$(git describe --tags --abbrev=0 --match 'v[0-9]*' 2>/dev/null || true)
[ -n "$last" ] || { echo v0.1.0; exit; }
log=$(git log --format=%s "$last..HEAD")
IFS=. read -r major minor patch <<<"${last#v}"
if grep -Eq '^feat(\(|!|:)' <<<"$log"; then
  echo "v$major.$((minor + 1)).0"
elif grep -Eq '^(fix|perf|refactor|build)(\(|!|:)' <<<"$log"; then
  echo "v$major.$minor.$((patch + 1))"
fi
