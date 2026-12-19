//go:build solution

// Package types — LỜI GIẢI chặng 04. Chỉ xem sau khi đã tự làm!
package types

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
)

/* ===================== Bài 1 ===================== */

func Swap(a, b *int) {
	if a == nil || b == nil {
		return
	}
	*a, *b = *b, *a // gán song song: không cần biến tạm
}

/* ===================== Bài 2 ===================== */

type Rect struct {
	W, H float64
}

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

// Scale cần pointer receiver để thay đổi struct gốc.
func (r *Rect) Scale(k float64) {
	r.W *= k
	r.H *= k
}

/* ===================== Bài 3 ===================== */

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	R float64
}

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		if s == nil { // interface nil => gọi method sẽ panic
			continue
		}
		total += s.Area()
	}
	return total
}

/* ===================== Bài 4 ===================== */

type Weekday int

const (
	_ Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

// Mảng cố định, chỉ số trùng giá trị enum (ô 0 bỏ trống).
var weekdayNames = [...]string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

func (d Weekday) valid() bool { return d >= Monday && d <= Sunday }

func (d Weekday) String() string {
	if !d.valid() {
		return fmt.Sprintf("Weekday(%d)", int(d))
	}
	return weekdayNames[d]
}

func (d Weekday) IsWeekend() bool { return d == Saturday || d == Sunday }

func ParseWeekday(s string) (Weekday, bool) {
	for d := Monday; d <= Sunday; d++ {
		if strings.EqualFold(weekdayNames[d], s) {
			return d, true
		}
	}
	return 0, false
}

/* ===================== Bài 5 ===================== */

type Perm uint8

const (
	PermRead  Perm = 1 << iota // 1
	PermWrite                  // 2
	PermExec                   // 4
)

// Has: mọi bit của flag đều bật <=> p&flag == flag.
func (p Perm) Has(flag Perm) bool { return p&flag == flag }

func (p *Perm) Set(flag Perm)   { *p |= flag }
func (p *Perm) Clear(flag Perm) { *p &^= flag }

func (p Perm) String() string {
	b := []byte("---")
	if p.Has(PermRead) {
		b[0] = 'r'
	}
	if p.Has(PermWrite) {
		b[1] = 'w'
	}
	if p.Has(PermExec) {
		b[2] = 'x'
	}
	return string(b)
}

/* ===================== Bài 6 ===================== */

func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int:%d", x)
	case string:
		return fmt.Sprintf("string:len=%d", len(x))
	case []int:
		sum := 0
		for _, n := range x {
			sum += n
		}
		return fmt.Sprintf("ints:sum=%d", sum)
	case error: // đặt trước Stringer theo yêu cầu đề
		return "error:" + x.Error()
	case fmt.Stringer:
		return "stringer:" + x.String()
	default:
		return fmt.Sprintf("unknown:%T", x)
	}
}

/* ===================== Bài 7 ===================== */

type CountingReader struct {
	io.Reader
	N int
}

func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p) // gọi Read của reader nhúng (tránh đệ quy vào chính mình)
	c.N += n                   // cộng n kể cả khi err != nil: Reader có thể trả n > 0 cùng io.EOF
	return n, err
}

/* ===================== Bài 8 ===================== */

type Item struct {
	Name  string
	Qty   int
	Price int64
}

type Inventory struct {
	items map[string]*Item
}

func (inv *Inventory) Add(name string, qty int, price int64) {
	if qty <= 0 {
		return
	}
	if inv.items == nil { // lazy init => zero value dùng được
		inv.items = make(map[string]*Item)
	}
	if it, ok := inv.items[name]; ok {
		it.Qty += qty
		it.Price = price
		return
	}
	inv.items[name] = &Item{Name: name, Qty: qty, Price: price}
}

func (inv *Inventory) Remove(name string, qty int) bool {
	it, ok := inv.items[name] // đọc map nil an toàn
	if !ok || qty <= 0 || it.Qty < qty {
		return false
	}
	it.Qty -= qty
	if it.Qty == 0 {
		delete(inv.items, name)
	}
	return true
}

func (inv *Inventory) Total() int64 {
	var total int64
	for _, it := range inv.items {
		total += int64(it.Qty) * it.Price
	}
	return total
}

func (inv *Inventory) String() string {
	if len(inv.items) == 0 {
		return "(empty)"
	}
	names := make([]string, 0, len(inv.items))
	for name := range inv.items {
		names = append(names, name)
	}
	slices.Sort(names) // map không có thứ tự => phải sắp xếp để output ổn định
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = fmt.Sprintf("%s x %d", n, inv.items[n].Qty)
	}
	return strings.Join(parts, ", ")
}
