// Bài 07.04 — Channel Synchronization
// Nguồn: https://gobyexample.com/channel-synchronization (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/04_channel_synchronization
//
// Mục tiêu:
//   - Dùng channel để chờ một goroutine làm xong việc (done channel).
//   - Biết các biến thể: chan bool, chan struct{}, close(done) để báo cho NHIỀU goroutine.
//   - Trả kết quả + lỗi từ goroutine qua channel.
//   - Biết khi nào nên dùng channel, khi nào nên dùng sync.WaitGroup.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// worker làm việc rồi gửi true vào done để báo "tôi xong rồi".
func worker(done chan bool) {
	fmt.Print("working...")
	time.Sleep(100 * time.Millisecond) // bản gốc: 1 giây
	fmt.Println("done")

	done <- true
}

// result gom giá trị và lỗi để gửi qua một channel duy nhất.
type result struct {
	value int
	err   error
}

func compute(n int, out chan<- result) {
	if n < 0 {
		out <- result{err: errors.New("n phải >= 0")}
		return
	}
	out <- result{value: n * n}
}

func main() {
	/* ======================= 1. Done channel (bản gốc) ======================= */
	fmt.Println("==== 1. Done channel ====")
	// Buffer 1: worker gửi xong là đi tiếp được ngay, kể cả khi main chưa kịp nhận.
	done := make(chan bool, 1)
	go worker(done)

	// Block cho tới khi nhận được thông báo từ worker.
	<-done
	// Output: working...done

	// GOTCHA: Nếu xoá dòng `<-done`, main sẽ thoát trước khi worker kịp chạy
	// → có thể không in gì cả (xem bài 07.01).

	/* ======================= 2. chan struct{} + close ======================= */
	fmt.Println("==== 2. chan struct{} và close(done) ====")
	// TIP: Khi chỉ cần TÍN HIỆU (không cần dữ liệu), dùng chan struct{} — 0 byte, ý đồ rõ ràng.
	// Thay vì gửi 1 giá trị, ta close(done): mọi goroutine đang nhận đều được đánh thức
	// (broadcast), còn gửi 1 giá trị thì chỉ đánh thức ĐÚNG 1 người nhận.
	finished := make(chan struct{})
	go func() {
		defer close(finished) // defer đảm bảo luôn báo, kể cả khi return sớm
		time.Sleep(10 * time.Millisecond)
	}()
	<-finished
	fmt.Println("goroutine đã xong") // Output: goroutine đã xong

	// Broadcast: 3 goroutine cùng chờ tín hiệu "start".
	start := make(chan struct{})
	var wg sync.WaitGroup
	ready := make([]bool, 3)
	for i := range 3 {
		wg.Go(func() {
			<-start // cả 3 cùng chờ ở đây
			ready[i] = true
		})
	}
	close(start) // một lần close đánh thức cả 3
	wg.Wait()
	fmt.Println("ready =", ready) // Output: ready = [true true true]

	/* ======================= 3. Trả kết quả và lỗi ======================= */
	fmt.Println("==== 3. Trả kết quả + lỗi qua channel ====")
	out := make(chan result, 2)
	go compute(7, out)
	go compute(-1, out)
	for range 2 {
		r := <-out
		if r.err != nil {
			fmt.Println("lỗi:", r.err)
		} else {
			fmt.Println("kết quả:", r.value)
		}
	}
	// Output (ví dụ — thứ tự có thể khác):
	// kết quả: 49
	// lỗi: n phải >= 0

	/* ======================= 4. Chờ nhiều worker ======================= */
	fmt.Println("==== 4. Chờ N worker: channel vs WaitGroup ====")
	// Cách 1: đếm N lần nhận trên done channel.
	doneN := make(chan struct{}, 5)
	for range 5 {
		go func() {
			// ... làm việc ...
			doneN <- struct{}{}
		}()
	}
	for range 5 {
		<-doneN
	}
	fmt.Println("5 worker xong (channel)") // Output: 5 worker xong (channel)

	// Cách 2: sync.WaitGroup — gọn hơn khi không cần trả dữ liệu.
	var wg2 sync.WaitGroup
	for range 5 {
		wg2.Go(func() { /* ... làm việc ... */ })
	}
	wg2.Wait()
	fmt.Println("5 worker xong (WaitGroup)") // Output: 5 worker xong (WaitGroup)

	// TIP: Quy tắc ngón tay cái:
	//   - Cần TRUYỀN DỮ LIỆU / kết quả → channel.
	//   - Chỉ cần CHỜ xong → WaitGroup.
	//   - Cần báo "dừng lại" cho nhiều goroutine → close(channel) hoặc context (bài 07.07).

	// GOTCHA: Nếu worker gửi vào channel UNBUFFERED mà main không bao giờ nhận
	// (ví dụ main return sớm vì lỗi), worker bị kẹt mãi → goroutine leak (bài 07.13).
	// Buffer = số lần gửi tối đa là cách phòng tránh đơn giản.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Xoá dòng `<-done` ở section 1 và chạy vài lần.
//   2. Ở section 2, thay close(start) bằng `start <- struct{}{}` một lần. Chuyện gì xảy ra?
//   3. Viết hàm ping(done chan<- struct{}) dùng `defer close(done)` thay vì gửi giá trị.
