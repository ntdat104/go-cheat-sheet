//go:build !solution

// Package patterns — bài tập Chặng 08: Concurrency Patterns.
//
// Cách làm: sửa các hàm/type trong file này rồi chạy
//
//	go test -race ./exercises/08_concurrency_patterns/
//
// Lời giải mẫu ở solution.go (go test -race -tags solution ./exercises/08_concurrency_patterns/).
// LUÔN chạy với -race: code "ra đúng kết quả" nhưng có data race vẫn là code sai.
package patterns

import (
	"context"
	"errors"
	"time"
)

// ErrNoFuncs được FirstSuccess trả về khi không có hàm nào để chạy.
var ErrNoFuncs = errors.New("patterns: no functions")

/* ======================= Bài 1 (dễ): SafeCounter ======================= */

// SafeCounter là bộ đếm theo key, an toàn khi nhiều goroutine dùng đồng thời.
//
//	c := NewSafeCounter()
//	c.Inc("a"); c.Add("a", 4)
//	c.Value("a")   // 5
//	c.Value("zzz") // 0
//	s := c.Snapshot() // bản sao map; sửa s không ảnh hưởng c
//
// Gợi ý: sync.Mutex (hoặc RWMutex) + map. Nhớ khởi tạo map trong NewSafeCounter.
type SafeCounter struct {
	// TODO: thêm field
}

func NewSafeCounter() *SafeCounter {
	// TODO: viết code ở đây
	return &SafeCounter{}
}

// Inc tăng key thêm 1.
func (c *SafeCounter) Inc(key string) {
	// TODO: viết code ở đây
}

// Add cộng delta vào key.
func (c *SafeCounter) Add(key string, delta int) {
	// TODO: viết code ở đây
}

// Value trả giá trị hiện tại của key (0 nếu chưa có).
func (c *SafeCounter) Value(key string) int {
	// TODO: viết code ở đây
	return 0
}

// Snapshot trả về BẢN SAO của toàn bộ bộ đếm (không bao giờ nil).
func (c *SafeCounter) Snapshot() map[string]int {
	// TODO: viết code ở đây
	return nil
}

/* ======================= Bài 2 (dễ): ParallelSum ======================= */

// ParallelSum chia nums thành `parts` đoạn liên tiếp (xấp xỉ bằng nhau), mỗi đoạn
// tính tổng trong một goroutine riêng, rồi cộng các tổng con.
//
//   - parts <= 0 coi như 1; parts > len(nums) coi như len(nums).
//   - nums rỗng => 0.
//
// Ví dụ:
//
//	ParallelSum([]int{1, 2, 3, 4, 5}, 2) // 15
//
// Gợi ý: sync.WaitGroup (wg.Go), mỗi goroutine ghi vào ô riêng của slice partial.
func ParallelSum(nums []int, parts int) int {
	// TODO: viết code ở đây
	return 0
}

/* ======================= Bài 3 (trung bình): OrderedPool ======================= */

// OrderedPool chạy fn trên mọi phần tử của inputs bằng ĐÚNG `workers` goroutine
// worker (workers <= 0 coi như 1) và trả về kết quả CÙNG THỨ TỰ với inputs.
// Không bao giờ có quá `workers` lời gọi fn chạy cùng lúc.
//
//	OrderedPool([]int{1, 2, 3}, 2, func(x int) int { return x * 10 }) // [10 20 30]
//
// Gợi ý: kênh jobs mang (index, value); worker ghi out[index].
func OrderedPool(inputs []int, workers int, fn func(int) int) []int {
	// TODO: viết code ở đây
	return nil
}

/* ======================= Bài 4 (trung bình): TokenBucket ======================= */

// TokenBucket là rate limiter kiểu "xô token" với đồng hồ truyền vào (để test
// được mà không cần sleep):
//
//   - xô chứa tối đa `capacity` token, ban đầu ĐẦY;
//   - cứ mỗi `refillEvery` trôi qua (tính từ thời điểm `now` lúc tạo) thì thêm 1 token,
//     không vượt quá capacity; phần thời gian lẻ chưa đủ một chu kỳ phải được GIỮ LẠI
//     cho lần sau (tức là mốc tham chiếu chỉ tiến thêm n*refillEvery);
//   - Allow(now) lấy 1 token nếu có và trả true, ngược lại trả false;
//   - now lùi về quá khứ thì không nạp thêm token;
//   - an toàn khi gọi Allow từ nhiều goroutine.
//
// Ví dụ:
//
//	tb := NewTokenBucket(2, time.Second, t0)
//	tb.Allow(t0), tb.Allow(t0), tb.Allow(t0) // true true false
//	tb.Allow(t0.Add(time.Second))            // true
type TokenBucket struct {
	// TODO: thêm field
}

func NewTokenBucket(capacity int, refillEvery time.Duration, now time.Time) *TokenBucket {
	// TODO: viết code ở đây
	return &TokenBucket{}
}

func (tb *TokenBucket) Allow(now time.Time) bool {
	// TODO: viết code ở đây
	return false
}

/* ======================= Bài 5 (trung bình): Pipeline có hủy ======================= */

// Pipeline phát các phần tử của src qua một chuỗi stage, MỖI stage chạy trong
// goroutine riêng, nối nhau bằng channel. Kênh trả về phát kết quả theo đúng thứ tự
// src và được ĐÓNG khi hết dữ liệu.
//
//   - Không có stage nào => phát nguyên src.
//   - Khi ctx bị hủy, mọi goroutine phải thoát và kênh kết quả phải được đóng
//     (kể cả khi consumer ngừng đọc) — không rò rỉ goroutine.
//   - Không bao giờ trả về nil.
//
// Ví dụ:
//
//	double := func(x int) int { return x * 2 }
//	inc := func(x int) int { return x + 1 }
//	for v := range Pipeline(ctx, []int{1, 2, 3}, double, inc) { ... } // 3 5 7
func Pipeline(ctx context.Context, src []int, stages ...func(int) int) <-chan int {
	// TODO: viết code ở đây
	return nil
}

/* ======================= Bài 6 (khó): ParallelMap có giới hạn ======================= */

// ParallelMap áp dụng fn cho mọi phần tử của in, tối đa `limit` lời gọi chạy cùng lúc
// (limit <= 0 coi như 1), trả về kết quả đúng thứ tự.
//   - fn nhận một ctx con; khi có lời gọi đầu tiên trả lỗi, ctx con bị hủy, KHÔNG
//     khởi chạy thêm phần tử mới, và ParallelMap trả (nil, lỗi đó) sau khi mọi
//     goroutine đã thoát.
//   - Nếu ctx cha bị hủy trước khi xong thì trả (nil, ctx.Err()).
//   - Thành công: trả (kết quả, nil). in rỗng => slice rỗng (len 0), nil error.
func ParallelMap[T, R any](ctx context.Context, in []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error) {
	// TODO: viết code ở đây
	return nil, nil
}

/* ======================= Bài 7 (khó): FirstSuccess ======================= */

// FirstSuccess chạy đồng thời mọi fns (vd. gọi cùng một dịch vụ ở nhiều replica)
// và trả về kết quả THÀNH CÔNG đầu tiên; ngay khi có kết quả, hủy ctx đã truyền cho
// các hàm còn lại.
//   - Không có hàm nào => ("", ErrNoFuncs).
//   - Tất cả đều lỗi => ("", errors.Join(mọi lỗi)) — errors.Is phải tìm thấy từng lỗi.
//   - ctx cha bị hủy trước khi có kết quả => ("", ctx.Err()).
//   - Không được để goroutine nào kẹt vĩnh viễn (gợi ý: kênh kết quả có buffer len(fns)).
func FirstSuccess(ctx context.Context, fns ...func(context.Context) (string, error)) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

/* ======================= Bài 8 (tổng hợp): errgroup tối giản ======================= */

// Group là phiên bản tối giản của golang.org/x/sync/errgroup, chỉ dùng stdlib.
//   - Zero value (var g Group) dùng được: chạy và chờ, trả lỗi đầu tiên, không có ctx.
//   - WithContext(ctx) trả Group + ctx con; ctx con bị hủy khi có f đầu tiên trả lỗi,
//     HOẶC khi Wait return (kể cả thành công).
//   - SetLimit(n) (gọi trước Go): tối đa n goroutine chạy cùng lúc; Go BLOCK tới khi có slot.
//     n <= 0 nghĩa là không giới hạn.
//   - Go(f) chạy f trong goroutine mới.
//   - Wait() chờ MỌI goroutine xong rồi trả lỗi khác nil ĐẦU TIÊN (hoặc nil).
//
// Gợi ý: sync.WaitGroup + sync.Once + context.WithCancelCause + semaphore channel.
type Group struct {
	// TODO: thêm field
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	// TODO: viết code ở đây
	return &Group{}, ctx
}

func (g *Group) SetLimit(n int) {
	// TODO: viết code ở đây
}

func (g *Group) Go(f func() error) {
	// TODO: viết code ở đây
}

func (g *Group) Wait() error {
	// TODO: viết code ở đây
	return nil
}
