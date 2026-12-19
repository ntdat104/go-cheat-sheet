package patterns

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// peakTracker đo số lời gọi chạy đồng thời tối đa.
type peakTracker struct {
	cur, peak atomic.Int32
}

func (p *peakTracker) enter() {
	n := p.cur.Add(1)
	for {
		old := p.peak.Load()
		if n <= old || p.peak.CompareAndSwap(old, n) {
			return
		}
	}
}

func (p *peakTracker) leave() { p.cur.Add(-1) }

// drain đọc hết ch; fail nếu ch là nil hoặc không được đóng trong `within`.
func drain(t *testing.T, ch <-chan int, within time.Duration) []int {
	t.Helper()
	if ch == nil {
		t.Fatal("kênh trả về là nil")
	}
	var got []int
	timeout := time.After(within)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-timeout:
			t.Fatalf("kênh không được đóng sau %v (đã nhận %d giá trị)", within, len(got))
		}
	}
}

/* ======================= Bài 1 ======================= */

func TestSafeCounter(t *testing.T) {
	t.Run("tuần tự", func(t *testing.T) {
		c := NewSafeCounter()
		c.Inc("a")
		c.Add("a", 4)
		c.Add("b", -2)
		tests := []struct {
			key  string
			want int
		}{{"a", 5}, {"b", -2}, {"zzz", 0}}
		for _, tt := range tests {
			if got := c.Value(tt.key); got != tt.want {
				t.Errorf("Value(%q) = %d, muốn %d", tt.key, got, tt.want)
			}
		}
	})

	t.Run("đồng thời", func(t *testing.T) {
		c := NewSafeCounter()
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() {
				for range 200 {
					c.Inc("hits")
					c.Add(fmt.Sprintf("k%d", i%5), 1)
					_ = c.Value("hits")
				}
			})
		}
		wg.Wait()
		if got := c.Value("hits"); got != 10000 {
			t.Errorf("hits = %d, muốn 10000", got)
		}
		for k := range 5 {
			if got := c.Value(fmt.Sprintf("k%d", k)); got != 2000 {
				t.Errorf("k%d = %d, muốn 2000", k, got)
			}
		}
	})

	t.Run("Snapshot là bản sao", func(t *testing.T) {
		c := NewSafeCounter()
		if s := c.Snapshot(); s == nil {
			t.Fatal("Snapshot() của counter rỗng không được là nil")
		}
		c.Add("x", 3)
		s := c.Snapshot()
		if !maps.Equal(s, map[string]int{"x": 3}) {
			t.Fatalf("Snapshot() = %v, muốn map[x:3]", s)
		}
		s["x"] = 100
		if got := c.Value("x"); got != 3 {
			t.Errorf("sửa snapshot làm đổi counter: Value(x) = %d, muốn 3", got)
		}
	})
}

/* ======================= Bài 2 ======================= */

func TestParallelSum(t *testing.T) {
	big := make([]int, 10001)
	for i := range big {
		big[i] = i
	}
	tests := []struct {
		name  string
		nums  []int
		parts int
		want  int
	}{
		{"rỗng", nil, 4, 0},
		{"một phần", []int{1, 2, 3}, 1, 6},
		{"hai phần", []int{1, 2, 3, 4, 5}, 2, 15},
		{"parts > len", []int{7, 8}, 10, 15},
		{"parts <= 0", []int{1, 1, 1}, 0, 3},
		{"số âm", []int{-5, 10, -5, 3}, 3, 3},
		{"lớn", big, 7, 10000 * 10001 / 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelSum(tt.nums, tt.parts); got != tt.want {
				t.Errorf("ParallelSum(len=%d, %d) = %d, muốn %d", len(tt.nums), tt.parts, got, tt.want)
			}
		})
	}
}

/* ======================= Bài 3 ======================= */

func TestOrderedPool(t *testing.T) {
	tests := []struct {
		name    string
		inputs  []int
		workers int
	}{
		{"rỗng", []int{}, 3},
		{"1 worker", []int{1, 2, 3, 4}, 1},
		{"3 worker", []int{5, 4, 3, 2, 1, 0, 9, 8, 7, 6}, 3},
		{"workers <= 0", []int{1, 2}, 0},
		{"nhiều worker hơn job", []int{1, 2}, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pt peakTracker
			fn := func(x int) int {
				pt.enter()
				defer pt.leave()
				// việc lâu với số nhỏ => kết quả về lộn xộn nếu không giữ thứ tự
				time.Sleep(time.Duration(10-x%10) * time.Millisecond)
				return x * x
			}
			got := OrderedPool(tt.inputs, tt.workers, fn)
			want := make([]int, len(tt.inputs))
			for i, v := range tt.inputs {
				want[i] = v * v
			}
			if len(got) != len(want) || !slices.Equal(got, want) {
				t.Errorf("OrderedPool(%v, %d) = %v, muốn %v", tt.inputs, tt.workers, got, want)
			}
			if limit := int32(max(tt.workers, 1)); pt.peak.Load() > limit {
				t.Errorf("có %d lời gọi chạy cùng lúc, vượt quá %d worker", pt.peak.Load(), limit)
			}
		})
	}
}

/* ======================= Bài 4 ======================= */

func TestTokenBucket(t *testing.T) {
	t0 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	ms := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Millisecond) }

	t.Run("chuỗi thời gian", func(t *testing.T) {
		tb := NewTokenBucket(3, 100*time.Millisecond, t0)
		steps := []struct {
			at   time.Time
			want bool
			note string
		}{
			{ms(0), true, "xô đầy ban đầu (1)"},
			{ms(0), true, "xô đầy ban đầu (2)"},
			{ms(0), true, "xô đầy ban đầu (3)"},
			{ms(0), false, "hết token"},
			{ms(50), false, "chưa đủ một chu kỳ"},
			{ms(100), true, "nạp 1 token"},
			{ms(100), false, "lại hết"},
			{ms(350), true, "nạp 2 token (100->300), giữ 50ms lẻ"},
			{ms(350), true, "token thứ 2"},
			{ms(350), false, "hết"},
			{ms(400), true, "50ms lẻ + 50ms = 1 chu kỳ"},
			{ms(200), false, "thời gian lùi: không nạp"},
			{ms(10_000), true, "lâu rồi: đầy lại nhưng tối đa 3 (1)"},
			{ms(10_000), true, "(2)"},
			{ms(10_000), true, "(3)"},
			{ms(10_000), false, "không vượt capacity"},
		}
		for i, s := range steps {
			if got := tb.Allow(s.at); got != s.want {
				t.Fatalf("bước %d (%s): Allow(t0+%v) = %v, muốn %v",
					i, s.note, s.at.Sub(t0), got, s.want)
			}
		}
	})

	t.Run("đồng thời", func(t *testing.T) {
		tb := NewTokenBucket(10, time.Second, t0)
		var allowed atomic.Int32
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() {
				if tb.Allow(ms(500)) {
					allowed.Add(1)
				}
			})
		}
		wg.Wait()
		if got := allowed.Load(); got != 10 {
			t.Errorf("số request được phép = %d, muốn đúng 10", got)
		}
	})
}

/* ======================= Bài 5 ======================= */

func TestPipeline(t *testing.T) {
	double := func(x int) int { return x * 2 }
	inc := func(x int) int { return x + 1 }
	square := func(x int) int { return x * x }

	tests := []struct {
		name   string
		src    []int
		stages []func(int) int
		want   []int
	}{
		{"không stage", []int{1, 2, 3}, nil, []int{1, 2, 3}},
		{"src rỗng", nil, []func(int) int{double}, nil},
		{"double rồi inc", []int{1, 2, 3}, []func(int) int{double, inc}, []int{3, 5, 7}},
		{"inc rồi double", []int{1, 2, 3}, []func(int) int{inc, double}, []int{4, 6, 8}},
		{"3 stage", []int{1, 2, 3, 4}, []func(int) int{inc, square, double}, []int{8, 18, 32, 50}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := drain(t, Pipeline(context.Background(), tt.src, tt.stages...), 2*time.Second)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Pipeline = %v, muốn %v", got, tt.want)
			}
		})
	}

	t.Run("hủy giữa chừng thì kênh được đóng", func(t *testing.T) {
		src := make([]int, 100_000)
		for i := range src {
			src[i] = i
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		ch := Pipeline(ctx, src, inc, double)
		if ch == nil {
			t.Fatal("kênh trả về là nil")
		}
		for i := range 3 {
			if v := <-ch; v != (i+1)*2 {
				t.Fatalf("giá trị thứ %d = %d, muốn %d", i, v, (i+1)*2)
			}
		}
		cancel()
		rest := drain(t, ch, 2*time.Second)
		if len(rest) > 1000 {
			t.Errorf("sau khi hủy vẫn nhận %d giá trị — các stage không tôn trọng ctx", len(rest))
		}
	})

	t.Run("ctx đã hủy từ trước", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		got := drain(t, Pipeline(ctx, make([]int, 100_000), inc), 2*time.Second)
		if len(got) > 1000 {
			t.Errorf("ctx đã hủy nhưng vẫn nhận %d giá trị", len(got))
		}
	})
}

/* ======================= Bài 6 ======================= */

func TestParallelMap(t *testing.T) {
	errBoom := errors.New("boom")

	t.Run("thành công, đúng thứ tự, đúng giới hạn", func(t *testing.T) {
		for _, limit := range []int{0, 1, 3, 100} {
			t.Run(fmt.Sprintf("limit=%d", limit), func(t *testing.T) {
				in := []string{"a", "bb", "ccc", "dddd", "eeeee", "ffffff", "g"}
				var pt peakTracker
				got, err := ParallelMap(context.Background(), in, limit,
					func(_ context.Context, s string) (int, error) {
						pt.enter()
						defer pt.leave()
						time.Sleep(time.Duration(8-len(s)) * time.Millisecond)
						return len(s), nil
					})
				if err != nil {
					t.Fatalf("err = %v, muốn nil", err)
				}
				if want := []int{1, 2, 3, 4, 5, 6, 1}; !slices.Equal(got, want) {
					t.Errorf("got %v, muốn %v", got, want)
				}
				if l := int32(max(limit, 1)); pt.peak.Load() > l {
					t.Errorf("chạy cùng lúc %d > limit %d", pt.peak.Load(), l)
				}
			})
		}
	})

	t.Run("input rỗng", func(t *testing.T) {
		got, err := ParallelMap(context.Background(), []int{}, 2,
			func(_ context.Context, x int) (int, error) { return x, nil })
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("ParallelMap(rỗng) = (%#v, %v), muốn slice rỗng KHÁC nil và err nil", got, err)
		}
	})

	t.Run("lỗi đầu tiên hủy phần còn lại", func(t *testing.T) {
		in := make([]int, 100)
		for i := range in {
			in[i] = i
		}
		var started, sawCancel atomic.Int32
		start := time.Now()
		got, err := ParallelMap(context.Background(), in, 4,
			func(ctx context.Context, x int) (int, error) {
				started.Add(1)
				if x == 2 {
					return 0, errBoom
				}
				select {
				case <-time.After(2 * time.Second):
					return x, nil
				case <-ctx.Done():
					sawCancel.Add(1)
					return 0, ctx.Err()
				}
			})
		if !errors.Is(err, errBoom) {
			t.Fatalf("err = %v, muốn errBoom", err)
		}
		if got != nil {
			t.Errorf("khi lỗi phải trả nil, got %v", got)
		}
		if n := started.Load(); n > 20 {
			t.Errorf("đã khởi chạy %d phần tử — sau lỗi không được chạy thêm", n)
		}
		if sawCancel.Load() == 0 {
			t.Error("các lời gọi đang chạy không thấy ctx bị hủy")
		}
		if d := time.Since(start); d > time.Second {
			t.Errorf("mất %v — có vẻ không hủy các lời gọi còn lại", d)
		}
	})

	t.Run("ctx cha đã hủy", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		got, err := ParallelMap(ctx, []int{1, 2, 3}, 2,
			func(ctx context.Context, x int) (int, error) { return x, nil })
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Errorf("= (%v, %v), muốn (nil, context.Canceled)", got, err)
		}
	})
}

/* ======================= Bài 7 ======================= */

func TestFirstSuccess(t *testing.T) {
	errA := errors.New("replica A down")
	errB := errors.New("replica B down")

	t.Run("không có hàm", func(t *testing.T) {
		if _, err := FirstSuccess(context.Background()); !errors.Is(err, ErrNoFuncs) {
			t.Errorf("err = %v, muốn ErrNoFuncs", err)
		}
	})

	t.Run("lấy kết quả thành công nhanh nhất, hủy phần còn lại", func(t *testing.T) {
		slowCanceled := make(chan struct{})
		got, err := FirstSuccess(context.Background(),
			func(ctx context.Context) (string, error) { // chậm, phải bị hủy
				select {
				case <-time.After(5 * time.Second):
					return "slow", nil
				case <-ctx.Done():
					close(slowCanceled)
					return "", ctx.Err()
				}
			},
			func(context.Context) (string, error) { return "", errA }, // lỗi nhanh: bỏ qua
			func(context.Context) (string, error) {
				time.Sleep(10 * time.Millisecond)
				return "fast", nil
			},
		)
		if got != "fast" || err != nil {
			t.Fatalf("= (%q, %v), muốn (\"fast\", nil)", got, err)
		}
		select {
		case <-slowCanceled:
		case <-time.After(2 * time.Second):
			t.Error("hàm chậm không bị hủy sau khi đã có kết quả")
		}
	})

	t.Run("tất cả lỗi", func(t *testing.T) {
		got, err := FirstSuccess(context.Background(),
			func(context.Context) (string, error) { return "", errA },
			func(context.Context) (string, error) {
				time.Sleep(5 * time.Millisecond)
				return "", errB
			},
		)
		if got != "" || !errors.Is(err, errA) || !errors.Is(err, errB) {
			t.Errorf("= (%q, %v), muốn (\"\", lỗi gộp chứa errA và errB)", got, err)
		}
	})

	t.Run("ctx cha timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := FirstSuccess(ctx, func(context.Context) (string, error) {
			time.Sleep(300 * time.Millisecond) // phớt lờ ctx
			return "late", nil
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, muốn DeadlineExceeded", err)
		}
		if d := time.Since(start); d > 200*time.Millisecond {
			t.Errorf("mất %v — phải return ngay khi ctx hết hạn", d)
		}
	})
}

/* ======================= Bài 8 ======================= */

func TestGroup(t *testing.T) {
	errFirst := errors.New("first")
	errLater := errors.New("later")

	t.Run("tất cả thành công", func(t *testing.T) {
		g, ctx := WithContext(context.Background())
		var done atomic.Int32
		for range 10 {
			g.Go(func() error {
				time.Sleep(time.Millisecond)
				done.Add(1)
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			t.Fatalf("Wait() = %v, muốn nil", err)
		}
		if n := done.Load(); n != 10 {
			t.Errorf("Wait return khi mới xong %d/10 việc", n)
		}
		if ctx.Err() == nil {
			t.Error("ctx phải bị hủy sau khi Wait return")
		}
	})

	t.Run("trả lỗi đầu tiên và hủy ctx", func(t *testing.T) {
		g, ctx := WithContext(context.Background())
		start := time.Now()
		g.Go(func() error { return errFirst })
		g.Go(func() error {
			select {
			case <-ctx.Done():
				return errLater // lỗi đến SAU errFirst
			case <-time.After(5 * time.Second):
				return nil
			}
		})
		err := g.Wait()
		if !errors.Is(err, errFirst) {
			t.Errorf("Wait() = %v, muốn errFirst", err)
		}
		if !errors.Is(context.Cause(ctx), errFirst) {
			t.Errorf("Cause(ctx) = %v, muốn errFirst", context.Cause(ctx))
		}
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("mất %v — ctx không được hủy khi có lỗi", d)
		}
	})

	t.Run("SetLimit", func(t *testing.T) {
		g, _ := WithContext(context.Background())
		g.SetLimit(2)
		var pt peakTracker
		var sum atomic.Int64
		for i := 1; i <= 20; i++ {
			g.Go(func() error {
				pt.enter()
				defer pt.leave()
				time.Sleep(time.Millisecond)
				sum.Add(int64(i))
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			t.Fatalf("Wait() = %v", err)
		}
		if sum.Load() != 210 {
			t.Errorf("sum = %d, muốn 210", sum.Load())
		}
		if pt.peak.Load() > 2 {
			t.Errorf("chạy cùng lúc %d > limit 2", pt.peak.Load())
		}
	})

	t.Run("zero value", func(t *testing.T) {
		var g Group
		var done atomic.Int32
		g.Go(func() error { done.Add(1); return nil })
		g.Go(func() error { time.Sleep(5 * time.Millisecond); done.Add(1); return errFirst })
		if err := g.Wait(); !errors.Is(err, errFirst) {
			t.Errorf("Wait() = %v, muốn errFirst", err)
		}
		if done.Load() != 2 {
			t.Errorf("Wait return khi mới xong %d/2 việc", done.Load())
		}
	})
}
