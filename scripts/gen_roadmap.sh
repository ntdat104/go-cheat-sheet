#!/usr/bin/env bash
# Sinh bảng lộ trình trong README.md (giữa ROADMAP:START/END) từ header của từng bài học.
# Kiểm tra luôn: mọi ví dụ của gobyexample (nếu có repo ../gobyexample) đều đã được phủ.
# Dùng: ./scripts/gen_roadmap.sh
set -euo pipefail
cd "$(dirname "$0")/.."

table=$(mktemp)
{
  echo
  echo "| Chặng | Số bài | Bài tập |"
  echo "|---|---|---|"
  for s in lessons/*/; do
    s=${s%/}; name=$(basename "$s")
    title=$(head -1 "$s/README.md" | sed 's/^# *//')
    n=$(ls -d "$s"/*/ | wc -l | tr -d ' ')
    ex="—"; [ -d "exercises/$name" ] && ex="[exercises/$name](exercises/$name)"
    echo "| [$title]($s) | $n | $ex |"
  done
  echo
  for s in lessons/*/; do
    s=${s%/}
    title=$(head -1 "$s/README.md" | sed 's/^# *//')
    echo "<details><summary><b>$title</b></summary>"
    echo
    echo "| Bài | Nguồn |"
    echo "|---|---|"
    for d in "$s"/*/; do
      d=${d%/}; f="$d/main.go"
      t=$(grep -m1 '^// Bài' "$f" | sed 's|^// ||')
      src=$(grep -m1 '^// Nguồn' "$f" | sed 's|^// Nguồn: *||')
      url=$(echo "$src" | grep -o 'https://gobyexample.com/[a-z0-9-]*' | head -1 || true)
      if [ -n "$url" ]; then src="[gobyexample/${url##*/}]($url)"; else src="bổ sung"; fi
      echo "| [$t]($d) | $src |"
    done
    echo
    echo "</details>"
    echo
  done
  echo "Capstone: [projects/](projects) — wordfreq CLI · todo REST API · concurrent crawler."
  echo
} > "$table"

awk -v tf="$table" '
  /<!-- ROADMAP:START -->/ { print; while ((getline l < tf) > 0) print l; skip=1; next }
  /<!-- ROADMAP:END -->/   { skip=0 }
  !skip
' README.md > README.md.tmp && mv README.md.tmp README.md
rm -f "$table"
echo "README.md: đã cập nhật lộ trình"

gbe=../gobyexample/examples
if [ -d "$gbe" ]; then
  covered=$(grep -rhoE 'https://gobyexample.com/[a-z0-9-]+' lessons/*/*/main.go | sed 's|.*/||' | sort -u)
  missing=0
  for slug in $(ls "$gbe"); do
    echo "$covered" | grep -qx "$slug" || { echo "  THIẾU: $slug"; missing=1; }
  done
  total=$(ls "$gbe" | wc -l | tr -d ' ')
  [ $missing -eq 0 ] && echo "Đã phủ đủ $total/$total ví dụ gobyexample"
fi
