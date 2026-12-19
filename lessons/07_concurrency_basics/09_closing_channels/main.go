// Bài 07.09 — Closing Channels
// Nguồn: https://gobyexample.com/closing-channels (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/09_closing_channels
//
// Mục tiêu:
//   - Dùng close(ch) để báo "không còn giá trị nào nữa" cho phía nhận.
//   - Đọc theo dạng `v, ok := <-ch` để phân biệt giá trị thật với channel đã đóng.
//   - Thuộc lòng bảng hành vi: gửi/nhận/close trên channel mở, đã đóng, nil.
//   - Dùng nil channel để "tắt" một case trong select.
package main

import (
	"fmt"
	"sync"
)

func main() {
	/* ======================= 1. Bản gốc gobyexample ======================= */
	fmt.Println("==== 1. close để báo hết việc ====")
	jobs := make(chan int, 5)
	done := make(chan bool)

	// Worker nhận liên tục. `more` = false khi jobs đã bị close VÀ đã nhận hết giá trị.
	go func() {
		for {
			j, more := <-jobs
			if more {
				fmt.Println("received job", j)
			} else {
				fmt.Println("received all jobs")
				done <- true
				return
			}
		}
	}()

	for j := 1; j <= 3; j++ {
		jobs <- j
		fmt.Println("sent job", j)
	}
	close(jobs)
	fmt.Println("sent all jobs")

	// Đồng bộ với worker (xem bài 07.04).
	<-done
	// Output (ví dụ — các dòng sent/received có thể đan xen khác):
	// sent job 1
	// received job 1
	// sent job 2
	// received job 2
	// sent job 3
	// received job 3
	// sent all jobs
	// received all jobs

	// Đọc từ channel đã đóng và đã rỗng: nhận ngay zero value, ok = false.
	_, ok := <-jobs
	fmt.Println("received more jobs:", ok) // Output: received more jobs: false

	/* ======================= 2. Đọc từ channel đã đóng ======================= */
	fmt.Println("==== 2. Đọc từ channel đã đóng ====")
	// Giá trị còn trong buffer vẫn đọc được sau khi close; hết rồi mới ra zero value.
	c := make(chan int, 2)
	c <- 10
	c <- 20
	close(c)
	v, ok := <-c
	fmt.Println(v, ok) // Output: 10 true
	v, ok = <-c
	fmt.Println(v, ok) // Output: 20 true
	v, ok = <-c
	fmt.Println(v, ok) // Output: 0 false
	v, ok = <-c
	fmt.Println(v, ok) // Output: 0 false   (đọc bao nhiêu lần cũng vậy, không bao giờ block)

	// GOTCHA: Nếu chỉ viết `v := <-c` (không có ok), bạn không phân biệt được
	// "nhận số 0 thật" với "channel đã đóng" → vòng lặp vô hạn xử lý số 0.
	// Dùng `v, ok` hoặc `for v := range c` (bài 07.10).

	/* ======================= 3. Chỉ sender được close ======================= */
	fmt.Println("==== 3. Gửi vào channel đã đóng → panic ====")
	// GOTCHA: Gửi vào channel đã đóng → PANIC: "send on closed channel".
	// GOTCHA: Close channel đã đóng → PANIC: "close of closed channel".
	// GOTCHA: Close nil channel → PANIC: "close of nil channel".
	// => Quy tắc: CHỈ phía GỬI (sender/owner) được close, và chỉ close MỘT lần.
	//    Phía nhận không bao giờ close, vì nó không biết sender có còn gửi nữa không.
	//    Nếu có NHIỀU sender: dùng WaitGroup chờ tất cả xong rồi mới close (xem dưới).
	fmt.Println(catchPanic(func() {
		ch := make(chan int, 1)
		close(ch)
		ch <- 1
	})) // Output: panic: send on closed channel
	fmt.Println(catchPanic(func() {
		ch := make(chan int)
		close(ch)
		close(ch)
	})) // Output: panic: close of closed channel

	// Nhiều sender → một goroutine "điều phối" close sau khi tất cả sender xong.
	results := make(chan int)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Go(func() { results <- i * 10 })
	}
	go func() {
		wg.Wait()
		close(results) // an toàn: không còn ai gửi nữa
	}()
	total := 0
	for r := range results {
		total += r
	}
	fmt.Println("total =", total) // Output: total = 60

	// TIP: Không phải channel nào cũng cần close. Close là để BÁO cho phía nhận
	// (vd để range kết thúc). Channel không còn ai tham chiếu sẽ được GC dù chưa close.
	// TIP: Muốn close "an toàn" từ nhiều nơi (vd hàm Stop gọi nhiều lần) → sync.Once.

	/* ======================= 4. Bảng hành vi ======================= */
	fmt.Println("==== 4. Bảng hành vi channel ====")
	// | Thao tác   | nil channel | channel mở              | channel đã đóng           |
	// |------------|-------------|-------------------------|---------------------------|
	// | gửi ch<-v  | block mãi   | gửi / block nếu đầy     | PANIC                     |
	// | nhận <-ch  | block mãi   | nhận / block nếu rỗng   | giá trị còn lại, rồi zero,false |
	// | close(ch)  | PANIC       | OK                      | PANIC                     |
	fmt.Println("(xem bảng trong comment)") // Output: (xem bảng trong comment)

	/* ======================= 5. Nil channel trong select ======================= */
	fmt.Println("==== 5. Nil channel tắt case trong select ====")
	// Vì thao tác trên nil channel block mãi, một case dùng nil channel KHÔNG BAO GIỜ
	// được chọn. Mẹo: khi một channel đã đóng, gán nó = nil để select ngừng chọn nó
	// (nếu không, case đó luôn sẵn sàng với zero value → vòng lặp quay vô ích).
	a := make(chan int)
	b := make(chan int)
	go func() {
		defer close(a)
		for i := range 3 {
			a <- i
		}
	}()
	go func() {
		defer close(b)
		for i := range 2 {
			b <- 100 + i
		}
	}()
	sum := 0
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil // a đã đóng → tắt case này
				continue
			}
			sum += v
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			sum += v
		}
	}
	fmt.Println("merge sum =", sum) // Output: merge sum = 204
}

// catchPanic chạy f và trả về thông điệp panic (nếu có) dưới dạng chuỗi.
func catchPanic(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint("panic: ", r)
		}
	}()
	f()
	return "không panic"
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Ở section 5, bỏ dòng `a = nil` và đếm số vòng lặp — điều gì xảy ra?
//   2. Viết hàm safeClose dùng sync.Once để close một channel nhiều lần không panic.
//   3. Ở section 3, cho goroutine nhận đóng channel `results` và quan sát panic.
