// Bài 07.11 — Timers
// Nguồn: https://gobyexample.com/timers (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/11_timers
//
// Mục tiêu:
//   - Tạo timer (bộ hẹn giờ) bằng time.NewTimer, chờ trên timer.C.
//   - Huỷ timer bằng Stop, đặt lại bằng Reset — và ý nghĩa giá trị bool trả về.
//   - Biết time.AfterFunc chạy callback trong goroutine riêng.
//   - Biết thay đổi ngữ nghĩa timer từ Go 1.23 (channel đồng bộ, không còn giá trị "cũ").
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	/* ======================= 1. Timer cơ bản (bản gốc) ======================= */
	fmt.Println("==== 1. Timer cơ bản ====")
	// Timer biểu diễn MỘT sự kiện trong tương lai. Bạn nói chờ bao lâu, nó cung cấp
	// channel C sẽ nhận giá trị (thời điểm fire) khi tới hạn.
	timer1 := time.NewTimer(200 * time.Millisecond) // bản gốc: 2s

	// <-timer1.C block cho tới khi timer fire.
	<-timer1.C
	fmt.Println("Timer 1 fired") // Output: Timer 1 fired

	// Nếu chỉ muốn chờ, time.Sleep là đủ. Lợi ích của timer là có thể HUỶ trước khi fire.
	timer2 := time.NewTimer(100 * time.Millisecond) // bản gốc: 1s
	fired := make(chan struct{})
	go func() {
		<-timer2.C
		fmt.Println("Timer 2 fired")
		close(fired)
	}()
	stop2 := timer2.Stop()
	if stop2 {
		fmt.Println("Timer 2 stopped")
	}
	// Output: Timer 2 stopped

	// Chờ lâu hơn thời hạn của timer2 để chứng minh nó KHÔNG fire.
	select {
	case <-fired:
		fmt.Println("??? không nên xảy ra")
	case <-time.After(200 * time.Millisecond):
		fmt.Println("timer2 không fire vì đã Stop") // Output: timer2 không fire vì đã Stop
	}
	// GOTCHA: goroutine ở trên vẫn đang chờ <-timer2.C mãi (Stop KHÔNG close channel C).
	// Trong chương trình thật, đó là goroutine leak — cần select thêm một done channel.

	/* ======================= 2. Giá trị trả về của Stop ======================= */
	fmt.Println("==== 2. Stop trả về gì? ====")
	// Stop() trả về true nếu nó ngăn được timer fire; false nếu timer đã fire
	// hoặc đã bị stop trước đó.
	t := time.NewTimer(10 * time.Millisecond)
	<-t.C                          // chờ timer fire
	fmt.Println("Stop:", t.Stop()) // Output: Stop: false
	t2 := time.NewTimer(time.Hour)
	fmt.Println("Stop:", t2.Stop()) // Output: Stop: true
	fmt.Println("Stop:", t2.Stop()) // Output: Stop: false   (đã stop rồi)

	/* ======================= 3. Reset ======================= */
	fmt.Println("==== 3. Reset ====")
	// Reset(d) đặt lại timer để fire sau d tính từ BÂY GIỜ. Trả về true nếu timer
	// đang active (chưa fire/chưa stop) trước khi reset.
	t3 := time.NewTimer(time.Hour)
	fmt.Println("Reset khi đang active:", t3.Reset(20*time.Millisecond)) // Output: Reset khi đang active: true
	start := time.Now()
	<-t3.C
	fmt.Println("fire sau khoảng 20ms:", time.Since(start) < time.Second) // Output: fire sau khoảng 20ms: true
	fmt.Println("Reset sau khi đã fire:", t3.Reset(10*time.Millisecond))  // Output: Reset sau khi đã fire: false
	<-t3.C                                                                // timer dùng lại được sau Reset
	fmt.Println("t3 fire lần 2")                                          // Output: t3 fire lần 2

	// Ngữ nghĩa timer thay đổi ở Go 1.23 (áp dụng khi go.mod khai báo go >= 1.23):
	//   - Sau Stop/Reset, channel C KHÔNG còn giá trị "cũ" (stale) nào — không cần
	//     "drain" (xả) channel như code cũ:
	//         if !t.Stop() { <-t.C }   // idiom TRƯỚC Go 1.23, nay không cần
	//   - Timer/Ticker không còn được tham chiếu sẽ được GC kể cả khi chưa Stop.
	// GOTCHA: Bạn sẽ thấy idiom drain trong nhiều codebase cũ. Với Go >= 1.23 nó vô hại
	// nếu viết dạng select non-blocking, nhưng dạng `<-t.C` trần có thể block mãi.

	/* ======================= 4. Idle timeout với Reset ======================= */
	fmt.Println("==== 4. Idle timeout bằng Reset ====")
	// Ứng dụng kinh điển: đóng kết nối nếu không có hoạt động trong khoảng `idle`.
	// Mỗi lần có hoạt động → Reset timer.
	events := make(chan string)
	go func() {
		for _, e := range []string{"a", "b", "c"} {
			time.Sleep(10 * time.Millisecond) // nhỏ hơn idle → không timeout
			events <- e
		}
		// sau đó im lặng → idle timeout sẽ xảy ra
	}()
	const idle = 150 * time.Millisecond
	idleTimer := time.NewTimer(idle)
	defer idleTimer.Stop()
	var got []string
loop:
	for {
		select {
		case e := <-events:
			got = append(got, e)
			idleTimer.Reset(idle) // có hoạt động → hẹn lại từ đầu
		case <-idleTimer.C:
			fmt.Println("idle timeout, đã nhận:", got)
			break loop
		}
	}
	// Output: idle timeout, đã nhận: [a b c]

	/* ======================= 5. time.AfterFunc ======================= */
	fmt.Println("==== 5. time.AfterFunc ====")
	// AfterFunc(d, f) gọi f trong goroutine RIÊNG sau d. Trả về *Timer để Stop được.
	// Timer này KHÔNG dùng channel C (C = nil).
	var wg sync.WaitGroup
	wg.Add(1)
	time.AfterFunc(10*time.Millisecond, func() {
		defer wg.Done()
		fmt.Println("AfterFunc chạy") // Output: AfterFunc chạy
	})
	wg.Wait()

	cancelled := time.AfterFunc(time.Hour, func() { fmt.Println("không bao giờ in") })
	fmt.Println("huỷ AfterFunc:", cancelled.Stop()) // Output: huỷ AfterFunc: true
	// GOTCHA: f chạy trên goroutine khác → mọi biến dùng chung phải được đồng bộ.

	// TIP: Chọn công cụ:
	//   time.Sleep      — chỉ chờ, không huỷ được.
	//   time.After      — một lần, dùng trong select, tiện nhưng không Stop được.
	//   time.NewTimer   — cần Stop/Reset.
	//   time.AfterFunc  — chạy callback sau d.
	//   context.WithTimeout — timeout lan truyền qua nhiều tầng (production).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Ở section 1, bỏ timer2.Stop() — dòng "Timer 2 fired" xuất hiện khi nào?
//   2. Ở section 4, tăng Sleep trong producer lên 200ms. Nhận được bao nhiêu sự kiện?
//   3. Sửa goroutine ở section 1 để không leak: select giữa timer2.C và một done channel.
