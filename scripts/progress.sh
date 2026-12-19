#!/usr/bin/env bash
# Hiển thị tiến độ làm bài tập: số test PASS / tổng số test ở mỗi chặng.
# Dùng: ./scripts/progress.sh
cd "$(dirname "$0")/.."

total_pass=0; total_all=0
printf '%-28s %8s  %s\n' "CHẶNG" "PASS" "TIẾN ĐỘ"
for d in exercises/*/; do
  stage=$(basename "$d")
  # Đếm test cấp cao nhất (Test...) qua output -json.
  json=$(go test -json -count=1 "./$d" 2>/dev/null)
  pass=$(echo "$json" | grep '"Action":"pass"' | grep -c '"Test":"Test[^/"]*"')
  failc=$(echo "$json" | grep '"Action":"fail"' | grep -c '"Test":"Test[^/"]*"')
  all=$((pass + failc))
  [ "$all" -eq 0 ] && { printf '%-28s %8s  %s\n' "$stage" "-" "(không chạy được — lỗi compile?)"; continue; }
  filled=$((pass * 20 / all))
  bar=$(printf '%*s' "$filled" '' | tr ' ' '#')$(printf '%*s' $((20 - filled)) '' | tr ' ' '.')
  printf '%-28s %4d/%-3d  [%s]\n' "$stage" "$pass" "$all" "$bar"
  total_pass=$((total_pass + pass)); total_all=$((total_all + all))
done
echo
echo "Tổng: $total_pass/$total_all bài tập đã PASS"
