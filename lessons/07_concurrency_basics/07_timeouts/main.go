// Bài 07.07 — Timeouts
// Nguồn: https://gobyexample.com/timeouts (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/07_timeouts
//
// Mục tiêu:
//   - Cài đặt timeout bằng select + time.After.
//   - Hiểu vì sao channel kết quả nên có buffer 1 (tránh goroutine leak khi timeout).
//   - Biết bẫy time.After trong vòng lặp và cách dùng time.NewTimer thay thế.
//   - Làm quen context.WithTimeout — cách chuẩn để timeout/huỷ trong code production.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// slowCall giả lập một lời gọi tốn thời gian d rồi trả kết quả.
// Channel trả về có buffer 1: nếu người gọi đã bỏ đi (timeout), goroutine vẫn gửi
// được và kết thúc — KHÔNG bị kẹt mãi (goroutine leak).
func slowCall(d time.Duration, res string) <-chan string {
	c := make(chan string, 1)
	go func() {
		time.Sleep(d)
		c <- res
	}()
	return c
}

// slowCallCtx là phiên bản "lịch sự": nó lắng nghe ctx.Done() để dừng sớm khi bị huỷ.
func slowCallCtx(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d): // giả lập công việc mất d
		return "xong việc", nil
	case <-ctx.Done():
		// ctx.Err() là context.DeadlineExceeded (hết giờ) hoặc context.Canceled (bị huỷ).
		return "", ctx.Err()
	}
}

func main() {
	/* ======================= 1. Timeout bằng select + time.After (bản gốc) ======================= */
	fmt.Println("==== 1. select + time.After ====")
	// Bản gốc dùng 2s/1s/3s; ở đây thu nhỏ 10 lần để chạy nhanh.
	c1 := slowCall(200*time.Millisecond, "result 1")
	select {
	case res := <-c1:
		fmt.Println(res)
	case <-time.After(100 * time.Millisecond):
		// time.After trả về <-chan Time, sẽ nhận một giá trị sau 100ms.
		fmt.Println("timeout 1")
	}
	// Output: timeout 1

	c2 := slowCall(200*time.Millisecond, "result 2")
	select {
	case res := <-c2:
		fmt.Println(res)
	case <-time.After(300 * time.Millisecond):
		fmt.Println("timeout 2")
	}
	// Output: result 2

	// GOTCHA: Nếu c1 là UNBUFFERED, sau khi timeout không còn ai nhận từ c1 nữa →
	// goroutine trong slowCall kẹt mãi ở `c <- res`. Trong server chạy lâu, mỗi request
	// timeout rò rỉ một goroutine → bộ nhớ tăng dần. Luôn dùng buffer 1 cho kiểu này.

	/* ======================= 2. Bẫy time.After trong vòng lặp ======================= */
	fmt.Println("==== 2. time.After trong vòng lặp ====")
	// GOTCHA: Viết thế này trong vòng lặp nhận message:
	//
	//     for {
	//         select {
	//         case msg := <-msgs:
	//             handle(msg)
	//         case <-time.After(time.Minute): // tạo TIMER MỚI mỗi vòng lặp!
	//             return
	//         }
	//     }
	//
	// Vấn đề:
	//   (a) Mỗi vòng tạo một timer mới. TRƯỚC Go 1.23, timer chưa fire thì không được GC
	//       cho tới khi hết hạn → với 10.000 msg/s và timeout 1 phút, có hàng trăm nghìn
	//       timer sống trong bộ nhớ ("time.After leak"). Từ Go 1.23 timer không còn được
	//       tham chiếu sẽ được GC ngay, nhưng vẫn tốn cấp phát mỗi vòng.
	//   (b) Về NGỮ NGHĨA: timeout bị đặt lại sau mỗi message → đây là "idle timeout"
	//       (không có message trong 1 phút), KHÔNG phải "tổng thời gian tối đa 1 phút".
	//       Nhiều người viết vậy nhưng ý định là cái sau.
	//
	// TIP: Tạo timer MỘT lần ngoài vòng lặp. Dưới đây là "tổng thời gian tối đa":
	msgs := make(chan int)
	stop := make(chan struct{})
	go func() {
		for i := 0; ; i++ {
			select {
			case msgs <- i:
				time.Sleep(10 * time.Millisecond)
			case <-stop: // consumer báo dừng → producer thoát, không leak
				return
			}
		}
	}()
	deadline := time.NewTimer(55 * time.Millisecond)
	defer deadline.Stop() // giải phóng timer nếu thoát sớm
	received := 0
loop:
	for {
		select {
		case <-msgs:
			received++
		case <-deadline.C:
			break loop
		}
	}
	close(stop)
	fmt.Println("nhận được vài message trước deadline:", received > 0)
	// Output: nhận được vài message trước deadline: true
	// Muốn "idle timeout" thì dùng timer.Reset(d) mỗi khi nhận message (xem bài 07.11).

	/* ======================= 3. context.WithTimeout ======================= */
	fmt.Println("==== 3. context.WithTimeout ====")
	// Trong code thực tế (HTTP handler, gọi DB, gọi API), timeout được truyền bằng
	// context.Context — tham số ĐẦU TIÊN theo quy ước, tên ctx.
	// Lợi ích so với time.After: lan truyền qua NHIỀU tầng hàm, huỷ được goroutine con,
	// thư viện chuẩn (net/http, database/sql) đều hiểu context.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel() // GOTCHA: LUÔN gọi cancel (go vet cảnh báo nếu quên) để giải phóng tài nguyên

	_, err := slowCallCtx(ctx, 200*time.Millisecond)
	fmt.Println("err:", err)                                                      // Output: err: context deadline exceeded
	fmt.Println("là DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded)) // Output: là DeadlineExceeded: true

	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()
	res, err := slowCallCtx(ctx2, 10*time.Millisecond)
	fmt.Println(res, err) // Output: xong việc <nil>

	// Huỷ thủ công bằng WithCancel:
	ctx3, cancel3 := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel3() // ví dụ: người dùng bấm "Huỷ"
	}()
	_, err = slowCallCtx(ctx3, time.Second)
	fmt.Println("err:", err) // Output: err: context canceled

	// TIP: Context sẽ được học kỹ ở chặng 08. Tạm nhớ: hàm chạy lâu/IO nên nhận ctx
	// và tôn trọng ctx.Done().
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi timeout ở case thứ nhất thành 300ms để thấy "result 1".
//   2. Viết lại section 1 bằng context.WithTimeout thay vì time.After.
//   3. Ở section 2, biến deadline thành "idle timeout" bằng deadline.Reset(...) mỗi khi nhận msg.
