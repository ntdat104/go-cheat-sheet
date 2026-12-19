package types

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"testing"
	"time"
)

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestSwap(t *testing.T) {
	tests := []struct {
		name         string
		x, y         int
		wantX, wantY int
	}{
		{"khác nhau", 1, 2, 2, 1},
		{"âm", -5, 7, 7, -5},
		{"bằng nhau", 3, 3, 3, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y := tc.x, tc.y
			Swap(&x, &y)
			if x != tc.wantX || y != tc.wantY {
				t.Errorf("Swap(%d, %d) => x=%d y=%d, muốn x=%d y=%d", tc.x, tc.y, x, y, tc.wantX, tc.wantY)
			}
		})
	}
	t.Run("nil không panic", func(t *testing.T) {
		x := 1
		Swap(&x, nil)
		Swap(nil, &x)
		if x != 1 {
			t.Errorf("x bị thay đổi thành %d", x)
		}
	})
}

func TestRect(t *testing.T) {
	tests := []struct {
		r                Rect
		area, perim      float64
		k                float64
		scaledW, scaledH float64
	}{
		{Rect{3, 4}, 12, 14, 2, 6, 8},
		{Rect{1.5, 2}, 3, 7, 0.5, 0.75, 1},
		{Rect{}, 0, 0, 10, 0, 0},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%v", tc.r), func(t *testing.T) {
			if got := tc.r.Area(); !almostEqual(got, tc.area) {
				t.Errorf("%+v.Area() = %v, muốn %v", tc.r, got, tc.area)
			}
			if got := tc.r.Perimeter(); !almostEqual(got, tc.perim) {
				t.Errorf("%+v.Perimeter() = %v, muốn %v", tc.r, got, tc.perim)
			}
			r := tc.r
			r.Scale(tc.k)
			if !almostEqual(r.W, tc.scaledW) || !almostEqual(r.H, tc.scaledH) {
				t.Errorf("Scale(%v) => %+v, muốn {W:%v H:%v}", tc.k, r, tc.scaledW, tc.scaledH)
			}
		})
	}
}

func TestShapes(t *testing.T) {
	c := Circle{R: 2}
	if got, want := c.Area(), 4*math.Pi; !almostEqual(got, want) {
		t.Errorf("Circle{2}.Area() = %v, muốn %v", got, want)
	}
	if got, want := c.Perimeter(), 4*math.Pi; !almostEqual(got, want) {
		t.Errorf("Circle{2}.Perimeter() = %v, muốn %v", got, want)
	}

	// Rect (value) và *Rect đều phải thoả Shape.
	var _ Shape = Rect{}
	var _ Shape = &Rect{}

	tests := []struct {
		name   string
		shapes []Shape
		want   float64
	}{
		{"rỗng", nil, 0},
		{"một rect", []Shape{Rect{2, 3}}, 6},
		{"trộn", []Shape{Rect{2, 3}, Circle{1}, &Rect{1, 1}}, 7 + math.Pi},
		{"có nil", []Shape{nil, Rect{1, 2}, nil}, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := TotalArea(tc.shapes); !almostEqual(got, tc.want) {
				t.Errorf("TotalArea = %v, muốn %v", got, tc.want)
			}
		})
	}
}

func TestWeekday(t *testing.T) {
	strTests := []struct {
		d       Weekday
		want    string
		weekend bool
	}{
		{Monday, "Monday", false},
		{Friday, "Friday", false},
		{Saturday, "Saturday", true},
		{Sunday, "Sunday", true},
		{Weekday(0), "Weekday(0)", false},
		{Weekday(9), "Weekday(9)", false},
	}
	for _, tc := range strTests {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.d.String(); got != tc.want {
				t.Errorf("Weekday(%d).String() = %q, muốn %q", int(tc.d), got, tc.want)
			}
			if got := tc.d.IsWeekend(); got != tc.weekend {
				t.Errorf("Weekday(%d).IsWeekend() = %v, muốn %v", int(tc.d), got, tc.weekend)
			}
		})
	}

	parseTests := []struct {
		in     string
		want   Weekday
		wantOK bool
	}{
		{"Monday", Monday, true},
		{"friday", Friday, true},
		{"SUNDAY", Sunday, true},
		{"funday", 0, false},
		{"", 0, false},
	}
	for _, tc := range parseTests {
		t.Run("parse "+tc.in, func(t *testing.T) {
			got, ok := ParseWeekday(tc.in)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("ParseWeekday(%q) = (%d, %v), muốn (%d, %v)", tc.in, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestPerm(t *testing.T) {
	hasTests := []struct {
		p, flag Perm
		want    bool
	}{
		{PermRead | PermWrite, PermRead, true},
		{PermRead | PermWrite, PermExec, false},
		{PermRead, PermRead | PermWrite, false},
		{PermRead | PermWrite | PermExec, PermRead | PermExec, true},
	}
	for _, tc := range hasTests {
		t.Run(fmt.Sprintf("%d has %d", tc.p, tc.flag), func(t *testing.T) {
			if got := tc.p.Has(tc.flag); got != tc.want {
				t.Errorf("Perm(%d).Has(%d) = %v, muốn %v", tc.p, tc.flag, got, tc.want)
			}
		})
	}

	strTests := []struct {
		p    Perm
		want string
	}{
		{0, "---"},
		{PermRead, "r--"},
		{PermRead | PermExec, "r-x"},
		{PermRead | PermWrite | PermExec, "rwx"},
	}
	for _, tc := range strTests {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.p.String(); got != tc.want {
				t.Errorf("Perm(%d).String() = %q, muốn %q", tc.p, got, tc.want)
			}
		})
	}

	t.Run("set/clear", func(t *testing.T) {
		var p Perm
		p.Set(PermRead | PermWrite)
		if p != PermRead|PermWrite {
			t.Fatalf("sau Set(r|w) p = %d, muốn %d", p, PermRead|PermWrite)
		}
		p.Set(PermWrite) // set lại bit đã bật => không đổi
		p.Clear(PermRead)
		p.Clear(PermExec) // clear bit đang tắt => không đổi
		if p != PermWrite {
			t.Errorf("sau Clear(r) p = %d, muốn %d", p, PermWrite)
		}
	})
}

type celsius float64

func (c celsius) String() string { return "temp" }

// errStringer vừa là error vừa là Stringer: Describe phải ưu tiên error.
type errStringer struct{}

func (errStringer) Error() string  { return "E" }
func (errStringer) String() string { return "S" }

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "nil"},
		{"int", 42, "int:42"},
		{"string", "abc", "string:len=3"},
		{"string utf8", "chào", "string:len=5"},
		{"ints", []int{1, 2, 3}, "ints:sum=6"},
		{"ints rỗng", []int{}, "ints:sum=0"},
		{"error", errors.New("boom"), "error:boom"},
		{"error trước stringer", errStringer{}, "error:E"},
		{"stringer", celsius(1), "stringer:temp"},
		{"stringer stdlib", time.Second, "stringer:1s"},
		{"float", 3.14, "unknown:float64"},
		{"int64 không phải int", int64(1), "unknown:int64"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Describe(tc.in); got != tc.want {
				t.Errorf("Describe(%#v) = %q, muốn %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestCountingReader(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"rỗng", ""},
		{"ngắn", "hello"},
		{"utf8", "xin chào Việt Nam"},
		{"dài", strings.Repeat("go", 5000)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cr := &CountingReader{Reader: strings.NewReader(tc.in)}
			var r io.Reader = cr // *CountingReader phải là io.Reader
			data, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("ReadAll lỗi: %v", err)
			}
			if string(data) != tc.in {
				t.Errorf("dữ liệu đọc = %q..., muốn %q...", trunc(string(data)), trunc(tc.in))
			}
			if cr.N != len(tc.in) {
				t.Errorf("N = %d, muốn %d", cr.N, len(tc.in))
			}
		})
	}
}

func trunc(s string) string {
	if len(s) > 20 {
		return s[:20]
	}
	return s
}

func TestInventory(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		var inv Inventory
		if got := inv.String(); got != "(empty)" {
			t.Errorf("kho rỗng String() = %q, muốn %q", got, "(empty)")
		}
		if inv.Remove("x", 1) {
			t.Error("Remove trên kho rỗng phải trả false")
		}
		if inv.Total() != 0 {
			t.Errorf("Total kho rỗng = %d", inv.Total())
		}
	})

	t.Run("add/remove/total", func(t *testing.T) {
		var inv Inventory
		inv.Add("banana", 5, 3000)
		inv.Add("apple", 2, 10000)
		inv.Add("apple", 1, 12000) // cộng dồn + cập nhật giá
		inv.Add("cherry", 0, 999)  // bỏ qua
		if got, want := inv.String(), "apple x 3, banana x 5"; got != want {
			t.Errorf("String() = %q, muốn %q", got, want)
		}
		if got, want := inv.Total(), int64(3*12000+5*3000); got != want {
			t.Errorf("Total() = %d, muốn %d", got, want)
		}

		steps := []struct {
			name string
			qty  int
			ok   bool
			str  string
		}{
			{"banana", 10, false, "apple x 3, banana x 5"},
			{"banana", 2, true, "apple x 3, banana x 3"},
			{"apple", 3, true, "banana x 3"},
			{"apple", 1, false, "banana x 3"},
			{"banana", 3, true, "(empty)"},
		}
		for _, s := range steps {
			if got := inv.Remove(s.name, s.qty); got != s.ok {
				t.Errorf("Remove(%q, %d) = %v, muốn %v", s.name, s.qty, got, s.ok)
			}
			if got := inv.String(); got != s.str {
				t.Errorf("sau Remove(%q, %d): String() = %q, muốn %q", s.name, s.qty, got, s.str)
			}
		}
	})
}
