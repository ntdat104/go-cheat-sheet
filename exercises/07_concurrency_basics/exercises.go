//go:build !solution

// Package concurrency chứa bài tập chặng 07 — Concurrency cơ bản.
//
// Cách làm: sửa các hàm trong file này rồi chạy
//
//	go test -race ./exercises/07_concurrency_basics/
//
// Lời giải mẫu ở solution.go (go test -race -tags solution ./exercises/07_concurrency_basics/).
// Mọi lời giải phải: không data race, không goroutine leak, không dùng time.Sleep để đồng bộ.
package concurrency

import (
	"context"
	"time"
)

// Bài 1 (dễ) — SumParallel tính tổng nums bằng cách chia slice thành `parts` đoạn
// gần bằng nhau, mỗi đoạn cộng trong một goroutine riêng, rồi gộp kết quả.
//   - parts <= 0 coi như 1; parts > len(nums) thì dùng len(nums) đoạn.
//   - nums rỗng → 0.
//
// Ví dụ: SumParallel([]int{1, 2, 3, 4, 5}, 2) == 15
// Gợi ý: sync.WaitGroup + mỗi goroutine ghi vào ô riêng của một slice kết quả,
// hoặc gửi tổng từng phần qua channel buffered.
func SumParallel(nums []int, parts int) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 2 (dễ) — PingPong mô phỏng 2 goroutine "ping" và "pong" chuyền bóng cho nhau
// n lượt qua channel. Mỗi lượt goroutine ping ghi "ping" vào log rồi chuyền bóng cho
// pong; pong ghi "pong" rồi chuyền lại. Trả về log theo đúng thứ tự.
//
// Ví dụ: PingPong(2) == []string{"ping", "pong", "ping", "pong"}
//
//	PingPong(0) trả về slice rỗng (len 0).
//
// Gợi ý: hai channel unbuffered (ping, pong); "quả bóng" có thể chính là slice log
// được chuyển qua channel — chuyển quyền sở hữu nên không cần mutex.
func PingPong(n int) []string {
	// TODO: viết code ở đây
	return nil
}

// Bài 3 (trung bình) — Merge gộp hai channel a và b thành một channel đầu ra.
//   - Mọi giá trị từ a và b đều phải xuất hiện ở đầu ra (thứ tự giữa a và b tuỳ ý).
//   - Channel đầu ra phải được close khi CẢ a và b đều đã close.
//   - Merge phải trả về ngay (không block), việc chuyển dữ liệu chạy trong goroutine.
//
// Gợi ý: một goroutine với for-select; khi một channel đã đóng thì gán nó = nil
// để tắt case đó (bài 07.09). Hoặc 2 goroutine + WaitGroup rồi close.
func Merge(a, b <-chan int) <-chan int {
	// TODO: viết code ở đây
	return nil
}

// Bài 4 (trung bình) — WithTimeout chạy f trong goroutine riêng và chờ tối đa d.
//   - Nếu f xong trước hạn: trả về (kết quả của f, true).
//   - Nếu hết hạn trước: trả về (0, false) NGAY, không chờ f.
//   - KHÔNG được làm rò rỉ goroutine: khi timeout, goroutine chạy f sau này vẫn
//     phải kết thúc được (không kẹt ở thao tác gửi).
//
// Gợi ý: select + time.NewTimer (nhớ Stop) hoặc time.After; channel kết quả buffer 1.
func WithTimeout(f func() int, d time.Duration) (int, bool) {
	// TODO: viết code ở đây
	return 0, false
}

// Bài 5 (trung bình) — Generate trả về channel phát ra start, start+1, start+2, ...
// vô hạn, cho tới khi done bị close. Khi done bị close, goroutine phải thoát và
// close channel đầu ra (để `for range` phía nhận kết thúc).
//
// Ví dụ: đọc 3 giá trị từ Generate(done, 5) được 5, 6, 7; sau close(done),
// channel đầu ra sẽ bị close (có thể còn nhận thêm tối đa vài giá trị trước đó).
//
// Gợi ý: select giữa `out <- i` và `<-done` (bài 07.13).
func Generate(done <-chan struct{}, start int) <-chan int {
	// TODO: viết code ở đây
	return nil
}

// Bài 6 (khó) — ParallelMap áp dụng f lên từng phần tử của in, chạy song song nhưng
// KHÔNG quá `workers` lời gọi f cùng lúc. Kết quả giữ đúng thứ tự của in.
//   - workers <= 0 coi như 1.
//   - in rỗng → slice rỗng (len 0).
//
// Ví dụ: ParallelMap([]int{1, 2, 3}, 2, func(x int) int { return x * x }) == []int{1, 4, 9}
// Gợi ý: semaphore bằng buffered channel (bài 07.03), hoặc worker pool đọc chỉ số
// từ một channel jobs; mỗi goroutine ghi vào out[i] riêng → không race.
func ParallelMap(in []int, workers int, f func(int) int) []int {
	// TODO: viết code ở đây
	return nil
}

// Bài 7 (khó, tổng hợp) — SquareSum tính tổng bình phương các phần tử của nums bằng
// pipeline: một goroutine phát các số → `workers` goroutine bình phương (fan-out) →
// gộp kết quả (fan-in) rồi cộng dồn.
//   - workers <= 0 coi như 1.
//   - Nếu ctx đã bị huỷ (trước hoặc trong khi chạy): trả về (0, ctx.Err()).
//   - Không goroutine nào được kẹt lại sau khi hàm return, kể cả khi bị huỷ giữa chừng.
//
// Ví dụ: SquareSum(context.Background(), []int{1, 2, 3}, 2) == (14, nil)
// Gợi ý: kiểm tra ctx.Err() ngay đầu hàm; mọi thao tác gửi đều select với ctx.Done();
// close channel kết quả sau khi WaitGroup của các worker xong.
func SquareSum(ctx context.Context, nums []int, workers int) (int, error) {
	// TODO: viết code ở đây
	return 0, nil
}
