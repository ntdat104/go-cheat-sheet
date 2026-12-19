// Bài 03.02 — Multiple return values (nhiều giá trị trả về)
// Nguồn: https://gobyexample.com/multiple-return-values (mở rộng thêm)
// Chạy:  go run ./lessons/03_functions/02_multiple_return_values
//
// Mục tiêu:
//   - Trả về nhiều giá trị, nhận bằng multiple assignment, bỏ qua bằng `_`.
//   - Thành thạo idiom (result, error) và (value, ok).
//   - Hiểu named return values, naked return và khi nào nên/không nên dùng.
//   - Kết hợp named return + defer để sửa giá trị trả về.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// (int, int) trong chữ ký cho biết hàm trả về 2 int.
func vals() (int, int) {
	return 3, 7
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	a, b := vals()
	fmt.Println(a) // Output: 3
	fmt.Println(b) // Output: 7

	// Chỉ lấy một phần kết quả: dùng blank identifier `_`.
	_, c := vals()
	fmt.Println(c) // Output: 7

	/* ======================= 2. Idiom (result, error) ======================= */
	fmt.Println("==== 2. Idiom (result, error) ====")
	// Quy ước: error là giá trị trả về CUỐI CÙNG. Kiểm tra err trước khi dùng result.
	if q, err := divide(10, 2); err == nil {
		fmt.Println("10/2 =", q) // Output: 10/2 = 5
	}
	if _, err := divide(1, 0); err != nil {
		fmt.Println("lỗi:", err) // Output: lỗi: chia cho 0
	}
	// GOTCHA: khi err != nil, các giá trị khác thường là zero value và KHÔNG nên dùng.

	/* ======================= 3. Idiom (value, ok) ======================= */
	fmt.Println("==== 3. Idiom (value, ok) ====")
	// Dùng bool thay error khi "không tìm thấy" là trường hợp bình thường, không cần lý do.
	users := map[int]string{1: "An", 2: "Bình"}
	if name, ok := findUser(users, 2); ok {
		fmt.Println("tìm thấy:", name) // Output: tìm thấy: Bình
	}
	_, ok := findUser(users, 99)
	fmt.Println("99 tồn tại?", ok) // Output: 99 tồn tại? false

	/* ======================= 4. Named return values ======================= */
	fmt.Println("==== 4. Named return values ====")
	// Kết quả có tên được khởi tạo bằng zero value và đóng vai trò như biến local.
	mn, mx := minMax([]int{4, 1, 9, 3})
	fmt.Println(mn, mx) // Output: 1 9
	// TIP: Named return làm tài liệu rõ nghĩa hơn, ví dụ (lat, lng float64) thay vì (float64, float64).
	// GOTCHA: "naked return" (return không kèm giá trị) khó đọc ở hàm dài — chỉ dùng ở hàm ngắn.
	fmt.Println(split(17)) // Output: 7 10

	/* ======================= 5. Named return + defer ======================= */
	fmt.Println("==== 5. Named return + defer ====")
	// defer chạy SAU khi return gán giá trị cho kết quả có tên => có thể sửa kết quả.
	// Ứng dụng thật: bọc lỗi, chuyển panic thành error.
	_, err := parsePort("abc")
	fmt.Println(err) // Output: parsePort "abc": strconv.Atoi: parsing "abc": invalid syntax
	v, err := safeDiv(1, 0)
	fmt.Println(v, err) // Output: 0 recovered: runtime error: integer divide by zero

	/* ======================= 6. Chuyển tiếp nhiều giá trị ======================= */
	fmt.Println("==== 6. Chuyển tiếp nhiều giá trị ====")
	// Kết quả nhiều giá trị có thể truyền thẳng làm đối số của hàm khác nếu khớp số lượng/kiểu.
	fmt.Println(sum2(vals())) // Output: 10
	fmt.Println(vals())       // Output: 3 7
	// GOTCHA: không thể trộn: sum3(vals(), 1) là lỗi biên dịch.
	// GOTCHA: không thể dùng trực tiếp trong biểu thức: vals() + 1 là lỗi.

	/* ======================= 7. Gotcha := với nhiều giá trị ======================= */
	fmt.Println("==== 7. Gotcha := với nhiều giá trị ====")
	// := tái sử dụng biến đã có trong CÙNG scope (cần ít nhất 1 biến mới).
	n1, err := strconv.Atoi("1")
	n2, err := strconv.Atoi("2") // err được gán lại, n2 mới
	fmt.Println(n1+n2, err)      // Output: 3 <nil>
	// TIP: Trả về quá 3 giá trị thường là dấu hiệu nên gom vào struct.
}

var errDivZero = errors.New("chia cho 0")

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errDivZero
	}
	return a / b, nil
}

func findUser(m map[int]string, id int) (string, bool) {
	name, ok := m[id]
	return name, ok
}

// minMax với named results; return tường minh vẫn được khuyến khích.
func minMax(xs []int) (minV, maxV int) {
	if len(xs) == 0 {
		return 0, 0
	}
	minV, maxV = xs[0], xs[0]
	for _, x := range xs[1:] {
		minV = min(minV, x)
		maxV = max(maxV, x)
	}
	return minV, maxV
}

// split: ví dụ naked return từ Tour of Go — chấp nhận được vì hàm rất ngắn.
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func parsePort(s string) (port int, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("parsePort %q: %w", s, err) // sửa err sau khi return đã gán
		}
	}()
	return strconv.Atoi(s)
}

func safeDiv(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}

func sum2(a, b int) int { return a + b }

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm stats(xs []float64) (mean, stddev float64).
//   2. Viết divmod(a, b int) (q, r int, err error) dùng named results.
//   3. Bỏ `if err != nil` trong defer của parsePort và xem điều gì xảy ra khi s hợp lệ.
