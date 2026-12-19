//go:build !solution

// Package types chứa bài tập chặng 04 — Types (pointer, struct, method, interface, enum, embedding).
//
// Cách làm: sửa các hàm/method có "TODO" trong file này rồi chạy
//
//	go test ./exercises/04_types/
//
// Lời giải mẫu: solution.go (go test -tags solution ./exercises/04_types/).
package types

import (
	"io"
)

/* ===================== Bài 1 (dễ) — Pointers ===================== */

// Swap hoán đổi giá trị của hai biến mà a và b trỏ tới.
//
//	x, y := 1, 2
//	Swap(&x, &y) // x == 2, y == 1
//
// Nếu a hoặc b là nil thì không làm gì (không được panic).
func Swap(a, b *int) {
	// TODO: viết code ở đây
}

/* ===================== Bài 2 (dễ) — Struct & methods ===================== */

// Rect là hình chữ nhật.
type Rect struct {
	W, H float64
}

// Area trả về diện tích W*H.
func (r Rect) Area() float64 {
	// TODO: viết code ở đây
	return 0
}

// Perimeter trả về chu vi 2*(W+H).
func (r Rect) Perimeter() float64 {
	// TODO: viết code ở đây
	return 0
}

// Scale nhân cả W và H với k. Phải THAY ĐỔI r gốc => cần pointer receiver.
func (r *Rect) Scale(k float64) {
	// TODO: viết code ở đây
}

/* ===================== Bài 3 (dễ) — Interface ===================== */

// Shape là interface cho mọi hình.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle là hình tròn bán kính R. Dùng math.Pi.
type Circle struct {
	R float64
}

// Area trả về πR².
func (c Circle) Area() float64 {
	// TODO: viết code ở đây
	return 0
}

// Perimeter trả về 2πR.
func (c Circle) Perimeter() float64 {
	// TODO: viết code ở đây
	return 0
}

// TotalArea trả về tổng diện tích các hình. Phần tử nil trong slice bị bỏ qua.
func TotalArea(shapes []Shape) float64 {
	// TODO: viết code ở đây
	return 0
}

/* ===================== Bài 4 (trung bình) — Enum + Stringer ===================== */

// Weekday là enum ngày trong tuần, Monday = 1 ... Sunday = 7 (0 là giá trị không hợp lệ).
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

// String trả về tên tiếng Anh ("Monday"...). Giá trị không hợp lệ trả về "Weekday(n)",
// ví dụ Weekday(9).String() == "Weekday(9)".
func (d Weekday) String() string {
	// TODO: viết code ở đây
	return ""
}

// IsWeekend trả về true với Saturday và Sunday.
func (d Weekday) IsWeekend() bool {
	// TODO: viết code ở đây
	return false
}

// ParseWeekday chuyển tên (không phân biệt hoa thường, ví dụ "friday", "FRIDAY") thành Weekday.
// Trả về (0, false) nếu không hợp lệ.
func ParseWeekday(s string) (Weekday, bool) {
	// TODO: viết code ở đây
	return 0, false
}

/* ===================== Bài 5 (trung bình) — Bit flags ===================== */

// Perm là tập quyền dạng bit flags.
type Perm uint8

const (
	PermRead  Perm = 1 << iota // 1
	PermWrite                  // 2
	PermExec                   // 4
)

// Has trả về true nếu p chứa TẤT CẢ các bit trong flag.
//
//	(PermRead|PermWrite).Has(PermRead)           == true
//	(PermRead).Has(PermRead|PermWrite)           == false
func (p Perm) Has(flag Perm) bool {
	// TODO: viết code ở đây
	return false
}

// Set bật các bit trong flag (sửa p tại chỗ).
func (p *Perm) Set(flag Perm) {
	// TODO: viết code ở đây
}

// Clear tắt các bit trong flag (sửa p tại chỗ). Gợi ý: toán tử &^.
func (p *Perm) Clear(flag Perm) {
	// TODO: viết code ở đây
}

// String trả về dạng "rwx", bit nào tắt thì thay bằng '-'. Ví dụ PermRead|PermExec => "r-x".
func (p Perm) String() string {
	// TODO: viết code ở đây
	return ""
}

/* ===================== Bài 6 (trung bình) — Type switch ===================== */

// Describe mô tả giá trị v theo kiểu động của nó:
//
//	nil            => "nil"
//	int            => "int:<v>"              ví dụ "int:42"
//	string         => "string:len=<n>"       n là số BYTE, ví dụ "string:len=3"
//	[]int          => "ints:sum=<tổng>"      ví dụ "ints:sum=6"
//	error          => "error:<Error()>"
//	fmt.Stringer   => "stringer:<String()>"  (kiểm tra SAU error)
//	kiểu khác      => "unknown:<%T>"          ví dụ "unknown:float64"
func Describe(v any) string {
	// TODO: viết code ở đây
	return ""
}

/* ===================== Bài 7 (khó) — Embedding interface ===================== */

// CountingReader bọc một io.Reader và đếm tổng số byte đã đọc vào N.
// Nó NHÚNG io.Reader, nên chỉ cần ghi đè Read.
//
//	cr := &CountingReader{Reader: strings.NewReader("hello")}
//	io.ReadAll(cr) // cr.N == 5
type CountingReader struct {
	io.Reader
	N int
}

// Read đọc từ Reader bên trong, cộng số byte đọc được vào N, trả về đúng (n, err) của reader gốc.
func (c *CountingReader) Read(p []byte) (int, error) {
	// TODO: viết code ở đây
	return 0, io.EOF
}

/* ===================== Bài 8 (tổng hợp) — Zero value hữu dụng ===================== */

// Item là một mặt hàng.
type Item struct {
	Name  string
	Qty   int
	Price int64 // đơn giá (đồng)
}

// Inventory là kho hàng. Zero value PHẢI dùng được ngay: `var inv Inventory; inv.Add(...)`.
// Bạn được tự do thêm field.
type Inventory struct {
	items map[string]*Item
}

// Add thêm qty sản phẩm name với đơn giá price. Nếu đã có name thì cộng dồn Qty và
// cập nhật Price thành giá mới. qty <= 0 thì bỏ qua.
func (inv *Inventory) Add(name string, qty int, price int64) {
	// TODO: viết code ở đây
}

// Remove bớt qty sản phẩm. Trả về false (và không thay đổi gì) nếu không có name hoặc
// không đủ số lượng. Khi Qty về 0 thì xoá mặt hàng khỏi kho.
func (inv *Inventory) Remove(name string, qty int) bool {
	// TODO: viết code ở đây
	return false
}

// Total trả về tổng giá trị kho = Σ Qty*Price.
func (inv *Inventory) Total() int64 {
	// TODO: viết code ở đây
	return 0
}

// String liệt kê mặt hàng theo tên tăng dần dạng "name x qty", nối bằng ", ".
// Kho rỗng trả về "(empty)". Ví dụ: "apple x 3, banana x 5".
func (inv *Inventory) String() string {
	// TODO: viết code ở đây
	return ""
}
