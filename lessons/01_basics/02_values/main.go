// Bài 01.02 — Values (giá trị và kiểu cơ bản)
// Nguồn: https://gobyexample.com/values (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/02_values
//
// Mục tiêu:
//   - Làm quen với các kiểu giá trị cơ bản: string, số nguyên, số thực, bool.
//   - Biết đầy đủ "họ" kiểu số: int8..int64, uint8..uint64, float32/64, byte, rune.
//   - Hiểu zero value (giá trị mặc định) của từng kiểu.
//   - Nắm các bẫy về chia số nguyên, so sánh float.
package main

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// String có thể nối bằng `+`.
	fmt.Println("go" + "lang") // Output: golang

	// Số nguyên và số thực.
	fmt.Println("1+1 =", 1+1)         // Output: 1+1 = 2
	fmt.Println("7.0/3.0 =", 7.0/3.0) // Output: 7.0/3.0 = 2.3333333333333335

	// Boolean với các toán tử logic quen thuộc.
	fmt.Println(true && false) // Output: false
	fmt.Println(true || false) // Output: true
	fmt.Println(!true)         // Output: false

	/* ======================= 2. Các kiểu cơ bản ======================= */
	fmt.Println("==== 2. Các kiểu cơ bản ====")
	// Số nguyên có dấu: int8, int16, int32, int64, int (32 hoặc 64 bit tùy nền tảng; hầu hết là 64).
	// Số nguyên không dấu: uint8, uint16, uint32, uint64, uint, uintptr.
	// Số thực: float32, float64. Số phức: complex64, complex128.
	// Alias: byte = uint8 (một byte dữ liệu), rune = int32 (một Unicode code point).
	var (
		i   int        = 42
		i8  int8       = -128
		u8  uint8      = 255
		f32 float32    = 3.14
		f64 float64    = 3.14
		b   byte       = 'A'
		r   rune       = 'ệ' // rune literal dùng dấu nháy đơn
		c   complex128 = complex(1, 2)
	)
	fmt.Println(i, i8, u8, f32, f64, b, r, c) // Output: 42 -128 255 3.14 3.14 65 7879 (1+2i)
	fmt.Printf("%T %T %T %T\n", b, r, f32, c) // Output: uint8 int32 float32 complex128

	// unsafe.Sizeof cho biết số byte một giá trị chiếm trong bộ nhớ.
	fmt.Println("sizeof int:", unsafe.Sizeof(i), "int8:", unsafe.Sizeof(i8)) // Output (ví dụ): sizeof int: 8 int8: 1

	// Giới hạn của các kiểu nằm trong package math.
	fmt.Println(math.MaxInt8, math.MinInt8, math.MaxUint8) // Output: 127 -128 255
	fmt.Println(math.MaxInt64)                             // Output: 9223372036854775807

	/* ======================= 3. Zero value ======================= */
	fmt.Println("==== 3. Zero value ====")
	// Mọi biến trong Go đều được khởi tạo. Không có "giá trị rác" như C.
	var zi int
	var zf float64
	var zb bool
	var zs string
	var zp *int
	var zsl []int
	var zm map[string]int
	fmt.Printf("%v %v %v %q %v %v %v\n", zi, zf, zb, zs, zp, zsl, zm)
	// Output: 0 0 false "" <nil> [] map[]
	fmt.Println(zp == nil, zsl == nil, zm == nil) // Output: true true true
	// TIP: Thiết kế kiểu sao cho zero value dùng được ngay ("make the zero value useful"),
	// ví dụ sync.Mutex, bytes.Buffer, strings.Builder đều dùng được mà không cần khởi tạo.

	/* ======================= 4. Phép toán số học ======================= */
	fmt.Println("==== 4. Phép toán số học ====")
	// GOTCHA: chia hai số nguyên cho kết quả nguyên (cắt phần thập phân, làm tròn về 0).
	fmt.Println(7/2, -7/2) // Output: 3 -3
	fmt.Println(7%3, -7%3) // Output: 1 -1
	// Muốn kết quả thực thì phải có ít nhất một toán hạng là float.
	fmt.Println(7.0/2, float64(7)/2) // Output: 3.5 3.5

	// GOTCHA: float không chính xác tuyệt đối (IEEE 754).
	fmt.Println(0.1+0.2 == 0.3) // Output: true   (hằng số tính ở compile-time với độ chính xác cao!)
	x, y := 0.1, 0.2
	fmt.Println(x+y == 0.3, x+y) // Output: false 0.30000000000000004
	// TIP: so sánh float bằng sai số epsilon.
	fmt.Println(math.Abs(x+y-0.3) < 1e-9) // Output: true

	// Chia float cho 0 không panic, cho ra Inf; chia int cho 0 (biến) thì panic.
	zero := 0.0
	fmt.Println(1/zero, -1/zero, math.IsNaN(zero/zero)) // Output: +Inf -Inf true

	/* ======================= 5. String là bất biến ======================= */
	fmt.Println("==== 5. String là bất biến ====")
	s := "hello"
	// s[0] = 'H' // lỗi biên dịch: cannot assign to s[0] (string là immutable).
	s = "H" + s[1:]        // tạo string mới
	fmt.Println(s, len(s)) // Output: Hello 5
	// Raw string dùng backtick: không xử lý escape, có thể nhiều dòng.
	raw := `C:\path\n`
	fmt.Println(raw) // Output: C:\path\n
	// GOTCHA: len(string) là số BYTE, không phải số ký tự.
	fmt.Println(len("Việt")) // Output: 6

	/* ======================= 6. Bool ======================= */
	fmt.Println("==== 6. Bool ====")
	// GOTCHA: Go không tự chuyển số sang bool. `if 1 {}` là lỗi biên dịch.
	// && và || có short-circuit: vế phải không được tính nếu vế trái đã quyết định kết quả.
	calls := 0
	check := func() bool { calls++; return true }
	_ = false && check()
	_ = true || check()
	fmt.Println("check được gọi", calls, "lần") // Output: check được gọi 0 lần
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. In math.MaxUint32 và math.SmallestNonzeroFloat64.
//   2. Thử `var u uint8 = 256` và đọc lỗi biên dịch.
//   3. Tính 1/3 với int và float64, so sánh kết quả.
