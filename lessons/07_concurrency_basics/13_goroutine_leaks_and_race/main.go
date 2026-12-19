// Bài 07.13 — Goroutine leaks và Data race
// Nguồn: bổ sung
// Chạy:  go run ./lessons/07_concurrency_basics/13_goroutine_leaks_and_race
//
//	go run -race ./lessons/07_concurrency_basics/13_goroutine_leaks_and_race   (bật race detector)
//
// Mục tiêu:
//   - Hiểu data race (tranh chấp dữ liệu) là gì và vì sao nó là undefined behavior.
//   - Dùng race detector: `go run -race`, `go test -race`.
//   - Sửa race bằng 3 cách: sync.Mutex, sync/atomic, chuyển quyền sở hữu qua channel.
//   - Nhận diện goroutine leak (rò rỉ goroutine) và cách tránh bằng done channel / context.
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

/* ======================= Phần A: Data race ======================= */

// racyCounter CÓ DATA RACE: 1000 goroutine cùng đọc-sửa-ghi biến count không đồng bộ.
// Hàm này KHÔNG được gọi mặc định. Để thấy race detector bắt lỗi:
//  1. Bỏ comment dòng `racyCounter()` trong main (section 1).
//  2. Chạy: go run -race ./lessons/07_concurrency_basics/13_goroutine_leaks_and_race
//  3. Đọc báo cáo "WARNING: DATA RACE" — nó chỉ ra 2 goroutine và dòng code truy cập.
//
// Khi chạy KHÔNG có -race, kết quả thường < 1000 và thay đổi mỗi lần chạy.
func racyCounter() int {
	count := 0
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			count++ // RACE: count++ = đọc count, cộng 1, ghi lại — 3 bước, không nguyên tử
		})
	}
	wg.Wait()
	return count
}

// mutexCounter: sửa bằng sync.Mutex — tại một thời điểm chỉ 1 goroutine vào vùng găng.
func mutexCounter() int {
	var (
		mu    sync.Mutex
		count int
		wg    sync.WaitGroup
	)
	for range 1000 {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()
			count++
		})
	}
	wg.Wait()
	return count
}

// atomicCounter: sửa bằng sync/atomic — phù hợp cho bộ đếm / cờ đơn giản.
func atomicCounter() int64 {
	var count atomic.Int64 // Go 1.19+: kiểu atomic có type, khó dùng sai hơn atomic.AddInt64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { count.Add(1) })
	}
	wg.Wait()
	return count.Load()
}

// channelCounter: sửa bằng channel — chỉ MỘT goroutine sở hữu biến count,
// các goroutine khác gửi "yêu cầu tăng" cho nó.
func channelCounter() int {
	incs := make(chan struct{})
	result := make(chan int)
	go func() { // goroutine sở hữu count
		count := 0
		for range incs {
			count++
		}
		result <- count
	}()
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { incs <- struct{}{} })
	}
	wg.Wait()
	close(incs)
	return <-result
}

/* ======================= Phần B: Goroutine leak ======================= */

// leakyFirst gọi 3 "replica" song song và lấy kết quả nhanh nhất.
// LEAK: channel unbuffered → 2 goroutine chậm hơn kẹt mãi ở `ch <- ...` vì không
// còn ai nhận. Mỗi lần gọi hàm rò rỉ 2 goroutine (và bộ nhớ stack của chúng).
func leakyFirst() string {
	ch := make(chan string)
	for i := range 3 {
		go func() {
			time.Sleep(time.Duration(i+1) * time.Millisecond)
			ch <- fmt.Sprint("replica ", i)
		}()
	}
	return <-ch
}

// fixedFirst: buffer = số người gửi → ai cũng gửi được và kết thúc.
func fixedFirst() string {
	ch := make(chan string, 3)
	for i := range 3 {
		go func() {
			time.Sleep(time.Duration(i+1) * time.Millisecond)
			ch <- fmt.Sprint("replica ", i)
		}()
	}
	return <-ch
}

// leakyGenerator: phát số vô hạn. Nếu người dùng dừng đọc, goroutine kẹt mãi.
func leakyGenerator() <-chan int {
	out := make(chan int)
	go func() {
		for i := 0; ; i++ {
			out <- i
		}
	}()
	return out
}

// generator: có cơ chế huỷ qua context — goroutine thoát khi ctx bị huỷ.
func generator(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 0; ; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// waitGoroutines chờ tối đa 1s cho tới khi số goroutine <= want (goroutine cần chút
// thời gian để thực sự thoát sau khi được báo dừng).
func waitGoroutines(want int) int {
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if n := runtime.NumGoroutine(); n <= want {
			return n
		}
		time.Sleep(5 * time.Millisecond)
	}
	return runtime.NumGoroutine()
}

func main() {
	/* ======================= 1. Data race là gì ======================= */
	fmt.Println("==== 1. Data race ====")
	// Data race xảy ra khi: ≥2 goroutine truy cập CÙNG một biến, ĐỒNG THỜI,
	// ít nhất 1 truy cập là GHI, và không có đồng bộ (mutex/channel/atomic) giữa chúng.
	//
	// Hậu quả: Go memory model coi chương trình có data race là KHÔNG xác định —
	// mất cập nhật (lost update), đọc giá trị "rách" (torn read) với struct/interface/slice,
	// thậm chí crash. Map dùng đồng thời còn bị runtime phát hiện:
	// "fatal error: concurrent map writes".
	//
	// GOTCHA: "Chạy thử 100 lần đều đúng" KHÔNG chứng minh không có race.
	//
	// fmt.Println("racy:", racyCounter()) // ← bỏ comment dòng này + chạy với -race để xem báo cáo
	fmt.Println("(đoạn racyCounter đang được comment — xem hướng dẫn ở doc comment của hàm)")
	// Output: (đoạn racyCounter đang được comment — xem hướng dẫn ở doc comment của hàm)

	/* ======================= 2. Race detector ======================= */
	fmt.Println("==== 2. Race detector ====")
	// Bật bằng cờ -race: go run -race, go test -race, go build -race.
	// - Phát hiện race TẠI THỜI ĐIỂM CHẠY (chỉ bắt được đoạn code thực sự được chạy).
	// - Chậm hơn 2–20 lần, tốn bộ nhớ hơn 5–10 lần → bật trong test/CI, không bật production.
	// - Không có false positive: đã báo là có race thật.
	// TIP: Luôn chạy `go test -race ./...` trong CI cho code có concurrency.
	fmt.Println("go test -race ./...") // Output: go test -race ./...

	/* ======================= 3. Ba cách sửa race ======================= */
	fmt.Println("==== 3. Sửa race ====")
	fmt.Println("mutex:  ", mutexCounter())   // Output: mutex:   1000
	fmt.Println("atomic: ", atomicCounter())  // Output: atomic:  1000
	fmt.Println("channel:", channelCounter()) // Output: channel: 1000
	// TIP: Chọn cách nào?
	//   - Bảo vệ trạng thái dùng chung (map, struct) → sync.Mutex / sync.RWMutex.
	//   - Bộ đếm, cờ bật/tắt đơn lẻ → sync/atomic.
	//   - Luồng dữ liệu / chuyển quyền sở hữu giữa các bước → channel.

	/* ======================= 4. Goroutine leak ======================= */
	fmt.Println("==== 4. Goroutine leak ====")
	// Goroutine leak: goroutine bị block mãi mãi (chờ channel không ai gửi/nhận, chờ
	// lock không ai nhả...) nên không bao giờ kết thúc. GC KHÔNG thu hồi goroutine bị kẹt.
	// Trong server chạy lâu → bộ nhớ và số goroutine tăng dần đến khi sập.
	base := runtime.NumGoroutine()

	for range 10 {
		leakyFirst()
	}
	leaked := waitGoroutines(base) - base
	fmt.Println("leakyFirst x10 → goroutine bị kẹt:", leaked) // Output: leakyFirst x10 → goroutine bị kẹt: 20

	base2 := runtime.NumGoroutine()
	for range 10 {
		fixedFirst()
	}
	fmt.Println("fixedFirst x10 → goroutine bị kẹt:", waitGoroutines(base2)-base2) // Output: fixedFirst x10 → goroutine bị kẹt: 0

	/* ======================= 5. Huỷ generator bằng context ======================= */
	fmt.Println("==== 5. Huỷ generator ====")
	base3 := runtime.NumGoroutine()
	g := leakyGenerator()
	fmt.Println(<-g, <-g, <-g) // Output: 0 1 2
	// Người dùng không đọc nữa → goroutine generator kẹt ở `out <- i` mãi.
	fmt.Println("leakyGenerator → kẹt:", waitGoroutines(base3)-base3) // Output: leakyGenerator → kẹt: 1

	base4 := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	g2 := generator(ctx)
	fmt.Println(<-g2, <-g2, <-g2)                                     // Output: 0 1 2
	cancel()                                                          // báo generator dừng
	fmt.Println("generator(ctx) → kẹt:", waitGoroutines(base4)-base4) // Output: generator(ctx) → kẹt: 0

	// TIP: Quy tắc vàng: "Đừng bao giờ khởi chạy goroutine mà không biết nó sẽ DỪNG thế nào."
	// Mỗi `go` nên trả lời được: ai báo nó dừng (ctx/done)? ai chờ nó xong (WaitGroup)?
	// TIP: Phát hiện leak trong test: so sánh runtime.NumGoroutine trước/sau, dùng
	// thư viện go.uber.org/goleak, hoặc testing/synctest (Go 1.25) để test code có thời gian.
	// TIP: pprof goroutine profile (/debug/pprof/goroutine) cho thấy goroutine đang kẹt ở đâu.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ comment dòng racyCounter ở section 1, chạy cả có và không có -race.
//   2. Sửa leakyGenerator nhận thêm `done <-chan struct{}` thay vì context.
//   3. Viết hàm dùng map chung giữa 2 goroutine không khoá và quan sát "concurrent map writes".
