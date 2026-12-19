// Bài 07.08 — Non-Blocking Channel Operations
// Nguồn: https://gobyexample.com/non-blocking-channel-operations (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/08_non_blocking_channel_operations
//
// Mục tiêu:
//   - Dùng select + default để gửi/nhận KHÔNG block.
//   - Áp dụng: "thử gửi, đầy thì bỏ" (drop), "thử nhận, rỗng thì làm việc khác" (poll).
//   - Tránh bẫy busy-loop (vòng lặp bận) khi lạm dụng default.
package main

import (
	"fmt"
	"time"
)

// trySend gửi v vào ch nếu có thể ngay lập tức; trả về false nếu sẽ phải chờ.
func trySend(ch chan<- int, v int) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}

// tryRecv nhận từ ch nếu có sẵn giá trị; ok=false nếu không có gì.
func tryRecv(ch <-chan int) (v int, ok bool) {
	select {
	case v = <-ch:
		return v, true
	default:
		return 0, false
	}
}

func main() {
	/* ======================= 1. Bản gốc gobyexample ======================= */
	fmt.Println("==== 1. select + default ====")
	messages := make(chan string)
	signals := make(chan bool)

	// Nhận non-blocking: nếu messages có sẵn giá trị thì nhận, không thì chạy default ngay.
	select {
	case msg := <-messages:
		fmt.Println("received message", msg)
	default:
		fmt.Println("no message received")
	}
	// Output: no message received

	// Gửi non-blocking: messages unbuffered và KHÔNG có ai đang chờ nhận,
	// nên không gửi được → chạy default.
	msg := "hi"
	select {
	case messages <- msg:
		fmt.Println("sent message", msg)
	default:
		fmt.Println("no message sent")
	}
	// Output: no message sent

	// Nhiều case + default = select đa đường non-blocking.
	select {
	case msg := <-messages:
		fmt.Println("received message", msg)
	case sig := <-signals:
		fmt.Println("received signal", sig)
	default:
		fmt.Println("no activity")
	}
	// Output: no activity

	/* ======================= 2. trySend / tryRecv với buffered channel ======================= */
	fmt.Println("==== 2. trySend / tryRecv ====")
	buf := make(chan int, 2)
	fmt.Println(trySend(buf, 1), trySend(buf, 2), trySend(buf, 3)) // Output: true true false
	v, ok := tryRecv(buf)
	fmt.Println(v, ok) // Output: 1 true
	v, ok = tryRecv(buf)
	fmt.Println(v, ok) // Output: 2 true
	v, ok = tryRecv(buf)
	fmt.Println(v, ok) // Output: 0 false

	/* ======================= 3. Ứng dụng: drop khi quá tải ======================= */
	fmt.Println("==== 3. Drop khi quá tải (load shedding) ====")
	// Ví dụ: gửi log/metric — thà bỏ bớt còn hơn làm chậm luồng chính.
	logs := make(chan string, 3)
	dropped := 0
	for i := range 10 {
		select {
		case logs <- fmt.Sprintf("log %d", i):
		default:
			dropped++ // buffer đầy, không ai tiêu thụ → bỏ
		}
	}
	fmt.Println("giữ lại:", len(logs), "| bỏ:", dropped) // Output: giữ lại: 3 | bỏ: 7

	/* ======================= 4. Ứng dụng: tín hiệu "có việc mới" gộp lại ======================= */
	fmt.Println("==== 4. Coalescing signal (gộp tín hiệu) ====")
	// Channel buffer 1 + non-blocking send: nhiều lần "đánh thức" dồn lại thành MỘT.
	// Hữu ích cho "có dữ liệu mới, hãy refresh" — không cần biết bao nhiêu lần.
	wake := make(chan struct{}, 1)
	notify := func() {
		select {
		case wake <- struct{}{}:
		default: // đã có tín hiệu đang chờ rồi, không cần thêm
		}
	}
	for range 5 {
		notify()
	}
	fmt.Println("số tín hiệu đang chờ:", len(wake)) // Output: số tín hiệu đang chờ: 1

	/* ======================= 5. Bẫy busy-loop ======================= */
	fmt.Println("==== 5. Bẫy busy-loop ====")
	// GOTCHA: for { select { case v := <-ch: ...; default: } } với default RỖNG
	// sẽ quay vòng liên tục, đốt 100% một CPU core trong khi chờ. Nếu không có việc
	// khác để làm, hãy BỎ default để select block một cách hiệu quả.
	work := make(chan int)
	go func() {
		time.Sleep(20 * time.Millisecond)
		work <- 7
	}()
	spins := 0
spin:
	for {
		select {
		case v := <-work:
			fmt.Println("nhận", v, "| số vòng quay vô ích > 0:", spins > 0)
			// Output: nhận 7 | số vòng quay vô ích > 0: true
			break spin // labeled break: thoát cả vòng for
		default:
			spins++ // mỗi vòng ở đây là CPU bị lãng phí
		}
	}
	// TIP: Dùng default khi thật sự có việc thay thế (drop, trả lỗi "busy", làm việc khác),
	// không phải để "polling" chờ dữ liệu.
	fmt.Println("kết thúc") // Output: kết thúc
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Ở section 1, cho messages buffer 1. Output của select gửi thay đổi thế nào?
//   2. In giá trị spins ở section 5 để thấy CPU quay vô ích bao nhiêu vòng trong 20ms.
//   3. Viết lại section 5 không dùng default (select block) — vòng for còn cần không?
