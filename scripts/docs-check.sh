#!/usr/bin/env bash
# Báo link tương đối trong *.md trỏ tới file không có
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
bad=0
while IFS=: read -r file link; do
  target=${link%%#*}
  [ -z "$target" ] || [ -e "$(dirname "$file")/$target" ] || { echo "$file: $link"; bad=1; }
done < <(git ls-files -co --exclude-standard '*.md' | sort -u | xargs grep -oHE '\]\([^)]+\)' | sed -E 's/\]\(([^)]+)\)/\1/' | grep -vE ':(https?|mailto):')
[ "$bad" = 0 ] && echo "link tài liệu: sạch"
exit "$bad"
