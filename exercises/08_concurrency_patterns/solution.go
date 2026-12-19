//go:build solution

// Package patterns — LỜI GIẢI Chặng 08. Chỉ xem sau khi đã tự làm!
package patterns

import (
	"context"
	"errors"
	"maps"
	"sync"
	"time"
)

// ErrNoFuncs được FirstSuccess trả về khi không có hàm nào để chạy.
var ErrNoFuncs = errors.New("patterns: no functions")

/* ======================= Bài 1: SafeCounter ======================= */

// SafeCounter: mutex đặt ngay trên field nó bảo vệ.
type SafeCounter struct {
	mu sync.RWMutex
	m  map[string]int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{m: make(map[string]int)}
}

func (c *SafeCounter) Inc(key string) { c.Add(key, 1) }

func (c *SafeCounter) Add(key string, delta int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] += delta
}

func (c *SafeCounter) Value(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.m[key]
}

// Snapshot trả bản sao: trả thẳng c.m sẽ để lộ map cho truy cập không lock.
func (c *SafeCounter) Snapshot() map[string]int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return maps.Clone(c.m) // maps.Clone của map non-nil luôn non-nil
}

/* ======================= Bài 2: ParallelSum ======================= */

func ParallelSum(nums []int, parts int) int {
	if len(nums) == 0 {
		return 0
	}
	parts = min(max(parts, 1), len(nums))

	partial := make([]int, parts) // mỗi goroutine ghi ô riêng => không cần lock
	chunk := (len(nums) + parts - 1) / parts
	var wg sync.WaitGroup
	for p := range parts {
		lo := p * chunk
		hi := min(lo+chunk, len(nums))
		if lo >= hi {
			continue
		}
		wg.Go(func() {
			for _, v := range nums[lo:hi] {
				partial[p] += v
			}
		})
	}
	wg.Wait()

	total := 0
	for _, s := range partial {
		total += s
	}
	return total
}

/* ======================= Bài 3: OrderedPool ======================= */

func OrderedPool(inputs []int, workers int, fn func(int) int) []int {
	workers = max(workers, 1)
	out := make([]int, len(inputs))

	type job struct{ idx, val int }
	jobs := make(chan job)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for j := range jobs {
				out[j.idx] = fn(j.val) // ô riêng theo index => giữ thứ tự, không race
			}
		})
	}
	for i, v := range inputs {
		jobs <- job{i, v}
	}
	close(jobs) // báo worker hết việc
	wg.Wait()   // Wait tạo quan hệ happens-before => đọc out an toàn
	return out
}

/* ======================= Bài 4: TokenBucket ======================= */

type TokenBucket struct {
	mu       sync.Mutex
	capacity int
	tokens   int
	every    time.Duration
	last     time.Time // mốc đã được tính nạp tới
}

func NewTokenBucket(capacity int, refillEvery time.Duration, now time.Time) *TokenBucket {
	return &TokenBucket{capacity: capacity, tokens: capacity, every: refillEvery, last: now}
}

func (tb *TokenBucket) Allow(now time.Time) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	if tb.every > 0 && now.After(tb.last) {
		n := int(now.Sub(tb.last) / tb.every) // số chu kỳ trọn vẹn đã trôi qua
		if n > 0 {
			tb.tokens = min(tb.capacity, tb.tokens+n)
			// Chỉ tiến mốc n chu kỳ để giữ lại phần thời gian lẻ.
			tb.last = tb.last.Add(time.Duration(n) * tb.every)
		}
	}
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

/* ======================= Bài 5: Pipeline ======================= */

func Pipeline(ctx context.Context, src []int, stages ...func(int) int) <-chan int {
	// Stage nguồn.
	gen := make(chan int)
	go func() {
		defer close(gen)
		for _, v := range src {
			select {
			case gen <- v:
			case <-ctx.Done():
				return
			}
		}
	}()

	var in <-chan int = gen
	for _, f := range stages {
		out := make(chan int)
		go func(in <-chan int) {
			defer close(out) // stage tự đóng kênh ra của nó
			for v := range in {
				select {
				case out <- f(v):
				case <-ctx.Done():
					// Thoát ngay. Stage phía trước cũng thấy ctx.Done() nên sẽ tự
					// đóng kênh của nó; không ai bị kẹt.
					return
				}
			}
		}(in)
		in = out
	}
	return in
}

/* ======================= Bài 6: ParallelMap ======================= */

func ParallelMap[T, R any](ctx context.Context, in []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error) {
	limit = max(limit, 1)
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	out := make([]R, len(in))
	sem := make(chan struct{}, limit)
	var (
		wg       sync.WaitGroup
		once     sync.Once
		firstErr error
	)

loop:
	for i, v := range in {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		// select chọn ngẫu nhiên khi cả hai case sẵn sàng => kiểm tra lại.
		if ctx.Err() != nil {
			<-sem
			break
		}
		wg.Go(func() {
			defer func() { <-sem }()
			r, err := fn(ctx, v)
			if err != nil {
				once.Do(func() {
					firstErr = err
					cancel(err)
				})
				return
			}
			out[i] = r
		})
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err // ctx cha bị hủy (cause là nil => Err là Canceled/DeadlineExceeded)
	}
	return out, nil
}

/* ======================= Bài 7: FirstSuccess ======================= */

func FirstSuccess(ctx context.Context, fns ...func(context.Context) (string, error)) (string, error) {
	if len(fns) == 0 {
		return "", ErrNoFuncs
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // hủy các hàm còn chạy ngay khi ta return

	type result struct {
		val string
		err error
	}
	// Buffer len(fns): mọi goroutine gửi được ngay rồi thoát, kể cả khi ta
	// đã return và không còn ai đọc => không rò rỉ.
	results := make(chan result, len(fns))
	for _, f := range fns {
		go func() {
			v, err := f(ctx)
			results <- result{v, err}
		}()
	}

	var errs []error
	for range fns {
		select {
		case r := <-results:
			if r.err == nil {
				return r.val, nil
			}
			errs = append(errs, r.err)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", errors.Join(errs...)
}

/* ======================= Bài 8: Group ======================= */

type Group struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
	cancel  context.CancelCauseFunc // nil với zero value
	sem     chan struct{}           // nil = không giới hạn
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Group{cancel: cancel}, ctx
}

func (g *Group) SetLimit(n int) {
	if n <= 0 {
		g.sem = nil
		return
	}
	g.sem = make(chan struct{}, n)
}

func (g *Group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{} // block tới khi có slot — ở goroutine gọi Go
	}
	g.wg.Go(func() {
		if g.sem != nil {
			defer func() { <-g.sem }()
		}
		if err := f(); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel(err)
				}
			})
		}
	})
}

func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel(g.err) // giống errgroup: ctx luôn bị hủy khi Wait return
	}
	return g.err
}
