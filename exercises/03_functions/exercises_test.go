package functions

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"không đối số", nil, 0},
		{"một", []int{5}, 5},
		{"nhiều", []int{1, 2, 3}, 6},
		{"có số âm", []int{10, -3, -7, 4}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.in...); got != tt.want {
				t.Errorf("Sum(%v...) = %d, muốn %d", tt.in, got, tt.want)
			}
		})
	}
	t.Run("đối số rời", func(t *testing.T) {
		if got := Sum(1, 2, 3, 4); got != 10 {
			t.Errorf("Sum(1, 2, 3, 4) = %d, muốn 10", got)
		}
	})
}

func TestDivMod(t *testing.T) {
	tests := []struct {
		a, b, q, r int
		err        error
	}{
		{17, 5, 3, 2, nil},
		{10, 2, 5, 0, nil},
		{-7, 2, -3, -1, nil},
		{3, 7, 0, 3, nil},
		{1, 0, 0, 0, ErrDivideByZero},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d/%d", tt.a, tt.b), func(t *testing.T) {
			q, r, err := DivMod(tt.a, tt.b)
			if q != tt.q || r != tt.r || !errors.Is(err, tt.err) {
				t.Errorf("DivMod(%d, %d) = (%d, %d, %v), muốn (%d, %d, %v)",
					tt.a, tt.b, q, r, err, tt.q, tt.r, tt.err)
			}
		})
	}
}

func TestNewCounter(t *testing.T) {
	tests := []struct {
		start, step int
		want        []int
	}{
		{0, 1, []int{1, 2, 3}},
		{10, 5, []int{15, 20, 25}},
		{0, -2, []int{-2, -4}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("start=%d,step=%d", tt.start, tt.step), func(t *testing.T) {
			c := NewCounter(tt.start, tt.step)
			if c == nil {
				t.Fatal("NewCounter trả về nil (chưa cài đặt?)")
			}
			for i, w := range tt.want {
				if got := c(); got != w {
					t.Errorf("lần gọi %d: got %d, muốn %d", i+1, got, w)
				}
			}
		})
	}
	t.Run("trạng thái độc lập", func(t *testing.T) {
		a, b := NewCounter(0, 1), NewCounter(0, 1)
		if a == nil || b == nil {
			t.Fatal("NewCounter trả về nil (chưa cài đặt?)")
		}
		a()
		a()
		if got := b(); got != 1 {
			t.Errorf("counter b bị ảnh hưởng bởi a: b() = %d, muốn 1", got)
		}
	})
}

func TestMemoize(t *testing.T) {
	calls := map[int]int{}
	square := func(n int) int {
		calls[n]++
		return n * n
	}
	g := Memoize(square)
	if g == nil {
		t.Fatal("Memoize trả về nil (chưa cài đặt?)")
	}
	inputs := []int{4, 4, 3, 4, 3, 0, 0, -2}
	for _, n := range inputs {
		if got := g(n); got != n*n {
			t.Errorf("g(%d) = %d, muốn %d", n, got, n*n)
		}
	}
	for n, c := range calls {
		if c != 1 {
			t.Errorf("f(%d) được gọi %d lần, muốn đúng 1 lần", n, c)
		}
	}
	if len(calls) != 4 {
		t.Errorf("f được gọi với %d giá trị khác nhau, muốn 4", len(calls))
	}
}

func TestPipe(t *testing.T) {
	addOne := func(x int) int { return x + 1 }
	double := func(x int) int { return x * 2 }
	square := func(x int) int { return x * x }
	tests := []struct {
		name string
		fs   []func(int) int
		in   int
		want int
	}{
		{"rỗng = đồng nhất", nil, 7, 7},
		{"một hàm", []func(int) int{double}, 3, 6},
		{"trái sang phải", []func(int) int{addOne, double}, 3, 8},
		{"thứ tự ngược", []func(int) int{double, addOne}, 3, 7},
		{"ba hàm", []func(int) int{addOne, double, square}, 2, 36},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Pipe(tt.fs...)
			if p == nil {
				t.Fatal("Pipe trả về nil (chưa cài đặt?)")
			}
			if got := p(tt.in); got != tt.want {
				t.Errorf("Pipe(...)(%d) = %d, muốn %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestMapFilterReduce(t *testing.T) {
	t.Run("Map int->string", func(t *testing.T) {
		got := Map([]int{1, 2, 3}, strconv.Itoa)
		if want := []string{"1", "2", "3"}; !slices.Equal(got, want) {
			t.Errorf("Map = %q, muốn %q", got, want)
		}
	})
	t.Run("Map string->int", func(t *testing.T) {
		got := Map([]string{"go", "", "gopher"}, func(s string) int { return len(s) })
		if want := []int{2, 0, 6}; !slices.Equal(got, want) {
			t.Errorf("Map = %v, muốn %v", got, want)
		}
	})
	t.Run("Map rỗng", func(t *testing.T) {
		if got := Map([]int{}, strconv.Itoa); len(got) != 0 {
			t.Errorf("Map rỗng = %v, muốn len 0", got)
		}
	})
	t.Run("Filter", func(t *testing.T) {
		in := []int{5, -3, 8, 0, -1, 12}
		orig := slices.Clone(in)
		got := Filter(in, func(n int) bool { return n > 0 })
		if want := []int{5, 8, 12}; !slices.Equal(got, want) {
			t.Errorf("Filter = %v, muốn %v", got, want)
		}
		if !slices.Equal(in, orig) {
			t.Errorf("Filter đã sửa slice đầu vào: %v -> %v", orig, in)
		}
	})
	t.Run("Filter string", func(t *testing.T) {
		got := Filter([]string{"go", "rust", "gleam"}, func(s string) bool { return strings.HasPrefix(s, "g") })
		if want := []string{"go", "gleam"}; !slices.Equal(got, want) {
			t.Errorf("Filter = %q, muốn %q", got, want)
		}
	})
	t.Run("Reduce tổng", func(t *testing.T) {
		got := Reduce([]int{1, 2, 3, 4}, 10, func(a, n int) int { return a + n })
		if got != 20 {
			t.Errorf("Reduce tổng = %d, muốn 20", got)
		}
	})
	t.Run("Reduce thứ tự trái sang phải", func(t *testing.T) {
		got := Reduce([]int{1, 2, 3}, "", func(a string, n int) string { return a + strconv.Itoa(n) })
		if got != "123" {
			t.Errorf("Reduce nối chuỗi = %q, muốn %q", got, "123")
		}
	})
	t.Run("Reduce rỗng trả init", func(t *testing.T) {
		if got := Reduce(nil, 42, func(a, n int) int { return a + n }); got != 42 {
			t.Errorf("Reduce rỗng = %d, muốn 42", got)
		}
	})
}

func TestHanoi(t *testing.T) {
	t.Run("n=1", func(t *testing.T) {
		if got, want := Hanoi(1, "A", "C", "B"), []string{"A->C"}; !slices.Equal(got, want) {
			t.Errorf("Hanoi(1) = %q, muốn %q", got, want)
		}
	})
	t.Run("n=2", func(t *testing.T) {
		want := []string{"A->B", "A->C", "B->C"}
		if got := Hanoi(2, "A", "C", "B"); !slices.Equal(got, want) {
			t.Errorf("Hanoi(2) = %q, muốn %q", got, want)
		}
	})
	t.Run("n=3", func(t *testing.T) {
		want := []string{"A->C", "A->B", "C->B", "A->C", "B->A", "B->C", "A->C"}
		if got := Hanoi(3, "A", "C", "B"); !slices.Equal(got, want) {
			t.Errorf("Hanoi(3) = %q, muốn %q", got, want)
		}
	})
	t.Run("n<=0", func(t *testing.T) {
		for _, n := range []int{0, -3} {
			got := Hanoi(n, "A", "C", "B")
			if got == nil || len(got) != 0 {
				t.Errorf("Hanoi(%d) = %#v, muốn slice rỗng không nil", n, got)
			}
		}
	})
	// Mô phỏng các bước để kiểm tra luật chơi với n lớn hơn.
	for _, n := range []int{5, 10} {
		t.Run(fmt.Sprintf("hợp lệ n=%d", n), func(t *testing.T) {
			moves := Hanoi(n, "A", "C", "B")
			if len(moves) != 1<<n-1 {
				t.Fatalf("Hanoi(%d) có %d bước, muốn %d", n, len(moves), 1<<n-1)
			}
			pegs := map[string][]int{"A": nil, "B": nil, "C": nil}
			for d := n; d >= 1; d-- {
				pegs["A"] = append(pegs["A"], d)
			}
			for i, m := range moves {
				from, to, ok := strings.Cut(m, "->")
				src, dst := pegs[from], pegs[to]
				if !ok || len(src) == 0 {
					t.Fatalf("bước %d %q không hợp lệ", i, m)
				}
				disk := src[len(src)-1]
				if len(dst) > 0 && dst[len(dst)-1] < disk {
					t.Fatalf("bước %d %q đặt đĩa lớn lên đĩa nhỏ", i, m)
				}
				pegs[from] = src[:len(src)-1]
				pegs[to] = append(dst, disk)
			}
			if len(pegs["C"]) != n {
				t.Errorf("cuối cùng cọc C có %d đĩa, muốn %d", len(pegs["C"]), n)
			}
		})
	}
}

func TestChain(t *testing.T) {
	echo := Handler(func(req string) string { return "echo:" + req })
	// prefix tạo middleware thêm tag vào trước request và ghi lại thứ tự vào/ra.
	var trace []string
	prefix := func(tag string) Middleware {
		return func(next Handler) Handler {
			return func(req string) string {
				trace = append(trace, "in"+tag)
				resp := next(tag + req)
				trace = append(trace, "out"+tag)
				return resp
			}
		}
	}

	t.Run("không middleware", func(t *testing.T) {
		h := Chain(echo)
		if h == nil {
			t.Fatal("Chain trả về nil (chưa cài đặt?)")
		}
		if got := h("x"); got != "echo:x" {
			t.Errorf("Chain(echo)(\"x\") = %q, muốn %q", got, "echo:x")
		}
	})

	t.Run("thứ tự middleware", func(t *testing.T) {
		trace = nil
		h := Chain(echo, prefix("1"), prefix("2"), prefix("3"))
		if h == nil {
			t.Fatal("Chain trả về nil (chưa cài đặt?)")
		}
		if got, want := h("x"), "echo:321x"; got != want {
			t.Errorf("response = %q, muốn %q", got, want)
		}
		wantTrace := []string{"in1", "in2", "in3", "out3", "out2", "out1"}
		if !slices.Equal(trace, wantTrace) {
			t.Errorf("trace = %q, muốn %q", trace, wantTrace)
		}
	})

	t.Run("middleware chặn request", func(t *testing.T) {
		deny := func(next Handler) Handler {
			return func(req string) string {
				if req == "admin" {
					return "403"
				}
				return next(req)
			}
		}
		h := Chain(echo, deny)
		if h == nil {
			t.Fatal("Chain trả về nil (chưa cài đặt?)")
		}
		if got := h("admin"); got != "403" {
			t.Errorf("h(\"admin\") = %q, muốn %q", got, "403")
		}
		if got := h("guest"); got != "echo:guest" {
			t.Errorf("h(\"guest\") = %q, muốn %q", got, "echo:guest")
		}
	})
}
