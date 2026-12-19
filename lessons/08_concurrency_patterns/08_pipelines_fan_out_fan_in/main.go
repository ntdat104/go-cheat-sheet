// Bài 08.08 — Pipelines, Fan-out, Fan-in
// Nguồn: bổ sung (dựa trên bài blog "Go Concurrency Patterns: Pipelines and cancellation")
// Chạy:  go run ./lessons/08_concurrency_patterns/08_pipelines_fan_out_fan_in
//
// Mục tiêu:
//   - Xây pipeline (đường ống): chuỗi stage nối nhau bằng channel.
//   - Fan-out: nhiều goroutine cùng đọc một kênh để song song hóa một stage.
//   - Fan-in: gộp (merge) nhiều kênh về một kênh.
//   - Hủy cả pipeline bằng context để không rò rỉ goroutine.
//   - Bounded parallelism: giới hạn số goroutine xử lý cùng lúc.
package main

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"time"
)

// Quy ước của một stage:
//   - nhận kênh đầu vào chỉ-đọc, trả về kênh đầu ra chỉ-đọc;
//   - stage TỰ TẠO và TỰ ĐÓNG kênh đầu ra của nó (người tạo là người đóng);
//   - mọi lệnh gửi đều select với ctx.Done() để có thể hủy.

// generate là stage nguồn: phát các số rồi đóng kênh.
func generate(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// square là stage giữa: đọc in, ghi bình phương ra out.
func square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// merge (fan-in) gộp nhiều kênh thành một. Mỗi kênh vào có một goroutine chuyển tiếp;
// một goroutine nữa chờ tất cả xong rồi đóng out.
func merge[T any](ctx context.Context, chans ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, c := range chans {
		wg.Go(func() {
			for v := range c {
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// settleGoroutines chờ các goroutine đang thoát kịp kết thúc rồi đếm số goroutine (xấp xỉ),
// dùng để chứng minh pipeline không rò rỉ.
func settleGoroutines() int {
	for range 50 {
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	return runtime.NumGoroutine()
}

// boundedMap áp dụng fn cho mọi phần tử, tối đa `limit` lời gọi chạy cùng lúc,
// kết quả giữ đúng thứ tự. Đây là "bounded parallelism" bằng semaphore channel.
func boundedMap[T, R any](ctx context.Context, in []T, limit int, fn func(context.Context, T) R) ([]R, error) {
	out := make([]R, len(in))
	sem := make(chan struct{}, limit) // buffer = số slot
	var wg sync.WaitGroup
	for i, v := range in {
		select {
		case sem <- struct{}{}: // chiếm slot; nếu đầy thì chờ
		case <-ctx.Done():
			wg.Wait()
			return nil, ctx.Err()
		}
		wg.Go(func() {
			defer func() { <-sem }() // trả slot
			out[i] = fn(ctx, v)
		})
	}
	wg.Wait()
	return out, ctx.Err()
}

func main() {
	ctx := context.Background()

	/* ======================= 1. Pipeline tuyến tính ======================= */
	fmt.Println("==== 1. Pipeline: generate -> square -> square ====")
	// Các stage chạy ĐỒNG THỜI: trong khi square thứ 2 xử lý số 1,
	// square thứ nhất đã có thể xử lý số 2.
	for v := range square(ctx, square(ctx, generate(ctx, 1, 2, 3))) {
		fmt.Print(v, " ")
	}
	fmt.Println() // Output: 1 16 81

	/* ======================= 2. Fan-out + fan-in ======================= */
	fmt.Println("==== 2. Fan-out / fan-in ====")
	src := generate(ctx, 1, 2, 3, 4, 5, 6, 7, 8)
	// Fan-out: 3 bản square cùng đọc chung kênh src — mỗi giá trị chỉ đến MỘT worker.
	w1, w2, w3 := square(ctx, src), square(ctx, src), square(ctx, src)
	// Fan-in: gộp kết quả. Thứ tự không xác định => sort để in.
	var got []int
	for v := range merge(ctx, w1, w2, w3) {
		got = append(got, v)
	}
	slices.Sort(got)
	fmt.Println(got) // Output: [1 4 9 16 25 36 49 64]
	// GOTCHA: fan-out làm MẤT thứ tự. Cần thứ tự thì gắn index (bài 01) hoặc dùng boundedMap.

	/* ======================= 3. Hủy giữa chừng — không rò rỉ goroutine ======================= */
	fmt.Println("==== 3. Hủy pipeline ====")
	before := settleGoroutines()
	ctx3, cancel3 := context.WithCancel(ctx)
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i
	}
	pipe := merge(ctx3, square(ctx3, generate(ctx3, nums...)), square(ctx3, generate(ctx3, nums...)))
	// Consumer chỉ cần 3 giá trị đầu rồi bỏ đi.
	for range 3 {
		<-pipe
	}
	cancel3() // báo mọi stage dừng; nếu không có ctx, các stage block mãi ở `out <- ...`
	after := settleGoroutines()
	fmt.Println("rò rỉ goroutine?", after > before) // Output: rò rỉ goroutine? false

	// GOTCHA: pipeline không có cơ chế hủy là nguồn rò rỉ goroutine số 1:
	// consumer return sớm (vd. gặp lỗi) => producer kẹt vĩnh viễn ở lệnh gửi.
	// TIP: mọi lệnh gửi trong stage nên là `select { case out <- v: case <-ctx.Done(): return }`.

	/* ======================= 4. Bounded parallelism ======================= */
	fmt.Println("==== 4. Bounded parallelism ====")
	var running, peak int
	var mu sync.Mutex
	slowDouble := func(_ context.Context, x int) int {
		mu.Lock()
		running++
		peak = max(peak, running)
		mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
		return x * 2
	}
	res, err := boundedMap(ctx, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 3, slowDouble)
	fmt.Println(res, err)                           // Output: [2 4 6 8 10 12 14 16 18 20] <nil>
	fmt.Println("tối đa cùng lúc <= 3:", peak <= 3) // Output: tối đa cùng lúc <= 3: true

	// TIP: giới hạn concurrency quan trọng khi gọi tài nguyên ngoài (DB, API):
	// "spawn 10.000 goroutine cùng gọi API" = tự DDoS chính mình.
	// TIP: buffered channel giữa các stage có thể làm mượt khi tốc độ stage dao động,
	// nhưng KHÔNG sửa được stage chậm nhất — thông lượng pipeline = stage chậm nhất.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm stage filter(ctx, in, pred) chỉ cho số chẵn đi qua.
//   2. Bỏ cancel3() và quan sát số goroutine còn lại sau phần 3.
//   3. Viết stage batch(ctx, in, n) gom từng nhóm n phần tử thành []int.
