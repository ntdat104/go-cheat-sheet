// Bài 07.06 — Select
// Nguồn: https://gobyexample.com/select (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/06_select
//
// Mục tiêu:
//   - Dùng select để chờ trên NHIỀU thao tác channel cùng lúc.
//   - Hiểu: nếu nhiều case cùng sẵn sàng, select chọn NGẪU NHIÊN (không theo thứ tự viết).
//   - Biết select{} rỗng block mãi, và vòng lặp for-select là khung xương của code concurrent.
package main

import (
	"fmt"
	"time"
)

func main() {
	/* ======================= 1. Select cơ bản (bản gốc) ======================= */
	fmt.Println("==== 1. Select cơ bản ====")
	c1 := make(chan string)
	c2 := make(chan string)

	// Mỗi channel nhận giá trị sau một khoảng thời gian, giả lập gọi RPC chạy đồng thời.
	go func() {
		time.Sleep(100 * time.Millisecond) // bản gốc: 1s
		c1 <- "one"
	}()
	go func() {
		time.Sleep(200 * time.Millisecond) // bản gốc: 2s
		c2 <- "two"
	}()

	start := time.Now()
	// select chờ đồng thời cả hai; case nào sẵn sàng trước thì chạy case đó.
	for range 2 {
		select {
		case msg1 := <-c1:
			fmt.Println("received", msg1)
		case msg2 := <-c2:
			fmt.Println("received", msg2)
		}
	}
	// Output:
	// received one
	// received two
	elapsed := time.Since(start)
	// Tổng thời gian ~200ms (không phải 300ms) vì 2 lần Sleep chạy SONG SONG.
	fmt.Println("tổng thời gian < 290ms:", elapsed < 290*time.Millisecond)
	// Output (ví dụ): tổng thời gian < 290ms: true

	/* ======================= 2. Nhiều case sẵn sàng → chọn ngẫu nhiên ======================= */
	fmt.Println("==== 2. Chọn ngẫu nhiên ====")
	// GOTCHA: select KHÔNG ưu tiên case viết trước (khác switch). Khi nhiều case cùng
	// sẵn sàng, Go chọn ngẫu nhiên đều để tránh "đói" (starvation) một channel.
	a := make(chan int, 1000)
	b := make(chan int, 1000)
	for i := range 1000 {
		a <- i
		b <- i
	}
	countA, countB := 0, 0
	for range 1000 {
		select {
		case <-a:
			countA++
		case <-b:
			countB++
		}
	}
	fmt.Println("cả hai đều được chọn:", countA > 0 && countB > 0) // Output: cả hai đều được chọn: true
	fmt.Println("countA =", countA, "countB =", countB)            // Output (ví dụ): countA = 507 countB = 493

	// TIP: Muốn ưu tiên một channel (vd tín hiệu dừng), dùng select lồng nhau:
	//   select { case <-stop: return; default: }   // kiểm tra stop trước
	//   select { case <-stop: return; case v := <-data: ... }

	/* ======================= 3. Select gửi và nhận ======================= */
	fmt.Println("==== 3. Select có cả case gửi ====")
	// select hỗ trợ cả gửi lẫn nhận. Case gửi chỉ được chọn khi channel nhận được.
	in := make(chan int, 1)
	out := make(chan int, 1)
	in <- 10
	for range 2 {
		select {
		case v := <-in:
			fmt.Println("nhận từ in:", v)
		case out <- 99:
			fmt.Println("gửi vào out: 99")
		}
	}
	// Output (ví dụ — 2 dòng, thứ tự ngẫu nhiên):
	// nhận từ in: 10
	// gửi vào out: 99

	/* ======================= 4. for-select với tín hiệu dừng ======================= */
	fmt.Println("==== 4. Vòng lặp for-select ====")
	// Khung xương phổ biến nhất của một goroutine chạy lâu (long-running):
	data := make(chan int)
	quit := make(chan struct{})
	finished := make(chan int)
	go func() {
		sum := 0
		for {
			select {
			case v := <-data:
				sum += v
			case <-quit:
				finished <- sum
				return // GOTCHA: `break` ở đây chỉ thoát select, KHÔNG thoát for!
			}
		}
	}()
	for i := 1; i <= 4; i++ {
		data <- i
	}
	close(quit)
	fmt.Println("sum =", <-finished) // Output: sum = 10

	// GOTCHA: `break` bên trong select chỉ thoát khỏi select. Muốn thoát vòng for,
	// dùng `return` hoặc break có nhãn (labeled break):
	//
	//   loop:
	//       for {
	//           select {
	//           case <-quit:
	//               break loop
	//           }
	//       }

	/* ======================= 5. select{} rỗng ======================= */
	fmt.Println("==== 5. select{} ====")
	// `select {}` không có case nào → block MÃI MÃI. Đôi khi dùng ở cuối main của
	// server để "giữ" chương trình sống. Nếu không còn goroutine nào khác chạy,
	// runtime báo deadlock. Ở đây ta không chạy nó.
	fmt.Println("(bỏ qua select{} để chương trình kết thúc)")
	// Output: (bỏ qua select{} để chương trình kết thúc)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Ở section 1, đổi Sleep của c1 thành 300ms. Thứ tự in ra thay đổi thế nào?
//   2. Ở section 4, thay `return` bằng `break` và quan sát (chương trình sẽ treo/deadlock).
//   3. Viết lại section 4 dùng labeled break.
