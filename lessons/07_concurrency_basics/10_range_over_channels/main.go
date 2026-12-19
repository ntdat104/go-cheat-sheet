// Bài 07.10 — Range over Channels
// Nguồn: https://gobyexample.com/range-over-channels (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/10_range_over_channels
//
// Mục tiêu:
//   - Dùng `for v := range ch` để nhận đến khi channel bị đóng.
//   - Hiểu: có thể close channel còn dữ liệu, range vẫn nhận hết rồi mới dừng.
//   - Nhận ra bẫy "quên close" khiến range treo mãi (deadlock / goroutine leak).
//   - Liên hệ iterator của Go 1.23 (iter.Seq) — khi nào dùng channel, khi nào dùng iterator.
package main

import (
	"fmt"
	"iter"
	"strings"
)

// words trả về channel phát ra từng từ trong câu, rồi close.
func words(s string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)                      // KHÔNG có dòng này → range ở phía nhận sẽ treo mãi
		for w := range strings.FieldsSeq(s) { // Go 1.24: strings.FieldsSeq trả về iterator
			out <- w
		}
	}()
	return out
}

// countTo là iterator (Go 1.23) tương đương generator channel nhưng KHÔNG cần goroutine.
func countTo(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i) { // người dùng `break` → yield trả false → dừng ngay
				return
			}
		}
	}
}

func main() {
	/* ======================= 1. Bản gốc gobyexample ======================= */
	fmt.Println("==== 1. range qua channel ====")
	queue := make(chan string, 2)
	queue <- "one"
	queue <- "two"
	close(queue)

	// range lặp qua từng phần tử nhận được từ queue. Vì queue đã bị close,
	// vòng lặp kết thúc sau khi nhận hết 2 phần tử.
	for elem := range queue {
		fmt.Println(elem)
	}
	// Output:
	// one
	// two

	// Ví dụ này cũng cho thấy: close một channel CÒN dữ liệu là hợp lệ —
	// phía nhận vẫn lấy được hết phần còn lại.

	/* ======================= 2. range tương đương v, ok ======================= */
	fmt.Println("==== 2. range = vòng lặp v, ok ====")
	// `for v := range ch { ... }` tương đương:
	//
	//   for {
	//       v, ok := <-ch
	//       if !ok { break }
	//       ...
	//   }
	n := make(chan int, 3)
	n <- 1
	n <- 2
	n <- 3
	close(n)
	for {
		v, ok := <-n
		if !ok {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println() // Output: 1 2 3

	/* ======================= 3. Producer goroutine + range ======================= */
	fmt.Println("==== 3. Producer + range ====")
	for w := range words("go is fun") {
		fmt.Print("[", w, "]")
	}
	fmt.Println() // Output: [go][is][fun]

	// GOTCHA: Quên close ở producer → sau khi nhận hết, range chờ thêm giá trị mãi.
	// Nếu main là goroutine duy nhất còn lại → "fatal error: all goroutines are asleep - deadlock!".
	// Nếu còn goroutine khác → treo âm thầm.

	// GOTCHA: Thoát range SỚM (break) khi producer còn đang gửi trên unbuffered channel
	// → producer kẹt mãi ở `out <- w` → goroutine LEAK. Cần cơ chế huỷ (done channel /
	// context) để báo producer dừng — xem bài 07.13 và bài tập Generate.

	/* ======================= 4. Range over channel vs iterator ======================= */
	fmt.Println("==== 4. Channel vs iterator (Go 1.23) ====")
	for i := range countTo(10) {
		if i > 3 {
			break // an toàn: iterator dừng ngay, không có goroutine nào bị bỏ rơi
		}
		fmt.Print(i, " ")
	}
	fmt.Println() // Output: 1 2 3

	// TIP: Chỉ để DUYỆT một dãy giá trị trong cùng goroutine → dùng iterator (iter.Seq):
	// nhanh hơn nhiều (không đồng bộ, không goroutine), break không gây leak.
	// Dùng channel khi THỰC SỰ cần concurrency: producer và consumer chạy đồng thời,
	// nhiều producer/consumer, hoặc cần kết hợp với select/timeout.

	/* ======================= 5. Range trên nil channel ======================= */
	fmt.Println("==== 5. range trên nil channel ====")
	// GOTCHA: `for v := range nilChan` block MÃI MÃI (nil channel không bao giờ có giá trị
	// và cũng không thể close). Đừng range trên channel chưa make.
	fmt.Println("(không chạy để tránh treo)") // Output: (không chạy để tránh treo)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Xoá `defer close(out)` trong words() và chạy lại — đọc thông báo lỗi.
//   2. Viết generator fib(n int) <-chan int phát n số Fibonacci đầu tiên.
//   3. Viết lại fib dưới dạng iter.Seq[int] và so sánh.
