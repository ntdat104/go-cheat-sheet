// Bài 07.05 — Channel Directions
// Nguồn: https://gobyexample.com/channel-directions (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/05_channel_directions
//
// Mục tiêu:
//   - Khai báo tham số channel chỉ-gửi (chan<- T) và chỉ-nhận (<-chan T).
//   - Hiểu chuyển đổi ngầm từ chan T sang kiểu có hướng (và không có chiều ngược lại).
//   - Áp dụng idiom "generator trả về <-chan T" để đóng gói quyền sở hữu channel.
package main

import "fmt"

// ping chỉ được GỬI vào pings. Nếu cố nhận (<-pings) sẽ lỗi biên dịch:
//
//	invalid operation: cannot receive from send-only channel pings
func ping(pings chan<- string, msg string) {
	pings <- msg
}

// pong nhận từ pings (chỉ-nhận) và gửi sang pongs (chỉ-gửi).
func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

// counter là một "generator": nó TẠO, GỬI và ĐÓNG channel, rồi trả ra phía ngoài
// một <-chan int. Người dùng chỉ đọc được — không thể gửi bậy hay close nhầm.
func counter(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out) // chủ sở hữu (owner) là người close
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

// double đọc từ in, nhân đôi, ghi ra channel mới — một "stage" trong pipeline.
func double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * 2
		}
	}()
	return out
}

func main() {
	/* ======================= 1. Tham số có hướng (bản gốc) ======================= */
	fmt.Println("==== 1. ping / pong ====")
	pings := make(chan string, 1)
	pongs := make(chan string, 1)
	// chan string được chuyển NGẦM thành chan<- string / <-chan string khi truyền vào hàm.
	ping(pings, "passed message")
	pong(pings, pongs)
	fmt.Println(<-pongs) // Output: passed message

	/* ======================= 2. Quy tắc chuyển đổi kiểu ======================= */
	fmt.Println("==== 2. Chuyển đổi kiểu ====")
	bi := make(chan int, 1) // bidirectional (hai chiều)
	var sendOnly chan<- int = bi
	var recvOnly <-chan int = bi
	sendOnly <- 5
	fmt.Println(<-recvOnly) // Output: 5
	fmt.Printf("%T | %T | %T\n", bi, sendOnly, recvOnly)
	// Output: chan int | chan<- int | <-chan int

	// Không có chiều ngược lại: không thể chuyển <-chan int về chan int.
	//   var back chan int = recvOnly // lỗi biên dịch
	// GOTCHA: close() trên <-chan T là LỖI BIÊN DỊCH — chỉ phía gửi được close.
	//   close(recvOnly) // invalid operation: cannot close receive-only channel
	// Đó chính là lợi ích: compiler giúp bạn tuân thủ "chỉ sender mới close".

	/* ======================= 3. Generator + pipeline ======================= */
	fmt.Println("==== 3. Generator và pipeline ====")
	for v := range double(counter(4)) {
		fmt.Print(v, " ")
	}
	fmt.Println()
	// Output: 2 4 6 8

	// TIP: Chữ ký hàm nên dùng kiểu có hướng HẸP NHẤT có thể:
	//   - hàm chỉ đọc → nhận <-chan T
	//   - hàm chỉ ghi → nhận chan<- T
	//   - hàm tạo channel cho người khác đọc → trả về <-chan T
	// Đọc chữ ký là biết ai sở hữu channel, ai được close — tài liệu sống, compiler kiểm tra.

	// TIP: Cách nhớ cú pháp: mũi tên `<-` luôn chỉ HƯỚNG DỮ LIỆU đi.
	//   chan<- T : dữ liệu đi VÀO channel (gửi)
	//   <-chan T : dữ liệu đi RA khỏi channel (nhận)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Trong ping, thử viết `_ = <-pings` và đọc lỗi biên dịch.
//   2. Viết stage `filterOdd(in <-chan int) <-chan int` và ghép vào pipeline ở section 3.
//   3. Thử close(recvOnly) để thấy lỗi biên dịch.
