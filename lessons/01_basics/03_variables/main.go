// Bài 01.03 — Variables (biến)
// Nguồn: https://gobyexample.com/variables (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/03_variables
//
// Mục tiêu:
//   - Khai báo biến bằng `var` và `:=`, biết khi nào dùng cái nào.
//   - Hiểu zero value, suy luận kiểu (type inference).
//   - Gán nhiều biến cùng lúc, hoán đổi giá trị, blank identifier `_`.
//   - Nhận diện bẫy shadowing (che biến) — nguồn bug rất phổ biến.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Biến cấp package: chỉ dùng được `var`, KHÔNG dùng được `:=`.
var appName = "go-cheat-sheet"

// Khối var gom nhiều khai báo cho gọn.
var (
	maxRetry    = 3
	debug       bool // zero value: false
	defaultPort int  = 8080
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// `var` khai báo 1 hoặc nhiều biến.
	var a = "initial"
	fmt.Println(a) // Output: initial

	// Khai báo nhiều biến cùng lúc.
	var b, c int = 1, 2
	fmt.Println(b, c) // Output: 1 2

	// Go tự suy luận kiểu từ giá trị khởi tạo.
	var d = true
	fmt.Println(d) // Output: true

	// Biến không khởi tạo sẽ mang zero value. Với int là 0.
	var e int
	fmt.Println(e) // Output: 0

	// `:=` là cú pháp ngắn cho khai báo + khởi tạo; chỉ dùng được BÊN TRONG hàm.
	f := "apple"   // tương đương var f string = "apple"
	fmt.Println(f) // Output: apple

	/* ======================= 2. var vs := ======================= */
	fmt.Println("==== 2. var vs := ====")
	fmt.Println(appName, maxRetry, debug, defaultPort) // Output: go-cheat-sheet 3 false 8080
	// TIP (idiom thường dùng):
	//   - `x := value`      khi có giá trị khởi tạo ngay (phổ biến nhất trong hàm).
	//   - `var x T`         khi muốn zero value (vd: var buf bytes.Buffer, var count int).
	//   - `var x T = value` khi muốn kiểu khác với kiểu mặc định của literal.
	var ratio float32 = 1 // nếu viết ratio := 1 thì ratio là int
	n := 1
	fmt.Printf("%T %T\n", ratio, n) // Output: float32 int

	// `:=` cần ít nhất MỘT biến mới ở vế trái; các biến cũ sẽ chỉ được gán lại.
	x, err := strconv.Atoi("10")
	y, err := strconv.Atoi("20") // y mới, err được gán lại (không phải khai báo mới)
	fmt.Println(x+y, err)        // Output: 30 <nil>
	// x, err := strconv.Atoi("1") // lỗi biên dịch: no new variables on left side of :=

	/* ======================= 3. Multiple assignment ======================= */
	fmt.Println("==== 3. Multiple assignment ====")
	p, q := 1, 2
	// Vế phải được tính xong toàn bộ rồi mới gán -> hoán đổi không cần biến tạm.
	p, q = q, p
	fmt.Println(p, q) // Output: 2 1

	// Fibonacci bằng multiple assignment.
	fa, fb := 0, 1
	for range 10 {
		fa, fb = fb, fa+fb
	}
	fmt.Println("fib(10) =", fa) // Output: fib(10) = 55

	/* ======================= 4. Blank identifier _ ======================= */
	fmt.Println("==== 4. Blank identifier _ ====")
	// `_` nhận giá trị rồi vứt bỏ. Dùng khi hàm trả nhiều giá trị mà ta không cần hết.
	_, err = strconv.Atoi("abc")
	fmt.Println(err != nil) // Output: true
	// GOTCHA: biến local khai báo mà không dùng => lỗi "declared and not used".
	// Dùng `_ = v` tạm thời khi đang debug (nhưng đừng để lại trong code thật).
	unused := 42
	_ = unused

	/* ======================= 5. Shadowing ======================= */
	fmt.Println("==== 5. Shadowing ====")
	// Mỗi khối { } tạo scope mới. `:=` trong scope con tạo biến MỚI che biến ngoài.
	level := "outer"
	if true {
		level := "inner"   // biến mới, chỉ sống trong khối if
		fmt.Println(level) // Output: inner
	}
	fmt.Println(level) // Output: outer

	// GOTCHA kinh điển: shadow `err` trong khối con, lỗi bị "nuốt" mất.
	fmt.Println("buggy:", loadBuggy()) // Output: buggy: <nil>
	fmt.Println("fixed:", loadFixed()) // Output: fixed: config not found
	// TIP: `go vet -vettool=$(which shadow)` (golang.org/x/tools) có thể phát hiện shadowing.
	//      Linter như golangci-lint cũng có check này.

	/* ======================= 6. Scope và vòng đời ======================= */
	fmt.Println("==== 6. Scope và vòng đời ====")
	// Biến trong Go được escape analysis quyết định nằm ở stack hay heap.
	// Trả về con trỏ tới biến local là HOÀN TOÀN AN TOÀN (khác C).
	ptr := newCounter()
	*ptr++
	fmt.Println(*ptr) // Output: 101
}

var errNotFound = errors.New("config not found")

func find() (string, error) { return "", errNotFound }

// loadBuggy: `err` trong khối if là biến MỚI, err bên ngoài vẫn nil.
func loadBuggy() error {
	var err error
	if true {
		_, err := find() // shadow!
		_ = err
	}
	return err
}

// loadFixed: dùng `=` để gán vào biến err đã có.
func loadFixed() error {
	var err error
	if true {
		_, err = find()
	}
	return err
}

func newCounter() *int {
	v := 100
	return &v // v "escape" lên heap, vẫn sống sau khi hàm return
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi `var ratio float32 = 1` thành `ratio := 1` và quan sát %T.
//   2. Viết lại ví dụ Fibonacci để in 10 số đầu tiên trên một dòng.
//   3. Thử viết `count := 0` ở cấp package và đọc lỗi biên dịch.
