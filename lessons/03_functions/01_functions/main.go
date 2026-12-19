// Bài 03.01 — Functions (hàm)
// Nguồn: https://gobyexample.com/functions (mở rộng thêm)
// Chạy:  go run ./lessons/03_functions/01_functions
//
// Mục tiêu:
//   - Khai báo hàm với tham số, kiểu trả về; gom tham số cùng kiểu.
//   - Hiểu Go LUÔN truyền tham số theo giá trị (pass by value) — kể cả slice/map/pointer.
//   - Biết hàm là "first-class value": gán cho biến, truyền làm tham số.
//   - Nắm các quy tắc: không overload, không default parameter, return tường minh.
package main

import (
	"fmt"
	"strings"
)

// plus nhận 2 int và trả về tổng kiểu int.
func plus(a int, b int) int {
	// Go yêu cầu return tường minh; không tự trả về giá trị biểu thức cuối cùng.
	return a + b
}

// Các tham số liên tiếp cùng kiểu có thể gom lại, chỉ ghi kiểu ở tham số cuối.
func plusPlus(a, b, c int) int {
	return a + b + c
}

// Hàm không trả về gì thì bỏ phần kiểu trả về.
func greet(name string) {
	fmt.Println("Xin chào,", name)
}

// Tham số không dùng có thể đặt tên `_` (hay gặp khi implement interface/callback).
func ignoreSecond(a int, _ string) int { return a }

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	res := plus(1, 2)
	fmt.Println("1+2 =", res) // Output: 1+2 = 3

	res = plusPlus(1, 2, 3)
	fmt.Println("1+2+3 =", res) // Output: 1+2+3 = 6

	/* ======================= 2. Hàm không trả về, tham số _ ======================= */
	fmt.Println("==== 2. Hàm không trả về, tham số _ ====")
	greet("Gopher")                        // Output: Xin chào, Gopher
	fmt.Println(ignoreSecond(7, "bỏ qua")) // Output: 7

	/* ======================= 3. Pass by value ======================= */
	fmt.Println("==== 3. Pass by value ====")
	// Go copy giá trị đối số vào tham số. Sửa tham số không ảnh hưởng biến của caller.
	x := 10
	double(x)
	fmt.Println(x) // Output: 10
	// Muốn hàm sửa được biến của caller -> truyền con trỏ.
	doublePtr(&x)
	fmt.Println(x) // Output: 20

	// Slice cũng được copy, nhưng thứ được copy là slice header (ptr, len, cap)
	// -> cùng trỏ vào một backing array -> sửa phần tử thì caller thấy.
	nums := []int{1, 2, 3}
	zeroFirst(nums)
	fmt.Println(nums) // Output: [0 2 3]
	// Map cũng tương tự (copy "con trỏ" nội bộ).
	m := map[string]int{}
	setKey(m)
	fmt.Println(m) // Output: map[k:1]
	// GOTCHA: Gán lại cả slice/map bên trong hàm (s = ...) thì caller KHÔNG thấy.

	/* ======================= 4. Hàm là first-class value ======================= */
	fmt.Println("==== 4. Hàm là first-class value ====")
	// Gán hàm cho biến. Kiểu của biến là func(int, int) int.
	op := plus
	fmt.Printf("%T => %d\n", op, op(3, 4)) // Output: func(int, int) int => 7

	// Hàm ẩn danh (anonymous function / function literal).
	square := func(n int) int { return n * n }
	fmt.Println(square(5)) // Output: 25

	// Gọi ngay hàm ẩn danh (IIFE).
	fmt.Println(func(a, b int) int { return a * b }(6, 7)) // Output: 42

	// Truyền hàm làm tham số.
	fmt.Println(apply(10, square))              // Output: 100
	fmt.Println(strings.Map(func(r rune) rune { // stdlib dùng rất nhiều
		if r == 'a' {
			return 'A'
		}
		return r
	}, "banana")) // Output: bAnAnA

	// Zero value của kiểu func là nil; gọi hàm nil sẽ panic.
	var f func()
	fmt.Println(f == nil) // Output: true
	// GOTCHA: hàm chỉ so sánh được với nil, không so sánh 2 hàm với nhau được.

	/* ======================= 5. Những thứ Go KHÔNG có ======================= */
	fmt.Println("==== 5. Những thứ Go KHÔNG có ====")
	// - Không overload: không thể có 2 hàm `plus` khác tham số trong cùng package.
	// - Không tham số mặc định (default parameter): dùng struct option / variadic / functional options.
	// - Không named arguments khi gọi.
	// TIP: Thay vì default parameter, dùng struct cấu hình có zero value hợp lý:
	fmt.Println(connect(Config{Host: "db.local"}))                  // Output: db.local:5432 (timeout 30s)
	fmt.Println(connect(Config{Host: "x", Port: 1, TimeoutSec: 5})) // Output: x:1 (timeout 5s)

	/* ======================= 6. Hàm, thứ tự khai báo và init ======================= */
	fmt.Println("==== 6. Hàm, thứ tự khai báo và init ====")
	// Hàm cấp package có thể khai báo ở BẤT KỲ đâu trong package (không cần khai báo trước).
	// `func init()` chạy tự động trước main (dùng hạn chế: khó test, khó đọc).
	fmt.Println("initialized:", initialized) // Output: initialized: true
}

var initialized bool

func init() { initialized = true }

func double(n int)     { n *= 2 }
func doublePtr(n *int) { *n *= 2 }

func zeroFirst(s []int) {
	if len(s) > 0 {
		s[0] = 0
	}
}

func setKey(m map[string]int) { m["k"] = 1 }

// apply nhận một hàm làm tham số.
func apply(v int, fn func(int) int) int { return fn(v) }

// Config: zero value của các field được hiểu là "dùng mặc định".
type Config struct {
	Host       string
	Port       int
	TimeoutSec int
}

func connect(c Config) string {
	if c.Port == 0 {
		c.Port = 5432 // c là bản sao, sửa thoải mái
	}
	if c.TimeoutSec == 0 {
		c.TimeoutSec = 30
	}
	return fmt.Sprintf("%s:%d (timeout %ds)", c.Host, c.Port, c.TimeoutSec)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm max3(a, b, c int) int (thử cả cách dùng builtin max của Go 1.21).
//   2. Viết hàm swap(a, b *int) đổi giá trị hai biến của caller.
//   3. Thử khai báo thêm `func plus(a, b float64) float64` và đọc lỗi biên dịch.
