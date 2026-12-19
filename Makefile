# Dùng:
#   make run L=01_basics/01_hello_world   # chạy 1 bài học
#   make ex S=01_basics                    # chấm bài tập của bạn ở 1 chặng
#   make sol S=01_basics                   # chạy test với lời giải mẫu
#   make progress                          # xem tiến độ bài tập toàn bộ chặng
#   make list                              # liệt kê toàn bộ bài học
#   make verify                            # kiểm tra toàn repo (fmt, vet, chạy bài, test lời giải)

.PHONY: run ex sol progress list verify fmt

run:
	@test -n "$(L)" || (echo "Thiếu L, ví dụ: make run L=01_basics/01_hello_world" && exit 1)
	go run ./lessons/$(L)

ex:
	@test -n "$(S)" || (echo "Thiếu S, ví dụ: make ex S=01_basics" && exit 1)
	go test -race -count=1 ./exercises/$(S)/

sol:
	@test -n "$(S)" || (echo "Thiếu S, ví dụ: make sol S=01_basics" && exit 1)
	go test -race -count=1 -tags solution -v ./exercises/$(S)/

progress:
	@./scripts/progress.sh

list:
	@ls -d lessons/*/*/ | sed 's|lessons/||; s|/$$||'

verify:
	@./scripts/verify.sh

fmt:
	gofmt -w lessons exercises projects
