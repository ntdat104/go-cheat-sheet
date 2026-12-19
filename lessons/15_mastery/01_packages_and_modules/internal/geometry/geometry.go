// Package geometry là package con dùng để minh hoạ cho Bài 15.01.
//
// Vì nằm dưới thư mục `internal/`, package này CHỈ được import bởi code
// nằm trong cây thư mục cha của `internal` (tức là
// lessons/15_mastery/01_packages_and_modules/...). Code ở nơi khác import
// vào sẽ bị compiler từ chối: "use of internal package ... not allowed".
//
// Doc comment của package bắt đầu bằng "Package <tên>" — đây là quy ước
// để `go doc` hiển thị đẹp.
package geometry

import (
	"fmt"
	"math"
)

// Pi được export vì viết HOA chữ cái đầu → package khác truy cập được: geometry.Pi.
const Pi = math.Pi

// defaultPrecision viết thường → unexported, chỉ dùng được trong package geometry.
const defaultPrecision = 2

// InitOrder ghi lại thứ tự khởi tạo để main in ra quan sát.
// (Thực tế không nên có biến global mutable được export như thế này;
// ở đây chỉ để minh hoạ.)
var InitOrder []string

// Biến cấp package được khởi tạo TRƯỚC mọi hàm init(), theo thứ tự phụ thuộc.
// b phụ thuộc a nên dù khai báo trước, a vẫn được tính trước.
var (
	b = record("geometry: var b (phụ thuộc a)", a+1)
	a = record("geometry: var a", 1)
)

func record(msg string, v int) int {
	InitOrder = append(InitOrder, msg)
	return v
}

// init chạy tự động sau khi mọi biến package đã khởi tạo, trước main.main.
// Một file có thể có NHIỀU hàm init; không thể gọi init() thủ công.
func init() {
	InitOrder = append(InitOrder, fmt.Sprintf("geometry: init() #1 (a=%d, b=%d)", a, b))
}

func init() {
	InitOrder = append(InitOrder, "geometry: init() #2")
}

// Shape là interface được export. Method set của nó cũng phải export
// để package khác implement được.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rect là struct export, có field export (Width, Height) và field
// unexported (label) — package khác không đọc/ghi trực tiếp label được.
type Rect struct {
	Width, Height float64
	label         string
}

// NewRect là constructor: cách idiomatic để khởi tạo struct có field unexported.
func NewRect(w, h float64, label string) Rect {
	return Rect{Width: w, Height: h, label: label}
}

// Label là "getter". Quy ước Go: KHÔNG đặt tên GetLabel, chỉ Label.
func (r Rect) Label() string { return r.label }

// Area tính diện tích.
func (r Rect) Area() float64 { return round(r.Width * r.Height) }

// Perimeter tính chu vi.
func (r Rect) Perimeter() float64 { return round(2 * (r.Width + r.Height)) }

// Circle là hình tròn.
type Circle struct{ Radius float64 }

// Area tính diện tích.
func (c Circle) Area() float64 { return round(Pi * c.Radius * c.Radius) }

// Perimeter tính chu vi.
func (c Circle) Perimeter() float64 { return round(2 * Pi * c.Radius) }

// round là helper unexported: làm tròn tới defaultPrecision chữ số.
func round(x float64) float64 {
	p := math.Pow(10, defaultPrecision)
	return math.Round(x*p) / p
}
