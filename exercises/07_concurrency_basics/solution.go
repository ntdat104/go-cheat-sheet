//go:build solution

// Package concurrency — LỜI GIẢI MẪU chặng 07. Chỉ xem sau khi đã tự làm!
package concurrency

import (
	"context"
	"sync"
	"time"
)

// SumParallel: chia đoạn, mỗi goroutine ghi tổng vào ô riêng partial[p] → không cần mutex.
func SumParallel(nums []int, parts int) int {
	if len(nums) == 0 {
		return 0
	}
	parts = max(1, min(parts, len(nums))) // Go 1.21 builtin min/max
	partial := make([]int, parts)
	chunk := (len(nums) + parts - 1) / parts // làm tròn lên
	var wg sync.WaitGroup
	for p := range parts {
		lo := p * chunk
		hi := min(lo+chunk, len(nums))
		if lo >= hi {
			continue
		}
		wg.Go(func() {
			s := 0
			for _, v := range nums[lo:hi] {
				s += v
			}
			partial[p] = s
		})
	}
	wg.Wait() // Wait tạo happens-before: đọc partial sau đây là an toàn
	total := 0
	for _, s := range partial {
		total += s
	}
	return total
}

// PingPong: "quả bóng" là slice log, được chuyển qua channel unbuffered.
// Tại mỗi thời điểm chỉ một goroutine giữ slice → không có race.
func PingPong(n int) []string {
	if n <= 0 {
		return []string{}
	}
	ping := make(chan []string)
	pong := make(chan []string)
	result := make(chan []string)

	go func() { // người chơi "ping"
		for range n {
			log := <-ping
			pong <- append(log, "ping")
		}
	}()
	go func() { // người chơi "pong"
		for i := range n {
			log := append(<-pong, "pong")
			if i == n-1 {
				result <- log // lượt cuối: trả bóng cho trọng tài (main)
				return
			}
			ping <- log
		}
	}()

	ping <- make([]string, 0, 2*n) // giao bóng
	return <-result
}

// Merge: một goroutine, for-select; channel nào đã đóng thì gán nil để tắt case.
func Merge(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}

// WithTimeout: channel kết quả buffer 1 để goroutine luôn gửi được và thoát,
// kể cả khi không còn ai nhận (đã timeout).
func WithTimeout(f func() int, d time.Duration) (int, bool) {
	res := make(chan int, 1)
	go func() { res <- f() }()

	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case v := <-res:
		return v, true
	case <-timer.C:
		return 0, false
	}
}

// Generate: mọi lần gửi đều select với done → không bao giờ kẹt khi người nhận bỏ đi.
func Generate(done <-chan struct{}, start int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := start; ; i++ {
			select {
			case out <- i:
			case <-done:
				return
			}
		}
	}()
	return out
}

// ParallelMap: semaphore giới hạn số lời gọi f đồng thời; mỗi goroutine ghi out[i] riêng.
func ParallelMap(in []int, workers int, f func(int) int) []int {
	workers = max(workers, 1)
	out := make([]int, len(in))
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, v := range in {
		sem <- struct{}{} // lấy vé TRƯỚC khi tạo goroutine → không bao giờ quá workers goroutine sống
		wg.Go(func() {
			defer func() { <-sem }()
			out[i] = f(v)
		})
	}
	wg.Wait()
	return out
}

// SquareSum: generator → fan-out workers → fan-in, tất cả tôn trọng ctx.
func SquareSum(ctx context.Context, nums []int, workers int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	workers = max(workers, 1)

	// Huỷ nội bộ: khi hàm return (vì bất kỳ lý do gì), mọi goroutine đều được báo dừng.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Stage 1: phát số.
	src := make(chan int)
	go func() {
		defer close(src)
		for _, n := range nums {
			select {
			case src <- n:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Stage 2: fan-out — nhiều worker cùng đọc src.
	squares := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for n := range src {
				select {
				case squares <- n * n:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	// Fan-in: close squares khi mọi worker đã xong.
	go func() {
		wg.Wait()
		close(squares)
	}()

	// Stage 3: cộng dồn.
	sum := 0
	for {
		select {
		case v, ok := <-squares:
			if !ok {
				return sum, nil
			}
			sum += v
		case <-ctx.Done():
			// cancel() (defer) giúp các goroutine thoát; src/squares sẽ được close sau đó.
			return 0, ctx.Err()
		}
	}
}
