#!/usr/bin/env bash
# Kiểm tra toàn bộ repo: gofmt, go vet, chạy mọi bài học, chạy test lời giải mẫu.
# Dùng: ./scripts/verify.sh
set -u
cd "$(dirname "$0")/.."

fail=0
# macOS không có `timeout` → fallback sang gtimeout (coreutils) hoặc perl alarm.
run_limited() {
  local secs=$1; shift
  if command -v timeout >/dev/null; then timeout "$secs" "$@"
  elif command -v gtimeout >/dev/null; then gtimeout "$secs" "$@"
  else perl -e 'alarm shift; exec @ARGV' "$secs" "$@"
  fi
}
step() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }

step "gofmt"
unformatted=$(gofmt -l lessons exercises projects 2>/dev/null)
if [ -n "$unformatted" ]; then echo "$unformatted"; fail=1; else echo "ok"; fi

step "go vet (kèm lời giải)"
go vet -tags solution ./... || fail=1

step "chạy từng bài học"
# Các bài thoát với mã khác 0 có chủ đích.
expected_nonzero="lessons/06_errors/04_panic/ lessons/12_cli_os/09_exit/"
for d in lessons/*/*/; do
  [ -f "$d/main.go" ] || continue
  if out=$(run_limited 60 go run "./$d" 2>&1 </dev/null); then
    printf '  ok    %s\n' "$d"
  else
    code=$?
    if [[ " $expected_nonzero " == *" $d "* ]]; then
      printf '  ok    %s (exit %d có chủ đích)\n' "$d" "$code"
    else
      printf '  FAIL  %s (exit %d)\n' "$d" "$code"; echo "$out" | tail -5 | sed 's/^/        /'; fail=1
    fi
  fi
done

step "test bài học, lời giải mẫu và projects (-race)"
go test -race -tags solution ./lessons/... ./exercises/... ./projects/... 2>&1 | grep -v "no test files"
[ "${PIPESTATUS[0]}" -eq 0 ] || fail=1

if [ $fail -eq 0 ]; then printf '\n\033[32mTẤT CẢ OK\033[0m\n'; else printf '\n\033[31mCÓ LỖI\033[0m\n'; fi
exit $fail
