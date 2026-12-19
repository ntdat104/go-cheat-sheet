// Bài 07.12 — Tickers
// Nguồn: https://gobyexample.com/tickers (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/12_tickers
//
// Mục tiêu:
//   - Dùng time.NewTicker để làm việc lặp lại theo chu kỳ.
//   - Dừng ticker bằng Stop và dừng goroutine bằng done channel.
//   - Biết ticker BỎ tick khi consumer chậm (không dồn tick), Reset ticker, và bẫy time.Tick.
package main

import (
	"fmt"
	"time"
)

func main() {
	/* ======================= 1. Ticker cơ bản (bản gốc) ======================= */
	fmt.Println("==== 1. Ticker cơ bản ====")
	// Timer = một lần trong tương lai; Ticker = lặp lại đều đặn theo chu kỳ.
	ticker := time.NewTicker(50 * time.Millisecond) // bản gốc: 500ms
	done := make(chan bool)
	ticks := make(chan int)

	go func() {
		n := 0
		for {
			select {
			case <-done:
				ticks <- n
				return
			case t := <-ticker.C:
				n++
				fmt.Println("Tick at", t.Format("15:04:05.000"))
			}
		}
	}()

	// Chạy ~160ms → ticker tick khoảng 3 lần (tại 50, 100, 150ms).
	time.Sleep(160 * time.Millisecond) // bản gốc: 1600ms
	ticker.Stop()
	done <- true
	fmt.Println("Ticker stopped")
	// Output (ví dụ):
	// Tick at 10:00:00.050
	// Tick at 10:00:00.100
	// Tick at 10:00:00.150
	// Ticker stopped
	n := <-ticks
	fmt.Println("số tick trong khoảng 1..4:", n >= 1 && n <= 4) // Output: số tick trong khoảng 1..4: true

	// GOTCHA: ticker.Stop() KHÔNG close ticker.C (để tránh goroutine đang đọc nhận
	// nhầm zero value). Vì vậy `for t := range ticker.C` sẽ không bao giờ thoát
	// sau Stop → luôn cần done channel / context như trên.

	/* ======================= 2. Consumer chậm → tick bị bỏ ======================= */
	fmt.Println("==== 2. Consumer chậm: ticker bỏ tick ====")
	// Ticker không "dồn" tick: nếu consumer xử lý chậm hơn chu kỳ, tick bị bỏ qua
	// (drop) để theo kịp — nên số tick nhận được ít hơn thời_gian/chu_kỳ.
	fast := time.NewTicker(10 * time.Millisecond)
	start := time.Now()
	received := 0
	for range 3 {
		<-fast.C
		received++
		time.Sleep(35 * time.Millisecond) // xử lý chậm hơn chu kỳ 10ms
	}
	fast.Stop()
	elapsed := time.Since(start)
	fmt.Println("nhận", received, "tick trong", elapsed.Round(10*time.Millisecond))
	// Output (ví dụ): nhận 3 tick trong 120ms   (không phải 12 tick)

	/* ======================= 3. Reset ticker ======================= */
	fmt.Println("==== 3. Reset đổi chu kỳ ====")
	// Ticker.Reset(d) (Go 1.15+) dừng ticker và đặt chu kỳ mới d.
	tk := time.NewTicker(time.Hour)
	defer tk.Stop()
	tk.Reset(10 * time.Millisecond)
	<-tk.C
	fmt.Println("tick sau khi Reset sang 10ms") // Output: tick sau khi Reset sang 10ms

	/* ======================= 4. Làm việc ngay rồi mới chờ tick ======================= */
	fmt.Println("==== 4. Chạy ngay lần đầu ====")
	// GOTCHA: Tick đầu tiên đến sau MỘT chu kỳ, không phải ngay lập tức.
	// Nếu muốn chạy ngay (vd health check khi khởi động) → gọi hàm một lần trước vòng lặp.
	poll := func(i int) { fmt.Println("poll", i) }
	pt := time.NewTicker(10 * time.Millisecond)
	defer pt.Stop()
	poll(0) // chạy ngay
	for i := 1; i <= 2; i++ {
		<-pt.C
		poll(i)
	}
	// Output:
	// poll 0
	// poll 1
	// poll 2

	/* ======================= 5. time.Tick ======================= */
	fmt.Println("==== 5. time.Tick ====")
	// time.Tick(d) trả về thẳng <-chan Time, không có cách Stop.
	// Trước Go 1.23 nó LEAK ticker mãi mãi → chỉ dùng cho vòng lặp sống suốt chương trình.
	// Từ Go 1.23, ticker không còn được tham chiếu sẽ được GC, nên time.Tick an toàn hơn,
	// nhưng vẫn không Stop/Reset được.
	c := time.Tick(10 * time.Millisecond)
	<-c
	fmt.Println("nhận 1 tick từ time.Tick") // Output: nhận 1 tick từ time.Tick

	// TIP: Code production: NewTicker + defer Stop() + select với ctx.Done().
	// TIP: Ticker không chính xác tuyệt đối — đừng dùng để đếm thời gian; muốn đo
	// thời gian trôi qua thì dùng time.Since(start).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Ở section 1, đổi Sleep thành 260ms — có bao nhiêu tick?
//   2. Ở section 2, đổi Sleep xử lý thành 5ms (nhanh hơn chu kỳ) và so sánh thời gian.
//   3. Viết hàm heartbeat(stop <-chan struct{}, every time.Duration) in "♥" cho tới khi stop bị close.
