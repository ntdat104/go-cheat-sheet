// Bài 04.03 — Methods (phương thức)
// Nguồn: https://gobyexample.com/methods (mở rộng thêm)
// Chạy:  go run ./lessons/04_types/03_methods
//
// Mục tiêu:
//   - Định nghĩa method với value receiver và pointer receiver.
//   - Hiểu Go tự chuyển đổi giá trị <-> pointer khi gọi method (và khi nào KHÔNG).
//   - Nắm "method set" — nền tảng để hiểu interface ở bài sau.
//   - Biết quy tắc chọn pointer receiver trong thực tế.
package main

import (
	"fmt"
	"strings"
)

type rect struct {
	width, height int
}

// area có receiver kiểu *rect (pointer receiver).
func (r *rect) area() int {
	return r.width * r.height
}

// perim có receiver kiểu rect (value receiver): r là BẢN SAO của giá trị gọi.
func (r rect) perim() int {
	return 2*r.width + 2*r.height
}

// scaleValue dùng value receiver => chỉ sửa bản sao, bên gọi KHÔNG thấy thay đổi.
func (r rect) scaleValue(k int) {
	r.width *= k
	r.height *= k
}

// scale dùng pointer receiver => sửa trực tiếp struct gốc.
func (r *rect) scale(k int) {
	r.width *= k
	r.height *= k
}

// Method có thể định nghĩa trên BẤT KỲ named type nào khai báo trong cùng package,
// không chỉ struct. Ví dụ: kiểu dựa trên slice, int, func...
type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

type Words []string

func (w Words) Join() string { return strings.Join(w, " ") }

// Pointer receiver có thể xử lý receiver nil — đôi khi rất hữu ích (cây, linked list).
type node struct {
	val         int
	left, right *node
}

func (n *node) Sum() int {
	if n == nil { // gọi method trên nil pointer KHÔNG panic nếu method tự kiểm tra
		return 0
	}
	return n.val + n.left.Sum() + n.right.Sum()
}

// scaler dùng để minh hoạ method set ở section 4.
type scaler interface{ scale(k int) }

func main() {
	/* ======================= 1. Gọi method ======================= */
	fmt.Println("==== 1. Gọi method ====")
	r := rect{width: 10, height: 5}
	fmt.Println("area: ", r.area())  // Output: area:  50
	fmt.Println("perim:", r.perim()) // Output: perim: 30

	// Go tự chuyển đổi: r.area() với r là giá trị được hiểu là (&r).area() (vì r addressable),
	// rp.perim() với rp là pointer được hiểu là (*rp).perim().
	rp := &r
	fmt.Println("area: ", rp.area())  // Output: area:  50
	fmt.Println("perim:", rp.perim()) // Output: perim: 30

	/* ======================= 2. Value vs pointer receiver ======================= */
	fmt.Println("==== 2. Value vs pointer receiver ====")
	r.scaleValue(2)
	fmt.Println(r) // Output: {10 5}   (không đổi — sửa trên bản sao)
	r.scale(2)
	fmt.Println(r) // Output: {20 10}  (đã đổi)

	// GOTCHA: giá trị KHÔNG addressable thì không gọi được pointer method trực tiếp.
	//   rect{1, 2}.scale(2)          // compile error: cannot call pointer method scale on rect
	//   m := map[string]rect{...}; m["a"].scale(2) // compile error tương tự (phần tử map không addressable)
	// Nhưng phần tử slice thì addressable:
	rs := []rect{{1, 1}, {2, 2}}
	rs[0].scale(3)
	fmt.Println(rs) // Output: [{3 3} {2 2}]

	/* ======================= 3. Method trên kiểu không phải struct ======================= */
	fmt.Println("==== 3. Method trên kiểu không phải struct ====")
	fmt.Println(Celsius(100).Fahrenheit())       // Output: 212
	fmt.Println(Words{"học", "Go", "đi"}.Join()) // Output: học Go đi

	// Method value & method expression: method cũng là giá trị hàm.
	f := r.perim       // method value: đã "buộc" receiver r (bản sao tại thời điểm này)
	fmt.Println(f())   // Output: 60
	g := (*rect).area  // method expression: receiver trở thành tham số đầu tiên
	fmt.Println(g(&r)) // Output: 200

	// nil receiver
	var tree *node
	fmt.Println(tree.Sum()) // Output: 0
	tree = &node{val: 1, left: &node{val: 2}, right: &node{val: 3}}
	fmt.Println(tree.Sum()) // Output: 6

	/* ======================= 4. Method set ======================= */
	fmt.Println("==== 4. Method set ====")
	// Method set (tập phương thức) quyết định kiểu nào thoả mãn interface nào:
	//   - Method set của T   : các method có receiver T.
	//   - Method set của *T  : các method có receiver T VÀ *T.
	// => *rect có cả area, perim, scale...; rect chỉ có perim, scaleValue.
	var s scaler = &r // OK: *rect có scale
	s.scale(1)
	// var s2 scaler = r // compile error: rect does not implement scaler (method scale has pointer receiver)
	fmt.Println("*rect implements scaler") // Output: *rect implements scaler

	// Tại sao? Interface giữ một BẢN SAO giá trị; nếu cho phép gọi pointer method trên bản sao đó,
	// thay đổi sẽ "biến mất" — Go chặn ngay từ compile time để tránh bug âm thầm.

	/* ======================= 5. Khi nào chọn pointer receiver? ======================= */
	fmt.Println("==== 5. Khi nào chọn pointer receiver? ====")
	// Dùng POINTER receiver khi:
	//   1) Method cần sửa receiver.
	//   2) Struct lớn — tránh sao chép mỗi lần gọi.
	//   3) Struct chứa sync.Mutex hoặc field không được sao chép.
	//   4) Các method khác của kiểu đã dùng pointer receiver => NHẤT QUÁN, dùng hết pointer.
	// Dùng VALUE receiver khi:
	//   - Kiểu nhỏ, bất biến, giống "giá trị": time.Time, Celsius, Point nhỏ...
	//   - Kiểu là map/func/chan (đã là tham chiếu) hoặc slice không cần thay đổi độ dài.
	// TIP: Khi phân vân => dùng pointer receiver.
	// GOTCHA: trộn lẫn value và pointer receiver trên cùng kiểu làm method set khó đoán,
	// dễ gây lỗi "does not implement" khó hiểu. Hãy nhất quán.
	fmt.Println("rule: khi phân vân, dùng pointer receiver") // Output: rule: khi phân vân, dùng pointer receiver
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi scale thành value receiver; chạy lại và giải thích output section 2 và 4.
//   2. Viết method (w *Words) Add(s string) để append vào slice — vì sao cần pointer receiver?
//   3. Thử gọi rect{1, 2}.scale(2) và đọc lỗi compiler.
