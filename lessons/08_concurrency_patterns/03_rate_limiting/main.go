// Bài 08.03 — Rate Limiting
// Nguồn: https://gobyexample.com/rate-limiting (mở rộng thêm)
// Chạy:  go run ./lessons/08_concurrency_patterns/03_rate_limiting
//
// Mục tiêu:
//   - Giới hạn tốc độ xử lý bằng time.Tick / time.Ticker.
//   - Cho phép "burst" (dồn cục) bằng kênh có buffer — mô hình token bucket.
//   - Tự viết token bucket nhỏ có Stop() để không rò rỉ goroutine/ticker.
//   - Biết golang.org/x/time/rate là lựa chọn production.
package main

import (
	"fmt"
	"sync"
	"time"
)

// since trả về thời gian (làm tròn 50ms) kể từ mốc start — để output dễ đọc
// hơn time.Now() đầy đủ như bản gốc.
func since(start time.Time) time.Duration {
	return time.Since(start).Round(50 * time.Millisecond)
}

// TokenBucket là bộ giới hạn "token bucket" (xô token) tối giản:
//   - xô chứa tối đa `burst` token;
//   - cứ mỗi `every` lại thêm 1 token (nếu xô chưa đầy);
//   - muốn làm việc phải lấy 1 token, hết token thì chờ.
type TokenBucket struct {
	tokens chan struct{}
	stop   chan struct{}
	once   sync.Once
}

func NewTokenBucket(every time.Duration, burst int) *TokenBucket {
	tb := &TokenBucket{
		tokens: make(chan struct{}, burst),
		stop:   make(chan struct{}),
	}
	for range burst { // đổ đầy xô ban đầu => cho phép burst ngay
		tb.tokens <- struct{}{}
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop() // TIP: luôn Stop ticker khi không dùng nữa
		for {
			select {
			case <-t.C:
				select {
				case tb.tokens <- struct{}{}: // thêm token
				default: // xô đầy: bỏ token này, KHÔNG block
				}
			case <-tb.stop:
				return
			}
		}
	}()
	return tb
}

// Wait block tới khi lấy được 1 token.
func (tb *TokenBucket) Wait() { <-tb.tokens }

// Allow lấy token nếu có ngay, không chờ. Dùng để "từ chối" request (HTTP 429).
func (tb *TokenBucket) Allow() bool {
	select {
	case <-tb.tokens:
		return true
	default:
		return false
	}
}

// Stop dừng goroutine nạp token. sync.Once giúp gọi Stop nhiều lần không panic.
func (tb *TokenBucket) Stop() { tb.once.Do(func() { close(tb.stop) }) }

func main() {
	/* ======================= 1. Rate limit cơ bản bằng time.Tick ======================= */
	fmt.Println("==== 1. Rate limit cơ bản ====")
	requests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	// limiter nhận một giá trị mỗi 100ms (bản gốc 200ms) — đây là "bộ điều tốc".
	limiter := time.Tick(100 * time.Millisecond)

	start := time.Now()
	for req := range requests {
		<-limiter // block tới tick kế tiếp => tối đa 1 request / 100ms
		fmt.Println("request", req, since(start))
	}
	// Output (ví dụ):
	// request 1 100ms
	// request 2 200ms
	// request 3 300ms
	// request 4 400ms
	// request 5 500ms

	// TIP: time.Tick trước Go 1.23 làm rò rỉ ticker nếu không dùng nữa. Từ Go 1.23,
	// ticker/timer không còn được tham chiếu sẽ được GC thu hồi, nên time.Tick
	// an toàn hơn. Tuy vậy trong code lâu dài, NewTicker + defer Stop vẫn rõ ràng hơn.

	/* ======================= 2. Bursty limiter (kênh có buffer) ======================= */
	fmt.Println("==== 2. Bursty limiter ====")
	burstyLimiter := make(chan time.Time, 3)
	for range 3 { // đổ đầy => cho phép burst 3 request ngay lập tức
		burstyLimiter <- time.Now()
	}

	stopFill := make(chan struct{})
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case now := <-t.C:
				select {
				case burstyLimiter <- now:
				case <-stopFill:
					return
				}
			case <-stopFill:
				return
			}
		}
	}()

	burstyRequests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		burstyRequests <- i
	}
	close(burstyRequests)

	start = time.Now()
	for req := range burstyRequests {
		<-burstyLimiter
		fmt.Println("request", req, since(start))
	}
	close(stopFill) // dừng goroutine nạp token (bản gốc để nó chạy mãi)
	// Output (ví dụ): 3 request đầu phục vụ ngay, 2 request sau cách nhau ~100ms
	// request 1 0s
	// request 2 0s
	// request 3 0s
	// request 4 100ms
	// request 5 200ms

	/* ======================= 3. Token bucket tự viết: Wait và Allow ======================= */
	fmt.Println("==== 3. Token bucket ====")
	tb := NewTokenBucket(100*time.Millisecond, 2)
	defer tb.Stop()

	// Allow: không chờ — dùng cho API server "từ chối nếu quá tải".
	accepted, rejected := 0, 0
	for range 5 {
		if tb.Allow() {
			accepted++
		} else {
			rejected++
		}
	}
	fmt.Println("accepted:", accepted, "rejected:", rejected) // Output: accepted: 2 rejected: 3

	// Wait: chờ tới lượt — dùng cho client gọi API bên ngoài có quota.
	start = time.Now()
	tb.Wait()
	tb.Wait()
	fmt.Println("2 lần Wait sau khi cạn xô mất ~", since(start)) // Output (ví dụ): 2 lần Wait sau khi cạn xô mất ~ 200ms

	/* ======================= 4. Ghi chú production ======================= */
	fmt.Println("==== 4. Production ====")
	// TIP: production dùng golang.org/x/time/rate (rate.NewLimiter(r, burst)):
	//   - limiter.Wait(ctx) hủy được bằng context;
	//   - limiter.Allow() / Reserve() cho kịch bản từ chối hoặc đặt chỗ;
	//   - không cần goroutine nạp token — nó tính toán token theo thời gian trôi qua.
	//
	// GOTCHA: limiter trong 1 process chỉ giới hạn process đó. Chạy 10 replica
	// thì tốc độ tổng gấp 10 — cần limiter phân tán (Redis...) nếu muốn giới hạn toàn cục.
	//
	// GOTCHA: `<-limiter` trong vòng lặp không quan tâm context => không hủy được.
	// Trong code thật nên select giữa tick và <-ctx.Done().
	fmt.Println("xong")
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi burst của TokenBucket thành 5, quan sát accepted/rejected.
//   2. Thêm method WaitCtx(ctx context.Context) error vào TokenBucket.
//   3. Viết limiter "sliding window": cho phép tối đa N request trong mỗi cửa sổ 1 giây.
