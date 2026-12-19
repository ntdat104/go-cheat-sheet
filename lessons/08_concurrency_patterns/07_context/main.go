// Bài 08.07 — Context: hủy, timeout, deadline và giá trị theo request
// Nguồn: bổ sung (phần context trong HTTP server của gobyexample nằm ở chặng 13)
// Chạy:  go run ./lessons/08_concurrency_patterns/07_context
//
// Mục tiêu:
//   - Dùng context.Background / TODO làm gốc; tạo context con bằng WithCancel,
//     WithTimeout, WithDeadline, WithValue.
//   - Lan truyền (propagate) ctx qua goroutine; ctx là tham số ĐẦU TIÊN.
//   - Biết lấy nguyên nhân hủy bằng WithCancelCause + context.Cause.
//   - Dùng context.AfterFunc và WithoutCancel (Go 1.21).
//   - Biết khi nào KHÔNG nên dùng WithValue.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// slowOperation là mẫu hàm "tôn trọng context": ctx là tham số đầu, select
// giữa việc xong và ctx.Done(), trả về ctx.Err() khi bị hủy.
func slowOperation(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err() // context.Canceled hoặc context.DeadlineExceeded
	}
}

// worker lặp lại công việc cho tới khi ctx bị hủy.
func worker(ctx context.Context, id int, ticks *int) {
	t := time.NewTicker(10 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			*ticks++ // mỗi worker có biến riêng => không race
		case <-ctx.Done():
			return
		}
	}
}

// ctxKey là kiểu KHÔNG export dùng làm key cho WithValue. Dùng kiểu riêng
// (thay vì string) để không va chạm với key của package khác.
type ctxKey int

const requestIDKey ctxKey = 0

// WithRequestID / RequestIDFrom: cặp helper đóng gói key — idiom chuẩn.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestIDFrom(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

func handle(ctx context.Context) string {
	id, _ := RequestIDFrom(ctx)
	return "xử lý request " + id
}

var errUserQuit = errors.New("người dùng bấm hủy")

func main() {
	/* ======================= 1. Background và TODO ======================= */
	fmt.Println("==== 1. Background / TODO ====")
	// Background: gốc của cây context — dùng ở main, init, test.
	// TODO: "chưa biết dùng context nào" — đánh dấu chỗ cần sửa sau. Cả hai không bao giờ bị hủy.
	root := context.Background()
	fmt.Println(root.Err(), context.TODO().Err()) // Output: <nil> <nil>
	// GOTCHA: KHÔNG truyền nil làm context, kể cả khi hàm cho phép. Dùng context.TODO().

	/* ======================= 2. WithCancel: hủy thủ công, lan qua goroutine ======================= */
	fmt.Println("==== 2. WithCancel ====")
	ctx, cancel := context.WithCancel(root)
	var wg sync.WaitGroup
	ticks := make([]int, 3)
	for i := range 3 {
		wg.Go(func() { worker(ctx, i, &ticks[i]) }) // CÙNG ctx cho mọi goroutine
	}
	time.Sleep(50 * time.Millisecond)
	cancel() // một lần gọi => mọi goroutine nhận tín hiệu qua ctx.Done()
	wg.Wait()
	fmt.Println("đã dừng 3 worker, err =", ctx.Err()) // Output: đã dừng 3 worker, err = context canceled
	fmt.Println("tick mỗi worker (ví dụ):", ticks)    // Output (ví dụ): tick mỗi worker (ví dụ): [5 5 5]

	// TIP: luôn `defer cancel()` ngay sau khi tạo — kể cả khi tin rằng ctx sẽ
	// timeout. Không gọi cancel => rò rỉ tài nguyên tới khi parent bị hủy.
	// `go vet` (lostcancel) bắt lỗi quên cancel. Gọi cancel nhiều lần là an toàn.

	/* ======================= 3. WithTimeout và WithDeadline ======================= */
	fmt.Println("==== 3. WithTimeout / WithDeadline ====")
	ctxT, cancelT := context.WithTimeout(root, 30*time.Millisecond)
	defer cancelT()
	err := slowOperation(ctxT, time.Second)
	fmt.Println(err)                                      // Output: context deadline exceeded
	fmt.Println(errors.Is(err, context.DeadlineExceeded)) // Output: true

	// WithDeadline nhận một thời điểm tuyệt đối; WithTimeout(d) = WithDeadline(now+d).
	deadline := time.Now().Add(time.Hour)
	ctxD, cancelD := context.WithDeadline(root, deadline)
	defer cancelD()
	dl, ok := ctxD.Deadline()
	fmt.Println(ok, dl.Equal(deadline))                   // Output: true true
	fmt.Println(slowOperation(ctxD, 10*time.Millisecond)) // Output: <nil>

	// Context con không thể "sống lâu hơn" cha: con timeout 1h nhưng cha 20ms
	// => con bị hủy sau 20ms.
	parent, cancelP := context.WithTimeout(root, 20*time.Millisecond)
	defer cancelP()
	child, cancelC := context.WithTimeout(parent, time.Hour)
	defer cancelC()
	<-child.Done()
	fmt.Println("con bị hủy theo cha:", child.Err()) // Output: con bị hủy theo cha: context deadline exceeded

	/* ======================= 4. WithCancelCause + Cause (Go 1.20) ======================= */
	fmt.Println("==== 4. WithCancelCause ====")
	ctxC, cancelCause := context.WithCancelCause(root)
	cancelCause(errUserQuit)
	fmt.Println(ctxC.Err())                                  // Output: context canceled
	fmt.Println(context.Cause(ctxC))                         // Output: người dùng bấm hủy
	fmt.Println(errors.Is(context.Cause(ctxC), errUserQuit)) // Output: true
	// TIP: ctx.Err() chỉ cho biết "bị hủy"; Cause cho biết TẠI SAO. Rất có ích khi debug.
	// Có thêm WithTimeoutCause / WithDeadlineCause để gắn lỗi riêng cho timeout.
	ctxTC, cancelTC := context.WithTimeoutCause(root, time.Millisecond, errors.New("DB quá chậm"))
	defer cancelTC()
	<-ctxTC.Done()
	fmt.Println(context.Cause(ctxTC)) // Output: DB quá chậm

	/* ======================= 5. WithValue — và khi nào KHÔNG dùng ======================= */
	fmt.Println("==== 5. WithValue ====")
	reqCtx := WithRequestID(root, "req-42")
	fmt.Println(handle(reqCtx)) // Output: xử lý request req-42
	// Value đi xuyên qua các context con.
	sub, cancelSub := context.WithCancel(reqCtx)
	defer cancelSub()
	id, _ := RequestIDFrom(sub)
	fmt.Println(id) // Output: req-42
	_, found := RequestIDFrom(root)
	fmt.Println(found) // Output: false

	// NÊN dùng WithValue cho dữ liệu "theo request, đi xuyên API": request ID,
	// trace/span, thông tin xác thực đã kiểm tra.
	// KHÔNG NÊN dùng cho: tham số tùy chọn của hàm, DB connection, logger cấu hình,
	// config... — đó là dependency, hãy truyền tường minh (tham số/field struct).
	// GOTCHA: key kiểu string ("userID") dễ va chạm giữa các package; `go vet` cảnh báo.
	// GOTCHA: Value tra cứu tuyến tính theo chuỗi cha — đừng nhét hàng chục giá trị.

	/* ======================= 6. AfterFunc và WithoutCancel (Go 1.21) ======================= */
	fmt.Println("==== 6. AfterFunc / WithoutCancel ====")
	ctxA, cancelA := context.WithCancel(root)
	cleaned := make(chan struct{})
	stop := context.AfterFunc(ctxA, func() {
		// chạy trong goroutine riêng ngay khi ctxA bị hủy
		fmt.Println("AfterFunc: dọn dẹp tài nguyên") // Output: AfterFunc: dọn dẹp tài nguyên
		close(cleaned)
	})
	cancelA()
	<-cleaned
	fmt.Println("stop() sau khi đã chạy:", stop()) // Output: stop() sau khi đã chạy: false

	// WithoutCancel: giữ Value của cha nhưng KHÔNG bị hủy theo cha. Dùng cho việc
	// phải chạy tiếp sau khi request kết thúc (ghi audit log, gửi metrics).
	reqCtx2, cancelReq := context.WithCancel(WithRequestID(root, "req-99"))
	cancelReq()
	detached := context.WithoutCancel(reqCtx2)
	id2, _ := RequestIDFrom(detached)
	fmt.Println(reqCtx2.Err(), detached.Err(), id2) // Output: context canceled <nil> req-99

	/* ======================= 7. Quy tắc dùng context ======================= */
	fmt.Println("==== 7. Quy tắc ====")
	// TIP: chữ ký chuẩn: func DoSomething(ctx context.Context, arg Arg) error.
	// TIP: KHÔNG lưu ctx trong struct (trừ vài ngoại lệ như http.Request) — truyền theo từng lời gọi.
	// TIP: hàm nhận ctx thì phải TÔN TRỌNG nó: select trên ctx.Done() trong vòng lặp
	//      dài / khi chờ channel; truyền ctx xuống các lời gọi I/O bên dưới.
	// GOTCHA: hủy context chỉ là TÍN HIỆU; goroutine không tự dừng nếu code không kiểm tra ctx.
	// GOTCHA: `go func() { ... }()` dùng ctx của request sẽ bị hủy khi request kết thúc —
	//         nếu việc nền phải chạy tiếp, dùng WithoutCancel (kèm timeout riêng).
	fmt.Println("xong")
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Xóa `defer cancelT()` rồi chạy `go vet` — đọc cảnh báo lostcancel.
//   2. Viết hàm retry(ctx, n, fn) thử lại fn tối đa n lần, ngủ 10ms giữa các lần, dừng ngay khi ctx bị hủy.
//   3. Dùng WithTimeoutCause để phân biệt "timeout tổng" với "timeout từng bước" trong một hàm 2 bước.
