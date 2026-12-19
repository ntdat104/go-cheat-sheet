// Bài 01.04 — Constants (hằng số)
// Nguồn: https://gobyexample.com/constants (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/04_constants
//
// Mục tiêu:
//   - Khai báo hằng số bằng `const`, hiểu hằng được tính ở compile-time.
//   - Phân biệt untyped constant và typed constant.
//   - Dùng `iota` để tạo enum, bit flag, đơn vị (KB, MB...).
//   - Hiểu lỗi overflow được phát hiện ngay khi biên dịch.
package main

import (
	"fmt"
	"math"
	"time"
)

// `const` khai báo một giá trị hằng.
const s string = "constant"

/* Enum bằng iota: iota bắt đầu từ 0 trong mỗi khối const và tăng 1 mỗi dòng. */

// Weekday là một kiểu riêng để compiler giúp kiểm tra (không trộn lẫn với int thường).
type Weekday int

const (
	Sunday  Weekday = iota // 0
	Monday                 // 1 — lặp lại biểu thức "Weekday = iota" ngầm định
	Tuesday                // 2
	Wednesday
	Thursday
	Friday
	Saturday
)

// String giúp fmt in tên thay vì số (sẽ học kỹ ở chặng interfaces).
func (d Weekday) String() string {
	return [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[d]
}

// Đơn vị kích thước: bỏ qua giá trị 0 bằng `_`, dùng iota trong biểu thức.
const (
	_  = iota
	KB = 1 << (10 * iota) // 1 << 10
	MB                    // 1 << 20
	GB                    // 1 << 30
)

// Bit flag: mỗi hằng là một bit riêng, kết hợp bằng |.
type Perm uint8

const (
	Read  Perm = 1 << iota // 1
	Write                  // 2
	Exec                   // 4
)

// TIP: Bắt đầu enum từ 1 (hoặc có giá trị Unknown = 0) để zero value không vô tình
// mang nghĩa hợp lệ.
type Status int

const (
	StatusUnknown Status = iota
	StatusActive
	StatusBanned
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	fmt.Println(s) // Output: constant

	// `const` có thể xuất hiện ở bất kỳ đâu mà `var` xuất hiện được.
	const n = 500000000

	// Biểu thức hằng được tính với độ chính xác tùy ý (arbitrary precision).
	const d = 3e20 / n
	fmt.Println(d) // Output: 6e+11

	// Hằng số dạng số không có kiểu cho tới khi được gán kiểu, ví dụ bằng chuyển kiểu.
	fmt.Println(int64(d)) // Output: 600000000000

	// Hoặc được gán kiểu theo ngữ cảnh: math.Sin cần float64 nên n trở thành float64.
	fmt.Println(math.Sin(n)) // Output: -0.28470407323754404

	/* ======================= 2. Untyped vs typed ======================= */
	fmt.Println("==== 2. Untyped vs typed ====")
	const untyped = 10      // untyped integer constant
	const typed int32 = 10  // typed constant
	var f float64 = untyped // OK: untyped tự "thích nghi" với float64
	var i64 int64 = untyped // OK
	// var bad int64 = typed // LỖI: cannot use typed (constant of type int32) as int64
	fmt.Println(f, i64, typed) // Output: 10 10 10

	// Hằng untyped có "kiểu mặc định" khi cần: int, float64, rune, string, bool, complex128.
	x := untyped
	y := 2.5
	r := 'A'
	fmt.Printf("%T %T %T\n", x, y, r) // Output: int float64 int32

	// Đây là lý do có thể viết time.Sleep(2 * time.Second): 2 là untyped, tự thành Duration.
	fmt.Println(2 * time.Second) // Output: 2s
	// GOTCHA: nhưng với BIẾN thì không được:
	secs := 2
	// time.Sleep(secs * time.Second) // LỖI: mismatched types int and time.Duration
	fmt.Println(time.Duration(secs) * time.Second) // Output: 2s

	/* ======================= 3. Độ chính xác tùy ý ======================= */
	fmt.Println("==== 3. Độ chính xác tùy ý ====")
	// Hằng trung gian có thể vượt quá mọi kiểu, miễn kết quả cuối vừa kiểu đích.
	const huge = 1 << 100
	fmt.Println(huge >> 98) // Output: 4
	// fmt.Println(huge) // LỖI: cannot use huge (untyped int constant 1267...) as int value (overflows)

	/* ======================= 4. Overflow khi compile ======================= */
	fmt.Println("==== 4. Overflow khi compile ====")
	// var b byte = 256        // LỖI compile: cannot use 256 (untyped int constant) as byte value (overflows)
	// const big int8 = 200    // LỖI compile: cannot use 200 (untyped int constant) as int8 value ... (overflows)
	// Nhưng overflow với BIẾN thì xảy ra lúc runtime, im lặng "quay vòng" (wrap around):
	var b byte = 255
	b++
	fmt.Println(b) // Output: 0
	// GOTCHA: Go không báo lỗi integer overflow lúc runtime. Xem bài 01.08.

	/* ======================= 5. iota ======================= */
	fmt.Println("==== 5. iota ====")
	fmt.Println(Sunday, Wednesday, Saturday)          // Output: Sun Wed Sat
	fmt.Println(int(Monday), int(Saturday))           // Output: 1 6
	fmt.Println(KB, MB, GB)                           // Output: 1024 1048576 1073741824
	perm := Read | Write                              // kết hợp quyền
	fmt.Println(perm, perm&Exec != 0, perm&Read != 0) // Output: 3 false true
	var st Status
	fmt.Println(st == StatusUnknown) // Output: true

	// Trong cùng dòng, iota có cùng giá trị.
	const (
		a0, a1 = iota, iota * 10 // 0, 0
		b0, b1                   // 1, 10
	)
	fmt.Println(a0, a1, b0, b1) // Output: 0 0 1 10

	/* ======================= 6. Những gì KHÔNG thể là hằng ======================= */
	fmt.Println("==== 6. Những gì KHÔNG thể là hằng ====")
	// Chỉ có hằng boolean, rune, số, string. Slice, map, struct, kết quả hàm runtime đều không được.
	// const xs = []int{1, 2}       // LỖI
	// const now = time.Now()       // LỖI: không phải hằng
	const l = len("hello") // OK: len của string hằng là hằng
	fmt.Println(l)         // Output: 5
	// TIP: Muốn "hằng" kiểu slice/map thì dùng biến package + không export, hoặc hàm trả về bản sao.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm TB vào khối KB/MB/GB và in ra.
//   2. Bỏ comment dòng `var bad int64 = typed` và đọc lỗi.
//   3. Tạo enum Color (Red, Green, Blue) bắt đầu từ 1 kèm method String().
