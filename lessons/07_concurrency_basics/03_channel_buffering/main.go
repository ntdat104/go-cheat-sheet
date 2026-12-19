// Bài 07.03 — Channel Buffering
// Nguồn: https://gobyexample.com/channel-buffering (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/03_channel_buffering
//
// Mục tiêu:
//   - Tạo buffered channel (kênh có bộ đệm) bằng make(chan T, n).
//   - Hiểu khi nào gửi/nhận bị block với buffered channel.
//   - Dùng len/cap trên channel và biết vì sao không nên dựa vào len để ra quyết định.
//   - Dùng buffered channel làm semaphore giới hạn số goroutine chạy cùng lúc.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	/* ======================= 1. Buffered channel cơ bản ======================= */
	fmt.Println("==== 1. Buffered channel cơ bản ====")
	// Channel có bộ đệm chứa tối đa 2 giá trị. Gửi KHÔNG block khi buffer còn chỗ,
	// nên ta có thể gửi ngay trong main mà không cần goroutine nhận tương ứng.
	messages := make(chan string, 2)

	messages <- "buffered"
	messages <- "channel"

	fmt.Println(<-messages) // Output: buffered
	fmt.Println(<-messages) // Output: channel
	// Buffered channel là hàng đợi FIFO: vào trước ra trước.

	/* ======================= 2. Quy tắc block ======================= */
	fmt.Println("==== 2. Khi nào block? ====")
	// - Gửi block khi buffer ĐẦY (len == cap).
	// - Nhận block khi buffer RỖNG (len == 0).
	// - Unbuffered (cap 0) thì luôn "đầy và rỗng" → mọi lần gửi/nhận phải bắt tay.
	q := make(chan int, 3)
	q <- 1
	q <- 2
	fmt.Println("len =", len(q), "cap =", cap(q)) // Output: len = 2 cap = 3
	q <- 3
	fmt.Println("đầy:", len(q) == cap(q)) // Output: đầy: true
	// q <- 4 // GOTCHA: dòng này sẽ deadlock: buffer đầy và không ai nhận.
	<-q
	q <- 4 // giờ có chỗ rồi
	for range 3 {
		fmt.Print(<-q, " ")
	}
	fmt.Println() // Output: 2 3 4

	// GOTCHA: len(ch) chỉ là "ảnh chụp" tại một thời điểm. Trong chương trình nhiều
	// goroutine, ngay sau khi bạn đọc len, giá trị đã có thể thay đổi. Đừng viết
	// `if len(ch) > 0 { v := <-ch }` — dùng select với default (bài 07.08) thay vào đó.

	/* ======================= 3. Producer nhanh, consumer chậm ======================= */
	fmt.Println("==== 3. Buffer giúp hấp thụ chênh lệch tốc độ ====")
	// Buffer cho phép producer chạy trước consumer một đoạn, giảm số lần phải chờ.
	// Nhưng buffer KHÔNG làm hệ thống nhanh hơn về lâu dài: nếu consumer luôn chậm hơn,
	// buffer sẽ đầy và producer lại bị block (backpressure — áp lực ngược, là điều TỐT).
	jobs := make(chan int, 5)
	producerDone := make(chan struct{})
	go func() {
		for i := range 5 {
			jobs <- i // không bị block vì buffer = 5
		}
		close(jobs) // báo hết dữ liệu (chi tiết ở bài 07.09)
		close(producerDone)
	}()
	time.Sleep(20 * time.Millisecond) // giả lập consumer khởi động chậm
	select {
	case <-producerDone:
		fmt.Println("producer đã gửi xong 5 job trước khi consumer bắt đầu nhận")
	default:
		fmt.Println("producer vẫn đang chạy")
	}
	// Output (ví dụ): producer đã gửi xong 5 job trước khi consumer bắt đầu nhận
	sum := 0
	for j := range jobs {
		sum += j
	}
	fmt.Println("sum =", sum) // Output: sum = 10

	/* ======================= 4. Semaphore bằng buffered channel ======================= */
	fmt.Println("==== 4. Semaphore: giới hạn concurrency ====")
	// Idiom rất phổ biến: chan struct{} với cap = N làm "vé vào cửa".
	// Muốn chạy thì phải gửi được vào sem (lấy vé); xong thì nhận ra (trả vé).
	// struct{} có kích thước 0 byte → chỉ dùng làm tín hiệu.
	const maxConcurrent = 3
	sem := make(chan struct{}, maxConcurrent)
	var running, peak atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			sem <- struct{}{}        // lấy vé (block nếu đã có 3 goroutine chạy)
			defer func() { <-sem }() // trả vé

			cur := running.Add(1)
			for { // cập nhật peak bằng CAS để an toàn với race
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond) // giả lập công việc
			running.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("số goroutine chạy đồng thời tối đa <= 3:", peak.Load() <= maxConcurrent)
	// Output: số goroutine chạy đồng thời tối đa <= 3: true

	// TIP: Chọn kích thước buffer có lý do: 0 (đồng bộ chặt), 1 (tín hiệu/kết quả duy nhất
	// để goroutine gửi không bị kẹt), N = số worker/số job đã biết. Buffer "thật to cho
	// chắc" thường chỉ che giấu bug thiết kế.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ comment `q <- 4` đầu tiên ở section 2 để thấy deadlock.
//   2. Đổi buffer của `jobs` thành 0. Kết quả có đổi không? Producer có phải chờ không?
//   3. Đổi maxConcurrent thành 1 rồi đo thời gian chạy section 4.
