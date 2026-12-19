// Bài 08.10 — Errgroup và Semaphore (tự cài bằng stdlib)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/08_concurrency_patterns/10_errgroup_and_semaphore
//
// Mục tiêu:
//   - Hiểu errgroup: WaitGroup + "lỗi đầu tiên" + hủy context cho các goroutine còn lại.
//   - Tự cài errgroup tối giản bằng sync.WaitGroup + sync.Once + context.WithCancelCause.
//   - Thêm SetLimit (giới hạn concurrency) bằng semaphore là buffered channel.
//   - Biết production dùng golang.org/x/sync/errgroup và golang.org/x/sync/semaphore.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ======================= Semaphore bằng buffered channel =======================

// Semaphore đếm (counting semaphore): tối đa cap(ch) "giấy phép" được giữ cùng lúc.
type Semaphore chan struct{}

func NewSemaphore(n int) Semaphore { return make(Semaphore, n) }

// Acquire chiếm 1 giấy phép, chờ nếu hết; trả lỗi nếu ctx bị hủy trong lúc chờ.
func (s Semaphore) Acquire(ctx context.Context) error {
	select {
	case s <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// TryAcquire chiếm giấy phép nếu có ngay, không chờ.
func (s Semaphore) TryAcquire() bool {
	select {
	case s <- struct{}{}:
		return true
	default:
		return false
	}
}

// Release trả 1 giấy phép. GOTCHA: Release nhiều hơn Acquire sẽ block mãi
// (nhận từ kênh rỗng) — luôn ghép cặp bằng defer.
func (s Semaphore) Release() { <-s }

// ======================= Errgroup tối giản =======================

// Group mô phỏng API của golang.org/x/sync/errgroup.Group.
type Group struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
	cancel  context.CancelCauseFunc
	sem     Semaphore // nil = không giới hạn
}

// WithContext trả Group và ctx con; ctx bị hủy khi có goroutine đầu tiên trả lỗi
// hoặc khi Wait return.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Group{cancel: cancel}, ctx
}

// SetLimit giới hạn số goroutine chạy cùng lúc. Phải gọi trước Go.
func (g *Group) SetLimit(n int) { g.sem = NewSemaphore(n) }

// Go chạy f trong goroutine mới. Nếu có limit, Go BLOCK tới khi có slot
// (giống errgroup thật).
func (g *Group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{}
	}
	g.wg.Go(func() {
		if g.sem != nil {
			defer g.sem.Release()
		}
		if err := f(); err != nil {
			g.errOnce.Do(func() { // chỉ giữ lỗi ĐẦU TIÊN
				g.err = err
				if g.cancel != nil {
					g.cancel(err) // báo các goroutine khác dừng, kèm nguyên nhân
				}
			})
		}
	})
}

// Wait chờ mọi goroutine xong và trả lỗi đầu tiên (nếu có).
func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel(g.err)
	}
	return g.err
}

// fetch giả lập gọi một dịch vụ: tôn trọng ctx, có thể lỗi.
func fetch(ctx context.Context, name string, d time.Duration, fail bool) (string, error) {
	select {
	case <-time.After(d):
		if fail {
			return "", fmt.Errorf("fetch %s: %w", name, errUnavailable)
		}
		return "data-" + name, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

var errUnavailable = errors.New("service unavailable")

func main() {
	/* ======================= 1. Semaphore: giới hạn concurrency ======================= */
	fmt.Println("==== 1. Semaphore ====")
	ctx := context.Background()
	sem := NewSemaphore(2)
	var running, peak atomic.Int32
	var wg sync.WaitGroup
	for range 6 {
		if err := sem.Acquire(ctx); err != nil { // acquire Ở GOROUTINE CHA => không spawn thừa
			break
		}
		wg.Go(func() {
			defer sem.Release()
			n := running.Add(1)
			for { // cập nhật peak bằng CAS loop (xem bài 04)
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			running.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("tối đa chạy cùng lúc:", peak.Load()) // Output (ví dụ): tối đa chạy cùng lúc: 2

	full := NewSemaphore(1)
	fmt.Println(full.TryAcquire(), full.TryAcquire()) // Output: true false

	// TIP: Acquire ở goroutine cha (trước khi `go`) giới hạn cả SỐ GOROUTINE tồn tại.
	// Acquire bên trong goroutine thì vẫn giới hạn việc chạy, nhưng có thể đã spawn
	// hàng triệu goroutine đang chờ — tốn RAM.

	/* ======================= 2. Errgroup: tất cả thành công ======================= */
	fmt.Println("==== 2. Errgroup thành công ====")
	g, gctx := WithContext(ctx)
	names := []string{"users", "orders", "prices"}
	results := make([]string, len(names)) // mỗi goroutine ghi ô riêng
	for i, name := range names {
		g.Go(func() error {
			r, err := fetch(gctx, name, 10*time.Millisecond, false)
			results[i] = r
			return err
		})
	}
	err := g.Wait()
	fmt.Println(results, err) // Output: [data-users data-orders data-prices] <nil>

	/* ======================= 3. Errgroup: lỗi đầu tiên hủy phần còn lại ======================= */
	fmt.Println("==== 3. Errgroup có lỗi ====")
	g, gctx = WithContext(ctx)
	start := time.Now()
	var canceled atomic.Int32
	g.Go(func() error { // lỗi nhanh sau 10ms
		_, err := fetch(gctx, "flaky", 10*time.Millisecond, true)
		return err
	})
	for _, name := range []string{"slow1", "slow2"} {
		g.Go(func() error { // việc chậm 1s — sẽ bị hủy sớm
			_, err := fetch(gctx, name, time.Second, false)
			if errors.Is(err, context.Canceled) {
				canceled.Add(1)
			}
			return err
		})
	}
	err = g.Wait()
	fmt.Println(err)                                                              // Output: fetch flaky: service unavailable
	fmt.Println(errors.Is(err, errUnavailable))                                   // Output: true
	fmt.Println("số việc bị hủy:", canceled.Load())                               // Output: số việc bị hủy: 2
	fmt.Println("xong nhanh (<500ms):", time.Since(start) < 500*time.Millisecond) // Output: xong nhanh (<500ms): true
	fmt.Println("cause:", context.Cause(gctx))                                    // Output: cause: fetch flaky: service unavailable

	// GOTCHA: errgroup chỉ trả lỗi ĐẦU TIÊN; lỗi khác (vd. context.Canceled của slow1/2)
	// bị bỏ qua. Cần mọi lỗi => tự gom bằng slice + errors.Join (bài 02).
	// GOTCHA: hủy ctx chỉ có tác dụng nếu f thực sự kiểm tra gctx. f phớt lờ ctx thì
	// Wait vẫn phải chờ nó chạy hết.
	// GOTCHA: dùng gctx (ctx con) trong f, KHÔNG dùng ctx cha — nếu không sẽ không bị hủy.

	/* ======================= 4. Errgroup + SetLimit ======================= */
	fmt.Println("==== 4. Errgroup + SetLimit ====")
	g, _ = WithContext(ctx)
	g.SetLimit(3)
	var cur, maxSeen atomic.Int32
	var total atomic.Int64
	for i := 1; i <= 10; i++ {
		g.Go(func() error { // Go sẽ block khi đã có 3 goroutine đang chạy
			n := cur.Add(1)
			for {
				m := maxSeen.Load()
				if n <= m || maxSeen.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			total.Add(int64(i))
			cur.Add(-1)
			return nil
		})
	}
	fmt.Println(g.Wait(), total.Load(), maxSeen.Load() <= 3) // Output: <nil> 55 true

	/* ======================= 5. Production ======================= */
	fmt.Println("==== 5. Production ====")
	// TIP: trong dự án thật, dùng golang.org/x/sync/errgroup:
	//   g, ctx := errgroup.WithContext(ctx)
	//   g.SetLimit(8)
	//   g.Go(func() error { ... })
	//   g.TryGo(func() error { ... })  // không block nếu hết slot
	//   if err := g.Wait(); err != nil { ... }
	// và golang.org/x/sync/semaphore (Weighted: Acquire(ctx, n) với trọng số).
	// Bài học này KHÔNG import chúng để giữ "chỉ stdlib"; bản tự cài trên có cùng ý tưởng.
	//
	// TIP: Group zero value (var g Group) cũng dùng được — chỉ không có hủy context.
	var plain Group
	plain.Go(func() error { return nil })
	fmt.Println(plain.Wait()) // Output: <nil>
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm method TryGo(f) bool vào Group: trả false ngay nếu hết slot.
//   2. Cho Group recover panic trong f và biến nó thành error.
//   3. Viết Semaphore có trọng số: Acquire(ctx, n) chiếm n giấy phép một lúc.
