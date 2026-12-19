// Bài 07.02 — Channels
// Nguồn: https://gobyexample.com/channels (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/02_channels
//
// Mục tiêu:
//   - Tạo channel (kênh) bằng make(chan T), gửi `ch <- v` và nhận `<-ch`.
//   - Hiểu channel unbuffered là một ĐIỂM ĐỒNG BỘ (rendezvous): gửi và nhận phải gặp nhau.
//   - Hiểu lỗi "fatal error: all goroutines are asleep - deadlock!" xuất hiện khi nào.
//   - Nắm triết lý: "Don't communicate by sharing memory; share memory by communicating."
package main

import (
	"fmt"
	"time"
)

func main() {
	/* ======================= 1. Channel cơ bản ======================= */
	fmt.Println("==== 1. Channel cơ bản ====")
	// Channel là "ống" có kiểu để các goroutine truyền giá trị cho nhau.
	// make(chan string) tạo channel UNBUFFERED (không có bộ đệm) chứa giá trị string.
	messages := make(chan string)

	// Gửi "ping" vào channel từ một goroutine mới.
	go func() { messages <- "ping" }()

	// Nhận từ channel. Dòng này BLOCK (chặn) cho tới khi có giá trị.
	msg := <-messages
	fmt.Println(msg) // Output: ping

	// Nhờ việc nhận bị block, main tự động "chờ" goroutine gửi xong — không cần Sleep
	// hay WaitGroup. Đây chính là cách gobyexample kết thúc ví dụ gốc.

	/* ======================= 2. Unbuffered = điểm đồng bộ ======================= */
	fmt.Println("==== 2. Unbuffered = điểm đồng bộ ====")
	// Với channel unbuffered:
	//   - Người gửi bị block cho tới khi có người nhận sẵn sàng.
	//   - Người nhận bị block cho tới khi có người gửi.
	// => Hai goroutine "bắt tay" nhau tại đúng thời điểm trao giá trị (rendezvous).
	// Memory model: việc gửi trên channel HAPPENS-BEFORE việc nhận tương ứng hoàn tất.
	// Nghĩa là mọi thứ goroutine gửi đã ghi TRƯỚC khi gửi, goroutine nhận đều thấy được.
	handoff := make(chan int)
	go func() {
		fmt.Println("[sender] chuẩn bị gửi...")
		handoff <- 42 // block ở đây cho đến khi main nhận
		fmt.Println("[sender] đã gửi xong (main đã nhận)")
		handoff <- 0 // gửi thêm tín hiệu để main biết dòng trên đã in
	}()
	time.Sleep(50 * time.Millisecond) // chỉ để minh hoạ sender đang chờ; KHÔNG dùng Sleep để đồng bộ!
	fmt.Println("[main] nhận:", <-handoff)
	<-handoff
	// Output:
	// [sender] chuẩn bị gửi...
	// [main] nhận: 42
	// [sender] đã gửi xong (main đã nhận)
	// (Hai dòng cuối có thể đảo thứ tự: sau khi bắt tay, hai bên chạy độc lập.)

	/* ======================= 3. Truyền dữ liệu qua nhiều bước ======================= */
	fmt.Println("==== 3. Truyền dữ liệu (share memory by communicating) ====")
	// Thay vì nhiều goroutine cùng sửa một biến (cần mutex), ta "chuyển quyền sở hữu"
	// dữ liệu qua channel: tại một thời điểm chỉ một goroutine giữ dữ liệu.
	nums := make(chan int)
	squares := make(chan int)
	go func() { // stage 1: sinh số
		for i := 1; i <= 3; i++ {
			nums <- i
		}
	}()
	go func() { // stage 2: bình phương
		for range 3 {
			n := <-nums
			squares <- n * n
		}
	}()
	for range 3 {
		fmt.Print(<-squares, " ")
	}
	fmt.Println()
	// Output: 1 4 9

	/* ======================= 4. Deadlock ======================= */
	fmt.Println("==== 4. Deadlock: all goroutines are asleep ====")
	// GOTCHA: Đoạn sau gây deadlock nếu bỏ comment:
	//
	//     ch := make(chan int)
	//     ch <- 1          // main block chờ người nhận... nhưng không có ai cả
	//     fmt.Println(<-ch)
	//
	//   fatal error: all goroutines are asleep - deadlock!
	//   goroutine 1 [chan send]:
	//
	// Giải thích: runtime phát hiện TẤT CẢ goroutine đều đang block (ở đây chỉ có main),
	// không ai có thể đánh thức ai → chương trình không bao giờ tiến triển được nên
	// runtime dừng luôn với fatal error (không recover được, khác panic).
	//
	// GOTCHA: Runtime chỉ phát hiện deadlock TOÀN CỤC. Nếu còn một goroutine khác
	// đang chạy (vd HTTP server, ticker, goroutine đang Sleep), main có thể treo mãi mà
	// không có lỗi nào — đó là goroutine leak / treo âm thầm, khó debug hơn nhiều.
	//
	// Cách sửa: gửi trong goroutine khác (như section 1), hoặc dùng buffered channel (bài 07.03).
	ch := make(chan int)
	go func() { ch <- 1 }()
	fmt.Println("đã sửa:", <-ch) // Output: đã sửa: 1

	/* ======================= 5. Zero value và kiểu của channel ======================= */
	fmt.Println("==== 5. Zero value của channel ====")
	var nilCh chan int
	fmt.Println(nilCh == nil)                 // Output: true
	fmt.Printf("%T\n", messages)              // Output: chan string
	fmt.Println(len(messages), cap(messages)) // Output: 0 0
	// GOTCHA: Gửi hoặc nhận trên nil channel block MÃI MÃI (không panic).
	// Luôn khởi tạo bằng make. (Bài 07.09 sẽ cho thấy nil channel hữu ích trong select.)
	// TIP: Channel là kiểu tham chiếu — truyền vào hàm thì không cần con trỏ (*chan T).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ comment đoạn deadlock ở section 4 rồi chạy để tận mắt thấy thông báo lỗi.
//   2. Ở section 1, bỏ từ khoá `go` (gửi trực tiếp trong main). Điều gì xảy ra? Vì sao?
//   3. Thêm stage 3 vào pipeline ở section 3: cộng 100 vào mỗi số bình phương.
