package concurrency

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// guard là thời gian chờ tối đa cho mọi thao tác channel trong test: nếu lời giải
// treo (deadlock, quên close...) test sẽ FAIL với thông báo rõ ràng thay vì treo mãi.
const guard = 2 * time.Second

// collect đọc hết ch tới khi bị close. Fail nếu ch là nil hoặc không close trong guard.
func collect(t *testing.T, ch <-chan int) []int {
	t.Helper()
	if ch == nil {
		t.Fatal("hàm trả về nil channel (chưa cài đặt?)")
	}
	var got []int
	timeout := time.NewTimer(guard)
	defer timeout.Stop()
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-timeout.C:
			t.Fatalf("channel không được close sau %v (đã nhận %v)", guard, got)
			return nil
		}
	}
}

// within chạy f và fail nếu f không xong trong guard.
func within(t *testing.T, name string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(guard):
		t.Fatalf("%s không kết thúc sau %v (deadlock?)", name, guard)
	}
}

func TestSumParallel(t *testing.T) {
	big := make([]int, 10_000)
	want := 0
	for i := range big {
		big[i] = i
		want += i
	}
	tests := []struct {
		name  string
		nums  []int
		parts int
		want  int
	}{
		{"hai đoạn", []int{1, 2, 3, 4, 5}, 2, 15},
		{"một đoạn", []int{1, 2, 3}, 1, 6},
		{"parts > len", []int{4, 5}, 10, 9},
		{"parts <= 0", []int{7, 8}, 0, 15},
		{"có số âm", []int{-5, 10, -3}, 3, 2},
		{"nhiều phần tử", big, 7, want},
		{"rỗng", nil, 4, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got int
			within(t, "SumParallel", func() { got = SumParallel(tt.nums, tt.parts) })
			if got != tt.want {
				t.Errorf("SumParallel(%d phần tử, %d) = %d, muốn %d", len(tt.nums), tt.parts, got, tt.want)
			}
		})
	}
}

func TestPingPong(t *testing.T) {
	tests := []struct {
		n    int
		want []string
	}{
		{1, []string{"ping", "pong"}},
		{2, []string{"ping", "pong", "ping", "pong"}},
		{3, []string{"ping", "pong", "ping", "pong", "ping", "pong"}},
		{0, []string{}},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			var got []string
			within(t, "PingPong", func() { got = PingPong(tt.n) })
			if len(got) != len(tt.want) || !slices.Equal(got, tt.want) {
				t.Errorf("PingPong(%d) = %q, muốn %q", tt.n, got, tt.want)
			}
		})
	}
}

// source tạo channel phát các giá trị vals rồi close.
func source(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
	}{
		{"cả hai có dữ liệu", []int{1, 3, 5}, []int{2, 4}},
		{"a rỗng", nil, []int{10, 20}},
		{"b rỗng", []int{7}, nil},
		{"cả hai rỗng", nil, nil},
		{"nhiều giá trị", []int{1, 2, 3, 4, 5, 6, 7, 8}, []int{100, 200, 300}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(t, Merge(source(tt.a...), source(tt.b...)))
			want := slices.Concat(tt.a, tt.b)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("Merge: nhận %v (đã sort), muốn %v", got, want)
			}
		})
	}
}

func TestWithTimeout(t *testing.T) {
	t.Run("xong trước hạn", func(t *testing.T) {
		v, ok := WithTimeout(func() int { return 42 }, time.Second)
		if v != 42 || !ok {
			t.Errorf("WithTimeout(nhanh) = (%d, %v), muốn (42, true)", v, ok)
		}
	})
	t.Run("hết hạn", func(t *testing.T) {
		release := make(chan struct{})
		defer close(release) // cho f kết thúc sau khi test xong
		start := time.Now()
		v, ok := WithTimeout(func() int { <-release; return 1 }, 20*time.Millisecond)
		if v != 0 || ok {
			t.Errorf("WithTimeout(chậm) = (%d, %v), muốn (0, false)", v, ok)
		}
		if el := time.Since(start); el > time.Second {
			t.Errorf("WithTimeout phải trả về ngay khi hết hạn, nhưng mất %v", el)
		}
	})
	t.Run("f trả về 0 trước hạn", func(t *testing.T) {
		v, ok := WithTimeout(func() int { return 0 }, time.Second)
		if v != 0 || !ok {
			t.Errorf("WithTimeout(trả 0) = (%d, %v), muốn (0, true)", v, ok)
		}
	})
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		start int
		take  int
	}{
		{0, 5},
		{5, 3},
		{-2, 4},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			done := make(chan struct{})
			out := Generate(done, tt.start)
			if out == nil {
				close(done)
				t.Fatal("Generate trả về nil channel (chưa cài đặt?)")
			}
			for i := range tt.take {
				select {
				case v, ok := <-out:
					if !ok {
						t.Fatalf("channel bị close sớm sau %d giá trị", i)
					}
					if want := tt.start + i; v != want {
						t.Fatalf("giá trị thứ %d = %d, muốn %d", i, v, want)
					}
				case <-time.After(guard):
					t.Fatal("không nhận được giá trị (treo?)")
				}
			}
			close(done)
			// Sau khi done bị close, out phải được close (có thể còn vài giá trị đang gửi dở).
			collect(t, out)
		})
	}
}

func TestParallelMap(t *testing.T) {
	square := func(x int) int { return x * x }
	tests := []struct {
		name    string
		in      []int
		workers int
		want    []int
	}{
		{"cơ bản", []int{1, 2, 3}, 2, []int{1, 4, 9}},
		{"workers = 1", []int{3, 1, 2}, 1, []int{9, 1, 4}},
		{"workers <= 0", []int{5}, 0, []int{25}},
		{"workers > len", []int{2, 4}, 10, []int{4, 16}},
		{"rỗng", []int{}, 3, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			within(t, "ParallelMap", func() { got = ParallelMap(tt.in, tt.workers, square) })
			if len(got) != len(tt.want) || !slices.Equal(got, tt.want) {
				t.Errorf("ParallelMap(%v, %d) = %v, muốn %v", tt.in, tt.workers, got, tt.want)
			}
		})
	}

	t.Run("giới hạn concurrency", func(t *testing.T) {
		const workers = 3
		var running, peak atomic.Int32
		f := func(x int) int {
			cur := running.Add(1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			time.Sleep(2 * time.Millisecond) // giữ chỗ một chút để các lời gọi chồng lấn nhau
			running.Add(-1)
			return x + 1
		}
		in := make([]int, 30)
		want := make([]int, 30)
		for i := range in {
			in[i] = i
			want[i] = i + 1
		}
		var got []int
		within(t, "ParallelMap", func() { got = ParallelMap(in, workers, f) })
		if !slices.Equal(got, want) {
			t.Errorf("ParallelMap sai kết quả/thứ tự: %v", got)
		}
		if p := peak.Load(); p > workers {
			t.Errorf("có %d lời gọi f chạy cùng lúc, tối đa cho phép %d", p, workers)
		}
	})
}

func TestSquareSum(t *testing.T) {
	big := make([]int, 1000)
	want := 0
	for i := range big {
		big[i] = i
		want += i * i
	}
	tests := []struct {
		name    string
		nums    []int
		workers int
		want    int
	}{
		{"cơ bản", []int{1, 2, 3}, 2, 14},
		{"một worker", []int{2, 3}, 1, 13},
		{"workers <= 0", []int{4}, 0, 16},
		{"số âm", []int{-3, 4}, 3, 25},
		{"nhiều phần tử", big, 8, want},
		{"rỗng", nil, 2, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got int
			var err error
			within(t, "SquareSum", func() { got, err = SquareSum(context.Background(), tt.nums, tt.workers) })
			if err != nil || got != tt.want {
				t.Errorf("SquareSum(%d phần tử, %d) = (%d, %v), muốn (%d, nil)", len(tt.nums), tt.workers, got, err, tt.want)
			}
		})
	}

	t.Run("ctx đã bị huỷ", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var got int
		var err error
		within(t, "SquareSum", func() { got, err = SquareSum(ctx, []int{1, 2, 3}, 2) })
		if !errors.Is(err, context.Canceled) || got != 0 {
			t.Errorf("SquareSum(ctx đã huỷ) = (%d, %v), muốn (0, context.Canceled)", got, err)
		}
	})

	t.Run("ctx hết hạn", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), -time.Second) // đã quá hạn
		defer cancel()
		var err error
		within(t, "SquareSum", func() { _, err = SquareSum(ctx, []int{1, 2, 3}, 2) })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("SquareSum(ctx hết hạn) err = %v, muốn context.DeadlineExceeded", err)
		}
	})

	t.Run("huỷ giữa chừng không treo", func(t *testing.T) {
		// Dữ liệu lớn, huỷ ngay sau khi bắt đầu: hàm phải trả về (kết quả đúng hoặc
		// ctx.Err()) mà không treo.
		nums := make([]int, 200_000)
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(time.Millisecond)
			cancel()
		}()
		defer cancel()
		var err error
		within(t, "SquareSum", func() { _, err = SquareSum(ctx, nums, 4) })
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, muốn nil hoặc context.Canceled", err)
		}
	})
}
