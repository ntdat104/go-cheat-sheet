package generics

import (
	"iter"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	t.Run("int->string", func(t *testing.T) {
		got := Map([]int{1, 2, 3}, strconv.Itoa)
		if want := []string{"1", "2", "3"}; !slices.Equal(got, want) {
			t.Errorf("Map = %q, muốn %q", got, want)
		}
	})
	t.Run("string->len", func(t *testing.T) {
		got := Map([]string{"a", "chào", ""}, func(s string) int { return len(s) })
		if want := []int{1, 5, 0}; !slices.Equal(got, want) {
			t.Errorf("Map = %v, muốn %v", got, want)
		}
	})
	t.Run("nil => rỗng không nil", func(t *testing.T) {
		got := Map[int, int](nil, func(x int) int { return x })
		if got == nil || len(got) != 0 {
			t.Errorf("Map(nil) = %#v, muốn []int{}", got)
		}
	})
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"chẵn", []int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{"không có", []int{1, 3}, []int{}},
		{"nil", nil, []int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := slices.Clone(tc.in)
			got := Filter(tc.in, func(x int) bool { return x%2 == 0 })
			if got == nil || !slices.Equal(got, tc.want) {
				t.Errorf("Filter(%v) = %#v, muốn %v (không nil)", tc.in, got, tc.want)
			}
			if !slices.Equal(tc.in, orig) {
				t.Errorf("Filter đã sửa slice đầu vào: %v (ban đầu %v)", tc.in, orig)
			}
		})
	}
}

func TestReduce(t *testing.T) {
	t.Run("sum", func(t *testing.T) {
		if got := Reduce([]int{1, 2, 3, 4}, 0, func(a, x int) int { return a + x }); got != 10 {
			t.Errorf("sum = %d, muốn 10", got)
		}
	})
	t.Run("join (thứ tự trái->phải)", func(t *testing.T) {
		got := Reduce([]string{"a", "b", "c"}, ">", func(a, x string) string { return a + x })
		if got != ">abc" {
			t.Errorf("join = %q, muốn %q", got, ">abc")
		}
	})
	t.Run("rỗng => init", func(t *testing.T) {
		if got := Reduce(nil, 7, func(a, x int) int { return a * x }); got != 7 {
			t.Errorf("Reduce(nil, 7) = %d, muốn 7", got)
		}
	})
	t.Run("kiểu khác nhau", func(t *testing.T) {
		got := Reduce([]string{"go", "is", "fun"}, map[int]int{}, func(m map[int]int, s string) map[int]int {
			m[len(s)]++
			return m
		})
		if want := map[int]int{2: 2, 3: 1}; !maps.Equal(got, want) {
			t.Errorf("Reduce = %v, muốn %v", got, want)
		}
	})
}

type money int64

type product struct {
	name  string
	price money
	score float64
}

func TestSumByMaxBy(t *testing.T) {
	ps := []product{{"a", 100, 4.5}, {"b", 250, 4.9}, {"c", 50, 4.9}}

	if got := SumBy(ps, func(p product) money { return p.price }); got != 400 {
		t.Errorf("SumBy price = %d, muốn 400", got)
	}
	if got := SumBy([]string{"a", "bcd"}, func(s string) int { return len(s) }); got != 4 {
		t.Errorf("SumBy len = %d, muốn 4", got)
	}
	if got := SumBy(nil, func(p product) float64 { return p.score }); got != 0 {
		t.Errorf("SumBy(nil) = %v, muốn 0", got)
	}

	tests := []struct {
		name   string
		key    func(product) float64
		want   string
		wantOK bool
	}{
		{"theo giá", func(p product) float64 { return float64(p.price) }, "b", true},
		{"hoà => phần tử đầu", func(p product) float64 { return p.score }, "b", true},
		{"âm", func(p product) float64 { return -float64(p.price) }, "c", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := MaxBy(ps, tc.key)
			if got.name != tc.want || ok != tc.wantOK {
				t.Errorf("MaxBy = (%q, %v), muốn (%q, %v)", got.name, ok, tc.want, tc.wantOK)
			}
		})
	}
	t.Run("string key", func(t *testing.T) {
		got, ok := MaxBy([]string{"pear", "apple", "zoo"}, func(s string) string { return s })
		if got != "zoo" || !ok {
			t.Errorf("MaxBy = (%q, %v), muốn (\"zoo\", true)", got, ok)
		}
	})
	t.Run("rỗng", func(t *testing.T) {
		got, ok := MaxBy([]product{}, func(p product) int { return 0 })
		if ok || got != (product{}) {
			t.Errorf("MaxBy(rỗng) = (%v, %v), muốn (zero, false)", got, ok)
		}
	})
}

func TestGroupBy(t *testing.T) {
	t.Run("chữ cái đầu", func(t *testing.T) {
		got := GroupBy([]string{"an", "bo", "ai", "bi", "cu"}, func(s string) byte { return s[0] })
		want := map[byte][]string{'a': {"an", "ai"}, 'b': {"bo", "bi"}, 'c': {"cu"}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GroupBy = %q, muốn %q", got, want)
		}
	})
	t.Run("struct key", func(t *testing.T) {
		type k struct{ even bool }
		got := GroupBy([]int{1, 2, 3, 4}, func(n int) k { return k{n%2 == 0} })
		want := map[k][]int{{false}: {1, 3}, {true}: {2, 4}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GroupBy = %v, muốn %v", got, want)
		}
	})
	t.Run("rỗng => map rỗng không nil", func(t *testing.T) {
		got := GroupBy(nil, func(s string) int { return len(s) })
		if got == nil || len(got) != 0 {
			t.Errorf("GroupBy(nil) = %#v, muốn map rỗng", got)
		}
	})
}

func TestStack(t *testing.T) {
	var s Stack[string] // zero value dùng được
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop trên stack rỗng phải trả ok=false")
	}
	if _, ok := s.Peek(); ok {
		t.Fatal("Peek trên stack rỗng phải trả ok=false")
	}
	for _, v := range []string{"a", "b", "c"} {
		s.Push(v)
	}
	if s.Len() != 3 {
		t.Fatalf("Len = %d, muốn 3", s.Len())
	}
	if v, ok := s.Peek(); v != "c" || !ok || s.Len() != 3 {
		t.Errorf("Peek = (%q, %v), Len=%d; muốn (\"c\", true), Len=3", v, ok, s.Len())
	}
	var got []string
	for s.Len() > 0 {
		v, _ := s.Pop()
		got = append(got, v)
	}
	if want := []string{"c", "b", "a"}; !slices.Equal(got, want) {
		t.Errorf("thứ tự Pop = %v, muốn %v", got, want)
	}
	if v, ok := s.Pop(); v != "" || ok {
		t.Errorf("Pop khi rỗng = (%q, %v), muốn (\"\", false)", v, ok)
	}

	var ps Stack[*int]
	x := 1
	ps.Push(&x)
	if p, ok := ps.Pop(); !ok || p != &x {
		t.Errorf("Stack[*int] Pop sai")
	}
}

func TestRange(t *testing.T) {
	tests := []struct {
		start, end, step int
		want             []int
	}{
		{0, 10, 3, []int{0, 3, 6, 9}},
		{0, 9, 3, []int{0, 3, 6}},
		{5, 0, -2, []int{5, 3, 1}},
		{1, 1, 1, nil},
		{0, 5, 0, nil},
		{5, 0, 1, nil},
	}
	for _, tc := range tests {
		t.Run(strconv.Itoa(tc.start)+".."+strconv.Itoa(tc.end)+"/"+strconv.Itoa(tc.step), func(t *testing.T) {
			got := slices.Collect(Range(tc.start, tc.end, tc.step))
			if !slices.Equal(got, tc.want) {
				t.Errorf("Range(%d, %d, %d) = %v, muốn %v", tc.start, tc.end, tc.step, got, tc.want)
			}
		})
	}
	t.Run("break sớm", func(t *testing.T) {
		var got []int
		for v := range Range(0, 1_000_000, 1) { // nếu iterator không tôn trọng yield=false sẽ panic
			if v == 3 {
				break
			}
			got = append(got, v)
		}
		if want := []int{0, 1, 2}; !slices.Equal(got, want) {
			t.Errorf("got %v, muốn %v", got, want)
		}
	})
}

// naturals là iterator vô hạn 0, 1, 2, ...
func naturals() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; ; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func TestTakeWhile(t *testing.T) {
	t.Run("vô hạn", func(t *testing.T) {
		got := slices.Collect(TakeWhile(naturals(), func(n int) bool { return n*n < 30 }))
		if want := []int{0, 1, 2, 3, 4, 5}; !slices.Equal(got, want) {
			t.Errorf("TakeWhile = %v, muốn %v", got, want)
		}
	})
	t.Run("dừng ở phần tử đầu tiên sai", func(t *testing.T) {
		seq := slices.Values([]int{2, 4, 5, 6, 8})
		got := slices.Collect(TakeWhile(seq, func(n int) bool { return n%2 == 0 }))
		if want := []int{2, 4}; !slices.Equal(got, want) {
			t.Errorf("TakeWhile = %v, muốn %v", got, want)
		}
	})
	t.Run("break sớm", func(t *testing.T) {
		n := 0
		for range TakeWhile(naturals(), func(int) bool { return true }) {
			n++
			if n == 5 {
				break
			}
		}
		if n != 5 {
			t.Errorf("lặp %d lần, muốn 5", n)
		}
	})
}

func TestZip(t *testing.T) {
	collect := func(seq iter.Seq2[int, string]) []string {
		var out []string
		for a, b := range seq {
			out = append(out, strconv.Itoa(a)+b)
		}
		return out
	}
	tests := []struct {
		name string
		a    iter.Seq[int]
		b    iter.Seq[string]
		want []string
	}{
		{"a ngắn hơn", slices.Values([]int{1, 2}), slices.Values([]string{"a", "b", "c"}), []string{"1a", "2b"}},
		{"b ngắn hơn", slices.Values([]int{1, 2, 3}), slices.Values([]string{"x"}), []string{"1x"}},
		{"a vô hạn", naturals(), strings.SplitSeq("p,q,r", ","), []string{"0p", "1q", "2r"}},
		{"rỗng", slices.Values([]int{}), slices.Values([]string{"a"}), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := collect(Zip(tc.a, tc.b)); !slices.Equal(got, tc.want) {
				t.Errorf("Zip = %q, muốn %q", got, tc.want)
			}
		})
	}
	t.Run("break sớm với cả hai vô hạn", func(t *testing.T) {
		words := func(yield func(string) bool) {
			for {
				if !yield("w") {
					return
				}
			}
		}
		n := 0
		for range Zip(naturals(), words) {
			n++
			if n == 3 {
				break
			}
		}
		if n != 3 {
			t.Errorf("lặp %d lần, muốn 3", n)
		}
	})
}
